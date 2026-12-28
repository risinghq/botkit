// Package config reads settings from environment variables, and from what the
// operator saved on the website.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

var (
	// ErrBelowMinimum is wrapped by errors for numbers under a setting's minimum.
	ErrBelowMinimum = errors.New("below the minimum")
	// ErrNotAChoice is wrapped by errors for names a setting does not offer.
	ErrNotAChoice = errors.New("not one of")
	// ErrNoValue is wrapped by the error for a required setting that is unset.
	ErrNoValue = errors.New("needs a value")

	errNotANumber = errors.New("not a whole number")
	errNotATime   = errors.New("not a time such as 90s, 5m or 2h")
	errNotASwitch = errors.New("not true or false")
	errNotALevel  = errors.New("not debug, info, warn or error")
)

// Env reads typed settings. A malformed value in the environment does not fall
// back to the default: Env records it and keeps going, and Err reports every bad
// setting at once so the process can refuse to start. A malformed value that was
// saved on the website does fall back, because the operator needs a running bot to
// correct it there. An empty value counts as unset.
type Env struct {
	lookup func(string) (string, bool)
	// saved has what the operator saved on the website, by key. It is nil in a bot
	// that has no website.
	saved    map[string]string
	offers   []offered
	errs     []error
	readings []reading
}

// Entry is a setting the process asked for and the default it used when the
// variable was unset.
type Entry struct {
	Key string
	// Default is the default as a user writes it in the environment: "5m", not
	// "5m0s".
	Default string
}

// reading is what the code that reads a setting knows about it.
type reading struct {
	Entry

	kind     Kind
	required bool
	// problem says why the saved value was refused, or is empty.
	problem string
	check   func(value string) error
}

func FromEnviron() *Env {
	return New(os.LookupEnv)
}

// New reads from lookup, which has the signature of os.LookupEnv.
func New(lookup func(key string) (string, bool)) *Env {
	return &Env{lookup: lookup}
}

// WithSaved returns an Env that has read nothing yet. It takes from saved the
// settings of the website that the environment does not have.
func (e *Env) WithSaved(saved map[string]string) *Env {
	return &Env{lookup: e.lookup, saved: saved}
}

// Err joins the errors of every malformed setting read so far.
func (e *Env) Err() error {
	return errors.Join(e.errs...)
}

// Entries lists the settings read so far, once each, in the order of the
// first read. The code that reads a setting is the only place that knows its
// default, so this is how a caller learns the defaults without repeating
// them.
func (e *Env) Entries() []Entry {
	entries := make([]Entry, len(e.readings))
	for at := range e.readings {
		entries[at] = e.readings[at].Entry
	}

	return entries
}

func (e *Env) String(key, def string) string {
	return read(e, Entry{key, def}, Text, def, func(raw string) (string, error) { return raw, nil })
}

// Required reads text that the bot cannot work without, such as an API key. When the
// operator can still give it on the website, it is not an error but one of Missing.
func (e *Env) Required(key string) string {
	value := e.String(key, "")
	e.readingOf(key).required = true

	if value == "" && (e.saved == nil || e.offerOf(key) == nil) {
		e.Reject(fmt.Errorf("%s %w", key, ErrNoValue))
	}

	return value
}

// Choices reads comma-separated names, in any case, and returns them in lower
// case. Each must be one of options, which are in lower case.
func (e *Env) Choices(key string, def, options []string) []string {
	return read(e, Entry{key, strings.Join(def, ",")}, Text, def, func(raw string) ([]string, error) {
		var chosen []string

		for name := range strings.SplitSeq(raw, ",") {
			name = strings.ToLower(strings.TrimSpace(name))
			if !slices.Contains(options, name) {
				return nil, fmt.Errorf("%q is %w %s", name, ErrNotAChoice, strings.Join(options, ", "))
			}

			chosen = append(chosen, name)
		}

		return chosen, nil
	})
}

// Int reads a base-10 integer no smaller than minimum.
func (e *Env) Int(key string, def, minimum int) int {
	return read(e, Entry{key, strconv.Itoa(def)}, Number, def, func(raw string) (int, error) {
		number, err := strconv.Atoi(raw)
		if err != nil {
			return 0, errNotANumber
		}

		if number < minimum {
			return 0, fmt.Errorf("%w %d", ErrBelowMinimum, minimum)
		}

		return number, nil
	})
}

// Duration reads a Go duration such as "90s" or "5m", no shorter than minimum.
func (e *Env) Duration(key string, def, minimum time.Duration) time.Duration {
	return read(e, Entry{key, formatDuration(def)}, Time, def, func(raw string) (time.Duration, error) {
		duration, err := time.ParseDuration(raw)
		if err != nil {
			return 0, errNotATime
		}

		if duration < minimum {
			return 0, fmt.Errorf("%w %s", ErrBelowMinimum, minimum)
		}

		return duration, nil
	})
}

// Bool reads the forms strconv.ParseBool accepts: 1, t, true, 0, f, false, in
// any case.
func (e *Env) Bool(key string, def bool) bool {
	return read(e, Entry{key, strconv.FormatBool(def)}, Switch, def, func(raw string) (bool, error) {
		enabled, err := strconv.ParseBool(raw)
		if err != nil {
			return false, errNotASwitch
		}

		return enabled, nil
	})
}

// Level reads a slog level name: debug, info, warn or error, in any case.
func (e *Env) Level(key string, def slog.Level) slog.Level {
	return read(e, Entry{key, strings.ToLower(def.String())}, Text, def, func(raw string) (slog.Level, error) {
		var level slog.Level

		err := level.UnmarshalText([]byte(raw))
		if err != nil {
			return 0, errNotALevel
		}

		return level, nil
	})
}

// Reject records a bad setting that a reader outside this package found. The
// error names its key.
func (e *Env) Reject(err error) {
	e.errs = append(e.errs, err)
}

// read returns the value of a setting, or def when it has none that parse takes.
func read[T any](env *Env, entry Entry, kind Kind, def T, parse func(raw string) (T, error)) T { //nolint:ireturn // T is a plain value.
	offer := env.offerOf(entry.Key)

	take := func(raw string) (T, error) {
		value, err := parse(raw)
		if err == nil && offer != nil {
			err = offer.check(raw)
		}

		return value, err
	}

	env.record(reading{Entry: entry, kind: kind, check: func(raw string) error {
		_, err := take(raw)

		return err
	}})

	raw, source := env.value(entry.Key)
	if source == Default {
		return def
	}

	value, err := take(raw)

	switch {
	case err == nil:
		return value
	case source == Saved:
		env.readingOf(entry.Key).problem = err.Error()
	case offer != nil && offer.Secret:
		env.Reject(fmt.Errorf("%s: %w", entry.Key, err))
	default:
		env.Reject(fmt.Errorf("%s=%q: %w", entry.Key, raw, err))
	}

	return def
}

// value finds what a setting is set to, and where.
func (e *Env) value(key string) (string, Source) {
	raw, _ := e.lookup(key)

	raw = strings.TrimSpace(raw)
	if raw != "" {
		return raw, Outside
	}

	if e.offerOf(key) != nil && e.saved[key] != "" {
		return e.saved[key], Saved
	}

	return "", Default
}

func (e *Env) record(one reading) {
	if e.readingOf(one.Key) == nil {
		e.readings = append(e.readings, one)
	}
}

func (e *Env) readingOf(key string) *reading {
	at := slices.IndexFunc(e.readings, func(one reading) bool { return one.Key == key })
	if at < 0 {
		return nil
	}

	return &e.readings[at]
}

// formatDuration writes d the short way a person would: "5m" and "1h", not
// "5m0s" and "1h0m0s".
func formatDuration(d time.Duration) string {
	text := d.String()

	if strings.HasSuffix(text, "m0s") {
		text = strings.TrimSuffix(text, "0s")
	}

	if strings.HasSuffix(text, "h0m") {
		text = strings.TrimSuffix(text, "0m")
	}

	return text
}
