package cli_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

func TestTheOverviewCountsOnlyTheMessagesTheBotAnswered(t *testing.T) {
	t.Parallel()

	const (
		question = "what time is it?"
		urgent   = "what time is it? hurry"
	)

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	client := fake.New()
	cmd := siteBot()
	cmd.Configure = serving(module.Module{OnMessage: func(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
		switch msg.Text {
		case question:
			return chat.Send(ctx, "Ten.")
		case urgent:
			_, err := chat.Notify(ctx, "Ten!")

			return err //nolint:wrapcheck // The bot only logs it.
		default:
			return chat.React(ctx, "👍")
		}
	}})

	url, _ := listening(ctx, t, cmd, client)

	err := client.WaitConnected(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// The bot takes the messages of a chat in order, so the last one is counted last.
	for _, text := range []string{question, "thanks", urgent} {
		client.Deliver(messaging.Message{Sender: alice, PushName: "Ana", Text: text})
	}

	got := waitForAnswers(t, operatorWith(t, url, sitePassword), 2)
	if got.Name != "Direct chat with Ana" || got.Answers != 2 {
		t.Errorf("the overview shows %+v, want two answers to Ana", got)
	}
}

// waitForAnswers returns the busiest chat of the overview once it has count answers.
func waitForAnswers(t *testing.T, browser *visitor, count int64) module.ActiveChat {
	t.Helper()

	deadline := time.Now().Add(time.Minute)

	for {
		var overview struct {
			Activity module.Activity `json:"activity"`
		}

		status, answer := browser.ask(http.MethodGet, overviewPath, "")
		if status != http.StatusOK {
			t.Fatalf("the overview: %d %s", status, answer)
		}

		err := json.Unmarshal([]byte(answer), &overview)
		if err != nil {
			t.Fatal(err)
		}

		if chats := overview.Activity.Chats; len(chats) > 0 && chats[0].Answers >= count {
			return chats[0]
		}

		if time.Now().After(deadline) {
			t.Fatalf("the overview shows %+v, want %d answers", overview.Activity, count)
		}
	}
}
