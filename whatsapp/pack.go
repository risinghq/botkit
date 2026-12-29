package whatsapp

import (
	"fmt"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"

	"github.com/risinghq/botkit/messaging"
)

// PackMedia implements messaging.Transport.
func (c *Client) PackMedia(media *messaging.Media) ([]byte, error) {
	raw, ok := media.Raw.(proto.Message)
	if !ok {
		return nil, ErrForeignMedia
	}

	packed, err := proto.Marshal(raw)
	if err != nil {
		return nil, fmt.Errorf("pack %s: %w", media.Kind, err)
	}

	return packed, nil
}

// UnpackMedia implements messaging.Transport.
func (c *Client) UnpackMedia(kind messaging.MediaKind, packed []byte) (any, error) {
	var raw proto.Message

	switch kind {
	case messaging.MediaImage:
		raw = new(waE2E.ImageMessage)
	case messaging.MediaVideo:
		raw = new(waE2E.VideoMessage)
	case messaging.MediaAudio:
		raw = new(waE2E.AudioMessage)
	case messaging.MediaDocument:
		raw = new(waE2E.DocumentMessage)
	case messaging.MediaSticker:
		raw = new(waE2E.StickerMessage)
	default:
		return nil, ErrForeignMedia
	}

	err := proto.Unmarshal(packed, raw)
	if err != nil {
		return nil, fmt.Errorf("unpack %s: %w", kind, err)
	}

	return raw, nil
}
