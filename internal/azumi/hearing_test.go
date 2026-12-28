package azumi_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/internal/aitest"
	"github.com/risinghq/botkit/messaging"
)

const listening = "listening"

// listens has a server that hears the bytes of a recording as its words, and fails
// on "noise".
func listens(t *testing.T) botkittest.Option {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		file, _, err := req.FormFile("file")
		if err != nil {
			t.Errorf("the server got no recording: %v", err)

			return
		}

		said, err := io.ReadAll(file)
		if err != nil {
			t.Errorf("read the recording: %v", err)
		}

		if string(said) == "noise" {
			http.Error(writer, "no", http.StatusInternalServerError)

			return
		}

		err = json.NewEncoder(writer).Encode(map[string]string{"text": string(said)})
		if err != nil {
			t.Errorf("answer: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	return botkittest.Setting("BOTKIT_TRANSCRIBE_URL", server.URL+"/v1")
}

func spoken(words string) messaging.Audio {
	return messaging.Audio{Data: []byte(words), MIME: "audio/ogg; codecs=opus"}
}

func TestAVoiceReplyToTheBotIsAQuestion(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ words, want string }{
		"heard":        {"and tomorrow", `(sent with a voice message that says: "and tomorrow")`},
		"nobody spoke": {"", "(sent with a recording in which nobody speaks)"},
		"failed":       {"noise", "(sent with a voice message that you could not hear this time)"},
		"long":         {strings.Repeat("a", 10_001), "which goes on after these words: \"" + strings.Repeat("a", 10_000) + "\")"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			room, model := newGroup(t, listens(t))
			model.Next(aitest.Says("Sunny."))

			expect(t, room.Speak("luis", botkittest.Message{Text: "It rains."}, spoken(test.words)), "Sunny.")
			expectPart(t, model.Heard().Last(), test.want)
		})
	}
}

func TestSomeoneAsksAboutTheVoiceMessageOfAnother(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t, listens(t))
	model.Next(aitest.Says("At 5."))

	hers := spoken("we meet at 5")

	expect(t, room.Reply("luis", botkittest.Message{From: ana, Audio: &hers}, tag+" when?"), "At 5.")
	expectPart(t, model.Heard().Last(), "(replying to a voice message that says: \"we meet at 5\")\nwhen?")
}

func TestVoiceMessagesThatAreNotForTheBotStayUnheard(t *testing.T) {
	t.Parallel()

	reply := botkittest.Message{Text: "It rains."}

	room, _ := newGroup(t, listens(t))
	expect(t, room.Speak("luis", botkittest.Message{From: ana, Text: said}, spoken("noise")), "")

	room.Switch(listening, false)
	expect(t, room.Speak("luis", reply, spoken("noise")), "")

	without, _ := newGroup(t)
	expect(t, without.Speak("luis", reply, spoken("noise")), "")
}

func TestAnyVoiceMessageInPrivateIsAQuestion(t *testing.T) {
	t.Parallel()

	room, model := newGroup(t, listens(t), botkittest.Setting("AZUMI_DIRECT_CHATS", "true"))
	model.Next(aitest.Says("Sunny."))

	expect(t, room.SpeakDirect(ana, spoken("will it rain")), "Sunny.")
	expectPart(t, model.Heard().Last(), "will it rain")
}
