package config

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// Environment keys of a bot that transcribes or synthesizes speech.
const (
	KeyTranscribeURL   = "BOTKIT_TRANSCRIBE_URL"
	KeyTranscribeKey   = "BOTKIT_TRANSCRIBE_KEY"
	KeyTranscribeModel = "BOTKIT_TRANSCRIBE_MODEL"

	KeyTTSURL   = "BOTKIT_TTS_URL"
	KeyTTSKey   = "BOTKIT_TTS_KEY"
	KeyTTSModel = "BOTKIT_TTS_MODEL"
	KeyTTSVoice = "BOTKIT_TTS_VOICE"

	KeyTTSLanguages = "BOTKIT_TTS_LANGUAGES"
)

const (
	// defaultModel is the name OpenAI gives its hosted Whisper. A server with a
	// single model ignores it.
	defaultModel = "whisper-1"

	defaultTTSModel = "tts-1"
	defaultTTSVoice = "alloy"
)

// ErrNotLanguage is wrapped by errors for a language that is not two or three letters.
var ErrNotLanguage = errors.New("not a language code such as en, or en=en_us")

var languageCode = regexp.MustCompile(`^[a-z]{2,3}$`)

// ErrNotHTTP is wrapped by errors for a URL that is not an http or https one.
var ErrNotHTTP = errors.New("not an http or https URL")

// Speech is the transcription server a bot sends audio to. The server speaks
// the OpenAI transcription API.
type Speech struct {
	// URL is the server's address up to the version, as in
	// "http://127.0.0.1:8080/v1". Empty turns transcription off.
	URL string
	// Key is the bearer token of a hosted server. Empty sends none.
	Key   string
	Model string
}

// TTS is the speech synthesis server a bot sends text to. The server speaks
// the OpenAI audio speech API.
type TTS struct {
	URL   string
	Key   string
	Model string
	Voice string
	// Languages are those the voice speaks, the one to use for a text of unknown
	// language first. Empty leaves the language to the server.
	Languages []Language
}

// Language is one that a speech synthesis server has to be told about.
type Language struct {
	// Code is two or three letters, such as "en".
	Code string
	// Name is what the server calls it, such as "en_us".
	Name string
}

// voiceGroup is the title of the settings of both speech servers.
const voiceGroup = "Voice messages"

// Speech reads the transcription server's settings.
func (e *Env) Speech() Speech {
	e.Offer(voiceGroup,
		Setting{
			Key: KeyTranscribeURL, Title: "Server that listens",
			About: "The address of an OpenAI-compatible service that writes down voice messages, such as https://api.openai.com/v1. Without one, the bot does not understand them.",
		},
		Setting{Key: KeyTranscribeKey, Title: "Key for listening", About: "The key of that service, if it asks for one.", Secret: true},
		Setting{Key: KeyTranscribeModel, Title: "Model for listening", About: "The name the service gives the model that listens."},
	)

	return Speech{
		URL:   e.webService(KeyTranscribeURL),
		Key:   e.String(KeyTranscribeKey, ""),
		Model: e.String(KeyTranscribeModel, defaultModel),
	}
}

// TTS reads the speech synthesis server's settings.
func (e *Env) TTS() TTS {
	e.Offer(voiceGroup,
		Setting{
			Key: KeyTTSURL, Title: "Server that speaks",
			About: "The address of an OpenAI-compatible service that reads text aloud. Without one, the bot sends no voice messages.",
		},
		Setting{Key: KeyTTSKey, Title: "Key for speaking", About: "The key of that service, if it asks for one.", Secret: true},
		Setting{Key: KeyTTSModel, Title: "Model for speaking", About: "The name the service gives the model that speaks."},
		Setting{Key: KeyTTSVoice, Title: "Voice", About: "The name the service gives the voice."},
		Setting{
			Key: KeyTTSLanguages, Title: "Languages of the voice",
			About: "Codes such as es, en. The first is for a text whose language is not clear. Leave it empty when the service finds the language itself.",
		},
	)

	return TTS{
		URL:   e.webService(KeyTTSURL),
		Key:   e.String(KeyTTSKey, ""),
		Model: e.String(KeyTTSModel, defaultTTSModel),
		Voice: e.String(KeyTTSVoice, defaultTTSVoice),

		Languages: read(e, Entry{Key: KeyTTSLanguages}, Text, nil, parseLanguages),
	}
}

// parseLanguages reads comma-separated codes, each with the name the server gives it
// after an equals sign when that is another one.
func parseLanguages(raw string) ([]Language, error) {
	var languages []Language

	for part := range strings.SplitSeq(raw, ",") {
		code, name, renamed := strings.Cut(strings.TrimSpace(part), "=")
		if !renamed {
			name = code
		}

		if !languageCode.MatchString(code) || name == "" {
			return nil, ErrNotLanguage
		}

		languages = append(languages, Language{Code: code, Name: name})
	}

	return languages, nil
}

// webService reads the address of a service, which is empty when there is none.
func (e *Env) webService(key string) string {
	return read(e, Entry{Key: key}, Text, "", func(raw string) (string, error) {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Host == "" || parsed.Scheme != "http" && parsed.Scheme != "https" {
			return "", ErrNotHTTP
		}

		return raw, nil
	})
}
