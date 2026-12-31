package inbox_test

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot"
	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/inbox"
	"github.com/risinghq/botkit/internal/sqlite"
	"github.com/risinghq/botkit/messaging"
)

const (
	ana   messaging.Address = "51900000001@s.whatsapp.net"
	bea   messaging.Address = "51900000002@s.whatsapp.net"
	hello                   = "hello"
	wait                    = 5 * time.Second
)

type handler func(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error

func (h handler) Handle(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
	return h(ctx, msg, chat)
}

func newStore(t *testing.T) *sql.DB {
	t.Helper()

	database, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "bot.db"), sqlite.WithoutSync())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		closeErr := database.Close()
		if closeErr != nil {
			t.Error(closeErr)
		}
	})

	return database
}

func open(t *testing.T, database *sql.DB) *inbox.Inbox {
	t.Helper()

	store, err := inbox.Open(t.Context(), database, fake.New(), slog.New(slog.NewTextHandler(t.Output(), nil)))
	if err != nil {
		t.Fatal(err)
	}

	return store
}

// start runs a bot on database until the test ends, or until the returned stop.
func start(t *testing.T, database *sql.DB, app handler, chats ...messaging.Address) (client *fake.Client, stop func()) {
	t.Helper()

	client = fake.New()
	runtime := bot.New(client, app, slog.New(slog.NewTextHandler(t.Output(), nil)), bot.Options{Inbox: open(t, database), Chats: chats})
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan error, 1)

	go func() { stopped <- runtime.Run(ctx) }()

	stop = sync.OnceFunc(func() {
		cancel()

		select {
		case <-stopped: //nolint:errcheck // how the bot stopped is not what these tests check.
		case <-time.After(wait):
			t.Error("the bot did not stop")
		}
	})
	t.Cleanup(stop)

	waiting, end := context.WithTimeout(t.Context(), wait)
	defer end()

	err := client.WaitConnected(waiting)
	if err != nil {
		t.Fatal(err)
	}

	return client, stop
}

// crash runs a bot that dies in the middle of its answers to msgs, or to what an
// earlier crash left. To the next bot, one that hangs for good looks the same.
func crash(t *testing.T, database *sql.DB, msgs ...messaging.Message) {
	t.Helper()

	begun := make(chan struct{}, 1+len(msgs))
	release := make(chan struct{})

	client, stop := start(t, database, func(context.Context, messaging.Message, *messaging.Chat) error {
		begun <- struct{}{}

		<-release

		return nil
	})

	t.Cleanup(func() {
		close(release)
		stop()
	})

	for index := range msgs {
		client.Deliver(msgs[index])
	}

	for range max(1, len(msgs)) {
		select {
		case <-begun:
		case <-time.After(wait):
			t.Fatal("the bot never began to answer")
		}
	}
}

func echo(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
	return chat.Send(ctx, "answer to "+msg.Text) //nolint:wrapcheck // the test reads what was sent.
}

func sentTexts(client *fake.Client) []string {
	sent := client.Sent()
	texts := make([]string, 0, len(sent))

	for _, each := range sent {
		texts = append(texts, each.Text)
	}

	slices.Sort(texts)

	return texts
}

func waitForTexts(t *testing.T, client *fake.Client, want ...string) {
	t.Helper()

	waiting, end := context.WithTimeout(t.Context(), wait)
	defer end()

	err := client.WaitForActivity(waiting, len(want)-1, 0)
	if err != nil {
		t.Fatal(err)
	}

	if texts := sentTexts(client); !slices.Equal(texts, want) {
		t.Errorf("sent %q, want %q", texts, want)
	}
}

func left(t *testing.T, database *sql.DB) []bot.Kept {
	t.Helper()

	kept, err := open(t, database).Left(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	return kept
}

func TestTheNextRunAnswersWhatACrashLeft(t *testing.T) {
	t.Parallel()

	database := newStore(t)
	first := messaging.Message{ID: "1", Sender: ana, Text: hello}
	crash(t, database, first, messaging.Message{ID: "2", Sender: bea, Text: "two"})

	client, stop := start(t, database, echo)
	client.Deliver(first) // the service had no receipt for it.
	client.Deliver(messaging.Message{ID: "3", Sender: ana, Text: "three"})

	waitForTexts(t, client, "answer to hello", "answer to three", "answer to two")
	stop()

	if kept := left(t, database); len(kept) != 0 {
		t.Errorf("the inbox still holds %v", kept)
	}
}

func TestAMessageThatCrashesTheBotTwiceIsGivenUp(t *testing.T) {
	t.Parallel()

	database := newStore(t)
	crash(t, database, messaging.Message{ID: "1", Sender: ana, Text: "poison"}, messaging.Message{ID: "2", Sender: bea, Text: "fine"})
	crash(t, database)

	client, _ := start(t, database, echo)
	waitForTexts(t, client, "answer to fine")
}

func TestAttachmentsComeBack(t *testing.T) {
	t.Parallel()

	database := newStore(t)
	crash(t, database, messaging.Message{
		ID: "1", Sender: ana, Text: "what is this?",
		Media: &messaging.Media{Kind: messaging.MediaImage, MIME: "image/png", Raw: []byte("a cat")},
		Quoted: &messaging.Quoted{ID: "0", Text: "look", Media: &messaging.Media{
			Kind: messaging.MediaSticker, Raw: []byte("a wave"),
			Sound: &messaging.Media{Kind: messaging.MediaAudio, Raw: []byte("a meow")},
		}},
	})

	client, _ := start(t, database, func(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
		seen := msg.Media.MIME + " " + msg.Quoted.Text

		var seenSb227 strings.Builder

		for _, media := range []*messaging.Media{msg.Media, msg.Quoted.Media, msg.Quoted.Media.Sound} {
			data, err := chat.Download(ctx, media)
			if err != nil {
				return err //nolint:wrapcheck // the test reads what was sent.
			}

			seenSb227.WriteString(", " + string(data))
		}

		seen += seenSb227.String()

		return chat.Send(ctx, seen)
	})
	waitForTexts(t, client, "image/png look, a cat, a wave, a meow")
}

func TestAnAnswerThatTheEndOfTheSessionCutOffStays(t *testing.T) {
	t.Parallel()

	database := newStore(t)
	begun := make(chan struct{})

	client, stop := start(t, database, func(ctx context.Context, _ messaging.Message, _ *messaging.Chat) error {
		close(begun)
		<-ctx.Done()

		return context.Cause(ctx)
	})
	client.Deliver(messaging.Message{ID: "1", Sender: ana, Text: hello})
	<-begun
	client.EndSession(messaging.LoggedOut, "")
	stop()

	next, _ := start(t, database, echo)
	waitForTexts(t, next, "answer to hello")
}

func TestWhatNeedsNoAnswerLeavesTheInbox(t *testing.T) {
	t.Parallel()

	one := messaging.Message{ID: "1", Sender: ana, Text: hello}
	two := messaging.Message{ID: "2", Sender: bea, Text: "two"}

	t.Run("a failed answer", func(t *testing.T) {
		t.Parallel()

		database := newStore(t)
		client, stop := start(t, database, func(context.Context, messaging.Message, *messaging.Chat) error {
			return errors.New("the model is down") //nolint:err113 // any error does.
		})
		client.Deliver(one)
		stop()

		if kept := left(t, database); len(kept) != 0 {
			t.Errorf("the inbox still holds %v", kept)
		}
	})

	t.Run("a chat where the bot no longer works", func(t *testing.T) {
		t.Parallel()

		database := newStore(t)
		crash(t, database, one, two)

		client, stop := start(t, database, echo, bea)
		waitForTexts(t, client, "answer to two")
		stop()

		if kept := left(t, database); len(kept) != 0 {
			t.Errorf("the inbox still holds %v", kept)
		}
	})

	t.Run("a message of last week", func(t *testing.T) {
		t.Parallel()

		database := newStore(t)
		crash(t, database, one)

		_, err := database.ExecContext(t.Context(), "UPDATE inbox_messages SET at = at - 7 * 24 * 3600 * 1000")
		if err != nil {
			t.Fatal(err)
		}

		if kept := left(t, database); len(kept) != 0 {
			t.Errorf("Left() = %v, want none", kept)
		}
	})
}
