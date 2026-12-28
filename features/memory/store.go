package memory

import (
	"context"
	"database/sql"
	_ "embed" // for the schema.
	"errors"
	"fmt"
	"strconv"

	"github.com/risinghq/botkit/features/memory/internal/tables"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	table = "memories"

	// everywhere is the chat of a memory that every chat has.
	everywhere messaging.Address = ""
)

//go:embed internal/tables/schema.sql
var schema string

type store struct {
	database *sql.DB
	queries  *tables.Queries
}

func openStore(ctx context.Context, database *sql.DB) (store, error) {
	err := createTable(ctx, database)
	if err != nil {
		return store{}, fmt.Errorf("create the table of memories: %w", err)
	}

	return store{database: database, queries: tables.New(database)}, nil
}

// createTable also takes over what each bot kept in a table of its own in an older
// release. Those memories were for the whole chat, and the assistant did not keep
// who saved them.
func createTable(ctx context.Context, database *sql.DB) error {
	for _, old := range []string{"azumi_memories", "assistant_memories"} {
		err := module.RenameTable(ctx, database, old, table)
		if err != nil {
			return err
		}
	}

	_, err := database.ExecContext(ctx, schema)
	if err != nil {
		return fmt.Errorf("run the schema: %w", err)
	}

	for _, column := range []struct{ name, definition string }{
		{"author", "TEXT NOT NULL DEFAULT ''"},
		{"owner", "TEXT NOT NULL DEFAULT ''"},
		{"personal", "BOOLEAN NOT NULL DEFAULT FALSE"},
	} {
		err := module.AddColumn(ctx, database, table, column.name, column.definition)
		if err != nil {
			return err
		}
	}

	return nil
}

// all lists the newest first.
func (s store) all(ctx context.Context) ([]tables.Memory, error) {
	return listed(s.queries.AllMemories(ctx))
}

// of lists all that only chat has.
func (s store) of(ctx context.Context, chat messaging.Address) ([]tables.Memory, error) {
	return listed(s.queries.MemoriesOf(ctx, chat))
}

func (s store) sharedIn(ctx context.Context, chat messaging.Address) ([]tables.Memory, error) {
	return listed(s.queries.SharedIn(ctx, chat))
}

func (s store) personalOf(ctx context.Context, chat, owner messaging.Address) ([]tables.Memory, error) {
	return listed(s.queries.PersonalOf(ctx, tables.PersonalOfParams{Chat: chat, Owner: owner}))
}

func listed(kept []tables.Memory, err error) ([]tables.Memory, error) {
	if err != nil {
		return nil, fmt.Errorf("list the memories: %w", err)
	}

	return kept, nil
}

func (s store) count(ctx context.Context) (int, error) {
	kept, err := s.queries.CountMemories(ctx)
	if err != nil {
		return 0, fmt.Errorf("count the memories: %w", err)
	}

	return int(kept), nil
}

// add returns the number of the new memory. It refuses when there is no room for it.
func (s store) add(ctx context.Context, fact tables.AddMemoryParams) (int64, error) {
	number, err := s.queries.AddMemory(ctx, fact)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, noRoom(fact)
	}

	if err != nil {
		return 0, fmt.Errorf("save a memory: %w", err)
	}

	return number, nil
}

func noRoom(fact tables.AddMemoryParams) error {
	switch {
	case fact.Personal:
		return messaging.Refuse("I keep up to %d memories about one person here. One has to be forgotten or replaced first.", fact.Share)
	case fact.Share < fact.Most:
		return messaging.Refuse("A group has up to %d memories for everyone, and up to %d of them from one person. "+
			"One has to be forgotten or replaced first.", fact.Most, fact.Share)
	default:
		return messaging.Refuse("There are %d memories here, which is the most. One has to be forgotten or replaced first.", fact.Most)
	}
}

// one finds a memory that only chat has. It refuses when there is none.
func (s store) one(ctx context.Context, chat messaging.Address, number int64) (tables.Memory, error) {
	kept, err := s.queries.MemoryOf(ctx, tables.MemoryOfParams{Chat: chat, ID: number})
	if errors.Is(err, sql.ErrNoRows) {
		return tables.Memory{}, messaging.Refuse(
			"No memory of this chat has the number %d. One of everywhere is changed only on the website.", number)
	}

	if err != nil {
		return tables.Memory{}, fmt.Errorf("read a memory: %w", err)
	}

	return kept, nil
}

func (s store) change(ctx context.Context, number int64, text string, at int64) error {
	err := s.queries.ChangeMemory(ctx, tables.ChangeMemoryParams{Text: text, At: at, ID: number})
	if err != nil {
		return fmt.Errorf("change a memory: %w", err)
	}

	return nil
}

// remove drops all of them or none.
func (s store) remove(ctx context.Context, numbers ...int64) error {
	return module.Together(ctx, s.database, func(change *sql.Tx) error {
		for _, number := range numbers {
			err := s.queries.WithTx(change).RemoveMemory(ctx, number)
			if err != nil {
				return fmt.Errorf("remove a memory: %w", err)
			}
		}

		return nil
	})
}

func (s store) clear(ctx context.Context, chat messaging.Address) error {
	err := s.queries.RemoveMemoriesOf(ctx, chat)
	if err != nil {
		return fmt.Errorf("remove the memories of a chat: %w", err)
	}

	return nil
}

func (s store) clearAll(ctx context.Context) error {
	err := s.queries.RemoveAllMemories(ctx)
	if err != nil {
		return fmt.Errorf("remove all memories: %w", err)
	}

	return nil
}

// forgetChat is the OnDelete of the module.
func forgetChat(ctx context.Context, change *sql.Tx, place messaging.Address) error {
	return store{queries: tables.New(change)}.clear(ctx, place)
}

func carry(ctx context.Context, change *sql.Tx, trip module.Trip) error {
	number, err := strconv.ParseInt(trip.Load, 10, 64)
	if err != nil {
		return module.ErrNoLoad
	}

	take := tables.New(change).MoveMemory
	if trip.IsCopy {
		take = func(ctx context.Context, moved tables.MoveMemoryParams) (int64, error) {
			return tables.New(change).CopyMemory(ctx, tables.CopyMemoryParams(moved))
		}
	}

	taken, err := take(ctx, tables.MoveMemoryParams{Target: trip.To, Source: trip.From, ID: number})
	if err != nil {
		return fmt.Errorf("take a memory to another chat: %w", err)
	}

	if taken == 0 {
		return module.ErrNoLoad
	}

	return nil
}
