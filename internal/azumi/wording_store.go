package azumi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/risinghq/botkit/internal/azumi/internal/tables"
)

// ownWording is the number of the wording that comes with the bot, which has no row.
const ownWording = 0

// wordingStore is the only one that reads and writes how the operator wants the bot
// to write.
type wordingStore struct{ tables *tables.Store }

// style is one version of how the bot writes. Its text never changes, so that an
// answer can name the version it came from.
type style struct {
	number int64
	text   string
	// note says what is different in it.
	note string
	at   time.Time
}

func styleFrom(row *tables.Wording) style {
	return style{number: row.ID, text: row.Text, note: row.Note, at: time.Unix(row.At, 0)}
}

// all lists the versions of the operator, the newest first.
func (s wordingStore) all(ctx context.Context) ([]style, error) {
	rows, err := s.tables.Wordings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the versions of the rules: %w", err)
	}

	return each(rows, styleFrom), nil
}

// with reports false when there is no version number.
func (s wordingStore) with(ctx context.Context, number int64) (style, bool, error) {
	if number == ownWording {
		return style{number: ownWording, text: manner, note: "Comes with the bot, and improves with its updates"}, true, nil
	}

	row, err := s.tables.WordingWith(ctx, number)
	if errors.Is(err, sql.ErrNoRows) {
		return style{}, false, nil
	}

	if err != nil {
		return style{}, false, fmt.Errorf("read a version of the rules: %w", err)
	}

	return styleFrom(&row), true, nil
}

// used has the number of the version that the bot writes by, or of the two that share
// its answers. It is never empty.
func (s wordingStore) used(ctx context.Context) ([]int64, error) {
	numbers, err := inUse(ctx, s.tables.Queries)
	if err != nil {
		return nil, fmt.Errorf("read which rules are in use: %w", err)
	}

	return numbers, nil
}

func inUse(ctx context.Context, queries *tables.Queries) ([]int64, error) {
	numbers, err := queries.WordingsUsed(ctx)
	if err == nil && len(numbers) == 0 {
		numbers = []int64{ownWording}
	}

	return numbers, err
}

// compare makes the version share the answers with the one in use. It reports false,
// and changes nothing, when two share them already or it is the one in use.
func (s wordingStore) compare(ctx context.Context, number int64) (bool, error) {
	isNew := false

	err := s.tables.Together(ctx, func(change *tables.Queries) error {
		numbers, err := inUse(ctx, change)
		if err != nil {
			return err
		}

		isNew = len(numbers) == 1 && numbers[0] != number
		if !isNew {
			return nil
		}

		// The built-in one may be in use without a row.
		return errors.Join(useOnly(ctx, change, numbers[0]), change.UseWording(ctx, number))
	})
	if err != nil {
		return false, fmt.Errorf("compare two versions of the rules: %w", err)
	}

	return isNew, nil
}

// add keeps one, and makes the bot write by it when isUsed. It returns the number.
func (s wordingStore) add(ctx context.Context, one *style, isUsed bool) (int64, error) {
	var number int64

	err := s.tables.Together(ctx, func(change *tables.Queries) error {
		var err error

		number, err = change.AddWording(ctx, tables.AddWordingParams{Text: one.text, Note: one.note, At: one.at.Unix()})
		if err != nil || !isUsed {
			return err
		}

		return useOnly(ctx, change, number)
	})
	if err != nil {
		return 0, fmt.Errorf("save the rules: %w", err)
	}

	return number, nil
}

func (s wordingStore) use(ctx context.Context, number int64) error {
	err := s.tables.Together(ctx, func(change *tables.Queries) error { return useOnly(ctx, change, number) })
	if err != nil {
		return fmt.Errorf("change which rules are in use: %w", err)
	}

	return nil
}

// useOnly replaces the versions in use by number.
func useOnly(ctx context.Context, change *tables.Queries, number int64) error {
	return errors.Join(change.UseNoWording(ctx), change.UseWording(ctx, number))
}

// remove reports false, and keeps the version, while it is in use.
func (s wordingStore) remove(ctx context.Context, number int64) (bool, error) {
	isUsed := false

	err := s.tables.Together(ctx, func(change *tables.Queries) error {
		numbers, err := change.WordingsUsed(ctx)
		if err != nil {
			return err
		}

		isUsed = slices.Contains(numbers, number)
		if isUsed {
			return nil
		}

		return change.RemoveWording(ctx, number)
	})
	if err != nil {
		return false, fmt.Errorf("delete a version of the rules: %w", err)
	}

	return !isUsed, nil
}
