package azumi_test

import (
	"testing"

	"github.com/risinghq/botkit/internal/aitest"
)

func TestSomeoneIsLeftAloneUnlessTheyTagTheBot(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t, unlimited())
	asks := func(rule string) aitest.Step { return aitest.Calls("answer_me", map[string]any{"rule": rule}) }

	model.Next(asks("only when they tag you"), aitest.Says("Sure."))

	said := room.Write(ana, tag+" do not answer my replies").Messages[0]

	if got := room.Reply(ana, said, "haha"); len(got.Messages) != 0 || got.Reaction != "" || got.Read {
		t.Errorf("the bot answered someone who asked it not to: %+v", got)
	}

	model.Next(aitest.Says("Hi Luis."))
	expect(t, room.Reply("luis", said, "hello"), "Hi Luis.")

	model.Next(asks("also when they reply to you"), aitest.Says("I am back."))
	expect(t, room.Write(ana, tag+" answer me again"), "I am back.")

	model.Next(aitest.Says("Thanks."))
	expect(t, room.Reply(ana, said, "nice"), "Thanks.")
}

func TestAnAnswerLeavesOutTheNameOfWhoAsked(t *testing.T) {
	t.Parallel()

	for said, want := range map[string]string{
		"Ana, yes, do it":        "Yes, do it",
		"ana, ¿which one?":       "¿Which one?",
		"Luis, Ana said yes":     "Luis, Ana said yes",
		"Ana, Luis and Eva won":  "Ana, Luis and Eva won",
		"Ana is right, as usual": "Ana is right, as usual",
		"Ana, 🐺":                 "Ana, 🐺",
	} {
		room, model := newGroup(t, unlimited())
		model.Next(aitest.Says(said))
		expect(t, room.Write(ana, tag+" well?"), want)
	}
}
