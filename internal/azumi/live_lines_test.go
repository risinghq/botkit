//go:build live

package azumi_test

import (
	"encoding/json"
	"testing"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/messaging"
)

// line is one thing that a member sends to the bot.
type line func(t *testing.T, room *botkittest.Room) botkittest.Answer

func types(from, text string) line {
	return func(t *testing.T, room *botkittest.Room) botkittest.Answer {
		t.Helper()

		return room.Write(from, tag+" "+text)
	}
}

// chats writes to the group, not to the bot.
func chats(from, text string) line {
	return func(t *testing.T, room *botkittest.Room) botkittest.Answer {
		t.Helper()

		return room.Write(from, text)
	}
}

// showsOthers sends the group a picture without a tag.
func showsOthers(from, words string) line {
	return func(t *testing.T, room *botkittest.Room) botkittest.Answer {
		t.Helper()

		return room.WriteImage(from, messaging.Image{Data: lettered(t, "picture.png", words), MIME: pngType})
	}
}

// shows sends a picture with words on it, and a caption that may be empty.
func shows(from, words, caption string) line {
	return func(t *testing.T, room *botkittest.Room) botkittest.Answer {
		t.Helper()

		return room.WriteImage(from, messaging.Image{
			Data: lettered(t, "picture.png", words), MIME: pngType, Caption: tag + " " + caption,
		})
	}
}

// asksAboutSticker replies to a sticker of luis with words on it.
func asksAboutSticker(from, words, text string) line {
	return func(t *testing.T, room *botkittest.Room) botkittest.Answer {
		t.Helper()

		sticker := messaging.Sticker{Data: lettered(t, "sticker.webp", words)}

		return room.Reply(from, botkittest.Message{From: luis, Sticker: &sticker}, tag+" "+text)
	}
}

// speaks replies to the bot with a voice message. The server of listens hears its
// words as they are here, so the trial is about the answer and not about hearing.
func speaks(from, words string) line {
	return func(t *testing.T, room *botkittest.Room) botkittest.Answer {
		t.Helper()

		return room.Speak(from, botkittest.Message{Text: "Dime"}, spoken(words))
	}
}

// asksAboutVoice replies to a voice message of luis.
func asksAboutVoice(from, words, text string) line {
	return func(t *testing.T, room *botkittest.Room) botkittest.Answer {
		t.Helper()

		recorded := spoken(words)

		return room.Reply(from, botkittest.Message{From: luis, Audio: &recorded}, tag+" "+text)
	}
}

// lettered draws words, black on white, in a file with the ending of name.
func lettered(t *testing.T, name, words string) []byte {
	t.Helper()

	const font = "../typst/fonts/Inter-SemiBold.ttf"

	return file(t, name, "-f", "lavfi", "-i", "color=white:size=512x512:duration=1", "-frames:v", "1",
		"-vf", "drawtext=fontfile="+font+":fontsize=44:line_spacing=24:x=(w-tw)/2:y=(h-th)/2:text='"+words+"'")
}

// setTone chooses how the bot sounds in the group, as the operator does on the website.
func setTone(t *testing.T, room *botkittest.Room, tone string) {
	t.Helper()

	form, err := json.Marshal(map[string]string{"chat": "general", "tone": tone})
	if err != nil {
		t.Fatal(err)
	}

	expectSaid(t, room.Press("tone", "Tones", "Choose for a chat", "", string(form)), "Saved.")
}
