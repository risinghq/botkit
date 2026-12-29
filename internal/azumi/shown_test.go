package azumi_test

import (
	"strings"
	"testing"
	"time"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/aitest"
	"github.com/risinghq/botkit/messaging"
)

func TestPeopleGoOnAskingAboutAPicture(t *testing.T) {
	t.Parallel()

	const picture = "<image/png>"

	for name, test := range map[string]struct {
		between func(room *botkittest.Room, model *aitest.Model)
		want    int
	}{
		"soon after": {func(*botkittest.Room, *aitest.Model) {}, 1},
		"much later": {func(room *botkittest.Room, _ *aitest.Model) { room.SkipAhead(31 * time.Minute) }, 0},
		"after a reset": {func(room *botkittest.Room, _ *aitest.Model) {
			room.Write(ana, tag+" /reset")
		}, 0},
		"after another picture": {func(room *botkittest.Room, model *aitest.Model) {
			model.Next(aitest.Says("A dog."))
			room.WriteImage(ana, messaging.Image{Data: []byte(png + "dog"), MIME: pngType, Caption: tag + " and this?"})
		}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			room, model := newGroup(t, unlimited())
			model.Next(aitest.Says("A cat."))
			room.WriteImage(ana, messaging.Image{Data: []byte(png + "cat"), MIME: pngType, Caption: tag + " what is it?"})

			test.between(room, model)
			model.Next(aitest.Says("Black."))
			room.Write("luis", tag+" what colour?")

			if got := strings.Count(wholeTalk(model), picture); got != test.want {
				t.Errorf("the model saw %d pictures, want %d", got, test.want)
			}
		})
	}
}

func TestThePictureOfOneChatStaysInIt(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t, unlimited())
	model.Next(aitest.Says("A cat."), aitest.Says("What cat?"))
	room.WriteImage(ana, messaging.Image{Data: []byte(png + "cat"), MIME: pngType, Caption: tag + " what is it?"})
	room.In(elsewhere).Write(ana, tag+" what colour?")

	expectNoPart(t, wholeTalk(model), "<image/png>")
}

// wholeTalk is every turn of the conversation that the model heard last.
func wholeTalk(model *aitest.Model) string {
	var talk strings.Builder

	for _, turn := range model.Heard().Turns {
		talk.WriteString(turn.Text + "\n")
	}

	return talk.String()
}

func TestABareTagOnAPictureAsksForASticker(t *testing.T) {
	t.Parallel()

	const asksForSticker = "they want a sticker of it"

	picture := messaging.Image{Data: []byte(png), MIME: pngType}
	captioned := picture
	captioned.Caption = tag

	room, model := newGroup(t, listens(t), unlimited())
	heard := func(send func() botkittest.Answer) string {
		model.Next(aitest.Says("ok"))
		send()

		return model.Heard().Last()
	}

	expectPart(t, heard(func() botkittest.Answer { return room.WriteImage(ana, captioned) }), asksForSticker)
	expectPart(t, heard(func() botkittest.Answer {
		return room.Reply(ana, botkittest.Message{From: luis, Image: &picture}, tag)
	}), asksForSticker)
	expectNoPart(t, heard(func() botkittest.Answer {
		return room.Speak(ana, botkittest.Message{Image: &picture}, spoken("who is it"))
	}), asksForSticker)

	asked := heard(func() botkittest.Answer {
		return room.ReplyImage(ana, botkittest.Message{Text: "Send it again"}, picture)
	})
	expectPart(t, asked, "Send it again")
	expectNoPart(t, asked, asksForSticker)

	room.Switch("sticker making", false)
	expectNoPart(t, heard(func() botkittest.Answer { return room.WriteImage(ana, captioned) }), asksForSticker)
}
