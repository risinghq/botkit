package alerts_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/alerts"
	"github.com/risinghq/botkit/internal/record"
	"github.com/risinghq/botkit/internal/sqlite"
	"github.com/risinghq/botkit/module"
)

// The alerts, as the phone names them. waits is the one that the service holds back.
const (
	waits     = "later: Kit is down"
	offline   = "Kit is not connected"
	back      = "Kit works again"
	needsLook = "Kit needs a look"
	hello     = "Kit says hello"
	cancelled = "cancelled"
)

// Buttons of the page.
const (
	sendTest = "Send a test"
	turnOff  = "Turn off"
	turnOn   = "Turn on"
)

// phone is an ntfy server that notes what it gets.
type phone struct {
	*httptest.Server

	isDown atomic.Bool
	got    chan string
	topics chan string
}

func newPhone(t *testing.T, isMail bool) *phone {
	t.Helper()

	const room = 100

	service := &phone{got: make(chan string, room), topics: make(chan string, room)}

	var handler http.Handler = service
	if isMail {
		handler = mailService(service)
	}

	service.Server = httptest.NewServer(handler)
	t.Cleanup(service.Close)

	return service
}

func (p *phone) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if p.isDown.Load() {
		writer.WriteHeader(http.StatusServiceUnavailable)

		return
	}

	if request.Method == http.MethodDelete {
		topic, _ := strings.CutSuffix(strings.TrimPrefix(request.URL.Path, "/"), "/down")

		p.got <- cancelled

		p.topics <- topic

		return
	}

	body, err := io.ReadAll(request.Body)

	var message map[string]any
	if err == nil {
		err = json.Unmarshal(body, &message)
	}

	title, isTitle := message["title"].(string)
	topic, isTopic := message["topic"].(string)

	if err != nil || !isTitle || !isTopic {
		writer.WriteHeader(http.StatusBadRequest)

		return
	}

	if message["delay"] == "45m" && message["sequence_id"] == "down" {
		title = "later: " + title
	}

	p.got <- title

	p.topics <- topic
}

// heard empties the phone.
func (p *phone) heard() []string { return drain(p.got) }

func drain(from chan string) []string {
	var all []string

	for len(from) > 0 {
		all = append(all, <-from)
	}

	return all
}

// kit is a bot with alerts, whose health the test sets.
type kit struct {
	*alerts.Watch

	phone  *phone
	health record.Health
	// from is the start of the period of the last look.
	from time.Time
	page []module.Section
}

func newKit(t *testing.T) *kit {
	t.Helper()

	return newKitWith(t, "")
}

// newKitWith gives the bot the token of a mail service, or none for the app.
func newKitWith(t *testing.T, token string) *kit {
	t.Helper()

	bot := &kit{phone: newPhone(t, token != "")}

	watch, err := alerts.Open(t.Context(), newStore(t), alerts.Options{
		Bot: "kit", Service: bot.phone.URL, Token: token, Site: "https://kit.example.org",
		Diagnose: func(_ context.Context, from, _ time.Time) (record.Health, error) {
			bot.from = from

			return bot.health, nil
		},
		Log: slog.New(slog.NewTextHandler(t.Output(), nil)),
	})
	if err != nil {
		t.Fatal(err)
	}

	built, err := watch.Module(t.Context(), module.Host{})
	if err != nil {
		t.Fatal(err)
	}

	bot.Watch, bot.page = watch, built.Page

	return bot
}

func newStore(t *testing.T) *sql.DB {
	t.Helper()

	database, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "bot.db"), sqlite.WithoutSync())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		closeErr := database.Close()
		if closeErr != nil {
			t.Error(closeErr)
		}
	})

	return database
}

// press runs the button label of the page.
func (k *kit) press(ctx context.Context, label string, now time.Time) error {
	return k.submit(ctx, label, `{}`, now)
}

func (k *kit) submit(ctx context.Context, label, input string, now time.Time) error {
	actions := k.page[0].Actions
	index := slices.IndexFunc(actions, func(action module.Action) bool { return action.Label == label })

	_, err := actions[index].Run.Submit(ctx, module.Visit{Now: now}, "", json.RawMessage(input))

	return err
}

func after(minutes int) time.Duration { return time.Duration(minutes) * time.Minute }

func TestThePhoneHearsOfEachIncidentOnce(t *testing.T) {
	t.Parallel()

	var (
		bot     = newKit(t)
		start   = time.Date(2026, time.May, 4, 10, 0, 0, 0, time.UTC)
		online  = record.Health{IsOnline: true}
		failing = record.Health{IsOnline: true, Troubles: []string{"Errors in the log: 2."}}
	)

	isOffline := func(minutes int) record.Health { return record.Health{Offline: after(minutes)} }

	err := bot.press(t.Context(), turnOn, start)
	if err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct {
		name   string
		minute int
		health record.Health
		isDown bool
		want   []string
		// from is the minute from which the look must read the record.
		from int
	}{
		{name: "a bot that works leaves an alert for later", health: online, want: []string{waits}},
		{name: "not at every look", minute: 29, health: online},
		{name: "but in time to put it off", minute: 30, health: online, want: []string{waits}},
		{name: "a short loss of the connection", minute: 31, health: isOffline(1)},
		{name: "a long one", minute: 35, health: isOffline(5), want: []string{offline}},
		{name: "which goes on", minute: 36, health: isOffline(6)},
		{name: "is no reason to say that the bot is down", minute: 60, health: isOffline(30), want: []string{waits}},
		{name: "the connection is back", minute: 61, health: online, want: []string{back}},
		{name: "answers fail", minute: 62, health: failing, want: []string{needsLook}},
		{name: "and again within the hour", minute: 90, health: failing, want: []string{waits}, from: 62},
		{name: "the service of the alerts is down", minute: 122, health: failing, isDown: true, from: 62},
		{name: "what it missed comes later", minute: 123, health: failing, want: []string{waits, needsLook}, from: 62},
		{name: "the bot was off, which the phone heard", minute: 169, health: online, want: []string{back, waits}, from: 123},
		{name: "a bot that crashes before it connects", minute: 200, health: isOffline(1), from: 123},
		{name: "old trouble is no news", minute: 3000, health: online, want: []string{back, waits}, from: 3000 - 24*60},
	} {
		bot.health = step.health
		bot.phone.isDown.Store(step.isDown)

		err = bot.Look(t.Context(), start.Add(after(step.minute)))
		if (err != nil) != step.isDown {
			t.Errorf("%s: Look() = %v", step.name, err)
		}

		if got := bot.phone.heard(); !slices.Equal(got, step.want) {
			t.Errorf("%s: the phone got %q, want %q", step.name, got, step.want)
		}

		if want := start.Add(after(step.from)); !bot.from.Equal(want) {
			t.Errorf("%s: it read the record from %v, want %v", step.name, bot.from, want)
		}
	}
}

func TestTheOperatorTurnsTheAlertsOnAndOff(t *testing.T) {
	t.Parallel()

	bot := newKit(t)
	bot.health = record.Health{IsOnline: true}
	now := time.Date(2026, time.May, 4, 10, 0, 0, 0, time.UTC)

	for _, step := range []struct {
		press     string
		isDown    bool
		isRefused bool
		want      []string
	}{
		{press: sendTest, isRefused: true},
		{press: turnOff, isRefused: true},
		{press: turnOn, want: []string{waits}},
		{press: turnOn, isRefused: true},
		{press: sendTest, want: []string{hello}},
		{press: turnOff, isDown: true, isRefused: true},
		{press: turnOff, want: []string{cancelled}},
		{press: sendTest, isRefused: true},
	} {
		bot.phone.isDown.Store(step.isDown)

		err := bot.press(t.Context(), step.press, now)
		if (err != nil) != step.isRefused {
			t.Errorf("%s: %v, want a refusal: %t", step.press, err, step.isRefused)
		}

		bot.phone.isDown.Store(false)

		err = bot.Look(t.Context(), now)
		if err != nil {
			t.Errorf("after %s: Look() = %v", step.press, err)
		}

		if got := bot.phone.heard(); !slices.Equal(got, step.want) {
			t.Errorf("%s: the phone got %q, want %q", step.press, got, step.want)
		}
	}

	topics := slices.Compact(drain(bot.phone.topics))
	if len(topics) != 1 || !strings.HasPrefix(topics[0], "kit-") {
		t.Errorf("the alerts went to %q, want one name that begins with the bot", topics)
	}
}

func TestThePageOffersOnlyTheButtonsThatDoSomething(t *testing.T) {
	t.Parallel()

	bot := newKit(t)
	now := time.Date(2026, time.May, 4, 10, 0, 0, 0, time.UTC)

	hidden := func() []string {
		content, err := bot.page[0].Read(t.Context(), module.Visit{Now: now})
		if err != nil {
			t.Fatal(err)
		}

		return content.Hidden
	}

	if got := hidden(); !slices.Equal(got, []string{sendTest, turnOff}) {
		t.Errorf("while off, the page hides %q", got)
	}

	err := bot.press(t.Context(), turnOn, now)
	if err != nil {
		t.Fatal(err)
	}

	if got := hidden(); !slices.Equal(got, []string{turnOn}) {
		t.Errorf("while on, the page hides %q", got)
	}
}
