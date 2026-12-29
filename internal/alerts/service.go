package alerts

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/risinghq/botkit/internal/rest"
)

const (
	sendTimeout = 15 * time.Second

	// downAlert names the alert that waits at the service, so that the next one
	// replaces it.
	downAlert = "down"
)

// The urgencies of ntfy.
const (
	priorityNormal = 3
	priorityHigh   = 4
)

// alert is a message as ntfy takes it.
type alert struct {
	Topic    string `json:"topic"`
	Title    string `json:"title"`
	Message  string `json:"message"`
	Priority int    `json:"priority"`
	// Email is who gets the alert as a mail. It is empty for the ntfy app.
	Email string `json:"email,omitempty"`
	// Click is the page that opens with the alert.
	Click string `json:"click,omitempty"`
	// Delay holds the alert back at the service.
	Delay string `json:"delay,omitempty"`
	// Sequence names an alert that waits.
	Sequence string `json:"sequence_id,omitempty"` //nolint:tagliatelle // ntfy's name.
}

// service is an ntfy server, or the mail service of contrib/alerts-mail, which takes
// the same requests with a token.
type service struct{ api rest.Client }

func newService(address, token string) service {
	api := rest.Client{HTTP: &http.Client{Timeout: sendTimeout}, URL: address}
	if token != "" {
		api.Header = http.Header{"Authorization": {"Bearer " + token}}
	}

	return service{api: api}
}

func (s service) send(ctx context.Context, message alert) error {
	_, err := s.api.Send(ctx, http.MethodPost, "/", message)
	if err != nil {
		return fmt.Errorf("send an alert: %w", err)
	}

	return nil
}

// cancel drops the alert that waits.
func (s service) cancel(ctx context.Context, topic string) error {
	_, err := s.api.Send(ctx, http.MethodDelete, "/"+topic+"/"+downAlert, nil)
	if err != nil {
		return fmt.Errorf("cancel the alert that waits: %w", err)
	}

	return nil
}

// page is where a browser shows the alerts of topic.
func (s service) page(topic string) string { return s.api.URL + "/" + topic }

// link opens the app of an Android phone and adds topic there.
func (s service) link(topic string) string {
	address, err := url.Parse(s.page(topic))
	if err != nil {
		return s.page(topic)
	}

	if address.Scheme == "http" {
		address.RawQuery = "secure=false"
	}

	address.Scheme = "ntfy"

	return address.String()
}
