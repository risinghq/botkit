package whatsapp

import (
	"context"
	"errors"
	"fmt"

	"go.mau.fi/whatsmeow"
	"go.mau.fi/whatsmeow/types"

	"github.com/risinghq/botkit/messaging"
)

// portraits is the part of WhatsApp that knows profile pictures.
type portraits interface {
	GetProfilePictureInfo(
		ctx context.Context, person types.JID, params *whatsmeow.GetProfilePictureParams,
	) (*types.ProfilePictureInfo, error)
}

// ProfilePicture implements messaging.Portraitist. The account sees what the person
// shows to it, which may be more than they show to the others in a group.
func (c *Client) ProfilePicture(ctx context.Context, user messaging.Address) (string, error) {
	person, err := parseJID(user)
	if err != nil {
		return "", err
	}

	picture, err := c.portraits.GetProfilePictureInfo(ctx, person, &whatsmeow.GetProfilePictureParams{})

	switch {
	case errors.Is(err, whatsmeow.ErrProfilePictureUnauthorized):
		return "", messaging.Refuse("This person does not show their profile picture to the bot.")
	case errors.Is(err, whatsmeow.ErrProfilePictureNotSet):
		return "", messaging.Refuse("This person has no profile picture.")
	case err != nil:
		return "", fmt.Errorf("ask WhatsApp for a profile picture: %w", err)
	case picture == nil || picture.URL == "":
		return "", messaging.Refuse("WhatsApp gave no profile picture for this person.")
	}

	return picture.URL, nil
}
