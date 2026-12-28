package site

import (
	"fmt"
	"net/http"

	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

type overviewView struct {
	Accounts []messaging.Account `json:"accounts"`
	Glances  []glanceView        `json:"glances"`
	// Missing are the settings that the bot waits for.
	Missing []missingView `json:"missing"`
	// Activity is what the bot answered in the last two weeks.
	Activity module.Activity `json:"activity"`
}

type missingView struct {
	Title string `json:"title"`
	// Group is the subject whose form sets it.
	Group string `json:"group"`
}

type glanceView struct {
	Feature string          `json:"feature"`
	Figures []module.Figure `json:"figures"`
	// Page is set when the feature has a page to go on to.
	Page bool `json:"page"`
}

// overview answers how the bot is doing.
func (s *site) overview(request *http.Request) (any, error) {
	visit := s.bot.Visit()
	view := overviewView{Accounts: s.bot.Desk.Accounts(), Glances: []glanceView{}, Missing: missingOf(s.bot.Settings.Groups())}

	if view.Accounts == nil {
		view.Accounts = []messaging.Account{}
	}

	activity, err := visit.Activity(request.Context())
	if err != nil {
		return nil, fmt.Errorf("read what the bot answered: %w", err)
	}

	view.Activity = activity

	for _, glance := range s.bot.Glances {
		if !s.bot.Switches.On(glance.Feature) {
			continue
		}

		figures, err := glance.Read(request.Context(), visit)
		if err != nil {
			return nil, fmt.Errorf("glance at %s: %w", glance.Feature, err)
		}

		view.Glances = append(view.Glances, glanceView{
			Feature: glance.Feature, Figures: figures, Page: s.sections(glance.Feature) != nil,
		})
	}

	return view, nil
}

func missingOf(groups []config.Group) []missingView {
	missing := []missingView{}

	for _, group := range groups {
		for index := range group.Offers {
			if group.Offers[index].Missing() {
				missing = append(missing, missingView{Title: group.Offers[index].Title, Group: group.Title})
			}
		}
	}

	return missing
}
