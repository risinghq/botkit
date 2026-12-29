package site

import (
	"net/http"
	"strings"
)

// headerProto is how a proxy says what the browser spoke to it.
const headerProto = "X-Forwarded-Proto"

// encrypted sends a browser that reached the proxy without TLS to address, before
// it types a password, when address has TLS. Without a proxy nobody is moved,
// because the machine itself opens the website at localhost.
func encrypted(address string, next http.Handler) http.Handler {
	if !strings.HasPrefix(address, "https://") {
		return next
	}

	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.Header.Get(headerProto) {
		case "http":
			there := strings.TrimSuffix(address, "/") + request.URL.RequestURI()
			http.Redirect(writer, request, there, http.StatusPermanentRedirect) //nolint:gosec // address names the host, and the path starts with a slash.

			return
		case "https":
			writer.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}

		next.ServeHTTP(writer, request)
	})
}
