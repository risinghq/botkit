package record

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/risinghq/botkit/internal/record/internal/tables"
	"github.com/risinghq/botkit/module"
)

// glancePeriod is how far back the first page of the website looks.
const glancePeriod = 24 * time.Hour

// Module shows the report on the website, and deletes the entries that are old.
func (b *Book) Module(context.Context, module.Host) (module.Module, error) {
	desk := &desk{queries: b.queries}

	return module.Module{
		Name: "report", Fixed: true,
		About:  "Says what went wrong lately, and how fast and how costly the bot was.",
		Glance: desk.glance,
		Page: []module.Section{
			{Title: "Needs a look", LooksBack: true, Read: desk.reads(findingsContent)},
			{Title: "What it did", LooksBack: true, Read: desk.reads(figuresContent)},
			{Title: "Left unanswered", About: "Messages for the bot that it did not answer on purpose.", LooksBack: true, Read: desk.reads(unansweredContent)},
			{Title: "Warnings and errors", LooksBack: true, Read: desk.reads(problemsContent)},
			{Title: "Versions", About: "Compare them after an update.", LooksBack: true, Read: desk.reads(versionsContent)},
		},
		Jobs: []module.Job{{Name: "forget the old record", Every: pruneEvery, Always: true, Run: b.prune}},
	}, nil
}

// desk reads the record for the website. The sections of a page ask for the same
// period one after the other, so it keeps the last one.
type desk struct {
	queries *tables.Queries

	mu       sync.Mutex
	from, to time.Time
	last     *summary
}

func (d *desk) read(ctx context.Context, from, until time.Time) (*summary, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.last != nil && d.from.Equal(from) && d.to.Equal(until) {
		return d.last, nil
	}

	found, err := load(ctx, d.queries, from, until)
	if err != nil {
		return nil, err
	}

	d.from, d.to, d.last = from, until, found

	return found, nil
}

func (d *desk) reads(show func(*summary) module.Content) func(context.Context, module.Visit) (module.Content, error) {
	return func(ctx context.Context, visit module.Visit) (module.Content, error) {
		found, err := d.read(ctx, visit.From, visit.Now)
		if err != nil {
			return module.Content{}, err
		}

		return show(found), nil
	}
}

func (d *desk) glance(ctx context.Context, visit module.Visit) ([]module.Figure, error) {
	found, err := d.read(ctx, visit.Now.Add(-glancePeriod), visit.Now)
	if err != nil {
		return nil, err
	}

	return []module.Figure{{Label: "Needs a look today", Value: strconv.Itoa(len(findings(found)))}}, nil
}

func findingsContent(found *summary) module.Content {
	content := module.Content{Columns: []string{"What happened", "What to do"}, Empty: "Nothing went wrong in this time."}

	for index, need := range findings(found) {
		content.Rows = append(content.Rows, module.Row{ID: strconv.Itoa(index), Cells: []any{need.what, need.todo}})
	}

	return content
}

func figuresContent(found *summary) module.Content {
	total := &found.total

	return module.Content{Figures: []module.Figure{
		{Label: "Messages taken", Value: strconv.Itoa(total.accepted)},
		{Label: "Failed or never finished", Value: strconv.Itoa(total.failed + len(found.lost))},
		{Label: "Usual time to answer", Value: seconds(total.percentile(median))},
		{Label: "95% answered within", Value: seconds(total.percentile(nearly))},
		{Label: "Cost of the model", Value: fmt.Sprintf("$%.2f", total.dollars)},
		{Label: "Paid searches", Value: strconv.Itoa(total.searches)},
		{Label: "Starts", Value: strconv.Itoa(found.starts)},
		{Label: "Time offline", Value: found.offline.Round(time.Second).String()},
	}}
}

func unansweredContent(found *summary) module.Content {
	content := module.Content{Columns: []string{"Why", "Messages"}, Empty: "It left none."}

	for _, reason := range slices.Sorted(maps.Keys(found.unanswered)) {
		content.Rows = append(content.Rows, module.Row{ID: reason, Cells: []any{reason, found.unanswered[reason]}})
	}

	return content
}

func problemsContent(found *summary) module.Content {
	content := module.Content{Columns: []string{"What", "Level", "Times", "Last"}, Empty: "The log has none."}

	for index, trouble := range found.problems {
		content.Rows = append(content.Rows, module.Row{
			ID: strconv.Itoa(index), Cells: []any{trouble.String(), trouble.level, trouble.count, trouble.last},
		})
	}

	return content
}

func versionsContent(found *summary) module.Content {
	content := module.Content{
		Columns: []string{"Version", "Taken", "Failed", "Usual time", "95% within", "Cost of a call"},
		Empty:   "It took no messages.",
	}

	for _, build := range found.versions {
		content.Rows = append(content.Rows, module.Row{ID: build.version, Cells: []any{
			build.name(), build.accepted, build.failed, seconds(build.percentile(median)), seconds(build.percentile(nearly)),
			fmt.Sprintf("$%.5f", build.callCost()),
		}})
	}

	return content
}
