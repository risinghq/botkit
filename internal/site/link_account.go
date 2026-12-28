package site

import (
	"net/http"

	"github.com/risinghq/botkit/messaging"
)

// linkForm is the account that the operator wants to link.
type linkForm struct {
	Service string `json:"service"`
	// Phone asks for a code to type on this number, or is empty for one to scan.
	Phone string `json:"phone"`
}

func (s *site) linking(*http.Request) (any, error) { return s.bot.Desk.State(), nil }

func (s *site) startLinking(request *http.Request) (any, error) {
	form, err := read[linkForm](request)
	if err != nil {
		return nil, err
	}

	return s.bot.Desk.Start(messaging.Linking{Service: form.Service, Phone: form.Phone}) //nolint:wrapcheck // it is a refusal.
}

func (s *site) stopLinking(*http.Request) (any, error) {
	s.bot.Desk.Cancel()

	return s.bot.Desk.State(), nil
}

// connectAgain answers before the website closes for the moment it takes.
func (s *site) connectAgain(*http.Request) (any, error) {
	s.bot.Desk.Restart()

	return struct{}{}, nil
}
