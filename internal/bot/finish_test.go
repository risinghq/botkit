package bot_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot"
	"github.com/risinghq/botkit/messaging"
)

// slowly answers every message once release is closed, or fails when ctx ends.
func slowly(release <-chan struct{}) appFunc {
	return func(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
		select {
		case <-release:
			return chat.Send(ctx, "answer to "+msg.Text)
		case <-ctx.Done():
			return context.Cause(ctx)
		}
	}
}

func TestStoppingFinishesTheAnswersAndLeavesNewMessagesWithTheService(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	env := start(t, slowly(release), bot.Options{MaxInFlight: 1})

	env.client.Deliver(direct(alice, "one"))
	env.client.Deliver(direct(bob, "two")) // waits in the line
	env.stop()
	eventually(t, "the hold", env.client.Holding)
	env.client.Deliver(direct(alice, "three"))
	close(release)

	err := env.result(t)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run() = %v, want the end of its context", err)
	}

	sent := env.client.Sent()
	if len(sent) != 2 || sent[0].Text != "answer to one" || sent[1].Text != "answer to two" {
		t.Errorf("sent %v, want both answers", sent)
	}

	if held := env.client.Held(); len(held) != 1 || held[0].Text != "three" {
		t.Errorf("the service keeps %v, want the message that came while stopping", held)
	}
}

func TestStoppingGivesUpOnAnAnswerThatTakesTooLong(t *testing.T) {
	t.Parallel()

	env := start(t, slowly(nil), bot.Options{})
	env.bot.SetFinish(20 * time.Millisecond)
	env.client.Deliver(direct(alice, "one"))
	env.stop()
	env.wait(t)

	if sent := env.client.Sent(); len(sent) != 0 {
		t.Errorf("sent %v after giving up", sent)
	}
}

func TestASessionEndCutsTheLastAnswersShort(t *testing.T) {
	t.Parallel()

	env := start(t, slowly(nil), bot.Options{})
	env.client.Deliver(direct(alice, "one"))
	env.stop()
	eventually(t, "the hold", env.client.Holding)
	env.client.EndSession(messaging.LoggedOut, "")

	end, ended := errors.AsType[*messaging.SessionEndedError](env.result(t))
	if !ended || end.Reason != messaging.LoggedOut {
		t.Errorf("Run() = %v, want the end of the session", end)
	}
}
