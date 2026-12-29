package azumi

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// The buttons of an answer.
const (
	labelGood = "Good"
	labelBad  = "Bad"
)

// page lets the operator read the answers on the website, the newest first, and mark
// them.
func (r review) page() []module.Section {
	return []module.Section{{
		Title: "What people asked",
		About: "Only you can read this. An answer is deleted after 14 days, or when someone clears the conversation. " +
			"Mark answers as good or bad to see how each version of the rules does.",
		LooksBack: true,
		Read:      r.talks,
		RowActions: []module.Action{
			{Label: labelGood, Run: module.Submits(r.judges(good))},
			{Label: labelBad, Run: module.Submits(r.judges(bad))},
		},
	}}
}

func (r review) talks(ctx context.Context, visit module.Visit) (module.Content, error) {
	answers, err := r.store.since(ctx, visit.From)
	if err != nil {
		return module.Content{}, err
	}

	used, err := r.wordings.used(ctx)
	if err != nil {
		return module.Content{}, err
	}

	content := module.Content{Empty: "Nobody asked anything in this time."}

	for index := range answers {
		one := &answers[index]
		// Whoever knows the version judges the version, not the answer.
		isBlind := len(used) > 1 && slices.Contains(used, one.wording) && one.verdict == 0 && one.failure == ""
		content.Talks = append(content.Talks, one.talk(visit.Chat(ctx, one.chat), isBlind))
	}

	slices.Reverse(content.Talks)

	return content, nil
}

// talk is the answer on the page. Without isBlind it names the version of the rules.
func (g *given) talk(chat string, isBlind bool) module.Talk {
	asked := g.exchange.Question

	rules := wordingName(g.wording)
	if isBlind {
		rules = "shown after you mark it"
	}

	talk := module.Talk{
		ID: strconv.FormatInt(g.id, 10), Title: asked.From + " in " + chat, At: asked.At, Marks: g.marks(),
		Asked: asked.Text, Steps: g.steps(), Answered: g.exchange.Answer,
		Detail: fmt.Sprintf("%.1f s · $%s · %d paid searches · rules: %s · %s · bot %s",
			g.took.Seconds(), g.cost, g.searches, rules, g.model, g.version),
	}

	switch {
	case g.failure != "":
		talk.Hidden = []string{labelGood, labelBad}
	case g.verdict == good:
		talk.Chosen = labelGood
	case g.verdict == bad:
		talk.Chosen = labelBad
	}

	return talk
}

// judges returns what a button does to its answer.
func (r review) judges(thought verdict) func(context.Context, module.Visit, string, struct{}) (string, error) {
	return func(ctx context.Context, _ module.Visit, row string, _ struct{}) (string, error) {
		number, err := strconv.ParseInt(row, 10, 64)
		if err != nil {
			return "", messaging.Refuse("There is no such answer.")
		}

		isThere, err := r.store.judge(ctx, number, thought)
		if err != nil {
			return "", err
		}

		if !isThere {
			return "", messaging.Refuse("This answer was deleted. Load the page again.")
		}

		return "Marked.", nil
	}
}
