package azumi_test

import (
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/aitest"
	"github.com/risinghq/botkit/messaging"
)

func TestAQuestionComesWithWhatTheGroupJustSaid(t *testing.T) {
	t.Parallel()

	const said = "the red bike or the blue one"

	for name, test := range map[string]struct {
		between func(room *botkittest.Room)
		isSeen  bool
	}{
		"soon after":          {func(*botkittest.Room) {}, true},
		"much later":          {func(room *botkittest.Room) { room.SkipAhead(61 * time.Minute) }, false},
		"after a reset":       {func(room *botkittest.Room) { room.Write(ana, tag+" /reset") }, false},
		"with the switch off": {func(room *botkittest.Room) { room.Switch("earlier messages", false) }, false},
		"after 30 others": {func(room *botkittest.Room) {
			for range 30 {
				room.Write(ana, "hm")
			}
		}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			room, model := newGroup(t, unlimited())
			room.Write("luis", said)
			test.between(room)
			model.Next(aitest.Says("The red one."))
			room.Write(ana, tag+" which is better?")

			if got := strings.Contains(wholeTalk(model), "luis: "+said); got != test.isSeen {
				t.Errorf("the model saw what luis said: %v, want %v, in %q", got, test.isSeen, wholeTalk(model))
			}
		})
	}
}

func TestWhatAGroupSaidIsReadOnce(t *testing.T) {
	t.Parallel()

	const said = "the red bike or the blue one"

	room, model := newGroup(t, unlimited())
	room.Write("luis", said)
	room.WriteImage("luis", messaging.Image{Data: []byte(png), MIME: pngType})

	model.Next(aitest.Says("What bikes?"))
	room.In(elsewhere).Write(ana, tag+" which is better?")
	expectNoPart(t, wholeTalk(model), said)

	model.Next(aitest.Says("The red one."), aitest.Says("Because it is."))
	room.Write(ana, tag+" which is better?")
	expectPart(t, wholeTalk(model), "luis:  [picture]")
	expectNoPart(t, wholeTalk(model), "<image/png>")

	room.Write(ana, tag+" why?")

	// It comes with the new question, and was not saved with the last one.
	if got := strings.Count(wholeTalk(model), said); got != 1 {
		t.Errorf("the model read it %d times, want 1", got)
	}
}
