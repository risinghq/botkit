package alerts_test

import (
	"bytes"
	"io"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/record"
	"github.com/risinghq/botkit/module"
)

const (
	mailToken = "the-token-of-the-mail-service"
	allowed   = "me@example.org"
)

// mailService lets through what a mail service with one allowed address takes.
func mailService(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Authorization") != "Bearer "+mailToken {
			writer.WriteHeader(http.StatusUnauthorized)

			return
		}

		body, err := io.ReadAll(request.Body)
		if err != nil {
			writer.WriteHeader(http.StatusBadRequest)

			return
		}

		if request.Method == http.MethodPost && !bytes.Contains(body, []byte(`"email":"`+allowed+`"`)) {
			writer.WriteHeader(http.StatusForbidden)

			return
		}

		request.Body = io.NopCloser(bytes.NewReader(body))
		next.ServeHTTP(writer, request)
	})
}

func TestTheAlertsGoByMailToTheAddressOnThePage(t *testing.T) {
	t.Parallel()

	bot := newKitWith(t, mailToken)
	bot.health = record.Health{IsOnline: true}
	now := time.Date(2026, time.May, 4, 10, 0, 0, 0, time.UTC)

	for _, step := range []struct {
		name      string
		press     string
		input     string
		isDown    bool
		isRefused bool
		want      []string
		// shows is the address on the page afterwards.
		shows string
	}{
		{name: "no address", press: turnOn, input: `{"email":"me"}`, isRefused: true},
		{name: "an address the service refuses", press: turnOn, input: `{"email":"you@example.org"}`, isRefused: true},
		{name: "the service is down", press: turnOn, input: `{"email":"me@example.org"}`, isDown: true, isRefused: true},
		{
			name: "an address it accepts", press: turnOn, input: `{"email":"me@example.org"}`,
			want: []string{hello, waits}, shows: allowed,
		},
		{name: "a test", press: sendTest, input: `{}`, want: []string{hello}, shows: allowed},
		{name: "off", press: turnOff, input: `{}`, want: []string{cancelled}},
	} {
		bot.phone.isDown.Store(step.isDown)

		err := bot.submit(t.Context(), step.press, step.input, now)
		if (err != nil) != step.isRefused {
			t.Errorf("%s: %v, want a refusal: %t", step.name, err, step.isRefused)
		}

		bot.phone.isDown.Store(false)

		err = bot.Look(t.Context(), now)
		if err != nil {
			t.Errorf("%s: Look() = %v", step.name, err)
		}

		if got := bot.phone.heard(); !slices.Equal(got, step.want) {
			t.Errorf("%s: the service got %q, want %q", step.name, got, step.want)
		}

		content, err := bot.page[0].Read(t.Context(), module.Visit{Now: now})
		if err != nil {
			t.Fatal(err)
		}

		shown := ""
		if len(content.Rows) > 0 {
			shown = content.Rows[0].ID
		}

		if shown != step.shows {
			t.Errorf("%s: the page shows %q, want %q", step.name, shown, step.shows)
		}
	}
}
