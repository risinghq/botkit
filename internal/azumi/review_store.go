package azumi

import (
	"context"
	"fmt"
	"time"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/internal/azumi/internal/tables"
	"github.com/risinghq/botkit/messaging"
)

// reviewStore is the only one that reads and writes the answers that the operator
// can review. The conversation has its own table, because it is cut by count and
// holds no answer that failed.
type reviewStore struct{ tables *tables.Store }

// given is an answer of the model, or its failure.
type given struct {
	id             int64
	chat           messaging.Address
	message        string
	version, model string
	// wording is the number of the version of the rules that it followed.
	wording  int64
	exchange ai.Exchange
	failure  string
	took     time.Duration
	cost     ai.Dollars
	searches int64
	verdict  verdict
}

// verdict is what the operator thinks of an answer.
type verdict int64

const (
	good verdict = 1
	bad  verdict = -1
)

// judge reports false when the answer is gone.
func (s reviewStore) judge(ctx context.Context, number int64, thought verdict) (bool, error) {
	changed, err := s.tables.JudgeAnswer(ctx, tables.JudgeAnswerParams{Verdict: int64(thought), ID: number})
	if err != nil {
		return false, fmt.Errorf("mark an answer: %w", err)
	}

	return changed > 0, nil
}

func (s reviewStore) add(ctx context.Context, one *given) error {
	asked := one.exchange.Question.WithoutPicture()

	err := s.tables.AddAnswer(ctx, tables.AddAnswerParams{
		Chat: one.chat, Message: one.message, Version: one.version, Model: one.model, Wording: one.wording,
		Asker: asked.From, Question: asked.Text, Used: one.exchange.Used, Answer: one.exchange.Answer,
		Failure: one.failure, Took: one.took.Milliseconds(), Micros: one.cost, Searches: one.searches, At: asked.At.Unix(),
	})
	if err != nil {
		return fmt.Errorf("keep an answer for review: %w", err)
	}

	return nil
}

// since lists the answers to what was asked from then on, oldest first.
func (s reviewStore) since(ctx context.Context, from time.Time) ([]given, error) {
	rows, err := s.tables.AnswersSince(ctx, from.Unix())
	if err != nil {
		return nil, fmt.Errorf("read the answers: %w", err)
	}

	return each(rows, func(row *tables.Answer) given {
		return given{
			id: row.ID, chat: row.Chat, message: row.Message, version: row.Version, model: row.Model, wording: row.Wording,
			exchange: ai.Exchange{
				Question: ai.Question{At: time.Unix(row.At, 0), From: row.Asker, Text: row.Question},
				Used:     row.Used, Answer: row.Answer,
			},
			failure: row.Failure, took: time.Duration(row.Took) * time.Millisecond, cost: row.Micros, searches: row.Searches,
			verdict: verdict(row.Verdict),
		}
	}), nil
}

func (s reviewStore) deleteBefore(ctx context.Context, before time.Time) error {
	err := s.tables.DropAnswersBefore(ctx, before.Unix())
	if err != nil {
		return fmt.Errorf("delete the old answers: %w", err)
	}

	return nil
}
