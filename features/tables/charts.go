package tables

import (
	"context"
	_ "embed" // embeds the document that draws a chart.
	"slices"
	"unicode/utf8"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	asBars = "bars"

	minPoints = 2
	maxBars   = 15
	maxPoints = 60
	maxLabel  = 40
)

//go:embed chart.typ
var chartDocument string

type chart struct {
	Title   string    `about:"What the chart shows, as a finding: The dollar fell in December"                    json:"title"`
	Measure string    `about:"What the numbers measure and their unit: Soles per dollar"                          json:"measure"`
	Kind    string    `about:"bars compares things, and line shows how one thing changes over time"               choices:"bars,line" json:"kind"`
	Labels  []string  `about:"What each number is of: at most 15 for bars, or 60 moments evenly apart for a line" json:"labels"`
	Values  []float64 `about:"The numbers, one for each label in the same order. Bars take none below 0"          json:"values"`
	Note    string    `about:"A line under the chart, such as where the numbers come from"                        json:"note"         optional:"true"`
}

func (t *tables) sendChart(ctx context.Context, req module.Request, asked chart) (string, error) {
	err := asked.check()
	if err != nil {
		return "", err
	}

	return t.draw(ctx, req, chartDocument, "chart.json", asked)
}

// check refuses a chart that would mislead, or that nobody could read in a chat.
func (c chart) check() error {
	err := checkWords(c.Title, c.Note)
	if err != nil {
		return err
	}

	if utf8.RuneCountInString(c.Measure) > maxTitle {
		return messaging.Refuse("The measure must have at most %d characters.", maxTitle)
	}

	most := maxPoints
	if c.Kind == asBars {
		most = maxBars
	}

	if len(c.Values) < minPoints || len(c.Values) > most {
		return messaging.Refuse("A chart of this kind has %d to %d numbers.", minPoints, most)
	}

	if len(c.Labels) != len(c.Values) {
		return messaging.Refuse("There are %d labels for %d numbers.", len(c.Labels), len(c.Values))
	}

	if slices.ContainsFunc(c.Labels, func(label string) bool { return utf8.RuneCountInString(label) > maxLabel }) {
		return messaging.Refuse("A label must have at most %d characters.", maxLabel)
	}

	if c.Kind == asBars && slices.Min(c.Values) < 0 {
		return messaging.Refuse("Bars take no number below 0. Send a table instead.")
	}

	return nil
}
