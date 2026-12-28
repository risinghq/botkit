package settings

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/messaging"
)

// tryTimeout is how long the services may take to say whether a value works.
const tryTimeout = 20 * time.Second

// Desk lets the operator change the settings of the bot that runs.
type Desk struct {
	env     *config.Env
	store   *Store
	restart func()
	log     *slog.Logger
}

// NewDesk returns the Desk of the bot that read env. The bot uses a new value only
// after restart, which the Desk calls once it has saved one.
func NewDesk(env *config.Env, store *Store, restart func(), log *slog.Logger) *Desk {
	return &Desk{env: env, store: store, restart: restart, log: log}
}

// Groups are the settings as they are now, the secret ones too.
func (d *Desk) Groups() []config.Group { return d.env.Offers() }

// Save sets the settings that values names by key, and starts the bot again with them.
// An empty value goes back to the default. Unless all of them work, it saves none and
// returns a messaging.RefusalError.
func (d *Desk) Save(ctx context.Context, values map[string]string) error {
	ctx, cancel := context.WithTimeout(ctx, tryTimeout)
	defer cancel()

	var changes []Change

	for _, group := range d.env.Offers() {
		for index := range group.Offers {
			offer := &group.Offers[index]

			value, isGiven := values[offer.Key]
			if !isGiven {
				continue
			}

			change, err := d.changeOf(ctx, offer, strings.TrimSpace(value))
			if err != nil {
				return err
			}

			changes = append(changes, change)
		}
	}

	if len(changes) != len(values) {
		return messaging.Refuse("The bot has no such setting. Reload the page.")
	}

	err := d.store.Save(ctx, changes)
	if err != nil {
		return err
	}

	d.restart()

	return nil
}

// Missing are the titles of the settings that the bot waits for.
func (d *Desk) Missing() []string { return Missing(d.env) }

// changeOf checks one value, first by its form and then by trying it.
func (d *Desk) changeOf(ctx context.Context, offer *config.Offer, value string) (Change, error) {
	if offer.Source == config.Outside {
		return Change{}, messaging.Refuse("%s is set where the bot is installed, so it cannot be changed here.", offer.Title)
	}

	change := Change{Key: offer.Key, Value: value, Secret: offer.Secret}

	// A setting that is back at its default follows it when a new version changes it.
	if value == offer.Default {
		change.Value = ""
	}

	if change.Value == "" {
		return change, nil
	}

	err := d.env.Check(offer.Key, value)
	if err != nil {
		return Change{}, messaging.Refuse("%s: %s.", offer.Title, err)
	}

	if offer.Try == nil {
		return change, nil
	}

	err = offer.Try(ctx, value)

	refusal, isRefused := errors.AsType[*messaging.RefusalError](err)

	switch {
	case err == nil:
		return change, nil
	case isRefused:
		return Change{}, messaging.Refuse("%s: %s", offer.Title, refusal.Text)
	default:
		d.log.WarnContext(ctx, "could not try a setting", "setting", offer.Key, "error", err)

		return Change{}, messaging.Refuse("%s: the bot could not check it now. Try again in a moment.", offer.Title)
	}
}

// Missing are the titles of the settings that a bot with env waits for.
func Missing(env *config.Env) []string {
	missing := env.Missing()
	titles := make([]string, 0, len(missing))

	for index := range missing {
		titles = append(titles, missing[index].Title)
	}

	return slices.Compact(titles)
}
