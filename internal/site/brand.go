package site

import (
	"html"
	"net/http"
	"strings"

	"github.com/risinghq/botkit/module"
)

// branded is the page of the app in the look of brand, which may be nil. The app
// reads the name and the mark from the page, because it shows both before anyone
// signs in.
func branded(page []byte, brand *module.Brand) []byte {
	if brand == nil {
		return page
	}

	name, mark, style := html.EscapeString(brand.Name), html.EscapeString(brand.Mark), html.EscapeString(brand.Style)

	// It comes last in the head, so that it wins over the styles of the app.
	head := `<meta name="bot" content="` + name + `" data-mark="/front/` + mark + `" />` +
		`<link rel="stylesheet" href="/front/` + style + `" /></head>`

	return []byte(strings.Replace(string(page), "</head>", head, 1))
}

// index serves page at every path of the app.
func index(page []byte) http.HandlerFunc {
	return func(writer http.ResponseWriter, _ *http.Request) {
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		writer.Header().Set("Cache-Control", "no-cache")

		_, err := writer.Write(page)
		if err != nil {
			return // a visitor who left needs no page.
		}
	}
}
