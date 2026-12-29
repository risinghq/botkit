package cli_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/config"
)

func TestTheWebsiteMovesABrowserWithoutTLSToItsAddress(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	url, done := listeningWith(ctx, t, siteBot(), fake.New(), map[string]string{config.KeyHTTPURL: "https://bot.example.org/"})
	stay := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

	for _, visit := range []struct {
		name, proto  string
		status       int
		moved, keeps string
	}{
		{"through a proxy without TLS", "http", http.StatusPermanentRedirect, "https://bot.example.org/dashboard?a=1", ""},
		{"through a proxy with TLS", "https", http.StatusOK, "", "max-age=31536000"},
		{"on the machine itself", "", http.StatusOK, "", ""},
	} {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/dashboard?a=1", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}

		if visit.proto != "" {
			request.Header.Set("X-Forwarded-Proto", visit.proto)
		}

		response, err := stay.Do(request)
		if err != nil {
			t.Fatal(err)
		}

		err = response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}

		moved, keeps := response.Header.Get("Location"), response.Header.Get("Strict-Transport-Security")
		if response.StatusCode != visit.status || moved != visit.moved || keeps != visit.keeps {
			t.Errorf("%s: %d to %q, keeps %q, want %d to %q, keeps %q", visit.name, response.StatusCode, moved, keeps, visit.status, visit.moved, visit.keeps)
		}
	}

	cancel()

	err := stopped(t, done)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run() = %v, want context.Canceled", err)
	}
}
