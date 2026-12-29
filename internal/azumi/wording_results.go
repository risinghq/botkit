package azumi

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/module"
)

// tally is how the answers of one version of the rules did.
type tally struct {
	wording           int64
	good, bad, failed int
	// lengths are in characters, and waits in milliseconds.
	lengths, waits []int
	cost           ai.Dollars
}

func (t *tally) count(one *given) {
	t.cost += one.cost
	t.waits = append(t.waits, int(one.took.Milliseconds()))

	if one.failure != "" {
		t.failed++

		return
	}

	t.lengths = append(t.lengths, len([]rune(one.exchange.Answer)))

	switch one.verdict {
	case good:
		t.good++
	case bad:
		t.bad++
	}
}

// tallies has one for each version that answered, the newest version first.
func tallies(answers []given) []*tally {
	var all []*tally

	for index := range answers {
		one := &answers[index]

		place := slices.IndexFunc(all, func(each *tally) bool { return each.wording == one.wording })
		if place < 0 {
			place = len(all)
			all = append(all, &tally{wording: one.wording})
		}

		all[place].count(one)
	}

	slices.SortFunc(all, func(a, b *tally) int { return int(b.wording - a.wording) })

	return all
}

func (t *tally) row() module.Row {
	return module.Row{ID: wordingName(t.wording), Cells: []any{
		wordingName(t.wording), len(t.waits), t.good, t.bad, t.failed,
		fmt.Sprintf("%d characters", middle(t.lengths)),
		fmt.Sprintf("%.1f s", (time.Duration(middle(t.waits)) * time.Millisecond).Seconds()),
		"$" + (t.cost / ai.Dollars(len(t.waits))).String(),
	}}
}

// middle is the median, or zero without any.
func middle(all []int) int {
	if len(all) == 0 {
		return 0
	}

	return slices.Sorted(slices.Values(all))[len(all)/2]
}

// results shows how each version did.
func (w wordings) results(ctx context.Context, visit module.Visit) (module.Content, error) {
	answers, err := w.answers.since(ctx, visit.From)
	if err != nil {
		return module.Content{}, err
	}

	content := module.Content{
		Columns: []string{"Version", "Answers", "Good", "Bad", "Failed", "Usual length", "Usual time", "Cost each"},
		Empty:   "The bot answered nothing in this time.",
	}

	for _, one := range tallies(answers) {
		content.Rows = append(content.Rows, one.row())
	}

	return content, nil
}
