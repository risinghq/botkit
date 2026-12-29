package azumi_test

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/aitest"
	"github.com/risinghq/botkit/internal/azumi"
	"github.com/risinghq/botkit/module"
)

// reviewed opens a group, and returns what the operator reads of the answers since
// a time.
func reviewed(t *testing.T) (*botkittest.Room, *aitest.Model, func(since time.Time) string) {
	t.Helper()

	var database *sql.DB

	room, model := openGroup(t, azumi.ReviewedBot(&database), unlimited())

	return room, model, func(since time.Time) string {
		var out strings.Builder

		err := azumi.PrintAnswers(t.Context(), database, &out, since)
		if err != nil {
			t.Fatal(err)
		}

		return out.String()
	}
}

func contains(t *testing.T, text string, parts ...string) {
	t.Helper()

	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Errorf("no %q in:\n%s", part, text)
		}
	}
}

func TestTheOperatorReviewsAnswersAndFailures(t *testing.T) {
	t.Parallel()

	room, model, read := reviewed(t)
	model.Next(aitest.Says("At noon."), aitest.Fails(), aitest.Says(strings.Repeat("so ", 200)))

	room.Write(ana, tag+" when is lunch?")
	room.Write(ana, tag+" and dinner?")
	room.Write("luis", tag+" tell me all")

	contains(t, read(room.Now().Add(-time.Hour)),
		"3 answers since", "2 of them marked", "ana in ", "Q  when is lunch?", "A  At noon.",
		"Q  and dinner?", "!  failed: ask the model", "luis in ", "!  long: 599 characters")
	contains(t, read(room.Now().Add(time.Hour)), "0 answers since")
}

func TestTheWebsiteShowsTheAnswersOfADay(t *testing.T) {
	t.Parallel()

	const (
		page    = "answers"
		section = "What people asked"
	)

	room, model, _ := reviewed(t)
	if empty := room.Page(page, section); len(empty.Talks) > 0 || empty.Empty == "" {
		t.Errorf("before any question the page shows %+v, want only a text that says so", empty)
	}

	model.Next(aitest.Says("At noon."), aitest.Fails())
	room.Write(ana, tag+" when is lunch?")
	room.Write(ana, tag+" and dinner?")

	talks := room.Page(page, section).Talks
	if len(talks) != 2 {
		t.Fatalf("the page shows %d answers, want 2", len(talks))
	}

	newest, oldest := talks[0], talks[1]
	if newest.Asked != "and dinner?" || len(newest.Marks) == 0 {
		t.Errorf("the first is %+v, want the failed one with a mark", newest)
	}

	if oldest.Asked != "when is lunch?" || oldest.Answered != "At noon." || len(oldest.Marks) > 0 {
		t.Errorf("the last is %+v, want the good one without a mark", oldest)
	}

	room.SkipAhead(module.DefaultPeriod + time.Hour)

	if late := room.Page(page, section).Talks; len(late) > 0 {
		t.Errorf("a day later the page still shows %+v", late)
	}
}

func TestAnswersForReviewOutliveTheConversationButNotAReset(t *testing.T) {
	t.Parallel()

	const asked = 25

	room, model, read := reviewed(t)
	start := room.Now().Add(-time.Hour)

	for range asked {
		model.Next(aitest.Says("yes"))
		room.Write(ana, tag+" and now?")
	}

	contains(t, read(start), "25 answers since")

	room.Write(ana, tag+" /reset")
	contains(t, read(start), "0 answers since")

	model.Next(aitest.Says("yes"))
	room.Write(ana, tag+" again?")
	room.SkipAhead(15 * 24 * time.Hour)
	room.Advance(2 * time.Hour)
	contains(t, read(start), "0 answers since")
}
