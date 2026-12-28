package ai_test

import (
	"context"
	"testing"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

func TestWhatIsKnownOfAMessageStaysOutOfTheCache(t *testing.T) {
	t.Parallel()

	const note = "Ana is vegan"

	model := modelThat(t, "claude-haiku-5-5", func(sent request) object {
		blocks := sent.Messages[len(sent.Messages)-1].Content
		if len(blocks) != 2 || blocks[0].Cache == nil || blocks[1].Text != note || blocks[1].Cache != nil {
			t.Errorf("the model was sent %+v", blocks)
		}

		return says("Fish.", object{})
	})

	tools := toolboxOf(t, module.Module{
		KnowsOf: func(context.Context, messaging.Message) (string, error) { return note, nil },
	})

	reply, err := model.Answer(t.Context(), ai.Prompt{Asked: ai.Question{Text: "what can I eat?"}, Tools: tools})
	if err != nil {
		t.Fatal(err)
	}

	if reply.Question.Text != "what can I eat?" {
		t.Errorf("the conversation keeps %q", reply.Question.Text)
	}
}
