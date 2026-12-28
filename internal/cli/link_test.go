package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/cookiejar"
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/messaging"
)

const (
	linkPath     = "/site/link"
	overviewPath = "/site/overview"
	byPhone      = `{"service":"WhatsApp","phone":"+51900000000"}`
)

// freeAddress is an address that nothing listens at, for a bot that has to open
// the same one twice.
func freeAddress(t *testing.T) string {
	t.Helper()

	var open net.ListenConfig

	listener, err := open.Listen(t.Context(), "tcp", anyPort)
	if err != nil {
		t.Fatal(err)
	}

	address := listener.Addr().String()

	err = listener.Close()
	if err != nil {
		t.Fatal(err)
	}

	return address
}

// operator is a browser that has signed in at url.
func operator(t *testing.T, url string) *visitor {
	t.Helper()

	return operatorWith(t, url, sitePassword)
}

func operatorWith(t *testing.T, url, password string) *visitor {
	t.Helper()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	// With connections of its own, it uses none that a bot stopped at url left behind.
	connections := &http.Transport{}
	t.Cleanup(connections.CloseIdleConnections)

	browser := &visitor{t: t, url: url, client: http.Client{Jar: jar, Transport: connections}}

	status, answer := browser.ask(http.MethodPost, "/site/session", `{"password":"`+password+`"}`)
	if status != http.StatusOK {
		t.Fatalf("sign in: %d %s", status, answer)
	}

	return browser
}

// account is what the overview says of the only service of the bot.
func account(browser *visitor) messaging.Account {
	browser.t.Helper()

	status, answer := browser.ask(http.MethodGet, overviewPath, "")

	var overview struct {
		Accounts []messaging.Account `json:"accounts"`
	}

	err := json.Unmarshal([]byte(answer), &overview)
	if err != nil || status != http.StatusOK || len(overview.Accounts) != 1 {
		browser.t.Fatalf("overview: %d %s", status, answer)
	}

	return overview.Accounts[0]
}

// shows waits until the website says text about the attempt to link.
func shows(browser *visitor, text string) {
	browser.t.Helper()

	answer := ""

	for range 500 {
		_, answer = browser.ask(http.MethodGet, linkPath, "")
		if strings.Contains(answer, text) {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	browser.t.Fatalf("GET %s = %s, want %q", linkPath, answer, text)
}

func waitConnected(ctx context.Context, t *testing.T, client *fake.Client) {
	t.Helper()

	err := client.WaitConnected(ctx)
	if err != nil {
		t.Fatal(err)
	}
}

func stopsQuietly(t *testing.T, cancel context.CancelFunc, done <-chan error) {
	t.Helper()
	cancel()

	err := stopped(t, done)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("Run() = %v, want context.Canceled", err)
	}
}

func TestTheOperatorLinksTheBotFromItsWebsite(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	client := fake.NewUnpaired()
	url, done := listeningWith(ctx, t, siteBot(), client, map[string]string{config.KeyHTTPAddr: freeAddress(t)})
	browser := operator(t, url)

	if before := account(browser); !before.Linkable || before.Connected {
		t.Fatalf("account = %+v, want one to link", before)
	}

	browser.ask(http.MethodPost, linkPath, `{"service":"WhatsApp"}`)
	shows(browser, `"picture":"data:image/png;base64,`)

	browser.ask(http.MethodDelete, linkPath, "")
	shows(browser, `"phase":"idle"`)

	browser.ask(http.MethodPost, linkPath, byPhone)
	shows(browser, fake.PairingCode)

	client.AcceptLink()
	waitConnected(ctx, t, client)

	if after := account(browser); after.Linkable || !after.Connected {
		t.Errorf("account = %+v, want it connected", after)
	}

	status, answer := browser.ask(http.MethodPost, linkPath, byPhone)
	if status != http.StatusUnprocessableEntity {
		t.Errorf("a second account: %d %s, want a refusal", status, answer)
	}

	stopsQuietly(t, cancel, done)
}

func TestTheOperatorConnectsTheBotAgainAfterItsSessionEnded(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	client := fake.New()
	url, done := listeningWith(ctx, t, siteBot(), client, map[string]string{config.KeyHTTPAddr: freeAddress(t)})
	browser := operator(t, url)

	waitConnected(ctx, t, client)
	client.EndSession(messaging.Replaced, "")

	for account(browser).Remedy == "" && ctx.Err() == nil {
		time.Sleep(10 * time.Millisecond)
	}

	if ended := account(browser); ended.Remedy != fake.Remedy || ended.Connected {
		t.Errorf("account = %+v, want what to do", ended)
	}

	browser.ask(http.MethodPost, "/site/connect", "")

	waitConnected(ctx, t, client)

	if again := account(browser); again.Remedy != "" || !again.Connected {
		t.Errorf("account = %+v, want it connected", again)
	}

	stopsQuietly(t, cancel, done)
}
