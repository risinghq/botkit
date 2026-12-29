package inbox

import (
	"encoding/json"
	"fmt"

	"github.com/risinghq/botkit/messaging"
)

// packed is a message as the table holds it. Its attachments are apart, because
// only the service can write down their Raw.
type packed struct {
	Message messaging.Message `json:"message"`
	Media   *packedMedia      `json:"media,omitempty"`
	Quoted  *packedMedia      `json:"quoted,omitempty"`
}

type packedMedia struct {
	Kind  messaging.MediaKind `json:"kind"`
	MIME  string              `json:"mime"`
	Raw   []byte              `json:"raw"`
	Sound *packedMedia        `json:"sound,omitempty"`
}

func pack(client messaging.Transport, msg messaging.Message) ([]byte, error) {
	media, err := packMedia(client, msg.Media)
	if err != nil {
		return nil, err
	}

	quoted, err := packMedia(client, msg.QuotedMedia())
	if err != nil {
		return nil, err
	}

	msg.Media = nil

	if msg.Quoted != nil {
		bare := *msg.Quoted
		bare.Media = nil
		msg.Quoted = &bare
	}

	written, err := json.Marshal(packed{Message: msg, Media: media, Quoted: quoted}) //nolint:musttag // only this package reads it, so a Message keeps its Go names.
	if err != nil {
		return nil, fmt.Errorf("pack a message: %w", err)
	}

	return written, nil
}

func unpack(client messaging.Transport, written []byte) (messaging.Message, error) {
	var read packed

	err := json.Unmarshal(written, &read) //nolint:musttag // as in pack.
	if err != nil {
		return messaging.Message{}, fmt.Errorf("unpack a message: %w", err)
	}

	msg := read.Message

	msg.Media, err = unpackMedia(client, read.Media)
	if err != nil {
		return msg, err
	}

	if msg.Quoted != nil {
		msg.Quoted.Media, err = unpackMedia(client, read.Quoted)
	}

	return msg, err
}

func packMedia(client messaging.Transport, media *messaging.Media) (*packedMedia, error) {
	if media == nil {
		return nil, nil //nolint:nilnil // a message without an attachment.
	}

	raw, err := client.PackMedia(media)
	if err != nil {
		return nil, fmt.Errorf("pack the %s of a message: %w", media.Kind, err)
	}

	sound, err := packMedia(client, media.Sound)
	if err != nil {
		return nil, err
	}

	return &packedMedia{Kind: media.Kind, MIME: media.MIME, Raw: raw, Sound: sound}, nil
}

func unpackMedia(client messaging.Transport, media *packedMedia) (*messaging.Media, error) {
	if media == nil {
		return nil, nil //nolint:nilnil // a message without an attachment.
	}

	raw, err := client.UnpackMedia(media.Kind, media.Raw)
	if err != nil {
		return nil, fmt.Errorf("unpack the %s of a message: %w", media.Kind, err)
	}

	sound, err := unpackMedia(client, media.Sound)
	if err != nil {
		return nil, err
	}

	return &messaging.Media{Kind: media.Kind, MIME: media.MIME, Raw: raw, Sound: sound}, nil
}
