package messaging

import (
	"context"
	"fmt"
)

// Portraitist is an optional Transport interface for a service that shows the bot
// the profile pictures of people.
type Portraitist interface {
	// ProfilePicture is the web address of the picture of user. It fails with a
	// *RefusalError for a person who has none, or hides theirs from the bot.
	ProfilePicture(ctx context.Context, user Address) (string, error)
}

// ProfilePicture is the web address of the profile picture of user. It fails with a
// *RefusalError when the bot cannot see one.
func (c *Chat) ProfilePicture(ctx context.Context, user Address) (string, error) {
	err := c.check()
	if err != nil {
		return "", err
	}

	service, err := ServiceFor(c.client, c.msg.Chat)
	if err != nil {
		return "", err
	}

	portraitist, ok := service.(Portraitist)
	if !ok {
		return "", Refuse("The bot cannot see profile pictures on this service.")
	}

	address, err := portraitist.ProfilePicture(ctx, user)
	if err != nil {
		return "", fmt.Errorf("find a profile picture: %w", err)
	}

	return address, nil
}
