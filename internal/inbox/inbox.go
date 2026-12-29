// Package inbox keeps each message that the bot took until the bot is done with it,
// so that a crash does not lose it.
package inbox

import (
	"context"
	"database/sql"
	_ "embed" // for the schema.
	"fmt"
	"log/slog"
	"time"

	"github.com/risinghq/botkit/internal/bot"
	"github.com/risinghq/botkit/internal/inbox/internal/tables"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// tooOld is when nobody waits for the answer to a message any more.
const tooOld = 24 * time.Hour

//go:embed internal/tables/schema.sql
var schema string

// Inbox is the bot.Inbox of a bot with a database.
type Inbox struct {
	queries *tables.Queries
	client  messaging.Transport
	log     *slog.Logger
}

// Open makes the table. client packs and unpacks the attachments.
func Open(ctx context.Context, database *sql.DB, client messaging.Transport, log *slog.Logger) (*Inbox, error) {
	err := createTables(ctx, database)
	if err != nil {
		return nil, err
	}

	return &Inbox{queries: tables.New(database), client: client, log: log}, nil
}

func createTables(ctx context.Context, database *sql.DB) error {
	_, err := database.ExecContext(ctx, schema)
	if err != nil {
		return fmt.Errorf("create the table of the inbox: %w", err)
	}

	return nil
}

// Module is a module.New that forgets the messages of a deleted chat. It has no
// name, because the operator has nothing to decide about it.
func Module(ctx context.Context, host module.Host) (module.Module, error) {
	return module.Module{
		OnDelete: func(ctx context.Context, change *sql.Tx, place messaging.Address) error {
			err := tables.New(change).DropChat(ctx, place)
			if err != nil {
				return fmt.Errorf("forget the unfinished messages of a chat: %w", err)
			}

			return nil
		},
	}, createTables(ctx, host.Database)
}

// Keep implements bot.Inbox.
func (i *Inbox) Keep(ctx context.Context, msg messaging.Message) (int64, error) {
	packed, err := pack(i.client, msg)
	if err != nil {
		return 0, err
	}

	id, err := i.queries.Keep(ctx, tables.KeepParams{Chat: msg.Chat, At: time.Now().UnixMilli(), Message: packed})
	if err != nil {
		return 0, fmt.Errorf("keep a message: %w", err)
	}

	return id, nil
}

// Done implements bot.Inbox.
func (i *Inbox) Done(ctx context.Context, id int64) error {
	err := i.queries.Drop(ctx, id)
	if err != nil {
		return fmt.Errorf("forget a finished message: %w", err)
	}

	return nil
}

// Retry implements bot.Inbox.
func (i *Inbox) Retry(ctx context.Context, id int64) error {
	err := i.queries.MarkRetried(ctx, id)
	if err != nil {
		return fmt.Errorf("mark a message as tried again: %w", err)
	}

	return nil
}

// Left implements bot.Inbox. It gives up on a message that is too old, and on one
// that the bot tried again already, because that one may be what crashes the bot.
func (i *Inbox) Left(ctx context.Context) ([]bot.Kept, error) {
	rows, err := i.queries.Kept(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the unfinished messages: %w", err)
	}

	left := make([]bot.Kept, 0, len(rows))

	for _, row := range rows {
		msg, unpackErr := unpack(i.client, row.Message)

		why := whyGivenUp(row, unpackErr)
		if why == "" {
			left = append(left, bot.Kept{ID: row.ID, Message: msg})

			continue
		}

		i.log.ErrorContext(ctx, "gave up on an unfinished message", "id", msg.ID, "error", why)

		err = i.Done(ctx, row.ID)
		if err != nil {
			return nil, err
		}
	}

	return left, nil
}

// whyGivenUp is "" for a message that the bot should try again.
func whyGivenUp(row tables.InboxMessage, unpackErr error) string {
	switch {
	case unpackErr != nil:
		return unpackErr.Error()
	case row.Retried != 0:
		return "the bot stopped twice before it finished"
	case time.Since(time.UnixMilli(row.At)) > tooOld:
		return "it is more than a day old"
	default:
		return ""
	}
}
