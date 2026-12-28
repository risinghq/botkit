package cli_test

import (
	"context"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/config"
)

// A browser sends the cookies of a host to all its ports, so two bots on one
// computer get each other's.
func TestOneBrowserStaysSignedInToTwoBots(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	const (
		otherPassword = "the-password-of-the-other"
		bot           = "/site/bot"
	)

	firstURL, firstDone := listening(ctx, t, siteBot(), fake.New())
	otherURL, otherDone := listeningWith(ctx, t, siteBot(), fake.New(), map[string]string{config.KeySitePassword: otherPassword})

	first := operator(t, firstURL)
	other := &visitor{t: t, url: otherURL, client: first.client}

	status, answer := other.ask(http.MethodPost, "/site/session", `{"password":"`+otherPassword+`"}`)
	if status != http.StatusOK {
		t.Fatalf("sign in to the other bot: %d %s", status, answer)
	}

	for name, browser := range map[string]*visitor{"first": first, "other": other} {
		status, answer = browser.ask(http.MethodGet, bot, "")
		if status != http.StatusOK {
			t.Errorf("the %s bot, signed in to both: %d %s", name, status, answer)
		}
	}

	forge(t, first)

	status, _ = first.ask(http.MethodGet, bot, "")
	if status != http.StatusUnauthorized {
		t.Errorf("a changed cookie: %d, want %d", status, http.StatusUnauthorized)
	}

	stopsQuietly(t, cancel, firstDone)
	stopsQuietly(t, cancel, otherDone)
}

// forge makes each cookie of the browser end later than the bot signed.
func forge(t *testing.T, browser *visitor) {
	t.Helper()

	address, err := url.Parse(browser.url)
	if err != nil {
		t.Fatal(err)
	}

	cookies := browser.client.Jar.Cookies(address)
	for _, cookie := range cookies {
		cookie.Value = "9" + cookie.Value
		cookie.Path = "/"
	}

	browser.client.Jar.SetCookies(address, cookies)
}
