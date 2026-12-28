package site_test

import (
	"testing"
	"time"

	"github.com/risinghq/botkit/internal/site"
)

func TestALinkSignsInOnceAndNotForLong(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, time.May, 4, 10, 0, 0, 0, time.UTC)
	bot := site.NewSessions("a-password-of-the-test", func() time.Time { return now })
	link := bot.Link()

	if bot.IsCookie(link) {
		t.Error("a link passes as the cookie of a session")
	}

	if bot.Open(bot.Cookie()) {
		t.Error("the cookie of a session passes as a link")
	}

	if bot.Open(link + "x") {
		t.Error("a changed link signs in")
	}

	if !bot.Open(link) {
		t.Error("a new link does not sign in")
	}

	if bot.Open(link) {
		t.Error("a link signs in twice")
	}

	late := bot.Link()
	now = now.Add(15 * time.Minute)

	if bot.Open(late) {
		t.Error("a link signs in after its time")
	}
}
