package module_test

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/risinghq/botkit/internal/bot/fake"
	"github.com/risinghq/botkit/internal/sqlite"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	bookClub     messaging.Address = "120363000000000001@g.us"
	bookClubName                   = "Book club"
)

var errOutOfReach = errors.New("the service is out of reach")

// unsteadyGroups is a service that names its groups only while it is in reach.
type unsteadyGroups struct {
	*fake.Group

	inReach bool
}

func (u *unsteadyGroups) CommunityName(ctx context.Context, _ messaging.Address) (string, error) {
	if !u.inReach {
		return "", errOutOfReach
	}

	return bookClubName, ctx.Err() //nolint:wrapcheck // a visitor who left is told nothing.
}

func (u *unsteadyGroups) ListChannels(ctx context.Context, _ messaging.Address) ([]messaging.Entity, error) {
	if !u.inReach {
		return nil, errOutOfReach
	}

	return []messaging.Entity{{Address: bookClub, Name: bookClubName}}, ctx.Err() //nolint:wrapcheck // as above.
}

func visitTo(t *testing.T, service messaging.Transport) module.Visit {
	t.Helper()

	database, err := sqlite.Open(t.Context(), filepath.Join(t.TempDir(), "names.db"), sqlite.WithoutSync())
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		err := database.Close()
		if err != nil {
			t.Errorf("close the database: %v", err)
		}
	})

	built, err := module.Build(t.Context(), module.Host{Database: database, Log: slog.New(slog.DiscardHandler), Site: true})
	if err != nil {
		t.Fatal(err)
	}

	return built.Visit(service, time.Now())
}

func TestLeavingAPageEarlyLosesNoNames(t *testing.T) {
	t.Parallel()

	visit := visitTo(t, &unsteadyGroups{Group: fake.NewServer().Group(), inReach: true})

	left, leave := context.WithCancel(t.Context())
	leave()
	visit.Chat(left, bookClub)

	if got := visit.Chat(t.Context(), bookClub); got != bookClubName {
		t.Errorf("the next visit shows %q, want the name of the group", got)
	}
}

func TestAGroupGetsItsNameBackSoonAfterTheServiceReturns(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		service := &unsteadyGroups{Group: fake.NewServer().Group()}
		visit := visitTo(t, service)

		if got := visit.Chat(t.Context(), bookClub); got != "120363000000000001" {
			t.Errorf("without the service, the group is called %q, want its number", got)
		}

		service.inReach = true

		time.Sleep(time.Minute)

		if got := visit.Chat(t.Context(), bookClub); got != bookClubName {
			t.Errorf("a minute later the group is called %q, want its name", got)
		}

		service.inReach = false

		time.Sleep(time.Hour)

		if got := visit.Chat(t.Context(), bookClub); got != bookClubName {
			t.Errorf("without the service again, the group is called %q, want the name it had", got)
		}
	})
}
