package cli_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/cookiejar"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/cli"
	"github.com/risinghq/botkit/internal/config"
)

// The command runs beside the bot, as another process with the same settings. The
// operator set no password, so both use the one that the bot made.
func TestTheSignInCommandPrintsALinkThatOpensTheWebsiteOnce(t *testing.T) {
	const address = "https://bot.example.org"

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	store := filepath.Join(t.TempDir(), "bot.db")

	url, done := listeningWith(ctx, t, siteBot(), fake.New(), map[string]string{
		config.KeyStore: store, config.KeySitePassword: "",
	})

	t.Setenv(config.KeyStore, store)
	t.Setenv(config.KeyHTTPAddr, anyPort)
	t.Setenv(config.KeyHTTPURL, address)
	t.Setenv(config.KeyHTTPToken, hookToken)
	t.Setenv(config.KeySitePassword, "")

	status, out := operate(t, siteBot(), "sign-in")

	_, link, isPrinted := strings.Cut(strings.TrimSpace(out), address+"/dashboard#")
	if status != cli.ExitOK || !isPrinted {
		t.Fatalf("sign-in = %d, %q, want a link to %s", status, out, address)
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	browser := &visitor{t: t, url: url, client: http.Client{Jar: jar}}
	stranger := &visitor{t: t, url: url}

	const session = "/site/session"

	body := `{"link":"` + link + `"}`

	for _, step := range []struct {
		name       string
		who        *visitor
		path, body string
		status     int
	}{
		{"the link signs in", browser, session, body, http.StatusOK},
		{"it does not work again", stranger, session, body, http.StatusUnauthorized},
		{"nor does a made-up one", stranger, session, `{"link":"link.99999999999.x.x"}`, http.StatusUnauthorized},
	} {
		status, answer := step.who.ask(http.MethodPost, step.path, step.body)
		if status != step.status {
			t.Errorf("%s: %d %s, want %d", step.name, status, answer, step.status)
		}
	}

	status, answer := browser.ask(http.MethodGet, "/site/bot", "")
	if status != http.StatusOK {
		t.Errorf("after the link: %d %s, want the bot", status, answer)
	}

	cancel()

	err = stopped(t, done)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run() = %v, want context.Canceled", err)
	}
}

func TestABotWithoutAWebsiteGivesNoLink(t *testing.T) {
	t.Setenv(config.KeyHTTPAddr, "")

	status, out := operate(t, siteBot(), "sign-in")
	if status != cli.ExitFailure || out != "" {
		t.Errorf("sign-in = %d, %q, want a failure", status, out)
	}
}
