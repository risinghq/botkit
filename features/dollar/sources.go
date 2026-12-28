package dollar

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/risinghq/botkit/internal/rest"
)

const (
	// best is how many houses are named for each side.
	best = 3
	// limaOffset is in seconds. Peru has no summer time.
	limaOffset = -5 * 60 * 60
)

var (
	errNotARate = errors.New("that is not a rate of SUNAT")
	errNoHouses = errors.New("no house has a rate of today")
)

// readOfficial reads a line such as "28/12/2026|3.485|3.498|".
func readOfficial(ctx context.Context, sunat rest.Client) (string, error) {
	answer, err := sunat.Send(ctx, http.MethodGet, "", nil)
	if err != nil {
		return "", fmt.Errorf("read the rate of SUNAT: %w", err)
	}

	day, prices, _ := strings.Cut(strings.TrimSpace(string(answer.Body)), "|")
	buy, sell, _ := strings.Cut(strings.TrimSuffix(prices, "|"), "|")

	_, badDay := time.Parse("02/01/2006", day)
	_, badBuy := strconv.ParseFloat(buy, 64)
	_, badSell := strconv.ParseFloat(sell, 64)

	if errors.Join(badDay, badBuy, badSell) != nil {
		return "", errNotARate
	}

	return fmt.Sprintf("Official rate of SUNAT for %s, for taxes and invoices: compra %s, venta %s.", day, buy, sell), nil
}

// ranking is what perexchange publishes. It leaves out rates older than a day.
type ranking struct {
	GeneratedAt time.Time `json:"generated_at"` //nolint:tagliatelle // perexchange's name.
	BuyDollars  []house   `json:"buy_dollars"`  //nolint:tagliatelle // perexchange's name.
	SellDollars []house   `json:"sell_dollars"` //nolint:tagliatelle // perexchange's name.
}

type house struct {
	Name string  `json:"house"`
	Site string  `json:"site"`
	Rate float64 `json:"rate"`
}

func readHouses(ctx context.Context, perexchange rest.Client) (string, error) {
	var found ranking

	err := perexchange.Ask(ctx, http.MethodGet, "", nil, &found)
	if err != nil {
		return "", fmt.Errorf("read the exchange houses: %w", err)
	}

	if len(found.BuyDollars) == 0 || len(found.SellDollars) == 0 {
		return "", errNoHouses
	}

	return fmt.Sprintf("Exchange houses at %s in Lima, from perexchange.vercel.app:\nCheapest to buy dollars: %s.\nBest to sell dollars: %s.",
		found.GeneratedAt.In(time.FixedZone("Lima", limaOffset)).Format("15:04 on 02/01/2006"), named(found.BuyDollars), named(found.SellDollars)), nil
}

func named(houses []house) string {
	names := make([]string, 0, best)

	for _, one := range houses[:min(best, len(houses))] {
		names = append(names, strings.TrimSpace(fmt.Sprintf("%s %.3f %s", one.Name, one.Rate, one.Site)))
	}

	return strings.Join(names, ", ")
}
