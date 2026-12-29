package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/cli"
	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	settingsPath = "/site/settings"

	keyGreeting = "GREETING"
	keyTimes    = "TIMES"
	keyService  = "SERVICE_KEY"

	serviceKey = "a-long-key-of-the-service-1234"
)

// shownSetting is what the tests read of a setting on the website.
type shownSetting struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Hint    string `json:"hint"`
	Source  string `json:"source"`
	Missing bool   `json:"missing"`
	Problem string `json:"problem"`
}

// keyedBot answers every message with its settings. It needs the key of a service.
func keyedBot() cli.Command {
	cmd := siteBot()
	cmd.Configure = setUpBy(func(_ context.Context, host module.Host) (module.Module, error) {
		host.Env.Offer("Greeting",
			module.Setting{Key: keyGreeting, Title: "Greeting"},
			module.Setting{Key: keyTimes, Title: "Times"},
			module.Setting{Key: keyService, Title: "Service key", Secret: true, Try: func(_ context.Context, value string) error {
				if value != serviceKey {
					return messaging.Refuse("The service does not know this key.")
				}

				return nil
			}},
		)

		greeting := strings.Repeat(host.Env.String(keyGreeting, "Hi."), host.Env.Int(keyTimes, 1, 1))
		key := host.Env.Required(keyService)

		return module.Module{OnMessage: func(ctx context.Context, _ messaging.Message, chat *messaging.Chat) error {
			return chat.Send(ctx, greeting+" "+key)
		}}, nil
	})

	return cmd
}

func settingNamed(browser *visitor, key string) shownSetting {
	browser.t.Helper()

	_, answer := browser.ask(http.MethodGet, settingsPath, "")

	return settingIn(browser, answer, key)
}

// settingIn finds the setting in what the website answered.
func settingIn(browser *visitor, answer, key string) shownSetting {
	browser.t.Helper()

	var groups []struct {
		Settings []shownSetting `json:"settings"`
	}

	err := json.Unmarshal([]byte(answer), &groups)
	if err != nil {
		browser.t.Fatalf("GET %s = %s", settingsPath, answer)
	}

	for _, group := range groups {
		for _, setting := range group.Settings {
			if setting.Key == key {
				return setting
			}
		}
	}

	browser.t.Fatalf("the website has no setting %s: %s", key, answer)

	return shownSetting{}
}

// asksFor checks that the overview wants only this setting from the operator.
func asksFor(browser *visitor, setting string) {
	browser.t.Helper()

	_, overview := browser.ask(http.MethodGet, overviewPath, "")
	if want := `"missing":[` + setting + `]`; !strings.Contains(overview, want) {
		browser.t.Errorf("overview = %s, want %s", overview, want)
	}
}

func save(browser *visitor, values string) (status int, answer string) {
	browser.t.Helper()

	return browser.ask(http.MethodPut, settingsPath, values)
}

// settled waits until the bot that runs has the setting as wanted says. The website is
// away for a moment while the bot starts again.
func settled(browser *visitor, key string, wanted func(shownSetting) bool) shownSetting {
	browser.t.Helper()

	for range 1000 {
		answer, isUp := settingsIfUp(browser)
		if isUp {
			setting := settingIn(browser, answer, key)
			if wanted(setting) {
				return setting
			}
		}

		time.Sleep(10 * time.Millisecond)
	}

	browser.t.Fatalf("the setting %s never changed", key)

	return shownSetting{}
}

// settingsIfUp reads the settings with one request, since the website can go away
// between two.
func settingsIfUp(browser *visitor) (answer string, isUp bool) {
	browser.t.Helper()

	request, err := http.NewRequestWithContext(browser.t.Context(), http.MethodGet, browser.url+settingsPath, http.NoBody)
	if err != nil {
		browser.t.Fatal(err)
	}

	response, err := browser.client.Do(request)
	if err != nil {
		return "", false
	}

	raw, err := io.ReadAll(response.Body)
	err = errors.Join(err, response.Body.Close())

	return string(raw), err == nil && response.StatusCode == http.StatusOK
}

// answerTo is what the bot says to a message.
func answerTo(ctx context.Context, t *testing.T, client *fake.Client) string {
	t.Helper()
	waitConnected(ctx, t, client)

	before := len(client.Sent())
	client.Deliver(messaging.Message{Sender: alice})

	err := client.WaitForActivity(ctx, before, 0)
	if err != nil {
		t.Fatal(err)
	}

	return client.Sent()[before].Text
}

func TestTheBotWaitsForASettingAndUsesItOnceTheOperatorSavesIt(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	client := fake.New()
	url, done := listeningWith(ctx, t, keyedBot(), client, map[string]string{config.KeyHTTPAddr: freeAddress(t)})
	browser := operator(t, url)

	if before := settingNamed(browser, keyService); !before.Missing || client.Connected() {
		t.Fatalf("setting = %+v, connected = %t, want a bot that waits for it", before, client.Connected())
	}

	asksFor(browser, `{"title":"Service key","group":"Greeting"}`)

	status, answer := save(browser, `{"SERVICE_KEY":"wrong"}`)
	if status != http.StatusUnprocessableEntity || !strings.Contains(answer, "does not know this key") {
		t.Errorf("a wrong key: %d %s, want a refusal", status, answer)
	}

	status, answer = save(browser, `{"SERVICE_KEY":"`+serviceKey+`","GREETING":"Hello.","TIMES":"2"}`)
	if status != http.StatusOK {
		t.Fatalf("save: %d %s", status, answer)
	}

	saved := settled(browser, keyService, func(now shownSetting) bool { return !now.Missing })
	if saved.Value != "" || saved.Hint != "1234" {
		t.Errorf("setting = %+v, want only the end of the key", saved)
	}

	if got, want := answerTo(ctx, t, client), "Hello.Hello. "+serviceKey; got != want {
		t.Errorf("the bot says %q, want %q", got, want)
	}

	// A bot that runs starts again too, and an empty value goes back to the default.
	save(browser, `{"GREETING":""}`)
	settled(browser, keyGreeting, func(now shownSetting) bool { return now.Source == string(config.Default) })

	if got, want := answerTo(ctx, t, client), "Hi.Hi. "+serviceKey; got != want {
		t.Errorf("the bot says %q, want %q", got, want)
	}

	stopsQuietly(t, cancel, done)
}

func TestTheEnvironmentWinsOverTheWebsite(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	client := fake.New()
	url, done := listeningWith(ctx, t, keyedBot(), client, map[string]string{
		config.KeyHTTPAddr: freeAddress(t), keyService: serviceKey, keyGreeting: "Good day.",
	})
	browser := operator(t, url)

	status, answer := save(browser, `{"GREETING":"Hello."}`)
	if status != http.StatusUnprocessableEntity {
		t.Errorf("save: %d %s, want a refusal", status, answer)
	}

	status, answer = save(browser, `{"TIMES":"many"}`)
	if status != http.StatusUnprocessableEntity {
		t.Errorf("a number in words: %d %s, want a refusal", status, answer)
	}

	if got, want := answerTo(ctx, t, client), "Good day. "+serviceKey; got != want {
		t.Errorf("the bot says %q, want %q", got, want)
	}

	stopsQuietly(t, cancel, done)
}

func TestANewPasswordAsksForTheSecretsAgainAndKeepsTheRest(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	vars := map[string]string{
		config.KeyHTTPAddr: freeAddress(t), config.KeyStore: filepath.Join(t.TempDir(), "bot.db"),
	}

	before, stop := context.WithCancel(ctx)
	defer stop()

	url, done := listeningWith(before, t, keyedBot(), fake.New(), vars)
	browser := operator(t, url)

	save(browser, `{"SERVICE_KEY":"`+serviceKey+`","GREETING":"Hello."}`)
	settled(browser, keyService, func(now shownSetting) bool { return !now.Missing })
	stopsQuietly(t, stop, done)

	const newPassword = "another-password-of-the-test"

	vars[config.KeySitePassword] = newPassword
	client := fake.New()
	url, done = listeningWith(ctx, t, keyedBot(), client, vars)
	browser = operatorWith(t, url, newPassword)

	if after := settingNamed(browser, keyService); !after.Missing || client.Connected() {
		t.Errorf("setting = %+v, connected = %t, want the key asked again", after, client.Connected())
	}

	if kept := settingNamed(browser, keyGreeting); kept.Value != "Hello." {
		t.Errorf("setting = %+v, want it kept", kept)
	}

	stopsQuietly(t, cancel, done)
}
