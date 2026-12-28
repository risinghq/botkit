package cli_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// choosing is a bot whose operator chooses its groups on the website.
type choosing struct {
	*visitor

	app    *spy
	client *fake.Client
	// stop stops the bot and waits for it.
	stop func()
}

func newChoosing(t *testing.T, store string) choosing {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancel)

	client := fake.New()
	client.JoinGroups(
		messaging.Entity{Address: group, Name: "Book club"},
		messaging.Entity{Address: otherGroup, Name: "Neighbors"})

	app := newSpy()
	cmd := siteBot()
	cmd.Configure = serving(module.Module{OnMessage: app.Handle})

	url, done := listeningWith(ctx, t, cmd, client, map[string]string{config.KeyChats: "website", config.KeyStore: store})

	err := client.WaitConnected(ctx)
	if err != nil {
		t.Fatal(err)
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	bot := choosing{
		visitor: &visitor{t: t, url: url, client: http.Client{Jar: jar}}, app: app, client: client,
		stop: func() {
			cancel()

			err := stopped(t, done)
			if !errors.Is(err, context.Canceled) {
				t.Errorf("Run() = %v, want context.Canceled", err)
			}
		},
	}
	bot.expect(http.MethodPost, "/site/session", `{"password":"`+sitePassword+`"}`, "")

	return bot
}

func (c choosing) expect(method, path, body, want string) {
	c.t.Helper()

	status, answer := c.ask(method, path, body)
	if status != http.StatusOK || !strings.Contains(answer, want) {
		c.t.Fatalf("%s %s: %d %.900s, want %q", method, path, status, answer, want)
	}
}

func (c choosing) write(sender, chat messaging.Address) {
	c.client.Deliver(messaging.Message{Sender: sender, Chat: chat, Community: chat, Group: true})
}

func TestTheOperatorChoosesTheGroupsOnTheWebsite(t *testing.T) {
	t.Parallel()

	const (
		page    = "/site/pages/chats"
		choose  = page + "/Other%20groups/Work%20here"
		drop    = page + "/Works%20in/Stop%20working%20here"
		theirs  = `{"row":"` + string(group) + `","input":{}}`
		nowhere = "The bot works nowhere yet."

		ignored messaging.Address = "51900000009@s.whatsapp.net"
	)

	store := filepath.Join(t.TempDir(), "chosen.db")
	bot := newChoosing(t, store)

	bot.expect(http.MethodGet, page, "", nowhere)
	bot.expect(http.MethodGet, page, "", "Book club")

	bot.write(ignored, group)
	bot.client.Deliver(messaging.Message{Sender: ignored})
	bot.expect(http.MethodPost, choose, theirs, "Saved.")
	bot.write(ignored, otherGroup)
	bot.write(alice, group)

	if got := handledBy(t, bot.app); got != alice {
		t.Errorf("the bot heard %s, want only what came to the group after it was chosen", got)
	}

	bot.expect(http.MethodPost, drop, theirs, "Saved.")
	bot.expect(http.MethodGet, page, "", nowhere)
	bot.write(ignored, group)
	bot.expect(http.MethodPost, choose, theirs, "Saved.")
	bot.write(bob, group)

	if got := handledBy(t, bot.app); got != bob {
		t.Errorf("the bot heard %s, want nothing from the group while it was not chosen", got)
	}

	bot.stop()

	again := newChoosing(t, store)
	again.write(ignored, otherGroup)
	again.write(alice, group)

	if got := handledBy(t, again.app); got != alice {
		t.Errorf("after a restart the bot heard %s, want only the chosen group", got)
	}

	again.stop()
}

func TestABotWithoutAWebsiteHasNowhereToChooseGroups(t *testing.T) {
	t.Parallel()

	done := started(t.Context(), siteBot(), runEnvironment(t, map[string]string{config.KeyChats: "website"}), using(fake.New()))

	err := stopped(t, done)
	if !errors.Is(err, config.ErrNoWebsite) {
		t.Errorf("Run() = %v, want ErrNoWebsite", err)
	}
}
