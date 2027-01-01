package alerts

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/risinghq/botkit/internal/record"
	"github.com/risinghq/botkit/internal/rest"
	"github.com/risinghq/botkit/module"
)

// maxNote is the longest line that the alert service takes.
const maxNote = 200

// tooManyFailed is how many answers in a row must fail before the bot counts as broken.
// One or two can be the fault of a message.
const tooManyFailed = 3

// definition says to the alert service what the bot is.
type definition struct {
	Title string `json:"title"`
	// Host names the computer, so an outage of it is one alert for all its bots.
	Host string `json:"host,omitempty"`
	URL  string `json:"url,omitempty"`
	// ReportsEvery is in seconds. A bot that misses reports is down.
	ReportsEvery int `json:"reportsEvery"`
}

// report is all that is wrong with the bot now. What it leaves out works.
type report struct {
	Problems []problem `json:"problems"`
	Notes    []string  `json:"notes"`
}

type problem struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	URL    string `json:"url,omitempty"`
}

// reports says that the service of alerts.rising.sh takes the alerts. It decides what
// the operator hears, so the bot only says how it is. Only such a service has a token.
func (w *Watch) reports() bool { return w.Token != "" }

func (w *Watch) report(ctx context.Context, now time.Time) error {
	health, err := w.Diagnose(ctx, now.Add(-lookBack), now)
	if err != nil {
		return fmt.Errorf("look at the record: %w", err)
	}

	if w.isDefined {
		err = w.put(ctx, "/report", w.reportOf(health))
		if !isUnknown(err) {
			return err
		}
	}

	err = w.define(ctx)
	if err != nil {
		return err
	}

	w.isDefined = true

	return w.put(ctx, "/report", w.reportOf(health))
}

func (w *Watch) reportOf(health record.Health) report {
	current := report{Problems: []problem{}, Notes: []string{}}

	if !health.IsOnline {
		current.Problems = append(current.Problems, problem{
			ID: "connection", Title: "Not connected", URL: w.linkTo(pageOverview),
			Detail: "It cannot read or answer messages. Overview on its website says how to connect the account again.",
		})
	}

	if health.FailedInARow >= tooManyFailed {
		current.Problems = append(current.Problems, problem{
			ID: "answers", Title: "Its answers fail", URL: w.linkTo(pageReport),
			Detail: fmt.Sprintf("Its last %d answers failed. Report on its website shows the error.", health.FailedInARow),
		})
	}

	for _, trouble := range health.Troubles {
		current.Notes = append(current.Notes, shorten(trouble))
	}

	return current
}

func (w *Watch) define(ctx context.Context) error {
	return w.put(ctx, "", definition{
		Title: w.title(), Host: w.Host, URL: w.linkTo(pageReport), ReportsEvery: int(checkEvery.Seconds()),
	})
}

// linkTo is the address of a page for a mail. The service refuses an address without
// TLS, such as the localhost of a bot that has no public website, so it is empty then.
func (w *Watch) linkTo(page string) string {
	if !strings.HasPrefix(w.Site, "https://") {
		return ""
	}

	return w.pageOf(page)
}

func (w *Watch) put(ctx context.Context, path string, body any) error {
	_, err := w.service.api.Send(ctx, http.MethodPut, w.servicePath()+path, body)
	if err != nil {
		return fmt.Errorf("report to the alert service: %w", err)
	}

	return nil
}

func (w *Watch) servicePath() string { return "/v1/services/" + w.Bot }

func (w *Watch) reportPage() []module.Section {
	return []module.Section{{
		Title: "Your mail",
		About: "The bot reports to the alert service in its settings, which mails its operator. " +
			"The reports say how many things failed, and never what people wrote.",
		Read: func(context.Context, module.Visit) (module.Content, error) {
			return module.Content{
				Columns: []string{"Service"}, Rows: []module.Row{{ID: w.Service, Cells: []any{w.Service}}},
			}, nil
		},
		Actions: []module.Action{{Label: labelTest, Run: module.Submits(w.testReport)}},
	}}
}

func (w *Watch) testReport(ctx context.Context, _ module.Visit, _ string, _ struct{}) (string, error) {
	err := w.define(ctx)
	if err == nil {
		_, err = w.service.api.Send(ctx, http.MethodPost, w.servicePath()+"/test", nil)
	}

	if err != nil {
		w.Log.WarnContext(ctx, "could not send a test alert", "error", err)

		return "", errNotTaken
	}

	return "Sent. If you do not see the mail in a few minutes, look in the spam folder.", nil
}

// isUnknown says that the service does not know the bot yet, or forgot it.
func isUnknown(err error) bool {
	status, isStatus := errors.AsType[*rest.StatusError](err)

	return isStatus && status.Code == http.StatusNotFound
}

func shorten(line string) string {
	letters := []rune(strings.Join(strings.Fields(line), " "))
	if len(letters) <= maxNote {
		return string(letters)
	}

	return string(letters[:maxNote-1]) + "…"
}
