package cli_test

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/cli"
	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/internal/record"
	"github.com/risinghq/botkit/internal/sqlite"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	private = "what somebody wrote"
	number  = "51999888777"
)

// troubled answers with a call to a model, and fails when it is told to.
func troubled() cli.Command {
	cmd := runCommand(nil)
	cmd.Configure = setUpBy(func(_ context.Context, host module.Host) (module.Module, error) {
		return module.Module{OnMessage: func(ctx context.Context, msg messaging.Message, chat *messaging.Chat) error {
			host.Log.InfoContext(ctx, "asked the model", "dollars", "0.0025", "searches", 2, "answered", true)

			if msg.Text == private {
				return errors.New("no route to " + number) //nolint:err113 // any failure.
			}

			return chat.Send(ctx, "done")
		}}, nil
	})

	return cmd
}

// lived runs the bot until it has done with every text.
func lived(t *testing.T, cmd cli.Command, texts ...string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	client := fake.New()
	done := startedOn(ctx, t, cmd, client, map[string]string{config.KeyStore: os.Getenv(config.KeyStore)})

	for _, text := range texts {
		client.Deliver(messaging.Message{Sender: alice, Text: text})
	}

	err := client.WaitForWork(ctx)
	if err != nil {
		t.Fatal(err)
	}

	cancel()

	err = stopped(t, done)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run() = %v, want context.Canceled", err)
	}
}

// inStore changes the store of the environment.
func inStore(t *testing.T, change func(*sql.DB) error) {
	t.Helper()

	database, err := sqlite.Open(t.Context(), os.Getenv(config.KeyStore), sqlite.WithoutSync())
	if err != nil {
		t.Fatal(err)
	}

	err = errors.Join(change(database), database.Close())
	if err != nil {
		t.Fatal(err)
	}
}

// tells fails the test unless report has a line that matches each pattern.
func tells(t *testing.T, report string, patterns ...string) {
	t.Helper()

	for _, pattern := range patterns {
		if !regexp.MustCompile(`(?m)^` + pattern + `$`).MatchString(report) {
			t.Errorf("the report has no line %q:\n%s", pattern, report)
		}
	}
}

func TestTheReportTellsWhatHappenedBeforeARestart(t *testing.T) { //nolint:paralleltest // The store path comes from the environment.
	useStore(t)
	tells(t, run(t, troubled(), cli.ExitOK, "report"), "The record is empty.*")

	lived(t, troubled(), "hello", private)
	lived(t, troubled(), "hello again")

	report := run(t, troubled(), cli.ExitOK, "report", "1h")
	tells(t, report,
		"- Messages whose answer failed: 1 of 3.", "The record begins only then.",
		`taken +3`, `finished +2`, `failed +1`, `never finished +0`,
		`calls +3`, `cost +\$0\.0075`, `paid searches +6`, `starts +2`, `ERROR +1 .*no route to <number>`)

	if strings.Contains(report, "without a clean stop") {
		t.Errorf("the report tells of a crash after two clean stops:\n%s", report)
	}
}

func TestTheReportFindsACrashAndTheMessageItLost(t *testing.T) { //nolint:paralleltest // The store path comes from the environment.
	useStore(t)
	lived(t, troubled(), "hello")

	// A crash leaves neither the end of the message nor that of the run.
	inStore(t, func(database *sql.DB) error {
		_, err := database.ExecContext(t.Context(), `DELETE FROM record_entries WHERE name IN ('message_handled', 'stopped', 'disconnected')`)

		return err //nolint:wrapcheck // the test reads it as it is.
	})

	lived(t, troubled())

	tells(t, run(t, troubled(), cli.ExitOK, "report"),
		"- Runs that ended without a clean stop: 1.", "- Messages the bot took and never finished: 1.")

	// The alerts wait before they call the message lost, because a new run takes it up.
	inStore(t, func(database *sql.DB) error {
		const (
			crash = "Runs that ended without a clean stop: 1."
			lost  = "Messages the bot took and never finished: 1."
		)

		book, err := record.Open(t.Context(), database, "test", slog.New(slog.DiscardHandler))
		if err != nil {
			return err //nolint:wrapcheck // the test reads it as it is.
		}
		defer book.Close(nil)

		now := time.Now()

		for wait, want := range map[time.Duration][]string{time.Minute: {crash}, 20 * time.Minute: {crash, lost}} {
			health, err := book.Health(t.Context(), now.Add(-time.Hour), now.Add(wait))
			if err != nil {
				return err //nolint:wrapcheck // the test reads it as it is.
			}

			// The bot of the test never connects, so it is offline since its start.
			if health.IsOnline || health.Offline.Round(time.Minute) != wait || !slices.Equal(health.Troubles, want) {
				t.Errorf("after %v: Health() = %+v, want the troubles %q", wait, health, want)
			}
		}

		return nil
	})
}

func TestTheErrorsThatNeedALookLeaveOutThoseOfALostConnection(t *testing.T) { //nolint:paralleltest // The store path comes from the environment.
	useStore(t)
	lived(t, troubled())

	const event, failure = "EVENT", "ERROR"

	now := time.Now()
	entries := []struct {
		ago         time.Duration
		level, name string
	}{
		{60 * time.Minute, event, "started"},
		{59 * time.Minute, event, "connected"},
		{50 * time.Minute, failure, "a feature broke"},
		{42 * time.Minute, failure, "job failed before the loss was noticed"},
		{40 * time.Minute, event, "disconnected"},
		{30 * time.Minute, failure, "could not reconnect"},
		{20 * time.Minute, event, "connected"},
		{10 * time.Minute, failure, "a feature broke again"},
		{5 * time.Minute, event, "disconnected"},
		{4 * time.Minute, failure, "could not reconnect"},
	}

	inStore(t, func(database *sql.DB) error {
		_, err := database.ExecContext(t.Context(), `DELETE FROM record_entries`)

		for _, entry := range entries {
			_, insertErr := database.ExecContext(t.Context(),
				`INSERT INTO record_entries (at, version, level, name, message, attrs) VALUES (?, 'test', ?, ?, '', '{}')`,
				now.Add(-entry.ago).UnixMilli(), entry.level, entry.name)
			err = errors.Join(err, insertErr)
		}

		return err
	})

	tells(t, run(t, troubled(), cli.ExitOK, "report", "2h"),
		"- Errors in the log: 2.", "ERROR +2 +.*could not reconnect.*")
}

func TestHealthCountsTheAnswersThatFailedSinceTheLastGoodOne(t *testing.T) { //nolint:paralleltest // The store path comes from the environment.
	useStore(t)

	for _, step := range []struct {
		text string
		want int
	}{{private, 1}, {"hello", 0}, {private, 1}, {private, 2}} {
		lived(t, troubled(), step.text)

		inStore(t, func(database *sql.DB) error {
			book, err := record.Open(t.Context(), database, "test", slog.New(slog.DiscardHandler))
			if err != nil {
				return err //nolint:wrapcheck // the test reads it as it is.
			}
			defer book.Close(nil)

			now := time.Now()

			health, err := book.Health(t.Context(), now.Add(-time.Hour), now.Add(time.Second))
			if health.FailedInARow != step.want {
				t.Errorf("after %q: %d answers failed in a row, want %d", step.text, health.FailedInARow, step.want)
			}

			return err //nolint:wrapcheck // the test reads it as it is.
		})
	}
}

func TestTheRecordHoldsNoTextAndNoPerson(t *testing.T) { //nolint:paralleltest // The store path comes from the environment.
	useStore(t)
	lived(t, troubled(), "hello", private)

	inStore(t, func(database *sql.DB) error {
		var found int

		err := database.QueryRowContext(t.Context(),
			`SELECT count(*) FROM record_entries WHERE instr(attrs || name, ?) OR instr(attrs || name, ?) OR instr(attrs, ?)`,
			private, number, string(alice)).Scan(&found)
		if found > 0 {
			t.Errorf("%d entries hold a text, a number or an author, want none", found)
		}

		return err //nolint:wrapcheck // the test reads it as it is.
	})
}

func TestTheReportRefusesAPeriodItCannotRead(t *testing.T) { //nolint:paralleltest // The store path comes from the environment.
	useStore(t)

	for _, period := range []string{"yesterday", "-1h", "9000h"} {
		run(t, troubled(), cli.ExitUsage, "report", period)
	}

	run(t, troubled(), cli.ExitUsage, "report", "1h", "2h")
}

func TestABotThatStopsOnItsOwnSaysWhy(t *testing.T) { //nolint:paralleltest // The store path comes from the environment.
	useStore(t)

	unreachable := func(context.Context, *sql.DB, *slog.Logger) (messaging.Transport, error) {
		return nil, errors.New("the service refuses us") //nolint:err113 // any failure.
	}

	err := cli.Run(t.Context(), troubled(), env(t, map[string]string{config.KeyStore: os.Getenv(config.KeyStore)}),
		slog.New(slog.DiscardHandler), unreachable)
	if err == nil {
		t.Fatal("Run() = nil, want an error")
	}

	tells(t, run(t, troubled(), cli.ExitOK, "report"), "- The bot is not connected now.", "ERROR +1 .*the service refuses us.*")
}
