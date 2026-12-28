package azumi_test

import (
	"testing"
	"time"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/aitest"
	"github.com/risinghq/botkit/internal/azumi"
)

// thinkingTime is much longer than the patience of azumi.EagerBot.
const thinkingTime = 200 * time.Millisecond

func TestALongAnswerShowsThatTheBotIsAtWork(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		steps []aitest.Step
		want  string
	}{
		"it goes with the answer": {
			[]aitest.Step{aitest.Says("Here.").After(thinkingTime)}, "",
		},
		"a failure replaces it": {
			[]aitest.Step{aitest.Fails().After(thinkingTime)}, "⚠️",
		},
		"the reaction of the model replaces it and stays": {
			[]aitest.Step{
				aitest.Calls("react", map[string]any{"emoji": "🎉", "target": "their message"}).After(thinkingTime),
				aitest.Says("Congratulations!"),
			}, "🎉",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			room, model := openGroup(t, azumi.EagerBot())
			model.Next(test.steps...)

			got := room.Write(ana, tag+" news!")
			if got.ReactedTo == "" || got.Reaction != test.want {
				t.Errorf("the message %q was left with %q, want %q", got.ReactedTo, got.Reaction, test.want)
			}
		})
	}
}

func TestAQuickAnswerHasNoReaction(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t)
	model.Next(aitest.Says("Here."))

	if got := room.Write(ana, tag+" hello"); got.ReactedTo != "" {
		t.Errorf("the bot reacted with %q", got.Reaction)
	}
}

func TestAGroupHasALimitOfItsOwn(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t, botkittest.Setting("AZUMI_PER_MINUTE_GROUP", "2"))
	model.Next(aitest.Says("one"), aitest.Says("two"), aitest.Says("three"))

	expect(t, room.Write(ana, tag+" one"), "one")
	expect(t, room.Write("luis", tag+" two"), "two")
	expectSign(t, room.Write("rosa", tag+" three"), "⏳")

	room.Advance(time.Minute)
	expect(t, room.Write("rosa", tag+" three"), "three")
}

func TestTheBotRestsWhenTheMoneyOfTheDayIsSpent(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t, unlimited(), botkittest.Setting("AZUMI_CENTS_PER_DAY", "1"),
		botkittest.StartingAt(time.Date(2026, time.March, 2, 12, 0, 0, 0, time.UTC)))

	// A search costs a cent.
	model.Next(aitest.Says("one").Searching(1), aitest.Says("two"))

	expect(t, room.Write(ana, tag+" one"), "one")
	expectSign(t, room.Write(ana, tag+" two"), "😴")
	expectSign(t, room.Write(ana, tag+" two"), "")

	room.SkipAhead(24 * time.Hour)
	expect(t, room.Write(ana, tag+" two"), "two")
}
