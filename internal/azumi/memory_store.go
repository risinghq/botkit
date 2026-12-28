package azumi

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/risinghq/botkit/internal/azumi/internal/tables"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// everywhere is the chat of a memory that every chat has.
const everywhere messaging.Address = ""

// memoryStore is the only one that reads and writes the memories.
type memoryStore struct{ tables *tables.Store }

type memory struct {
	id     int64
	chat   messaging.Address
	text   string
	author string
	// owner is empty when the operator wrote it or nobody knows who did.
	owner messaging.Address
	at    time.Time
}

func memoryFrom(row *tables.Memory) memory {
	return memory{
		id: row.ID, chat: row.Chat, text: row.Text, author: row.Author,
		owner: messaging.Address(row.Owner), at: time.Unix(row.At, 0),
	}
}

// all lists the newest first.
func (s memoryStore) all(ctx context.Context) ([]memory, error) {
	rows, err := s.tables.AllMemories(ctx)

	return each(rows, memoryFrom), err
}

// of lists what only chat has.
func (s memoryStore) of(ctx context.Context, chat messaging.Address) ([]memory, error) {
	rows, err := s.tables.MemoriesOf(ctx, chat)

	return each(rows, memoryFrom), err
}

// seenBy lists what chat has, with what every chat has.
func (s memoryStore) seenBy(ctx context.Context, chat messaging.Address) ([]memory, error) {
	rows, err := s.tables.MemoriesSeenBy(ctx, chat)

	return each(rows, memoryFrom), err
}

func (s memoryStore) count(ctx context.Context) (int, error) {
	return whole(s.tables.CountMemories(ctx))
}

// add returns the number of the new memory. It refuses when its chat has the most.
func (s memoryStore) add(ctx context.Context, fact *memory) (int64, error) {
	number, err := s.tables.AddMemory(ctx, tables.AddMemoryParams{
		Chat: fact.chat, Text: fact.text, Author: fact.author, Owner: string(fact.owner), At: fact.at.Unix(), Most: maxMemories,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return 0, messaging.Refuse("There are %d memories here, which is the most. One has to be forgotten first.", maxMemories)
	}

	if err != nil {
		return 0, fmt.Errorf("save a memory: %w", err)
	}

	return number, nil
}

// one finds a memory that only chat has. It refuses when there is none.
func (s memoryStore) one(ctx context.Context, chat messaging.Address, number int64) (memory, error) {
	row, err := s.tables.MemoryOf(ctx, tables.MemoryOfParams{Chat: chat, ID: number})
	if errors.Is(err, sql.ErrNoRows) {
		return memory{}, messaging.Refuse("No memory of this chat has the number %d. One of everywhere is changed only on the website.", number)
	}

	if err != nil {
		return memory{}, fmt.Errorf("read a memory: %w", err)
	}

	return memoryFrom(&row), nil
}

func (s memoryStore) remove(ctx context.Context, row string) error {
	return s.tables.RemoveMemory(ctx, rowNumber(row))
}

func (s memoryStore) clear(ctx context.Context, chat messaging.Address) error {
	return s.tables.RemoveMemoriesOf(ctx, chat)
}

func (s memoryStore) clearAll(ctx context.Context) error { return s.tables.RemoveAllMemories(ctx) }

func carryMemory(ctx context.Context, change *sql.Tx, trip module.Trip) error {
	queries, number := tables.New(change), rowNumber(trip.Load)

	if trip.IsCopy {
		return carried(queries.CopyMemory(ctx, tables.CopyMemoryParams{Target: trip.To, Source: trip.From, ID: number}))
	}

	return carried(queries.MoveMemory(ctx, tables.MoveMemoryParams{Target: trip.To, Source: trip.From, ID: number}))
}

func deleteMemories(ctx context.Context, change *sql.Tx, chat messaging.Address) error {
	err := tables.New(change).RemoveMemoriesOf(ctx, chat)
	if err != nil {
		return fmt.Errorf("delete the memories of a chat: %w", err)
	}

	return nil
}
