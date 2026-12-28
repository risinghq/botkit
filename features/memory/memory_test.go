package memory_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/risinghq/botkit"
	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/discord"
	"github.com/risinghq/botkit/features/memory"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	ana   = "ana"
	luis  = "luis"
	owner = "owner"

	// elsewhere is another chat with the same members.
	elsewhere = "announcements"

	feature = "memory"
	title   = "Memories"

	vegan  = "Ana is vegan"
	friday = "The demo is on Friday"
)

// group is a bot with a stand-in for its AI, which uses a tool when someone writes
// "use" to it.
type group struct {
	*botkittest.Room

	tools *module.Toolbox
}

func newGroup(t *testing.T, earlier ...module.New) group {
	t.Helper()

	var tools module.Toolbox

	listener := func(context.Context, module.Host) (module.Module, error) {
		return module.Module{Equip: func(all module.Toolbox) { tools = all }}, nil
	}

	room := botkittest.NewServer(t, botkit.Bot{
		Name:      "parrot",
		Platforms: []messaging.Platform{discord.Platform()},
		Modules:   append(earlier, memory.New, botkittest.Puppet, listener),
	})

	return group{Room: room, tools: &tools}
}

// remember saves text for whom, a person or the group, and returns what the AI hears.
func (g group) remember(from, whom, text string) string {
	return g.Write(from, fmt.Sprintf(`%s use remember {"text": %q, "of": %q}`, botkittest.Tag, text, whom)).Text()
}

func (g group) use(from, tool, input string) string {
	return g.Write(from, botkittest.Tag+" use "+tool+" "+input).Text()
}

// known is what the AI reads in chat with every question, and what it reads only
// when person asks.
func (g group) known(t *testing.T, chat, person messaging.Address) (always, ofPerson string) {
	t.Helper()

	always, err := g.tools.Known(t.Context(), chat)
	if err != nil {
		t.Fatal(err)
	}

	ofPerson, err = g.tools.KnownOf(t.Context(), messaging.Message{Chat: chat, User: person, Group: true})
	if err != nil {
		t.Fatal(err)
	}

	return always, ofPerson
}

func expectPart(t *testing.T, got, want string) {
	t.Helper()

	if !strings.Contains(got, want) {
		t.Errorf("%q does not have %q", got, want)
	}
}

func expect(t *testing.T, got, want string) {
	t.Helper()

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTheAIReadsAboutAPersonOnlyWhenThatPersonWrites(t *testing.T) {
	t.Parallel()

	room := newGroup(t)

	expect(t, room.remember(ana, "person", vegan), "Saved as [1], about this person.")
	expect(t, room.remember(ana, "group", friday), "Saved as [2], for everyone in this group.")
	room.Press(feature, title, "Remember everywhere", "", `{"text": "Be kind"}`)

	always, ofAna := room.known(t, "general", ana)
	expectPart(t, always, "[2] "+friday+" (from ana, ")
	expectPart(t, always, "[3] (everywhere) Be kind (from the operator, ")
	expectPart(t, ofAna, "[1] "+vegan+" (from ana, ")

	if strings.Contains(always, vegan) || strings.Contains(ofAna, friday) {
		t.Errorf("the two kinds are mixed: %q and %q", always, ofAna)
	}

	_, ofLuis := room.known(t, "general", luis)
	expect(t, ofLuis, "")

	always, ofAna = room.known(t, elsewhere, ana)
	expect(t, ofAna, "")

	if strings.Contains(always, friday) || !strings.Contains(always, "Be kind") {
		t.Errorf("another chat knows %q", always)
	}

	expect(t, room.Write(ana, "!memories").Text(), "About you:\n- "+vegan+"\nIn this chat:\n- "+friday+"\n- Be kind")
	expect(t, room.Write(luis, "!memories").Text(), "In this chat:\n- "+friday+"\n- Be kind")
}

func TestTheAILooksUpWhatOthersToldIt(t *testing.T) {
	t.Parallel()

	room := newGroup(t)
	room.remember(ana, "person", vegan)
	room.remember(luis, "person", "Luis is not vegan")

	const nothing = "Nobody else here told you anything with those words."

	expectPart(t, room.use(luis, "recall", `{"words": "ana"}`), "[1] "+vegan)
	expect(t, room.use(ana, "recall", `{"words": "ana"}`), nothing)
	expect(t, room.In(elsewhere).Write(luis, botkittest.Tag+` use recall {"words": "ana"}`).Text(), nothing)
}

func TestOnlyWhoSavedAMemoryOrManagesTheGroupChangesIt(t *testing.T) {
	t.Parallel()

	room := newGroup(t)
	room.remember(ana, "person", vegan)
	room.remember(ana, "group", friday)
	room.remember(luis, "person", "Luis sings")
	room.Press(feature, title, "Remember everywhere", "", `{"text": "Be kind"}`)

	const refused = "You don't have permission to do that here."

	expectPart(t, room.use(luis, "remember", `{"text": "Ana eats meat", "of": "person", "replaces": 1}`), refused)
	expectPart(t, room.use(luis, "forget", `{"numbers": [2]}`), refused)
	// One refusal keeps them all.
	expectPart(t, room.use(luis, "forget", `{"numbers": [3, 1]}`), refused)
	expectPart(t, room.use(owner, "forget", `{"numbers": [4]}`), "No memory of this chat has the number 4.")
	expectPart(t, room.In(elsewhere).Write(ana, botkittest.Tag+` use forget {"numbers": [1]}`).Text(),
		"No memory of this chat has the number 1.")

	expect(t, room.use(ana, "remember", `{"text": "Ana eats fish", "of": "person", "replaces": 1}`), "Changed [1], which was: "+vegan+"\nIf that said something else that is still true, save it as a memory of its own.")
	expect(t, room.use(owner, "forget", `{"numbers": [2, 3]}`), "Forgot: "+friday+" | Luis sings")

	_, ofAna := room.known(t, "general", ana)
	expectPart(t, ofAna, "[1] Ana eats fish")
	expect(t, room.Write(luis, "!memories").Text(), "In this chat:\n- Be kind")
}

func TestNobodyFillsTheMemoriesOfAGroupAlone(t *testing.T) {
	t.Parallel()

	room := newGroup(t)

	for range 10 {
		expectPart(t, room.remember(ana, "group", "one more thing"), "for everyone in this group.")
	}

	expectPart(t, room.remember(ana, "group", "too much"), "up to 10 of them from one person")
	expectPart(t, room.remember(luis, "group", "a thing"), "for everyone in this group.")

	for range 20 {
		expectPart(t, room.remember(ana, "person", "one more thing"), "about this person.")
	}

	expectPart(t, room.remember(ana, "person", "too much"), "up to 20 memories about one person")
	expectPart(t, room.remember(luis, "person", strings.Repeat("ñ", 301)), "A memory has up to 300 characters.")
}

func TestADirectChatRemembersForItsOnePerson(t *testing.T) {
	t.Parallel()

	room := newGroup(t)

	expect(t, room.WriteDirect(ana, `use remember {"text": "Ana is vegan", "of": "person"}`).Text(), "Saved as [1], for this chat.")
	expect(t, room.WriteDirect(ana, "!memories").Text(), "In this chat:\n- "+vegan)
	expect(t, room.Write(ana, "!memories").Text(), "I remember nothing about you or this chat. Tag me and ask me to remember something.")
	expect(t, room.WriteDirect(ana, `use forget {"numbers": [1]}`).Text(), "Forgot: "+vegan)
}

func TestTheOperatorChangesAndClearsMemories(t *testing.T) {
	t.Parallel()

	room := newGroup(t)
	room.remember(ana, "person", vegan)
	room.Press(feature, title, "Remember in a chat", "", `{"chat": "general", "text": "The  demo is on Friday"}`)

	shown := func() []string {
		rows := room.Page(feature, title).Rows
		texts := make([]string, 0, len(rows))

		for _, row := range rows {
			texts = append(texts, fmt.Sprint(row.Cells[0]))
		}

		return texts
	}

	if got := shown(); !slices.Equal(got, []string{friday, vegan}) {
		t.Errorf("the page shows %q", got)
	}

	expect(t, room.Press(feature, title, "Change", "1", `{"text": "Ana eats fish"}`), "Saved.")
	expect(t, room.Press(feature, title, "Forget", "2", `{}`), "Forgotten.")

	if got := shown(); !slices.Equal(got, []string{"Ana eats fish"}) {
		t.Errorf("after a change and a removal the page shows %q", got)
	}

	room.Press(feature, title, "Clear a chat", "", `{"chat": "general"}`)

	if got := shown(); len(got) != 0 {
		t.Errorf("the cleared chat still has %q", got)
	}
}

func TestMemoriesOfAnOlderReleaseStay(t *testing.T) {
	t.Parallel()

	for name, columns := range map[string]string{
		"azumi_memories":     "author TEXT NOT NULL DEFAULT 'ana', owner TEXT NOT NULL DEFAULT 'ana'",
		"assistant_memories": "unused INTEGER",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			room := newGroup(t, func(ctx context.Context, host module.Host) (module.Module, error) {
				_, err := host.Database.ExecContext(ctx, "CREATE TABLE "+name+` (id INTEGER PRIMARY KEY AUTOINCREMENT,
					chat TEXT NOT NULL, text TEXT NOT NULL, at INTEGER NOT NULL, `+columns+`);
					INSERT INTO `+name+` (chat, text, at) VALUES ('general', 'The demo is on Friday', 0)`)
				if err != nil {
					return module.Module{}, fmt.Errorf("fill the older table: %w", err)
				}

				return module.Module{}, nil
			})

			always, _ := room.known(t, "general", ana)
			expectPart(t, always, "[1] "+friday)
			expect(t, room.remember(ana, "group", vegan), "Saved as [2], for everyone in this group.")
		})
	}
}
