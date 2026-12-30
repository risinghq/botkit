package azumi_test

import (
	"testing"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/aitest"
	"github.com/risinghq/botkit/internal/azumi"
)

const (
	lookAtPortrait = "look_at_profile_picture"
	dogOnABeach    = "A dog that runs on a beach."
)

// lookAt has ana ask the bot, which looks at the picture of who is called name. It
// returns what the model read last.
func lookAt(room *botkittest.Room, model *aitest.Model, name string) string {
	model.Next(calls(lookAtPortrait, `{"person": "`+name+`"}`), aitest.Says(dogOnABeach), aitest.Says(done))
	room.Write(ana, tag+" what do you think of the picture?")

	return wholeTalk(model)
}

func TestTheBotSeesTheProfilePictureOfWhoWrote(t *testing.T) {
	t.Parallel()

	for name, person := range map[string]string{
		"by name":          luis,
		"in other letters": "Luis",
		"who asks":         "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			room, model := openGroup(t, azumi.LocalBot(), unlimited())
			address := serve(t, []byte(png))
			room.Portray(luis, address)
			room.Portray(ana, address)
			room.Write(luis, "good morning")

			expectPart(t, lookAt(room, model, person), dogOnABeach)

			asked := model.Asked()
			expectPart(t, asked[len(asked)-2].Last(), "<image/png>")
		})
	}
}

func TestSomeoneWithoutAProfilePictureHasNone(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t, unlimited())
	room.Write(luis, "good morning")

	model.Next(calls(lookAtPortrait, `{"person": "luis"}`), aitest.Says(done))
	room.Write(ana, tag+" what is on the picture of luis?")

	expectPart(t, model.Heard().Last(), "luis has no profile picture.")
}

func TestAProfilePictureOfTwoPeopleWithOneNameIsNotGuessed(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t, unlimited())
	room.Write("Sol Vega", "good morning")
	room.Write("Sol Rios", "hello")

	model.Next(calls(lookAtPortrait, `{"person": "Sol"}`), aitest.Says(done))
	room.Write(ana, tag+" what is on the picture of Sol?")

	expectPart(t, model.Heard().Last(), "Several people here are called Sol.")
}
