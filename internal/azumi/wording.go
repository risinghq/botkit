package azumi

import (
	"context"
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"
	"strings"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	wordingFeature = "rules"

	// maxWording, in characters, keeps the cost of each answer in sight.
	maxWording = 10000
	// maxWordingNote is what fits a cell of the table.
	maxWordingNote = 100
)

// The buttons of the page.
const (
	labelNewWording    = "Add a version"
	labelUseWording    = "Use"
	labelEditWording   = "Edit as new"
	labelCompare       = "Compare"
	labelDeleteWording = "Delete"
)

// wordings let the operator change how the bot writes while it runs.
type wordings struct {
	store   wordingStore
	answers reviewStore
}

// current is the version that the answer to the message follows. Of two in use, the ID
// decides, so that a message that is tried again gets the same one.
func (w wordings) current(ctx context.Context, message string) (style, error) {
	numbers, err := w.store.used(ctx)
	if err != nil {
		return style{}, err
	}

	hash := fnv.New32a()
	_, _ = hash.Write([]byte(message)) // it never fails.
	number := numbers[int(hash.Sum32())%len(numbers)]

	one, isThere, err := w.store.with(ctx, number)
	if err != nil {
		return style{}, err
	}

	if !isThere {
		return style{}, fmt.Errorf("version %d of the rules is in use and missing", number) //nolint:err113 // nobody handles it.
	}

	return one, nil
}

// name is what the operator calls version number.
func wordingName(number int64) string {
	if number == ownWording {
		return "Built in"
	}

	return "Version " + strconv.FormatInt(number, 10)
}

// newWording is the form of a version.
type newWording struct {
	Text module.LongText `about:"One rule per line works best. A blank line in an answer starts a new message." label:"How the bot writes"`
	Note string          `about:"A few words, to find this version again"                                       label:"What is different"`
	Use  bool            `about:"Its next answer follows it. You can go back at any time."                      label:"Use it now"`
}

func (one *style) form() map[string]any {
	return map[string]any{"text": one.text, "note": "", "use": true}
}

func (w wordings) module() module.Module {
	return module.Module{
		Name: wordingFeature, Fixed: true,
		About: "How the bot writes: its length, its tone and its words. You can change it while the bot runs.",
		Page: []module.Section{{
			Title: "Versions",
			About: "What the bot does when someone is in danger, what it keeps private and how it uses its features are not part of this, " +
				"and hold in every version. Compare lets a version write half of the answers, until you press Use on one.",
			Read:    w.read,
			Actions: []module.Action{{Label: labelNewWording, Run: module.Submits(w.write)}},
			RowActions: []module.Action{
				{Label: labelUseWording, Run: module.Submits(w.use)},
				{Label: labelCompare, Run: module.Submits(w.compare)},
				{Label: labelEditWording, Run: module.Submits(w.write)},
				{
					Label: labelDeleteWording, Confirm: "Delete this version? You cannot get its text back.",
					Run: module.Submits(w.remove),
				},
			},
		}, {
			Title: "How the versions did",
			About: "Good and Bad are the answers that you marked under Answers. " +
				"With fewer than 30 marked for each version, a difference can be chance.",
			LooksBack: true,
			Read:      w.results,
		}},
	}
}

func (w wordings) read(ctx context.Context, _ module.Visit) (module.Content, error) {
	used, err := w.store.used(ctx)
	if err != nil {
		return module.Content{}, err
	}

	all, err := w.store.all(ctx)
	if err != nil {
		return module.Content{}, err
	}

	builtIn, _, err := w.store.with(ctx, ownWording)
	if err != nil {
		return module.Content{}, err
	}

	content := module.Content{Columns: []string{"Version", "What is different", "Saved", "In use"}}

	for _, one := range append(all, builtIn) {
		if one.number == used[0] {
			content.Values = one.form()
		}

		content.Rows = append(content.Rows, one.row(used))
	}

	return content, nil
}

// row is a line of the page while the versions in used write the answers.
func (one *style) row(used []int64) module.Row {
	row := module.Row{
		ID: strconv.FormatInt(one.number, 10), Values: one.form(),
		Cells: []any{wordingName(one.number), one.note, "", ""},
	}

	if one.number == ownWording {
		row.Hidden = append(row.Hidden, labelDeleteWording)
	} else {
		row.Cells[2] = one.at
	}

	isUsed, isShared := slices.Contains(used, one.number), len(used) > 1

	switch {
	case isUsed && isShared:
		row.Cells[3] = "Half of the answers"
	case isUsed:
		row.Cells[3] = "Now"
		row.Hidden = append(row.Hidden, labelUseWording)
	}

	if isUsed || isShared {
		row.Hidden = append(row.Hidden, labelCompare)
	}

	if isUsed {
		row.Hidden = append(row.Hidden, labelDeleteWording)
	}

	return row
}

func (w wordings) write(ctx context.Context, visit module.Visit, _ string, asked newWording) (string, error) {
	one := &style{text: strings.TrimSpace(string(asked.Text)), note: strings.TrimSpace(asked.Note), at: visit.Now}

	if length := len([]rune(one.text)); length > maxWording {
		return "", messaging.Refuse("The rules have %d characters. The most is %d.", length, maxWording)
	}

	if len([]rune(one.note)) > maxWordingNote {
		return "", messaging.Refuse("Say what is different in at most %d characters.", maxWordingNote)
	}

	number, err := w.store.add(ctx, one, asked.Use)
	if err != nil {
		return "", err
	}

	if !asked.Use {
		return "Saved as " + wordingName(number) + ". The bot does not use it yet.", nil
	}

	return "Saved as " + wordingName(number) + ". The next answer follows it.", nil
}

func (w wordings) use(ctx context.Context, _ module.Visit, row string, _ struct{}) (string, error) {
	one, err := w.chosen(ctx, row)
	if err != nil {
		return "", err
	}

	err = w.store.use(ctx, one.number)
	if err != nil {
		return "", err
	}

	return "The next answer follows " + wordingName(one.number) + ".", nil
}

func (w wordings) compare(ctx context.Context, _ module.Visit, row string, _ struct{}) (string, error) {
	one, err := w.chosen(ctx, row)
	if err != nil {
		return "", err
	}

	isNew, err := w.store.compare(ctx, one.number)
	if err != nil {
		return "", err
	}

	if !isNew {
		return "", messaging.Refuse("The bot uses this version, or compares two already. Press Use on one of them first.")
	}

	return "Comparing. Now mark the answers as good or bad under Answers.", nil
}

func (w wordings) remove(ctx context.Context, _ module.Visit, row string, _ struct{}) (string, error) {
	one, err := w.chosen(ctx, row)
	if err != nil {
		return "", err
	}

	if one.number == ownWording {
		return "", messaging.Refuse("The built-in version stays, so that there is always one to go back to.")
	}

	isGone, err := w.store.remove(ctx, one.number)
	if err != nil {
		return "", err
	}

	if !isGone {
		return "", messaging.Refuse("The bot uses this version. Use another one first.")
	}

	return "Deleted.", nil
}

// chosen is the version of a row, which someone may have deleted meanwhile.
func (w wordings) chosen(ctx context.Context, row string) (style, error) {
	number, err := strconv.ParseInt(row, 10, 64)
	if err != nil {
		return style{}, messaging.Refuse("There is no such version.")
	}

	one, isThere, err := w.store.with(ctx, number)
	if err != nil {
		return style{}, err
	}

	if !isThere {
		return style{}, messaging.Refuse("There is no such version any more. Load the page again.")
	}

	return one, nil
}
