// Package record keeps what the bot did in its store, so that the operator can look
// into the last days after an update or a crash. It holds the lines of the log and
// some events of the runtime, and never what people wrote, who or where.
package record

import (
	"context"
	"database/sql"
	_ "embed" // for the schema.
	"encoding/json"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/risinghq/botkit/internal/bot"
	"github.com/risinghq/botkit/internal/record/internal/tables"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

//go:embed internal/tables/schema.sql
var schema string

const (
	// Keep is how long an entry stays. What a bot keeps for review beside the record
	// stays as long.
	Keep = 14 * 24 * time.Hour

	pruneEvery = time.Hour

	// mostWaiting bounds the entries that wait for the store, so the bot never waits.
	mostWaiting = 1000

	saveTimeout = 10 * time.Second

	// levelEvent marks an event of the runtime among the levels of the log.
	levelEvent = "EVENT"
)

// Events of the record. The runtime names all but the first two.
const (
	eventStarted      = "started"
	eventStopped      = "stopped"
	eventConnected    = "connected"
	eventDisconnected = "disconnected"
	eventSessionEnded = "session_ended"
	eventAccepted     = "message_accepted"
	eventHandled      = "message_handled"
)

// Book is the record of one run of the bot. It is a bot.Recorder.
type Book struct {
	queries *tables.Queries
	version string
	// log is the log without the record, for what the record itself has to say.
	log *slog.Logger

	waiting chan tables.AddParams
	missed  atomic.Int64
	stop    chan struct{}
	stopped chan struct{}
}

// Open starts the record of a run of the build version. Close ends it.
func Open(ctx context.Context, database *sql.DB, version string, log *slog.Logger) (*Book, error) {
	err := createTables(ctx, database)
	if err != nil {
		return nil, err
	}

	book := &Book{
		queries: tables.New(database), version: version, log: log,
		waiting: make(chan tables.AddParams, mostWaiting), stop: make(chan struct{}), stopped: make(chan struct{}),
	}

	go book.write(context.WithoutCancel(ctx))

	book.add(time.Now(), levelEvent, eventStarted, facts{})

	return book, nil
}

func createTables(ctx context.Context, database *sql.DB) error {
	_, err := database.ExecContext(ctx, schema)
	if err != nil {
		return fmt.Errorf("create the table of the record: %w", err)
	}

	return nil
}

// Close saves what waits. failure is why the bot stopped on its own, or nil. A run
// without this end was a crash.
func (b *Book) Close(failure error) {
	why := facts{}
	if failure != nil {
		why.add("", slog.Any("error", failure))
	}

	b.add(time.Now(), levelEvent, eventStopped, why)
	close(b.stop)
	<-b.stopped
}

// Record keeps the events that the report needs. Those about messages that the bot
// does not take stay out, because it can run on somebody's own account.
func (b *Book) Record(ctx context.Context, name string, attrs ...slog.Attr) {
	b.log.LogAttrs(ctx, slog.LevelDebug, name, attrs...)

	switch name {
	case eventConnected, eventDisconnected, eventSessionEnded, eventAccepted, eventHandled:
		about := factsOf(ctx)
		for _, attr := range attrs {
			about.add("", attr)
		}

		b.add(time.Now(), levelEvent, name, about)
	}
}

// Module deletes the entries that are old.
func (b *Book) Module(context.Context, module.Host) (module.Module, error) {
	return module.Module{
		Jobs: []module.Job{{
			Name: "forget the old record", Every: pruneEvery, Always: true,
			Run: func(ctx context.Context, _ messaging.Transport, now time.Time) error {
				err := b.queries.DropBefore(ctx, now.Add(-Keep).UnixMilli())
				if err != nil {
					return fmt.Errorf("delete the old record: %w", err)
				}

				return nil
			},
		}},
	}, nil
}

// add leaves an entry for the writer.
func (b *Book) add(when time.Time, level, name string, about facts) {
	attrs, err := json.Marshal(about.rest)
	if err != nil || about.rest == nil {
		attrs = []byte("{}")
	}

	select {
	case b.waiting <- tables.AddParams{
		At: when.UnixMilli(), Version: b.version, Level: level, Name: name,
		Message: about.message, Attrs: string(attrs),
	}:
	default:
		b.missed.Add(1)
	}
}

// write is the only writer, so that the entries keep their order.
func (b *Book) write(ctx context.Context) {
	defer close(b.stopped)

	for {
		select {
		case entry := <-b.waiting:
			b.save(ctx, &entry)
		case <-b.stop:
			for len(b.waiting) > 0 {
				entry := <-b.waiting
				b.save(ctx, &entry)
			}

			return
		}
	}
}

func (b *Book) save(ctx context.Context, entry *tables.AddParams) {
	ctx, cancel := context.WithTimeout(ctx, saveTimeout)
	defer cancel()

	err := b.queries.Add(ctx, *entry)
	if err != nil {
		b.missed.Add(1)
		b.log.WarnContext(ctx, "could not keep an entry of the record", "entry", entry.Name, "error", err)

		return
	}

	if missed := b.missed.Swap(0); missed > 0 {
		b.log.WarnContext(ctx, "the record misses entries", "count", missed)
		b.add(time.Now(), slog.LevelWarn.String(), "the record misses entries", facts{rest: map[string]any{"count": missed}})
	}
}

// facts are the attributes of an entry.
type facts struct {
	message string
	rest    map[string]any
}

// factsOf begins with the message that ctx deals with.
func factsOf(ctx context.Context) facts {
	return facts{message: bot.MessageIn(ctx)}
}
