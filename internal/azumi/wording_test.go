package azumi_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/aitest"
	"github.com/risinghq/botkit/module"
)

const (
	rulesPage = "rules"
	versions  = "Versions"
	builtIn   = "0"
	first     = "1"

	pressUse    = "Use"
	pressDelete = "Delete"
	pirate      = "- Talk like a pirate."
	// lasting is a rule that no version can take out.
	lasting = "The danger someone was in is theirs to tell."
)

// writes saves a version of the rules on the website.
func writes(t *testing.T, room *botkittest.Room, text string, isUsed bool) string {
	t.Helper()

	form, err := json.Marshal(map[string]any{"text": text, "note": "a try", "use": isUsed})
	if err != nil {
		t.Fatal(err)
	}

	return room.Press(rulesPage, versions, "Add a version", "", string(form))
}

// followed asks something and returns the rules that the model got with it.
func followed(room *botkittest.Room, model *aitest.Model) string {
	model.Next(aitest.Says("Aye."))
	room.Write(ana, tag+" hello?")

	return model.Heard().Rules
}

// rowOf is the line of a version on the page.
func rowOf(t *testing.T, room *botkittest.Room, number string) module.Row {
	t.Helper()

	for _, row := range room.Page(rulesPage, versions).Rows {
		if row.ID == number {
			return row
		}
	}

	t.Fatalf("the page has no version %s", number)

	return module.Row{}
}

func TestTheNextAnswerFollowsTheVersionInUse(t *testing.T) {
	t.Parallel()

	room, model, read := reviewed(t)
	own := followed(room, model)
	contains(t, own, "Be brief and simple", lasting)

	writes(t, room, pirate, true)

	changed := followed(room, model)
	contains(t, changed, pirate, lasting)

	if strings.Contains(changed, "Be brief and simple") {
		t.Error("the rules still hold the version that the operator replaced")
	}

	contains(t, read(room.Now().Add(-time.Hour)), "rules: Built in", "rules: Version 1")

	room.Press(rulesPage, versions, pressUse, builtIn, "{}")

	if back := followed(room, model); back != own {
		t.Errorf("after going back the rules are:\n%s\nwant those that came with the bot", back)
	}
}

func TestADraftWaitsUntilTheOperatorUsesIt(t *testing.T) {
	t.Parallel()

	room, model, _ := reviewed(t)
	contains(t, writes(t, room, pirate, false), "does not use it yet")

	if strings.Contains(followed(room, model), pirate) {
		t.Error("the bot follows a version that is only saved")
	}

	room.Press(rulesPage, versions, pressUse, first, "{}")
	contains(t, followed(room, model), pirate)
}

func TestAVersionInUseCannotBeDeleted(t *testing.T) {
	t.Parallel()

	room, model, _ := reviewed(t)
	writes(t, room, pirate, true)

	contains(t, room.Press(rulesPage, versions, pressDelete, first, "{}"), "Use another one first")
	contains(t, room.Press(rulesPage, versions, pressDelete, builtIn, "{}"), "always one to go back to")
	contains(t, strings.Join(rowOf(t, room, first).Hidden, " "), pressUse, pressDelete)
	contains(t, followed(room, model), pirate)

	room.Press(rulesPage, versions, pressUse, builtIn, "{}")
	room.Press(rulesPage, versions, pressDelete, first, "{}")

	if rows := room.Page(rulesPage, versions).Rows; len(rows) != 1 || rows[0].ID != builtIn {
		t.Errorf("after deleting it the page shows %+v, want only the built-in version", rows)
	}

	contains(t, room.Press(rulesPage, versions, pressUse, first, "{}"), "no such version")
}

func TestTheRulesHaveAMostLength(t *testing.T) {
	t.Parallel()

	room, model, _ := reviewed(t)
	contains(t, writes(t, room, strings.Repeat("a", 10001), true), "The most is 10000")
	contains(t, followed(room, model), "Be brief and simple")

	own, isText := rowOf(t, room, builtIn).Values["text"].(string)
	if !isText {
		t.Fatal("the built-in version does not fill the form in")
	}

	contains(t, writes(t, room, own, true), "Saved as Version 1")
}
