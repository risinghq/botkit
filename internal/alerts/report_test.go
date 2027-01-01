package alerts_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/record"
)

const serviceToken = "the-token-of-the-alert-service"

// alertService takes reports only of bots it knows, as alerts.rising.sh does.
type alertService struct {
	*httptest.Server

	isKnown bool
	got     []string
}

func newAlertService(t *testing.T) *alertService {
	t.Helper()

	service := &alertService{}
	service.Server = httptest.NewServer(service)
	t.Cleanup(service.Close)

	return service
}

func (s *alertService) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if request.Header.Get("Authorization") != "Bearer "+serviceToken {
		writer.WriteHeader(http.StatusUnauthorized)

		return
	}

	path, isOfBot := strings.CutPrefix(request.URL.Path, "/v1/services/kit")

	switch {
	case !isOfBot:
		writer.WriteHeader(http.StatusBadRequest)

		return
	case path == "":
		s.isKnown = true
	case !s.isKnown:
		writer.WriteHeader(http.StatusNotFound)

		return
	}

	body, err := io.ReadAll(request.Body)
	if err != nil {
		writer.WriteHeader(http.StatusBadRequest)

		return
	}

	s.got = append(s.got, strings.TrimSpace(request.Method+" "+path+" "+strings.TrimSpace(string(body))))

	writer.WriteHeader(http.StatusNoContent)
}

func (s *alertService) heard() []string {
	got := s.got
	s.got = nil

	return got
}

func TestTheBotReportsAllThatIsWrongEachMinute(t *testing.T) {
	t.Parallel()

	const (
		defined = `PUT  {"title":"Kit","host":"basement","url":"https://kit.example.org/dashboard/features/report","reportsEvery":60}`
		well    = `PUT /report {"problems":[],"notes":[]}`
	)

	var (
		service = newAlertService(t)
		bot     = newKitAt(t, service.URL, serviceToken)
		now     = time.Date(2026, time.May, 4, 10, 0, 0, 0, time.UTC)
	)

	for _, step := range []struct {
		name      string
		health    record.Health
		isUnknown bool
		want      []string
	}{
		{name: "the first report", health: record.Health{IsOnline: true}, want: []string{defined, well}},
		{name: "the next", health: record.Health{IsOnline: true}, want: []string{well}},
		{
			name: "no connection", health: record.Health{},
			want: []string{`PUT /report {"problems":[{"id":"connection","title":"Not connected",` +
				`"detail":"It cannot read or answer messages. Overview on its website says how to connect the account again.",` +
				`"url":"https://kit.example.org/dashboard"}],"notes":[]}`},
		},
		{
			name: "trouble", health: record.Health{IsOnline: true, Troubles: []string{"Errors in the log: 2."}},
			want: []string{`PUT /report {"problems":[],"notes":["Errors in the log: 2."]}`},
		},
		{
			name: "two answers that failed", health: record.Health{IsOnline: true, FailedInARow: 2},
			want: []string{well},
		},
		{
			name: "a bot that fails to answer", health: record.Health{IsOnline: true, FailedInARow: 3},
			want: []string{`PUT /report {"problems":[{"id":"answers","title":"Its answers fail",` +
				`"detail":"Its last 3 answers failed. Report on its website shows the error.",` +
				`"url":"https://kit.example.org/dashboard/features/report"}],"notes":[]}`},
		},
		{
			name: "a service that forgot the bot", health: record.Health{IsOnline: true}, isUnknown: true,
			want: []string{defined, well},
		},
	} {
		if step.isUnknown {
			service.isKnown = false
		}

		bot.health = step.health

		err := bot.Look(t.Context(), now)
		if err != nil {
			t.Errorf("%s: Look() = %v", step.name, err)
		}

		if got := service.heard(); !slices.Equal(got, step.want) {
			t.Errorf("%s: the service got\n%q, want\n%q", step.name, got, step.want)
		}
	}
}

// The service refuses a report that has a link without TLS.
func TestABotWithoutAPublicWebsiteReportsNoLinks(t *testing.T) {
	t.Parallel()

	service := newAlertService(t)
	bot := newKitAt(t, service.URL, serviceToken)
	bot.Site = "http://localhost:8080"

	err := bot.Look(t.Context(), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	got := strings.Join(service.heard(), "\n")
	if !strings.Contains(got, `"id":"connection"`) || strings.Contains(got, `"url"`) {
		t.Errorf("the service got\n%s\nwant the lost connection and no link", got)
	}
}

func TestTheOperatorAsksTheAlertServiceForATest(t *testing.T) {
	t.Parallel()

	service := newAlertService(t)
	bot := newKitAt(t, service.URL, serviceToken)

	err := bot.press(t.Context(), sendTest, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	if got := service.heard(); len(got) != 2 || got[1] != "POST /test" {
		t.Errorf("the service got %q, want the bot and a test", got)
	}

	service.Close()

	err = bot.press(t.Context(), sendTest, time.Now())
	if err == nil {
		t.Error("a test that cannot leave is no refusal")
	}
}
