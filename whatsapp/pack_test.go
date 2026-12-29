package whatsapp_test

import (
	"errors"
	"path/filepath"
	"testing"

	"go.mau.fi/whatsmeow/proto/waE2E"
	"google.golang.org/protobuf/proto"

	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/whatsapp"
)

func TestPackedMediaIsTheSameAfterARestart(t *testing.T) {
	t.Parallel()

	path, key := "/v/file.enc", []byte("a key")
	before := openUnpaired(t, filepath.Join(t.TempDir(), "before.db"))
	after := openUnpaired(t, filepath.Join(t.TempDir(), "after.db"))

	for kind, raw := range map[messaging.MediaKind]proto.Message{
		messaging.MediaImage:    &waE2E.ImageMessage{DirectPath: &path, MediaKey: key},
		messaging.MediaVideo:    &waE2E.VideoMessage{DirectPath: &path, MediaKey: key},
		messaging.MediaAudio:    &waE2E.AudioMessage{DirectPath: &path, MediaKey: key},
		messaging.MediaDocument: &waE2E.DocumentMessage{DirectPath: &path, MediaKey: key},
		messaging.MediaSticker:  &waE2E.StickerMessage{DirectPath: &path, MediaKey: key},
	} {
		packed, err := before.PackMedia(&messaging.Media{Kind: kind, Raw: raw})
		if err != nil {
			t.Fatalf("PackMedia(%s): %v", kind, err)
		}

		got, err := after.UnpackMedia(kind, packed)
		if err != nil {
			t.Fatalf("UnpackMedia(%s): %v", kind, err)
		}

		if read, ok := got.(proto.Message); !ok || !proto.Equal(read, raw) {
			t.Errorf("%s came back as %v, want %v", kind, got, raw)
		}
	}

	_, err := before.PackMedia(&messaging.Media{Kind: messaging.MediaImage, Raw: []byte("from the fake")})
	if !errors.Is(err, whatsapp.ErrForeignMedia) {
		t.Errorf("PackMedia(foreign) = %v, want ErrForeignMedia", err)
	}
}
