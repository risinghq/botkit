package memory

import (
	"context"
	"strconv"
	"time"

	"github.com/risinghq/botkit/features/memory/internal/tables"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

func (m memories) page() []module.Section {
	type place struct {
		Chat messaging.Address `label:"Chat"`
	}

	type fact struct {
		Text string `about:"One short sentence that makes sense on its own" label:"What to remember"`
	}

	type chatFact struct {
		Chat messaging.Address `label:"Chat"`
		Text string            `about:"One short sentence that makes sense on its own" label:"What to remember"`
	}

	return []module.Section{{
		Title: title,
		About: "What the bot remembers. It reads what is for everyone in a chat with each question there, " +
			"and what is about a person only when that person asks.",
		Read: m.read,
		Actions: []module.Action{{
			Label: "Remember everywhere",
			Run: module.Submits(func(ctx context.Context, visit module.Visit, _ string, asked fact) (string, error) {
				return "Saved, for every chat.", m.write(ctx, visit, everywhere, asked.Text)
			}),
		}, {
			Label: "Remember in a chat",
			Run: module.Submits(func(ctx context.Context, visit module.Visit, _ string, asked chatFact) (string, error) {
				return "Saved.", m.write(ctx, visit, asked.Chat, asked.Text)
			}),
		}, {
			Label: "Clear a chat",
			Run: module.Submits(func(ctx context.Context, _ module.Visit, _ string, asked place) (string, error) {
				return "Cleared.", m.store.clear(ctx, asked.Chat)
			}),
		}, {
			Label: "Clear all", Confirm: "Forget everything, in every chat?",
			Run: module.Submits(func(ctx context.Context, _ module.Visit, _ string, _ struct{}) (string, error) {
				return "Cleared.", m.store.clearAll(ctx)
			}),
		}},
		RowActions: []module.Action{{
			Label: "Change",
			Run: module.Submits(func(ctx context.Context, visit module.Visit, row string, asked fact) (string, error) {
				return "Saved.", m.rewrite(ctx, visit, row, asked.Text)
			}),
		}, {
			Label: "Forget", Confirm: "Forget this for good?",
			Run: module.Submits(func(ctx context.Context, _ module.Visit, row string, _ struct{}) (string, error) {
				number, err := numberOf(row)
				if err != nil {
					return "", err
				}

				return "Forgotten.", m.store.remove(ctx, number)
			}),
		}},
	}}
}

// write saves what the operator wrote for all of chat.
func (m memories) write(ctx context.Context, visit module.Visit, chat messaging.Address, text string) error {
	text, err := clean(text)
	if err != nil {
		return err
	}

	_, err = m.store.add(ctx, tables.AddMemoryParams{
		Chat: chat, Text: text, At: visit.Now.Unix(), Author: "the operator", Most: perChat, Share: perChat,
	})

	return err
}

func (m memories) rewrite(ctx context.Context, visit module.Visit, row, text string) error {
	number, err := numberOf(row)
	if err != nil {
		return err
	}

	text, err = clean(text)
	if err != nil {
		return err
	}

	return m.store.change(ctx, number, text, visit.Now.Unix())
}

func numberOf(row string) (int64, error) {
	number, err := strconv.ParseInt(row, 10, 64)
	if err != nil {
		return 0, messaging.Refuse("There is no such memory.")
	}

	return number, nil
}

func (m memories) read(ctx context.Context, visit module.Visit) (module.Content, error) {
	content := module.Content{
		Columns: []string{"Memory", "Chat", "For", "From", "Since"},
		Empty:   "Nothing yet. People tag the bot and ask it to remember something.",
	}

	kept, err := m.store.all(ctx)
	for _, one := range kept {
		where, readers := "Everywhere", "Everyone"
		if one.Chat != everywhere {
			where = visit.Chat(ctx, one.Chat)
		}

		if one.Personal {
			readers = "Only this person"
		}

		content.Rows = append(content.Rows, module.Row{
			ID:     strconv.FormatInt(one.ID, 10),
			Cells:  []any{one.Text, where, readers, one.Author, time.Unix(one.At, 0)},
			Values: map[string]any{"text": one.Text},
		})
	}

	return content, err
}

func (m memories) glance(ctx context.Context, _ module.Visit) ([]module.Figure, error) {
	kept, err := m.store.count(ctx)

	return []module.Figure{{Label: title, Value: strconv.Itoa(kept)}}, err
}

func (m memories) loads(ctx context.Context, chat messaging.Address) ([]module.Load, error) {
	kept, err := m.store.of(ctx, chat)
	loads := make([]module.Load, 0, len(kept))

	for _, one := range kept {
		loads = append(loads, module.Load{ID: strconv.FormatInt(one.ID, 10), Label: one.Text, Detail: one.Author, At: time.Unix(one.At, 0)})
	}

	return loads, err
}
