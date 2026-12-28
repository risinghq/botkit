package site

import (
	"fmt"
	"net/http"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

type overviewView struct {
	Accounts []messaging.Account `json:"accounts"`
	Glances  []glanceView        `json:"glances"`
	// Missing are the titles of the settings that the bot waits for.
	Missing []string `json:"missing"`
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
	view := overviewView{Accounts: s.bot.Desk.Accounts(), Glances: []glanceView{}, Missing: s.bot.Settings.Missing()}

	if view.Accounts == nil {
		view.Accounts = []messaging.Account{}
	}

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
