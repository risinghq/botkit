// Package tables is the module that lets an AI answer with a table or a chart drawn
// as a picture, since a chat does not line up columns of text.
//
// It needs typst and prlimit.
package tables

import (
	"context"
	_ "embed" // embeds the document that draws a table.
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/risinghq/botkit/internal/typst"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	moduleName = "tables"
	about      = "Sends lists, comparisons and numbers as a picture of a table or a chart."

	maxColumns = 6
	maxRows    = 30
	maxTitle   = 80
	maxCell    = 120
	maxNote    = 200

	tooLarge = "The picture is too large. Use fewer rows or shorter cells."

	guide = `Tables and charts:
- Before you write an answer, count what it lists. With more than five items, dates or numbers, call send_table or send_chart first, also when nobody asked for a picture. A message with that much is hard to read on a phone.
- send_chart is for numbers of one kind: bars for which is larger, a line for how one changed over time, such as year by year.
- send_table is for the rest: a chronology, a list in groups, or things compared over the same points.
- When someone asks what there is of something, or in which order, they want the whole list: send it as a table, with a heading for each group.
- Nobody can correct a picture that was sent. Look up what you are not sure of first, then send one picture.
- A few items need neither.
- Two or three columns with a few words in each cell read best on a phone.
- A list of names alone says little. Add a column with what people would ask next, such as who made each one or when, if you know it or found it.
- Write everything in the picture in the language of the person who asks, also what you found in another one. Only names stay as they are.
- The chat sees the picture. Add one short sentence at most, and never repeat its items or numbers.`
)

//go:embed table.typ
var tableDocument string

//go:embed style.typ
var sharedStyle string

type tables struct {
	runner *typst.Runner
}

// New is a module.New. Without typst and prlimit on PATH the module offers
// nothing.
func New(ctx context.Context, host module.Host) (module.Module, error) {
	runner, err := typst.New("typst", "", typst.DefaultLimits())
	if errors.Is(err, exec.ErrNotFound) {
		host.Log.InfoContext(ctx, "tables disabled", "error", err)

		return module.Module{Name: moduleName, About: about, Needs: "typst and prlimit on the server"}, nil
	}

	if err != nil {
		return module.Module{}, fmt.Errorf("set up tables: %w", err)
	}

	feature := &tables{runner: runner.WithFonts()}

	return module.Module{Name: moduleName, About: about, Guide: guide, Tools: []module.Tool{{
		Name:        "send_table",
		Description: "Send a table as a picture: a long list, a comparison, a chronology, or the facts of one thing.",
		Place:       module.InBoth,
		Run:         module.Takes(feature.sendTable),
	}, {
		Name:        "send_chart",
		Description: "Send a chart as a picture: bars that compare numbers, or a line of how one changed over time.",
		Place:       module.InBoth,
		Run:         module.Takes(feature.sendChart),
	}}}, nil
}

type table struct {
	Title   string     `about:"A short title"                                                                                                                                         json:"title"`
	Columns []string   `about:"The names of the columns, at most 6. Leave them empty for the facts of one thing, where each row is the fact and its value"                            json:"columns"`
	Rows    [][]string `about:"The rows, at most 30, each with one short plain text for every column. A row with a single text is a heading for the rows below it: use it for groups" json:"rows"`
	Note    string     `about:"A line under the table, such as where the facts come from"                                                                                             json:"note"    optional:"true"`
}

func (t *tables) sendTable(ctx context.Context, req module.Request, asked table) (string, error) {
	err := asked.check()
	if err != nil {
		return "", err
	}

	// A nil slice would reach the document as none, which has no length.
	if asked.Columns == nil {
		asked.Columns = []string{}
	}

	return t.draw(ctx, req, tableDocument, "table.json", asked)
}

// draw sends the picture that document makes of data, which it reads from the file
// called name.
func (t *tables) draw(ctx context.Context, req module.Request, document, name string, data any) (string, error) {
	encoded, err := json.Marshal(data)
	if err != nil {
		return "", fmt.Errorf("encode %s: %w", name, err)
	}

	picture, err := t.runner.Render(ctx, document, map[string]string{"style.typ": sharedStyle, name: string(encoded)})
	if errors.Is(err, typst.ErrTooLarge) || errors.Is(err, typst.ErrLimit) {
		return "", messaging.Refuse(tooLarge)
	}

	if err != nil {
		return "", fmt.Errorf("draw %s: %w", name, err)
	}

	err = req.Chat.SendImage(ctx, messaging.Image{Data: picture, MIME: "image/png"})
	if err != nil {
		return "", fmt.Errorf("send the picture of %s: %w", name, err)
	}

	return "Sent.", nil
}

// check refuses a table that would not be readable in a chat.
func (t table) check() error {
	err := checkWords(t.Title, t.Note)
	if err != nil {
		return err
	}

	if len(t.Rows) == 0 || len(t.Rows) > maxRows {
		return messaging.Refuse("A table has 1 to %d rows.", maxRows)
	}

	return t.checkCells()
}

func (t table) checkCells() error {
	width := len(t.Columns)
	if width == 0 {
		width = len(slices.MaxFunc(t.Rows, func(a, b []string) int { return len(a) - len(b) }))
	}

	if width == 0 || width > maxColumns {
		return messaging.Refuse("A table has 1 to %d columns.", maxColumns)
	}

	isFull := func(row []string) bool { return len(row) == width }
	isBroken := func(row []string) bool { return !isFull(row) && len(row) != 1 }

	if !slices.ContainsFunc(t.Rows, isFull) || slices.ContainsFunc(t.Rows, isBroken) {
		return messaging.Refuse("Every row must have %d cells, or one that is a heading.", width)
	}

	cells := slices.Concat(append(t.Rows, t.Columns)...)
	if slices.ContainsFunc(cells, func(cell string) bool { return utf8.RuneCountInString(cell) > maxCell }) {
		return messaging.Refuse("A cell must have at most %d characters.", maxCell)
	}

	return nil
}

// checkWords refuses a title or a note that does not fit in a picture.
func checkWords(title, note string) error {
	if strings.TrimSpace(title) == "" || utf8.RuneCountInString(title) > maxTitle {
		return messaging.Refuse("The title must have 1 to %d characters.", maxTitle)
	}

	if utf8.RuneCountInString(note) > maxNote {
		return messaging.Refuse("The note must have at most %d characters.", maxNote)
	}

	return nil
}
