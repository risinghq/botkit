package azumi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // for a host without the timezone database.

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/internal/azumi/internal/tables"
	"github.com/risinghq/botkit/internal/openweb"
	"github.com/risinghq/botkit/internal/unasked"
	"github.com/risinghq/botkit/internal/youtube"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	limitsFeature = "limits"
	quotedFeature = "quoted messages"
	searchFeature = "web search"

	defaultTimeout = 3 * time.Minute
	saveTimeout    = 5 * time.Second

	resetDone = "Done, I forgot this conversation. I still have what I was asked to remember."
	tangled   = "I got tangled up with that one. Could you ask me again?"

	// partPause is between two messages that the bot sends in one go.
	partPause = 1200 * time.Millisecond
	// keptLines is how much of what the bot joined stays in its conversation.
	keptLines = 15
	// wordless is what the operator reads when only a tool spoke.
	wordless = "(No words, only what a tool sent.)"
)

// resetWord starts the message that ends a conversation. People type it after the
// tag, so it is no command of the kit.
var resetWord = regexp.MustCompile(`(?i)^/reset\b`)

// answers is the module that everything else of the bot is reached through.
type answers struct {
	model    ai.Model
	about    about
	tools    module.Toolbox
	switches *module.Switches
	history  history
	shown    *shown
	recent   *recent
	quiet    quiet
	journal  *journal
	limits   limits
	usage    usage
	hearing  hearing
	review   review
	wordings wordings

	zone    *time.Location
	direct  bool
	timeout time.Duration
	// patience is how long an answer takes before the bot shows that it is at work.
	patience time.Duration
	log      *slog.Logger
}

// newAnswers is a module.New.
func newAnswers(ctx context.Context, host module.Host) (module.Module, error) {
	return build(ctx, host, outside{allowed: openweb.IsPublic, ytdlp: youtube.Find(), patience: patience})
}

// outside is what differs between the bot and one in a test.
type outside struct {
	patience time.Duration
	// allowed accepts the addresses that the bot may open.
	allowed func(netip.AddrPort) bool
	// ytdlp is the path of yt-dlp, or "" without one.
	ytdlp string
}

// build puts the bot together. Its module has no name, because a bot that does not
// answer is one that is off.
func build(ctx context.Context, host module.Host, world outside) (module.Module, error) {
	address := host.Env.String("AZUMI_API_URL", "https://api.anthropic.com")
	offerSettings(host.Env, address)

	name := host.Env.String("AZUMI_MODEL", "claude-haiku-5-5")
	model, unknown := ai.New(host.Env.Required("AZUMI_API_KEY"), address, name)
	zone, noZone := time.LoadLocation(host.Env.String("AZUMI_TIME_ZONE", "UTC"))

	stored := tables.NewStore(host.Database)
	helped := supporters{store: supportersStore{tables: stored}, chipIn: strings.TrimSpace(host.Env.String("AZUMI_CHIP_IN", ""))}
	perMinute := host.Env.Int("AZUMI_PER_MINUTE", 1, 1)
	used := usage{store: usageStore{tables: stored}, zone: zone, log: host.Log}

	bot := &answers{
		model:    model,
		switches: host.Switches,
		history:  history{tables: stored},
		shown:    newShown(),
		recent:   newRecent(),
		quiet:    quiet{tables: stored},
		limits: limits{
			store: limitsStore{tables: stored}, supporters: helped.store, usage: used, perMinute: perMinute,
			forSupporters: max(host.Env.Int("AZUMI_PER_MINUTE_SUPPORTERS", supportersPerMinute, 1), perMinute),
			perGroup:      host.Env.Int("AZUMI_PER_MINUTE_GROUP", groupPerMinute, 0),
			perDay:        ai.Cents(host.Env.Int("AZUMI_CENTS_PER_DAY", 0, 0)),
		},
		usage:   used,
		hearing: hearing{speech: host.Speech, switches: host.Switches, log: host.Log},
		review: review{
			store: reviewStore{tables: stored}, wordings: wordingStore{tables: stored}, version: host.Version, model: name, log: host.Log,
		},
		wordings: wordings{store: wordingStore{tables: stored}, answers: reviewStore{tables: stored}},
		zone:     zone,
		direct:   host.Env.Bool("AZUMI_DIRECT_CHATS", false),
		timeout:  host.Env.Duration("AZUMI_TIMEOUT", defaultTimeout, time.Second),
		patience: world.patience,
		log:      host.Log,
	}
	bot.about = about{model: name, direct: bot.direct}
	files := openweb.NewFiles(world.allowed)
	sent := &sending{
		files: files, usage: bot.usage, log: host.Log, tts: host.TTS,
		voices: strings.Fields(strings.ReplaceAll(host.Env.String("AZUMI_VOICES", defaultVoices), ",", " ")),
	}
	taken := &pictures{log: host.Log}
	seen := &portraits{
		files: files, model: model, modelName: name, usage: bot.usage, known: make(map[messaging.Address][]messaging.Entity),
	}
	shared := &stickers{
		shelf: shelf{tables: stored}, switches: host.Switches, usage: bot.usage, log: host.Log, direct: bot.direct,
		model: model, modelName: name, files: files,
	}
	folder := host.Env.String("AZUMI_STICKERS", "")
	coding, noApp := newHub(host, githubStore{tables: stored}, shared.shelf)

	notes := &journal{
		journalStore: journalStore{tables: stored}, model: model, modelName: name, usage: bot.usage, log: host.Log,
	}
	bot.journal = notes
	summed := summaries{
		store: summariesStore{tables: stored}, journal: notes, switches: host.Switches, nameChat: host.NameChat, zone: zone, log: host.Log,
	}
	joining := joiner{
		store: joiningStore{tables: stored}, journal: notes, switches: host.Switches, zone: zone, log: host.Log, joinIn: bot.joinIn,
	}
	removing := &removals{store: removalsStore{tables: stored}, log: host.Log}
	voted := newLeaderboard(host, leaderboardStore{tables: stored})

	notes.readers = append(notes.readers, summed.reads, joining.reads)

	// Only now, so that the bot names every other bad setting with these.
	if unknown != nil {
		return module.Module{}, fmt.Errorf("AZUMI_MODEL: %w", unknown)
	}

	if noZone != nil {
		return module.Module{}, fmt.Errorf("AZUMI_TIME_ZONE: %w", noZone)
	}

	if noApp != nil {
		return module.Module{}, noApp
	}

	voted.journal, voted.history, voted.pictures, voted.zone = notes, bot.history, taken, zone

	watched := &videos{usage: bot.usage, log: host.Log, model: model, modelName: name, stickers: shared}

	err := errors.Join(shared.equip(ctx, host.TTS), sent.equip(ctx),
		taken.equip(ctx, openweb.Dialer(world.allowed)), watched.equip(ctx, world.ytdlp))
	if err != nil {
		return module.Module{}, err
	}

	watched.converter = sent.converter

	err = stored.Create(ctx)
	if err != nil {
		return module.Module{}, err
	}

	shared.library, err = openLibrary(ctx, shared.shelf, folder)
	if err != nil {
		return module.Module{}, fmt.Errorf("AZUMI_STICKERS: %w", err)
	}

	answering := "Answers in groups when someone tags it or replies to it."
	if bot.direct {
		answering = "Answers in private chats, and in groups when someone tags it or replies to it."
	}

	planned := roadmap{store: roadmapStore{tables: stored}, supporters: helped.store}

	return module.Module{
		Front:     front{switches: host.Switches, roadmap: planned.store, chipIn: helped.chipIn, url: host.URL, log: host.Log}.module(),
		Equip:     func(tools module.Toolbox) { bot.tools = tools },
		Wants:     bot.wants,
		OnMessage: bot.handle,
		OnDelete:  deleteConversation,
		Carries: []module.Cargo{
			{Title: "Conversations", Stays: "What was said in one chat would make no sense in another."},
			{Title: "Settings of a group", Stays: "The tone, summaries, joining in, removals and the leaderboard have a page each, where you add the other group."},
		},
		Jobs: []module.Job{
			{Name: "forget old calls", Every: keepCalls, Always: true, Run: bot.limits.prune},
			{Name: "forget old answers", Every: pruneAnswersEvery, Always: true, Run: bot.review.prune},
			{Name: "look at new stickers", Every: lookAtStickers, Run: shared.lookAtNew},
		},
		Parts: slices.Concat([]module.Module{
			{Name: "answers", Fixed: true, About: answering, Page: bot.review.page()},
			bot.wordings.module(),
			{Name: "about itself", Fixed: true, About: "Knows what it is, what it can do now and what it runs on, and says so when someone asks."},
			{Name: "connection", Fixed: true, About: "Connects again on its own when a chat service drops it."},
			{Name: limitsFeature, About: "Limits how many messages a minute each person gets answered.", Page: bot.limits.page()},
			{Name: quotedFeature, About: "Sees the message that someone replies to when they tag the bot."},
			bot.recent.module(),
			bot.quiet.module(),
			seen.module(),
			bot.hearing.module(),
			{Name: searchFeature, About: "Searches the web with the paid search of Claude, for what the bot's own search does not find."},
			checklist{store: checklistStore{tables: stored}}.module(),
			reminders{store: remindersStore{tables: stored}, zone: zone, carryOut: bot.carryOut}.module(),
			reactions{log: host.Log}.module(),
			bot.usage.module(),
			helped.module(),
			planned.module(),
			notes.module(),
			summed.module(),
			joining.module(),
			removing.module(),
		}, sent.modules(), watched.modules(), taken.modules(), shared.modules(), coding.modules(ctx), voted.modules()),
	}, nil
}

func (a *answers) wants(msg messaging.Message) bool {
	return msg.ForBot() && (msg.Group || a.direct) && a.saysSomething(msg)
}

// saysSomething reports whether msg has something to answer. A picture may be what
// the bot asked for, but a sticker alone is only a reaction.
func (a *answers) saysSomething(msg messaging.Message) bool {
	hasPicture := msg.Media != nil && msg.Media.Kind == messaging.MediaImage

	return strings.TrimSpace(msg.Text) != "" || hasPicture || a.hearing.hears(msg.Media)
}

func (a *answers) handle(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
	isUnwanted, err := a.quiet.wants(ctx, msg)
	if err != nil {
		return err
	}

	if isUnwanted {
		a.log.InfoContext(ctx, "left a message for the bot unanswered", "id", msg.ID, "chat", msg.Chat, "reason", "they asked for no answer to a reply")

		return nil
	}

	isAllowed, err := a.allow(ctx, msg, chat)
	if err != nil || !isAllowed {
		return err
	}

	// A receipt is a courtesy, which must not cost the answer.
	err = chat.MarkRead(ctx)
	if err != nil {
		a.log.WarnContext(ctx, "could not mark a message as read", "error", err)
	}

	if resetWord.MatchString(msg.WithoutTag()) {
		return a.reset(ctx, msg, chat)
	}

	return a.answer(ctx, msg, chat)
}

// allow reports whether the author may ask now. It tells them to wait once, and
// leaves what else they write in that minute unanswered.
func (a *answers) allow(ctx context.Context, msg messaging.Message, chat *messaging.Chat) (bool, error) {
	refused, err := a.limits.askMoney(ctx, msg)
	if err == nil && refused == nil && a.switches.On(limitsFeature) {
		refused, err = a.limits.ask(ctx, msg)
	}

	if err != nil || refused == nil {
		return err == nil, err
	}

	a.log.InfoContext(ctx, "left a message for the bot unanswered", "id", msg.ID, "chat", msg.Chat, "reason", refused.text)

	if !refused.isFirst {
		return false, nil
	}

	return false, signal(ctx, chat, refused.emoji, refused.text)
}

func (a *answers) reset(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
	err := a.history.clear(ctx, msg.Chat)
	if err != nil {
		return err
	}

	a.shown.forget(msg.Chat)
	a.recent.forget(msg.Chat)

	return signal(ctx, chat, signDone, resetDone)
}

func (a *answers) answer(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
	stopTyping := chat.ShowTyping(ctx)
	defer stopTyping()

	ctx, stopWorking := showWorking(ctx, chat, a.patience, a.log)
	defer stopWorking()

	reply, failure := a.think(ctx, forAnswer, ai.Prompt{
		Message: msg, Chat: chat, Asked: a.question(ctx, msg, chat), Tools: a.tools,
	})

	stopTyping()

	if failure != nil {
		stopWorking()

		return errors.Join(failure, a.apologize(ctx, reply, chat))
	}

	// Without text, a tool gave the answer.
	if reply.Answer == "" {
		return a.keep(ctx, msg, reply)
	}

	if msg.Group {
		reply.Answer = withoutName(reply.Answer, msg.PushName)
	}

	// Only the first message replies to the person, so that the rest does not notify
	// them again.
	notify := func(ctx context.Context, text string) error {
		_, err := chat.Notify(ctx, text)

		return err
	}

	said, err := sayEach(ctx, unasked.Messages(reply.Answer), notify, sayIn(chat, msg.Chat))
	if len(said) == 0 {
		return err
	}

	reply.Answer = strings.Join(said, "\n\n")

	return errors.Join(err, a.keep(ctx, msg, reply))
}

// carryOut answers a reminder as if its owner had asked for the task just now, but
// without a message to reply to. It reports false when it failed and did nothing.
// Nobody waits for it, so a failure is only logged.
func (a *answers) carryOut(ctx context.Context, transport messaging.Transport, due *reminder, now time.Time) bool {
	msg := messaging.Message{
		Chat: due.chat, Community: due.community, Group: due.isGroup, Time: now,
		Sender: due.person, User: due.person, PushName: due.name, Text: due.task,
	}
	chat := messaging.NewUnaskedChat(transport, msg)

	reply, err := a.think(ctx, forAnswer, ai.Prompt{
		Message: msg, Chat: chat, Asked: ai.Question{At: now, From: due.name, Text: dueNow + "\n" + due.task}, Tools: a.tools,
	})

	var said []string

	if err == nil && reply.Answer != "" {
		say := sayIn(chat, due.chat)
		said, err = sayEach(ctx, unasked.Messages(reply.Answer), say, say)
		reply.Answer = strings.Join(said, "\n\n")
	}

	if err != nil && len(said) == 0 {
		a.log.ErrorContext(ctx, "could not carry out a reminder", "error", err)

		return reply.Used.Acted()
	}

	// What people saw counts, also when the rest of it failed.
	err = errors.Join(err, a.keep(ctx, msg, reply))
	if err != nil {
		a.log.ErrorContext(ctx, "could not finish a reminder", "error", err)
	}

	return true
}

// joinIn says something in the chat of place, which nobody asked for, or nothing when
// the model has nothing to add to what it heard. It returns what it said.
func (a *answers) joinIn(
	ctx context.Context, transport messaging.Transport, place messaging.Message, heard, note string,
) (string, error) {
	isSpent, err := a.limits.isSpent(ctx, place.Time)
	if err != nil || isSpent {
		return "", err
	}

	chat := messaging.NewUnaskedChat(transport, place)

	reply, err := a.think(ctx, forJoining, ai.Prompt{
		Message: place, Chat: chat, Asked: ai.Question{At: place.Time, Text: unasked.Invite(heard, note)},
		Tools: a.tools.Unasked(), Silent: true,
	})

	var said []string

	if err == nil {
		say := sayIn(chat, place.Chat)
		said, err = sayEach(ctx, unasked.Parts(reply.Answer), say, say)
	}

	if len(said) == 0 && !reply.Used.Acted() {
		if errors.Is(err, ai.ErrNoAnswer) {
			return "", nil
		}

		return "", err
	}

	// What people saw counts, also when the rest of it failed.
	reply.Question.Text = unasked.Kept(lastLines(heard, keptLines))
	reply.Answer = strings.Join(said, "\n\n")

	err = errors.Join(err, a.keep(ctx, place, reply))
	if err != nil {
		a.log.ErrorContext(ctx, "could not finish joining in", "error", err)
	}

	if reply.Answer == "" {
		return wordless, nil
	}

	return reply.Answer, nil
}

// say sends one message.
type say func(ctx context.Context, text string) error

// sayIn sends to place, as a reply to nobody.
func sayIn(chat *messaging.Chat, place messaging.Address) say {
	return func(ctx context.Context, text string) error { return chat.SendTo(ctx, place, text) }
}

// sayEach sends the parts one by one, as a person does, and returns those that went.
// The first part goes through first, and the others through next.
func sayEach(ctx context.Context, parts []string, first, next say) ([]string, error) {
	send := first

	for index, part := range parts {
		if index > 0 {
			send = next

			select {
			case <-ctx.Done():
				return parts[:index], fmt.Errorf("say the rest: %w", ctx.Err())
			case <-time.After(partPause):
			}
		}

		err := send(ctx, part)
		if err != nil {
			return parts[:index], err
		}
	}

	return parts, nil
}

func lastLines(text string, most int) string {
	lines := strings.Split(text, "\n")

	return strings.Join(lines[max(0, len(lines)-most):], "\n")
}

// keep adds reply to the conversation, and to what the bot keeps of the chat. The person has it by now, so a stopping bot
// still saves it.
func (a *answers) keep(ctx context.Context, msg messaging.Message, reply ai.Reply) error {
	saving, cancel := context.WithTimeout(context.WithoutCancel(ctx), saveTimeout)
	defer cancel()

	a.shown.keep(msg.Chat, reply.Question)

	return errors.Join(a.history.save(saving, msg, reply.Exchange), a.journal.answered(saving, msg, reply.Answer))
}

// think asks the model. It adds to the prompt what is the same whatever the kind of
// the call: the rules, the conversation of the chat, and the search.
func (a *answers) think(ctx context.Context, kind string, prompt ai.Prompt) (ai.Reply, error) {
	past, err := a.history.current(ctx, prompt.Message.Chat, prompt.Message.Time)
	if err != nil {
		return ai.Reply{}, err
	}

	a.shown.restore(prompt.Message.Chat, past, prompt.Message.Time)

	written, err := a.wordings.current(ctx, prompt.Message.ID)
	if err != nil {
		return ai.Reply{}, err
	}

	prompt.Rules, prompt.Situation = a.rules(&written), a.situation(prompt.Message)
	prompt.Past, prompt.Zone = past, a.zone
	prompt.Search = a.switches.On(searchFeature)

	thinking, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()

	start := time.Now()

	reply, err := a.model.Answer(thinking, prompt)
	if reply.Answer != "" {
		reply.Answer = withSources(reply.Answer, reply.Sources)
	}

	// What it joins in with rests on what others said, who asked it nothing.
	if kind == forAnswer {
		a.review.keep(ctx, &given{
			chat: prompt.Message.Chat, message: prompt.Message.ID, wording: written.number, exchange: reply.Exchange,
			took: time.Since(start), cost: reply.Usage.Cost, searches: reply.Usage.Searches,
		}, err)
	}

	took := reply.Usage
	a.log.InfoContext(ctx, "asked the model",
		"for", kind, "dollars", took.Cost.String(), "input", took.Input, "cached", took.Cached, "output", took.Output,
		"searches", took.Searches, "exchanges", len(past), "answered", err == nil)

	if took != (ai.Usage{}) {
		a.usage.count(ctx, &spent{Usage: took, kind: kind, model: a.about.model}, prompt.Message.Time)
	}

	return reply, err
}

// apologize says that there is no answer, unless a tool has already done what the
// person sees.
func (a *answers) apologize(ctx context.Context, reply ai.Reply, chat *messaging.Chat) error {
	if reply.Used.Acted() {
		return nil
	}

	return signal(ctx, chat, signFailed, tangled)
}

// withSources adds the pages that the answer cites and does not name. They are bare
// links, which a phone shows with a preview.
func withSources(text string, sources []ai.Source) string {
	var missing []string

	for _, cited := range sources {
		if !strings.Contains(text, cited.Page) {
			missing = append(missing, cited.Page)
		}
	}

	if len(missing) == 0 {
		return text
	}

	return text + "\n\n" + strings.Join(missing, "\n")
}
