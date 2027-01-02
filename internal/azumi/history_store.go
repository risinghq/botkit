package azumi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/internal/azumi/internal/tables"
	"github.com/risinghq/botkit/messaging"
)

// A chat keeps its last keptExchanges. The conversation grows to mostExchanges before it
// is cut back to them: the API reads a conversation from its cache only while its start
// stays the same, and dropping one exchange with each answer would change it every time.
const (
	keptExchanges = 10
	mostExchanges = 20
)

// quietSpell ends a conversation. The model writes the way its earlier answers in the
// conversation do, so answers of last week would set the tone of today.
const quietSpell = 6 * time.Hour

// history is the one conversation that each chat has with the bot, whoever asks.
type history struct{ tables *tables.Store }

// current is the conversation that chat is in at now, oldest first. It starts after the
// last quiet spell, and not a fixed time ago, so that its start stays the same.
func (h history) current(ctx context.Context, chat messaging.Address, now time.Time) ([]ai.Exchange, error) {
	kept, err := h.of(ctx, chat)
	if err != nil {
		return nil, err
	}

	next := now

	for i := range slices.Backward(kept) {
		asked := kept[i].Question.At
		if next.Sub(asked) > quietSpell {
			return kept[i+1:], nil
		}

		next = asked
	}

	return kept, nil
}

// of is what the bot keeps of its conversations with chat, oldest first.
func (h history) of(ctx context.Context, chat messaging.Address) ([]ai.Exchange, error) {
	rows, err := h.tables.LastExchanges(ctx, tables.LastExchangesParams{Chat: chat, Most: mostExchanges})
	if err != nil {
		return nil, fmt.Errorf("read the conversation: %w", err)
	}

	slices.Reverse(rows)

	return each(rows, func(row *tables.Exchange) ai.Exchange {
		return ai.Exchange{
			Question: ai.Question{At: time.Unix(row.At, 0), From: row.Asker, Text: row.Question},
			Used:     row.Used, Answer: row.Answer,
		}
	}), nil
}

// save adds made to the conversation, without its picture, and drops what is too
// old for it.
func (h history) save(ctx context.Context, msg messaging.Message, made ai.Exchange) error {
	asked := made.Question.WithoutPicture()

	err := h.tables.Together(ctx, func(change *tables.Queries) error {
		return errors.Join(
			change.AddExchange(ctx, tables.AddExchangeParams{
				Chat: msg.Chat, Asker: asked.From, Question: asked.Text, Used: made.Used, Answer: made.Answer, At: asked.At.Unix(),
			}),
			change.CutExchanges(ctx, tables.CutExchangesParams{Chat: msg.Chat, Kept: keptExchanges, Most: mostExchanges}))
	})
	if err != nil {
		return fmt.Errorf("save an exchange: %w", err)
	}

	return nil
}

func deleteConversation(ctx context.Context, change *sql.Tx, chat messaging.Address) error {
	return forget(ctx, tables.New(change), chat)
}

func (h history) clear(ctx context.Context, chat messaging.Address) error {
	return h.tables.Together(ctx, func(change *tables.Queries) error { return forget(ctx, change, chat) })
}

// forget deletes the conversation of chat, and the answers kept from it for review.
func forget(ctx context.Context, change *tables.Queries, chat messaging.Address) error {
	err := errors.Join(change.RemoveExchangesOf(ctx, chat), change.RemoveAnswersOf(ctx, chat))
	if err != nil {
		return fmt.Errorf("delete the conversation of a chat: %w", err)
	}

	return nil
}
