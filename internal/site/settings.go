package site

import (
	"net/http"

	"github.com/risinghq/botkit/internal/config"
)

// shownOfSecret is how many characters of a secret the website shows, for the operator
// to tell one key from another.
const shownOfSecret = 4

type settingGroup struct {
	Title    string        `json:"title"`
	Settings []settingView `json:"settings"`
}

// settingView is one setting on the website.
type settingView struct {
	Key     string        `json:"key"`
	Title   string        `json:"title"`
	About   string        `json:"about"`
	Kind    config.Kind   `json:"kind"`
	Choices []string      `json:"choices,omitempty"`
	Source  config.Source `json:"source"`
	// Value is empty for a secret, of which there is only Hint.
	Value   string `json:"value"`
	Default string `json:"default"`
	Secret  bool   `json:"secret,omitempty"`
	// Hint is the end of a secret that is set.
	Hint     string `json:"hint,omitempty"`
	Required bool   `json:"required,omitempty"`
	Missing  bool   `json:"missing,omitempty"`
	Problem  string `json:"problem,omitempty"`
}

func (s *site) settings(*http.Request) (any, error) {
	offered := s.bot.Settings.Groups()
	groups := make([]settingGroup, 0, len(offered))

	for _, group := range offered {
		shown := settingGroup{Title: group.Title}
		for index := range group.Offers {
			shown.Settings = append(shown.Settings, settingOf(&group.Offers[index]))
		}

		groups = append(groups, shown)
	}

	return groups, nil
}

// saveSettings answers before the website closes for the moment it takes the bot to
// start again.
func (s *site) saveSettings(request *http.Request) (any, error) {
	values, err := read[map[string]string](request)
	if err != nil {
		return nil, err
	}

	err = s.bot.Settings.Save(request.Context(), values)
	if err != nil {
		return nil, err //nolint:wrapcheck // most are refusals, and the log names the rest.
	}

	return struct{}{}, nil
}

func settingOf(offer *config.Offer) settingView {
	view := settingView{
		Key: offer.Key, Title: offer.Title, About: offer.About, Kind: offer.Kind, Choices: offer.Choices,
		Source: offer.Source, Value: offer.Value, Default: offer.Default, Secret: offer.Secret,
		Required: offer.Required, Missing: offer.Missing(), Problem: offer.Problem,
	}

	if offer.Secret {
		view.Value = ""

		// A short one would be half given away.
		if len(offer.Value) >= 4*shownOfSecret {
			view.Hint = offer.Value[len(offer.Value)-shownOfSecret:]
		}
	}

	return view
}
