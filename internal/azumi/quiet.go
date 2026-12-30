package azumi

import (
	"context"
	"fmt"

	"github.com/risinghq/botkit/internal/azumi/internal/tables"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	onlyTagged = "only when they tag you"

	quietGuide = `When someone asks you not to answer them, to leave them alone or to stop butting in, call answer_me first, and only then say so in a few words. Remembering it does nothing.
You cannot be silent for a whole group or for some hours, so never say that you will. The operator can turn you off in a group.`

	quietSet   = "From now on you answer this person only when they tag you, in every group, and not when they just reply to a message of yours."
	quietUnset = "You answer this person again when they reply to a message of yours."
)

// quiet are the people who asked for no answer to a mere reply. In a group people
// reply to a message of the bot to talk to each other about it.
type quiet struct{ tables *tables.Store }

func (q quiet) module() module.Module {
	type wish struct {
		Rule string `about:"When to answer the person who writes to you now" choices:"only when they tag you,also when they reply to you"`
	}

	return module.Module{
		Name: "leaving people alone", Fixed: true, Guide: quietGuide,
		About: "Whoever asks it gets answers only when they tag the bot, and not when they reply to one of its messages.",
		Tools: []module.Tool{{
			Name:        "answer_me",
			Description: "Set when you answer the person who writes to you now. It is for them alone, never for someone else.",
			Place:       module.InCommunity,
			Run: module.Takes(func(ctx context.Context, req module.Request, asked wish) (string, error) {
				return q.set(ctx, req.Message.User, asked.Rule == onlyTagged)
			}),
		}},
	}
}

func (q quiet) set(ctx context.Context, person messaging.Address, isQuiet bool) (string, error) {
	save, done := q.tables.RemoveQuiet, quietUnset
	if isQuiet {
		save, done = q.tables.AddQuiet, quietSet
	}

	err := save(ctx, person)
	if err != nil {
		return "", fmt.Errorf("save whom to leave alone: %w", err)
	}

	return done, nil
}

// wants reports whether the author of msg asked not to be answered here.
func (q quiet) wants(ctx context.Context, msg messaging.Message) (bool, error) {
	if !msg.Group || msg.Tag != "" {
		return false, nil
	}

	isQuiet, err := q.tables.IsQuiet(ctx, msg.User)
	if err != nil {
		return false, fmt.Errorf("read whom to leave alone: %w", err)
	}

	return isQuiet, nil
}
