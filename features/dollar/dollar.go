// Package dollar is the module that lets an AI say what a US dollar costs in Peru:
// the official rate of SUNAT, and what the exchange houses ask and pay.
package dollar

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/risinghq/botkit/internal/rest"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	officialURL = "https://www.sunat.gob.pe/a/txt/tipoCambio.txt"
	housesURL   = "https://perexchange.vercel.app/data/ranking.json"

	timeout = 10 * time.Second
)

type rates struct {
	official rest.Client
	houses   rest.Client
	log      *slog.Logger
}

// New is a module.New.
func New(_ context.Context, host module.Host) (module.Module, error) {
	return from(officialURL, housesURL, host.Log), nil
}

func from(official, houses string, log *slog.Logger) module.Module {
	client := &http.Client{Timeout: timeout}
	read := rates{
		official: rest.Client{HTTP: client, URL: official}, houses: rest.Client{HTTP: client, URL: houses}, log: log,
	}

	return module.Module{
		Name: "dollar", About: "Knows what a dollar costs in Peru, from SUNAT and the exchange houses.",
		Tools: []module.Tool{{
			Name:    "read_dollar_rate",
			Unasked: true,
			Description: "Read today's exchange rate (tipo de cambio) between the US dollar and the Peruvian sol: the official one " +
				"of SUNAT, and the best exchange houses. It is free and exact, so use it instead of a web search. " +
				"It knows no other currency and no past day.",
			Place: module.InBoth,
			Run: module.Takes(func(ctx context.Context, _ module.Request, _ struct{}) (string, error) {
				return read.today(ctx)
			}),
		}},
	}
}

// today tells what it can when only one of the two sources answers.
func (r rates) today(ctx context.Context) (string, error) {
	var (
		group               sync.WaitGroup
		official, houses    string
		noOfficial, noHouse error
	)

	group.Go(func() { official, noOfficial = readOfficial(ctx, r.official) })
	group.Go(func() { houses, noHouse = readHouses(ctx, r.houses) })
	group.Wait()

	err := errors.Join(noOfficial, noHouse)
	if err != nil {
		r.log.WarnContext(ctx, "a rate of the dollar was not read", "error", err)
	}

	if noOfficial != nil && noHouse != nil {
		return "", messaging.Refuse("Neither SUNAT nor the exchange houses can be read now.")
	}

	if noOfficial != nil {
		official = "SUNAT can't be read now, so the official rate is unknown."
	}

	if noHouse != nil {
		houses = "The exchange houses can't be read now."
	}

	return strings.Join([]string{"All rates are soles for one US dollar.", official, houses}, "\n"), nil
}
