package discord

import (
	"encoding/json"
	"fmt"

	api "github.com/disgoorg/disgo/discord"

	"github.com/risinghq/botkit/messaging"
)

// PackMedia implements messaging.Transport. Discord lets a link to a file expire
// after about a day, so Download fails after that.
func (c *Client) PackMedia(media *messaging.Media) ([]byte, error) {
	attachment, ok := media.Raw.(api.Attachment)
	if !ok {
		return nil, ErrForeignMedia
	}

	packed, err := json.Marshal(attachment)
	if err != nil {
		return nil, fmt.Errorf("pack %s: %w", media.Kind, err)
	}

	return packed, nil
}

// UnpackMedia implements messaging.Transport.
func (c *Client) UnpackMedia(kind messaging.MediaKind, packed []byte) (any, error) {
	var attachment api.Attachment

	err := json.Unmarshal(packed, &attachment)
	if err != nil {
		return nil, fmt.Errorf("unpack %s: %w", kind, err)
	}

	return attachment, nil
}
