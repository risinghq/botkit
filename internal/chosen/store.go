package chosen

import (
	"context"
	"database/sql"
	_ "embed" // for the schema.
	"fmt"

	"github.com/risinghq/botkit/internal/chosen/internal/tables"
	"github.com/risinghq/botkit/messaging"
)

//go:embed internal/tables/schema.sql
var schema string

type store struct{ queries *tables.Queries }

func openStore(ctx context.Context, database *sql.DB) (store, error) {
	_, err := database.ExecContext(ctx, schema)
	if err != nil {
		return store{}, fmt.Errorf("create the table of chosen chats: %w", err)
	}

	return store{queries: tables.New(database)}, nil
}

func (s store) all(ctx context.Context) ([]messaging.Address, error) {
	chats, err := s.queries.Chosen(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the chosen chats: %w", err)
	}

	return chats, nil
}

func (s store) choose(ctx context.Context, chat messaging.Address) error {
	err := s.queries.Choose(ctx, chat)
	if err != nil {
		return fmt.Errorf("choose a chat: %w", err)
	}

	return nil
}

func (s store) drop(ctx context.Context, chat messaging.Address) error {
	err := s.queries.Drop(ctx, chat)
	if err != nil {
		return fmt.Errorf("drop a chosen chat: %w", err)
	}

	return nil
}
