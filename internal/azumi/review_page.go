package azumi

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/risinghq/botkit/module"
)

// page lets the operator read the answers on the website, the newest first.
func (r review) page() []module.Section {
	return []module.Section{{
		Title:     "What people asked",
		About:     "Only you can read this. An answer is deleted after 14 days, or when someone clears the conversation.",
		LooksBack: true,
		Read:      r.talks,
	}}
}

func (r review) talks(ctx context.Context, visit module.Visit) (module.Content, error) {
	answers, err := r.store.since(ctx, visit.From)
	if err != nil {
		return module.Content{}, err
	}

	content := module.Content{Empty: "Nobody asked anything in this time."}

	for index := range answers {
		one := &answers[index]
		content.Talks = append(content.Talks, one.talk(visit.Chat(ctx, one.chat)))
	}

	slices.Reverse(content.Talks)

	return content, nil
}

func (g *given) talk(chat string) module.Talk {
	asked := g.exchange.Question

	return module.Talk{
		ID: strconv.FormatInt(g.id, 10), Title: asked.From + " in " + chat, At: asked.At, Marks: g.marks(),
		Asked: asked.Text, Steps: g.steps(), Answered: g.exchange.Answer,
		Detail: fmt.Sprintf("%.1f s · $%s · %d paid searches · rules: %s · %s · bot %s",
			g.took.Seconds(), g.cost, g.searches, wordingName(g.wording), g.model, g.version),
	}
}
