package azumi_test

import (
	"strings"
	"testing"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/aitest"
	"github.com/risinghq/botkit/module"
)

const (
	answersPage  = "answers"
	askedSection = "What people asked"
	results      = "How the versions did"
	pressCompare = "Compare"
	pressGood    = "Good"
	pressBad     = "Bad"
	// manyAnswers is enough for both versions to write some of them.
	manyAnswers = 20
)

// compared has a bot whose built-in rules share the answers with Version 1.
func compared(t *testing.T) (*botkittest.Room, *aitest.Model) {
	t.Helper()

	room, model, _ := reviewed(t)
	writes(t, room, pirate, false)
	contains(t, room.Press(rulesPage, versions, pressCompare, first, "{}"), "Comparing")

	return room, model
}

// pirates counts which of many answers followed Version 1.
func pirates(room *botkittest.Room, model *aitest.Model) int {
	count := 0

	for range manyAnswers {
		if strings.Contains(followed(room, model), pirate) {
			count++
		}
	}

	return count
}

func talksOf(room *botkittest.Room) []module.Talk {
	return room.Page(answersPage, askedSection).Talks
}

func TestTwoVersionsShareTheAnswersUntilOneIsUsed(t *testing.T) {
	t.Parallel()

	room, model := compared(t)
	if count := pirates(room, model); count == 0 || count == manyAnswers {
		t.Errorf("%d of %d answers followed the compared version, want some of them", count, manyAnswers)
	}

	for _, number := range []string{first, builtIn} {
		row := rowOf(t, room, number)
		if row.Cells[3] != "Half of the answers" {
			t.Errorf("version %s shows %q in use, want half of the answers", number, row.Cells[3])
		}
	}

	contains(t, room.Press(rulesPage, versions, pressDelete, first, "{}"), "Use another one first")
	room.Press(rulesPage, versions, pressUse, first, "{}")

	if count := pirates(room, model); count != manyAnswers {
		t.Errorf("after Use %d of %d answers followed the version, want all", count, manyAnswers)
	}
}

func TestOnlyTwoDifferentVersionsAreCompared(t *testing.T) {
	t.Parallel()

	const second = "2"

	room, _, _ := reviewed(t)
	writes(t, room, pirate, false)
	writes(t, room, "- Rhyme.", false)

	contains(t, room.Press(rulesPage, versions, pressCompare, builtIn, "{}"), "uses this version")
	room.Press(rulesPage, versions, pressCompare, first, "{}")
	contains(t, room.Press(rulesPage, versions, pressCompare, second, "{}"), "compares two already")
	contains(t, strings.Join(rowOf(t, room, second).Hidden, " "), pressCompare)
}

func TestTheVersionShowsOnceTheAnswerIsMarked(t *testing.T) {
	t.Parallel()

	room, model := compared(t)
	followed(room, model)

	before := talksOf(room)[0]
	contains(t, before.Detail, "rules: shown after you mark it")

	room.Press(answersPage, askedSection, pressBad, before.ID, "{}")
	room.Press(answersPage, askedSection, pressGood, before.ID, "{}")

	after := talksOf(room)[0]
	if after.Chosen != pressGood || strings.Contains(after.Detail, "shown after") {
		t.Errorf("the marked answer shows %+v, want Good and the version", after)
	}

	contains(t, room.Press(answersPage, askedSection, pressGood, "99", "{}"), "was deleted")
}

func TestThePageCountsHowEachVersionDid(t *testing.T) {
	t.Parallel()

	room, model, _ := reviewed(t)
	followed(room, model)
	followed(room, model)
	model.Next(aitest.Fails())
	room.Write(ana, tag+" and now?")

	failed, second, oldest := talksOf(room)[0], talksOf(room)[1], talksOf(room)[2]
	contains(t, strings.Join(failed.Hidden, " "), pressGood, pressBad)
	room.Press(answersPage, askedSection, pressGood, second.ID, "{}")
	room.Press(answersPage, askedSection, pressBad, oldest.ID, "{}")

	writes(t, room, pirate, true)
	followed(room, model)

	rows := room.Page(rulesPage, results).Rows
	if len(rows) != 2 {
		t.Fatalf("the page shows %d versions, want 2", len(rows))
	}

	for index, want := range [][]any{{"Version 1", 1, 0, 0, 0, "4 characters"}, {"Built in", 3, 1, 1, 1, "4 characters"}} {
		for column, cell := range want {
			if rows[index].Cells[column] != cell {
				t.Errorf("row %d has %v, want it to start with %v", index, rows[index].Cells, want)

				break
			}
		}
	}
}
