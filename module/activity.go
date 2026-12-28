package module

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module/internal/tables"
)

const (
	// shownActivity is a day more than the two weeks on the website, because a day
	// there starts at the midnight of the reader.
	shownActivity = 15 * 24 * time.Hour
	keptActivity  = 30 * 24 * time.Hour

	secondsInHour = 3600
)

// Activity is what the bot answered lately.
type Activity struct {
	Hours []ActiveHour `json:"hours"`
	// Chats are those with an answer, the latest first.
	Chats []ActiveChat `json:"chats"`
}

// ActiveHour is an hour with an answer.
type ActiveHour struct {
	At      time.Time `json:"at"`
	Answers int64     `json:"answers"`
}

// ActiveChat is a chat with an answer.
type ActiveChat struct {
	Name    string    `json:"name"`
	Answers int64     `json:"answers"`
	Last    time.Time `json:"last"`
}

// activity counts the messages that the bot answered, and keeps nothing of what
// they say. It does so only in a bot with a website.
type activity struct {
	queries *tables.Queries
	keeps   bool
	log     *slog.Logger
}

// count adds msg. The answer is out already, so a failure only goes to the log.
func (a activity) count(ctx context.Context, msg messaging.Message) {
	if !a.keeps {
		return
	}

	err := a.queries.CountAnswer(ctx, tables.CountAnswerParams{Chat: msg.Chat, Hour: hourOf(msg.Time), Last: msg.Time.Unix()})
	if err != nil {
		a.log.ErrorContext(ctx, "could not count an answer", "error", err)

		return
	}

	err = a.queries.RemoveAnswersBefore(ctx, hourOf(msg.Time.Add(-keptActivity)))
	if err != nil {
		a.log.ErrorContext(ctx, "could not remove old counts of answers", "error", err)
	}
}

// Activity is what the bot answered in the last two weeks.
func (v Visit) Activity(ctx context.Context) (Activity, error) {
	rows, err := v.directory.queries.AnswersSince(ctx, hourOf(v.Now.Add(-shownActivity)))
	if err != nil {
		return Activity{}, fmt.Errorf("read the counts of answers: %w", err)
	}

	lately := Activity{Hours: []ActiveHour{}, Chats: []ActiveChat{}}
	chats := map[messaging.Address]*ActiveChat{}

	for _, row := range rows {
		at := time.Unix(row.Hour*secondsInHour, 0).UTC()
		if count := len(lately.Hours); count == 0 || !lately.Hours[count-1].At.Equal(at) {
			lately.Hours = append(lately.Hours, ActiveHour{At: at})
		}

		lately.Hours[len(lately.Hours)-1].Answers += row.Answers

		if chats[row.Chat] == nil {
			chats[row.Chat] = &ActiveChat{Name: v.Chat(ctx, row.Chat)}
		}

		chats[row.Chat].Answers += row.Answers
		chats[row.Chat].Last = time.Unix(row.Last, 0).UTC()
	}

	for _, chat := range chats {
		lately.Chats = append(lately.Chats, *chat)
	}

	slices.SortFunc(lately.Chats, func(one, other ActiveChat) int {
		return cmp.Or(other.Last.Compare(one.Last), cmp.Compare(one.Name, other.Name))
	})

	return lately, nil
}

func hourOf(at time.Time) int64 { return at.Unix() / secondsInHour }
