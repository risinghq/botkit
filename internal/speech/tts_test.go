package speech_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/internal/speech"
	"github.com/risinghq/botkit/module"
)

const (
	testTTSModel = "tts-1"
	testText     = "hello world"
	testVoice    = "nova"
)

func TestNewTTSNilWhenEmpty(t *testing.T) {
	t.Parallel()

	if client := speech.NewTTS(config.TTS{}); client != nil {
		t.Errorf("NewTTS(empty) = %v, want nil", client)
	}
}

func assertTTSRequest(t *testing.T, req *http.Request, want map[string]string) {
	t.Helper()

	if req.URL.Path != "/v1/audio/speech" {
		t.Errorf("path = %q, want /v1/audio/speech", req.URL.Path)
	}

	if got := req.Header.Get("Authorization"); got != "Bearer tts-secret" {
		t.Errorf("Authorization = %q, want Bearer tts-secret", got)
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Errorf("read body: %v", err)

		return
	}

	var payload map[string]string

	err = json.Unmarshal(body, &payload)
	if err != nil {
		t.Errorf("unmarshal body: %v", err)

		return
	}

	if !maps.Equal(payload, want) {
		t.Errorf("payload = %v, want %v", payload, want)
	}
}

// A server may refuse a field that it does not know. So no language goes to one
// without them, and the manner goes only to a model that follows it.
func TestSynthesizeSendsOnlyWhatTheServerTakes(t *testing.T) {
	t.Parallel()

	for name, want := range map[string]map[string]string{
		"a model without a manner": {
			"model": testTTSModel, "input": testText, "voice": testVoice, "response_format": "wav",
		},
		"a model with a manner": {
			"model": "gpt-4o-mini-tts", "input": testText, "voice": testVoice, "response_format": "wav", "instructions": "slowly",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synthesizes(t, want)
		})
	}
}

func synthesizes(t *testing.T, want map[string]string) {
	t.Helper()

	wantAudio := []byte("OggS-audio-bytes")

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, req *http.Request) {
		assertTTSRequest(t, req, want)

		_, err := writer.Write(wantAudio)
		if err != nil {
			t.Errorf("write response: %v", err)
		}
	}))
	t.Cleanup(server.Close)

	client := speech.NewTTS(config.TTS{
		URL: server.URL + "/v1/", Key: "tts-secret", Model: want["model"], Voice: "alloy",
	})

	got, err := client.Synthesize(t.Context(), module.Utterance{
		Text: testText, Language: "en", Voice: testVoice, Manner: "slowly",
	})
	if err != nil {
		t.Fatalf("Synthesize() error = %v", err)
	}

	if !bytes.Equal(got, wantAudio) {
		t.Errorf("audio = %q, want %q", got, wantAudio)
	}
}

func TestSynthesizeErrors(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		status int
		body   string
	}{
		"non-200 status": {http.StatusBadGateway, "upstream error"},
		"empty body":     {http.StatusOK, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
				writer.WriteHeader(test.status)

				_, err := io.WriteString(writer, test.body)
				if err != nil {
					t.Errorf("write: %v", err)
				}
			}))
			t.Cleanup(server.Close)

			client := speech.NewTTS(config.TTS{URL: server.URL, Model: testTTSModel, Voice: "alloy"})

			_, err := client.Synthesize(t.Context(), module.Utterance{Text: "hello"})
			if !errors.Is(err, speech.ErrTTSServer) {
				t.Errorf("err = %v, want ErrTTSServer", err)
			}
		})
	}
}
