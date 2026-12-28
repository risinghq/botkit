package chosen

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

func (c *Chats) page() []module.Section {
	return []module.Section{
		{
			Title:      "Works in",
			About:      "The bot ignores every chat that is not here.",
			Read:       c.readChosen,
			RowActions: []module.Action{c.turn("Stop working here", false)},
		},
		{
			Title:      "Other groups",
			About:      "The groups that the account of the bot is in. The bot ignores them.",
			Read:       c.readOthers,
			RowActions: []module.Action{c.turn("Work here", true)},
		},
	}
}

func (c *Chats) turn(label string, isOn bool) module.Action {
	return module.Action{
		Label: label,
		Run: module.Submits(func(ctx context.Context, _ module.Visit, chat string, _ struct{}) (string, error) {
			return "Saved.", c.set(ctx, messaging.Address(chat), isOn)
		}),
	}
}

// readChosen asks no service for its groups, so the operator can stop the bot in
// one that it has left, or while a service is out of reach.
func (c *Chats) readChosen(ctx context.Context, visit module.Visit) (module.Content, error) {
	chats, err := c.store.all(ctx)
	if err != nil {
		return module.Content{}, err
	}

	groups := make([]messaging.Entity, 0, len(chats))
	for _, chat := range chats {
		groups = append(groups, messaging.Entity{Address: chat, Name: visit.Chat(ctx, chat)})
	}

	return table(groups, "The bot works nowhere yet. Choose a group below."), nil
}

func (c *Chats) readOthers(ctx context.Context, visit module.Visit) (module.Content, error) {
	lister, ok := visit.Transport.(messaging.GroupLister)
	if !ok {
		return module.Content{Empty: "This service does not tell the bot which groups it is in, so you cannot choose them here. Ask the person who set up the bot to list them."}, nil
	}

	groups, err := lister.Groups(ctx)
	if refusal, refused := errors.AsType[*messaging.RefusalError](err); refused {
		return module.Content{Empty: refusal.Text}, nil
	}

	if err != nil {
		return module.Content{}, fmt.Errorf("list the groups of the account: %w", err)
	}

	others := slices.DeleteFunc(groups, func(group messaging.Entity) bool { return c.Has(group.Address) })

	return table(others, "The account is in no other group."), nil
}

func table(groups []messaging.Entity, empty string) module.Content {
	slices.SortFunc(groups, func(one, other messaging.Entity) int { return cmp.Compare(one.Name, other.Name) })

	content := module.Content{Columns: []string{"Group"}, Empty: empty}
	for _, group := range groups {
		content.Rows = append(content.Rows, module.Row{ID: string(group.Address), Cells: []any{group.Name}})
	}

	return content
}
