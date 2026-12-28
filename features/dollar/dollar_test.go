package dollar_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/risinghq/botkit"
	"github.com/risinghq/botkit/botkittest"
	"github.com/risinghq/botkit/discord"
	"github.com/risinghq/botkit/features/dollar"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

const (
	official = "28/12/2026|3.485|3.498|\n"
	houses   = `{"generated_at": "2026-12-28T13:40:03Z",
		"buy_dollars": [{"house": "Uno", "site": "https://uno.pe/", "rate": 3.486}, {"house": "Dos", "site": null, "rate": 3.4875},
			{"house": "Tres", "site": null, "rate": 3.49}, {"house": "Cuatro", "site": null, "rate": 3.5}],
		"sell_dollars": [{"house": "Dos", "site": null, "rate": 3.481}]}`

	saysOfficial = "\nOfficial rate of SUNAT for 28/12/2026, for taxes and invoices: compra 3.485, venta 3.498."
	saysHouses   = "\nExchange houses at 08:40 on 28/12/2026 in Lima, from perexchange.vercel.app:" +
		"\nCheapest to buy dollars: Uno 3.486 https://uno.pe/, Dos 3.487, Tres 3.490." +
		"\nBest to sell dollars: Dos 3.481."
	unit = "All rates are soles for one US dollar."
)

// serve answers every request with body, or with an error when it is empty.
func serve(t *testing.T, body string) string {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if body == "" {
			writer.WriteHeader(http.StatusBadGateway)
		}

		_, err := io.WriteString(writer, body)
		if err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)

	return server.URL
}

func TestAnAIReadsTheRateOfTheDollar(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ official, houses, want string }{
		"both answer":           {official, houses, unit + saysOfficial + saysHouses},
		"SUNAT is down":         {"", houses, unit + "\nSUNAT can't be read now, so the official rate is unknown." + saysHouses},
		"SUNAT sends a page":    {"<html>a|b|c</html>", houses, unit + "\nSUNAT can't be read now, so the official rate is unknown." + saysHouses},
		"the houses are down":   {official, "", unit + saysOfficial + "\nThe exchange houses can't be read now."},
		"every house is closed": {official, `{"buy_dollars": [], "sell_dollars": []}`, unit + saysOfficial + "\nThe exchange houses can't be read now."},
		"nobody answers":        {"", "", "error: Neither SUNAT nor the exchange houses can be read now."},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			room := botkittest.NewServer(t, botkit.Bot{
				Name: "teller", Platforms: []messaging.Platform{discord.Platform()},
				Modules: []module.New{botkittest.Puppet, dollar.From(serve(t, test.official), serve(t, test.houses))},
			})

			if got := room.Write("ana", "use read_dollar_rate {}").Text(); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
