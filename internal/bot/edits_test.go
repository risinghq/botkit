package bot_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot"
	"github.com/risinghq/botkit/messaging"
)

// tagged wants the messages for the bot, and keeps the text of those it got.
type tagged struct {
	appFunc
}

func (tagged) Wants(msg messaging.Message) bool { return msg.ForBot() }

func TestAnEditThatTagsTheBotIsAnsweredOnce(t *testing.T) {
	t.Parallel()

	served := make(chan string, 10)
	env := start(t, tagged{func(_ context.Context, msg messaging.Message, _ *messaging.Chat) error {
		served <- msg.Text

		return nil
	}}, bot.Options{})

	noon := time.Date(2026, 9, 27, 12, 0, 0, 0, time.UTC)
	write := func(author messaging.Address, id, text string, after time.Duration, edited bool) {
		env.client.Deliver(messaging.Message{
			ID: id, Sender: author, Chat: group, Group: true, Text: text, Time: noon.Add(after), Edited: edited,
		})
	}

	write(alice, "1", "why?", 0, false)
	write(alice, "1", "but why?", time.Minute, true)
	write(bob, "1", "@bot from someone else", time.Minute, true)
	write(alice, "1", "@bot why?", time.Minute, true)
	write(alice, "1", "@bot why??", 2*time.Minute, true)

	write(alice, "2", "@bot hello", 0, false)
	write(alice, "2", "@bot hello!", time.Minute, true)

	write(alice, "3", "old", 0, false)
	write(alice, "3", "@bot old", time.Hour, true)

	write(alice, "4", "@bot unknown", 0, true)

	env.stop()
	env.wait(t)
	close(served)

	got := slices.Sorted(func(yield func(string) bool) {
		for text := range served {
			if !yield(text) {
				return
			}
		}
	})
	if want := []string{"@bot hello", "@bot why?"}; !slices.Equal(got, want) {
		t.Errorf("answered %q, want %q", got, want)
	}
}
