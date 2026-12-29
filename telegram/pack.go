package telegram

import (
	"encoding/json"
	"fmt"

	"github.com/risinghq/botkit/messaging"
)

// packedFile is a file as PackMedia writes it down.
type packedFile struct {
	ID   string `json:"id"`
	Size int64  `json:"size"`
}

// PackMedia implements messaging.Transport.
func (c *Client) PackMedia(media *messaging.Media) ([]byte, error) {
	attached, ok := media.Raw.(file)
	if !ok {
		return nil, ErrForeignMedia
	}

	packed, err := json.Marshal(packedFile{ID: attached.id, Size: attached.size})
	if err != nil {
		return nil, fmt.Errorf("pack %s: %w", media.Kind, err)
	}

	return packed, nil
}

// UnpackMedia implements messaging.Transport.
func (c *Client) UnpackMedia(kind messaging.MediaKind, packed []byte) (any, error) {
	var read packedFile

	err := json.Unmarshal(packed, &read)
	if err != nil {
		return nil, fmt.Errorf("unpack %s: %w", kind, err)
	}

	return file{id: read.ID, size: read.Size}, nil
}
