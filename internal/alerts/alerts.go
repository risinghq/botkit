// Package alerts tells the operator when something is wrong with the bot, through an
// alert service or in the ntfy app. The alerts hold counts only, never what people
// wrote, who or where.
package alerts

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "embed" // for the schema.
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/risinghq/botkit/internal/alerts/internal/tables"
	"github.com/risinghq/botkit/internal/record"
)

const (
	checkEvery = time.Minute

	// lookBack bounds the time whose trouble goes into one alert.
	lookBack = 24 * time.Hour

	// patience is how long the bot may lack a connection. Most losses heal sooner.
	patience = 5 * time.Minute

	// troublePause keeps a fault that repeats from filling the phone.
	troublePause = time.Hour

	// The bot leaves an alert at the service that says it is down, and puts it off
	// every beatEvery. ntfy.sh takes 250 messages a day from one address, which leaves
	// room for five bots.
	beatEvery = 30 * time.Minute
	downAfter = 45 * time.Minute
)

// Pages of the website that an alert opens.
const (
	pageOverview = "/dashboard"
	pageReport   = "/dashboard/features/report"
)

//go:embed internal/tables/schema.sql
var schema string

// Diagnose says how the bot did from one time to another.
type Diagnose func(ctx context.Context, from, until time.Time) (record.Health, error)

// Options are what a Watch needs.
type Options struct {
	// Bot names the bot in the alerts.
	Bot string
	// Service is the address of the ntfy server or the alert service.
	Service string
	// Token opens the alert service. It is empty for an ntfy server.
	Token string
	// Host names the computer to the alert service, or is empty.
	Host string
	// Site is the address of the bot's website, or empty.
	Site     string
	Diagnose Diagnose
	Log      *slog.Logger
}

// Watch looks at the bot every minute. It reports each look to an alert service. To an
// ntfy server it sends nothing until the operator turns the alerts on.
type Watch struct {
	Options

	queries *tables.Queries
	service service

	// isDefined says that the alert service knows the bot as it is since its start. Only
	// Look uses it.
	isDefined bool

	// mu keeps a look and the operator's buttons apart.
	mu sync.Mutex
}

// Open makes the table.
func Open(ctx context.Context, database *sql.DB, options Options) (*Watch, error) {
	_, err := database.ExecContext(ctx, schema)
	if err != nil {
		return nil, fmt.Errorf("create the table of the alerts: %w", err)
	}

	watch := &Watch{Options: options, queries: tables.New(database), service: newService(options.Service, options.Token)}

	// A name that no phone has must not turn the alerts on if the bot goes back to ntfy.
	if watch.reports() {
		err = watch.queries.Stop(ctx)
		if err != nil {
			return nil, fmt.Errorf("forget the phone of the alerts: %w", err)
		}
	}

	return watch, nil
}

// Run looks until ctx is done. A bot that waits for the operator to connect it needs
// it too, so it is no job of a module.
func (w *Watch) Run(ctx context.Context) {
	ticks := time.NewTicker(checkEvery)
	defer ticks.Stop()

	for {
		err := w.Look(ctx, time.Now())
		if err != nil && ctx.Err() == nil {
			// A warning, because an error would cause the next alert.
			w.Log.WarnContext(ctx, "could not look after the alerts", "error", err)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticks.C:
		}
	}
}

// Look reports to the alert service, or sends the alerts that are due.
func (w *Watch) Look(ctx context.Context, now time.Time) error {
	if w.reports() {
		return w.report(ctx, now)
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	state, isOn, err := w.state(ctx)
	if err != nil || !isOn {
		return err
	}

	from := time.UnixMilli(state.ToldUntil)
	if oldest := now.Add(-lookBack); from.Before(oldest) {
		from = oldest
	}

	health, err := w.Diagnose(ctx, from, now)
	if err != nil {
		return fmt.Errorf("look at the record: %w", err)
	}

	// An alert that fails stays due, and does not hold up the others.
	return errors.Join(
		w.connection(ctx, &state, health, now),
		w.beat(ctx, &state, health, now),
		w.trouble(ctx, &state, health, now),
		w.save(ctx, state),
	)
}

// connection tells once that the bot has no connection, and once that it is back.
func (w *Watch) connection(ctx context.Context, state *tables.Alert, health record.Health, now time.Time) error {
	wasDown := state.BeatAt != 0 && now.Sub(time.UnixMilli(state.BeatAt)) > downAfter

	switch {
	case !health.IsOnline && health.Offline >= patience && state.OfflineTold == 0:
		err := w.send(ctx, state, alert{
			Title: "is not connected", Priority: priorityHigh, Click: pageOverview,
			Message: "It cannot read or answer messages. Open Overview on its website, which says how to connect the account again.",
		})
		if err != nil {
			return err
		}

		state.OfflineTold = 1
	case health.IsOnline && (state.OfflineTold != 0 || wasDown):
		err := w.send(ctx, state, alert{
			Title: "works again", Priority: priorityNormal, Click: pageOverview, Message: "It is connected.",
		})
		if err != nil {
			return err
		}

		state.OfflineTold = 0
	}

	return nil
}

// beat puts off the alert that the bot is down. A bot that keeps crashing before it
// connects does not get here, so that alert comes for it too.
func (w *Watch) beat(ctx context.Context, state *tables.Alert, health record.Health, now time.Time) error {
	isAlive := health.IsOnline || state.OfflineTold != 0
	if !isAlive || now.Sub(time.UnixMilli(state.BeatAt)) < beatEvery {
		return nil
	}

	err := w.send(ctx, state, alert{
		Title: "is down", Priority: priorityHigh, Click: pageOverview,
		Message: "It stopped, or its computer is off or has no internet. It answers nobody until it runs again.",
		Delay:   fmt.Sprintf("%dm", int(downAfter.Minutes())), Sequence: downAlert,
	})
	if err != nil {
		return err
	}

	state.BeatAt = now.UnixMilli()

	return nil
}

func (w *Watch) trouble(ctx context.Context, state *tables.Alert, health record.Health, now time.Time) error {
	if len(health.Troubles) == 0 || now.Sub(time.UnixMilli(state.TroubleAt)) < troublePause {
		return nil
	}

	err := w.send(ctx, state, alert{
		Title: "needs a look", Priority: priorityNormal, Click: pageReport,
		Message: strings.Join(health.Troubles, "\n") + "\nOpen Report on its website.",
	})
	if err != nil {
		return err
	}

	state.ToldUntil, state.TroubleAt = now.UnixMilli(), now.UnixMilli()

	return nil
}

// send completes message, whose title lacks the name of the bot and whose click is a
// page of the website.
func (w *Watch) send(ctx context.Context, state *tables.Alert, message alert) error {
	message.Topic = state.Topic
	message.Title = w.title() + " " + message.Title
	message.Click = w.pageOf(message.Click)

	return w.service.send(ctx, message)
}

func (w *Watch) title() string { return strings.ToUpper(w.Bot[:1]) + w.Bot[1:] }

// pageOf is the address of a page of the website, or empty without a website.
func (w *Watch) pageOf(page string) string {
	if w.Site == "" {
		return ""
	}

	return w.Site + page
}

// state is the row of the table, if the alerts are on.
func (w *Watch) state(ctx context.Context) (state tables.Alert, isOn bool, err error) {
	state, err = w.queries.Get(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return tables.Alert{}, false, nil
	}

	if err != nil {
		return tables.Alert{}, false, fmt.Errorf("read the state of the alerts: %w", err)
	}

	return state, true, nil
}

func (w *Watch) save(ctx context.Context, state tables.Alert) error {
	err := w.queries.Save(ctx, tables.SaveParams{
		ToldUntil: state.ToldUntil, TroubleAt: state.TroubleAt, OfflineTold: state.OfflineTold, BeatAt: state.BeatAt,
	})
	if err != nil {
		return fmt.Errorf("save the state of the alerts: %w", err)
	}

	return nil
}

// newTopic makes the name under which the phone finds the alerts. Whoever knows it
// can read them, so it is hard to guess, and still short enough to type.
func newTopic(bot string) string {
	const long = 4

	// rand.Text has no 8 and 9. In many fonts, l and i look like other letters.
	random := strings.NewReplacer("l", "8", "i", "9").Replace(strings.ToLower(rand.Text()))

	return strings.Join([]string{bot, random[:long], random[long : 2*long], random[2*long : 3*long]}, "-")
}
