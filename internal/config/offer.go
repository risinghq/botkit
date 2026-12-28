package config

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// ErrNotOffered is wrapped by the error for a setting that the website does not have.
var ErrNotOffered = errors.New("not a setting of the website")

// Setting is a setting that the operator can also change on the website. The code
// that reads the setting offers it first, so that both know the same rules.
type Setting struct {
	Key string
	// Title and About say what it is to a person who has never seen the key.
	Title, About string
	// Secret is set for a key or a password. The website never shows it again.
	Secret bool
	// Choices are the only values it takes. Empty is any.
	Choices []string
	// Check refuses a value that could never work, or is nil.
	Check func(value string) error
	// Try finds out whether a value works, such as by asking the service whose key it
	// is, or is nil. It runs only when the operator saves the value on the website.
	Try func(ctx context.Context, value string) error
}

// Kind is what a value is, so that the website can ask for it properly.
type Kind string

const (
	Text   Kind = "text"
	Number Kind = "number"
	Switch Kind = "switch"
	Time   Kind = "time"
)

// Source is where the value of a setting comes from.
type Source string

const (
	// Outside is the environment. It wins, and the website cannot change it.
	Outside Source = "outside"
	Saved   Source = "saved"
	Default Source = "default"
)

// Offer is a setting of the website as it is now.
type Offer struct {
	Setting

	Kind Kind
	// Value is the one in use, which is empty when there is none.
	Value string
	// Default is what it goes back to.
	Default string
	Source  Source
	// Required is set for one that the bot cannot work without.
	Required bool
	// Problem says why the saved value is not in use, or is empty.
	Problem string
}

// Missing reports whether the bot waits for the operator to set it.
func (o *Offer) Missing() bool { return o.Required && o.Value == "" }

// Group is the settings of one subject.
type Group struct {
	Title  string
	Offers []Offer
}

type offered struct {
	Setting

	group string
}

// Offer puts settings on the website, under the title of their group. Call it before
// the settings are read. Two callers may add to one group.
func (e *Env) Offer(group string, settings ...Setting) {
	for _, one := range settings {
		if e.offerOf(one.Key) == nil {
			e.offers = append(e.offers, offered{Setting: one, group: group})
		}
	}
}

// Offers lists the settings of the website, in the order in which the groups came.
func (e *Env) Offers() []Group {
	var groups []Group

	for _, one := range e.offers {
		place := slices.IndexFunc(groups, func(group Group) bool { return group.Title == one.group })
		if place < 0 {
			place = len(groups)
			groups = append(groups, Group{Title: one.group})
		}

		groups[place].Offers = append(groups[place].Offers, e.stateOf(one.Setting))
	}

	return groups
}

// Missing lists the settings that the bot cannot work without and that the operator
// can still give it on the website.
func (e *Env) Missing() []Offer {
	var missing []Offer

	for _, group := range e.Offers() {
		for index := range group.Offers {
			if group.Offers[index].Missing() {
				missing = append(missing, group.Offers[index])
			}
		}
	}

	return missing
}

// Check refuses a value that the reader of key would not take.
func (e *Env) Check(key, value string) error {
	offer := e.offerOf(key)
	if offer == nil {
		return fmt.Errorf("%s is %w", key, ErrNotOffered)
	}

	entry := e.readingOf(key)
	if entry == nil {
		return offer.check(value)
	}

	return entry.check(value)
}

func (e *Env) stateOf(setting Setting) Offer {
	state := Offer{Setting: setting, Kind: Text, Source: Default}

	entry := e.readingOf(setting.Key)
	if entry != nil {
		state.Kind, state.Default, state.Required = entry.kind, entry.Default, entry.required
		state.Problem = entry.problem
	}

	state.Value = state.Default

	raw, source := e.value(setting.Key)
	if source != Default && state.Problem == "" {
		state.Value, state.Source = raw, source
	}

	return state
}

func (e *Env) offerOf(key string) *offered {
	at := slices.IndexFunc(e.offers, func(one offered) bool { return one.Key == key })
	if at < 0 {
		return nil
	}

	return &e.offers[at]
}

// check applies the rules that a setting has besides those of its kind.
func (o *offered) check(value string) error {
	if len(o.Choices) > 0 && !slices.Contains(o.Choices, value) {
		return fmt.Errorf("%w %s", ErrNotAChoice, strings.Join(o.Choices, ", "))
	}

	if o.Check != nil {
		return o.Check(value)
	}

	return nil
}
