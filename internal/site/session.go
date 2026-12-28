package site

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/risinghq/botkit/internal/stretch"
)

const (
	// lasts is how long the operator stays signed in.
	lasts = 30 * 24 * time.Hour

	// pace is the least that each try of a password takes, one after another, and
	// maxWaiting how many tries can wait. A guesser gets a few a second, whatever
	// the address.
	pace       = 200 * time.Millisecond
	maxWaiting = 20
)

// sessions signs the cookie of the operator. The key comes from the password, so
// a session outlives a restart, and a new password ends all of them.
type sessions struct {
	key     []byte
	rounds  stretch.Rounds
	waiting chan struct{}
	turn    chan struct{}
	now     func() time.Time
	used    usedLinks
}

func newSessions(password string, rounds stretch.Rounds) *sessions {
	return &sessions{
		key: keyOf(password, rounds), rounds: rounds,
		waiting: make(chan struct{}, maxWaiting), turn: make(chan struct{}, 1), now: time.Now,
	}
}

// keyOf needs no salt of its own, because the key is never stored.
func keyOf(password string, rounds stretch.Rounds) []byte {
	return rounds.Key(password, []byte("sessions of the website"))
}

// try waits for its turn and reports whether given is the password. It is not
// heard when too many wait.
func (s *sessions) try(given string) (opens, heard bool) {
	select {
	case s.waiting <- struct{}{}:
	default:
		return false, false
	}

	s.turn <- struct{}{}

	least := time.After(pace)
	opens = subtle.ConstantTimeCompare(keyOf(given, s.rounds), s.key) == 1

	<-least
	<-s.turn
	<-s.waiting

	return opens, true
}

// issue makes the value of a cookie: when it ends, a random part and the signature
// of both.
func (s *sessions) issue() string {
	signed := strconv.FormatInt(s.now().Add(lasts).Unix(), 10) + "." + rand.Text()

	return signed + "." + s.sign(signed)
}

func (s *sessions) sign(text string) string {
	mac := hmac.New(sha256.New, s.key)
	mac.Write([]byte(text))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// cookieName differs between bots, because a browser shares the cookies of localhost
// among its ports, and signing in to one bot would sign out of another.
func (s *sessions) cookieName() string {
	const enough = 8

	return "botkit_" + s.sign("name of the cookie")[:enough]
}

func (s *sessions) valid(cookie string) bool {
	_, isRunning := s.endOf(cookie)

	return isRunning && s.isSigned(cookie)
}

// isSigned reports whether the last part of text is the signature of the rest.
func (s *sessions) isSigned(text string) bool {
	cut := strings.LastIndexByte(text, '.')

	return cut >= 0 && hmac.Equal([]byte(text[cut+1:]), []byte(s.sign(text[:cut])))
}

// endOf reads the time that text starts with, and reports whether it is to come.
func (s *sessions) endOf(text string) (end time.Time, isRunning bool) {
	first, _, _ := strings.Cut(text, ".")

	seconds, err := strconv.ParseInt(first, 10, 64)
	if err != nil {
		return time.Time{}, false
	}

	end = time.Unix(seconds, 0)

	return end, s.now().Before(end)
}

// signIn takes the password, or a link that the sign-in command printed.
func (s *site) signIn(writer http.ResponseWriter, request *http.Request) {
	given, err := read[struct {
		Password string `json:"password"`
		Link     string `json:"link"`
	}](request)
	if err != nil {
		s.fail(writer, request, err)

		return
	}

	if given.Link != "" {
		if !s.sessions.openLink(given.Link) {
			s.send(writer, request, http.StatusUnauthorized, failure{Error: "That link no longer works. Ask for a new one, or type the password."})

			return
		}

		s.letIn(writer, request)

		return
	}

	opens, heard := s.sessions.try(given.Password)
	if !heard {
		s.send(writer, request, http.StatusTooManyRequests, failure{Error: "Too many people are signing in. Try again in a minute."})

		return
	}

	if !opens {
		s.log.WarnContext(request.Context(), "wrong password on the website", "from", request.RemoteAddr)
		s.send(writer, request, http.StatusUnauthorized, failure{Error: "That is not the password."})

		return
	}

	s.letIn(writer, request)
}

func (s *site) letIn(writer http.ResponseWriter, request *http.Request) {
	http.SetCookie(writer, s.cookie(request, s.sessions.issue(), int(lasts.Seconds())))
	s.send(writer, request, http.StatusOK, struct{}{})
}

func (s *site) signOut(writer http.ResponseWriter, request *http.Request) {
	http.SetCookie(writer, s.cookie(request, "", -1))
	s.send(writer, request, http.StatusOK, struct{}{})
}

// cookie is Secure when the browser came over TLS, which a proxy in front of the
// bot tells. Without TLS a browser would not keep a Secure one.
func (s *site) cookie(request *http.Request, value string, maxAge int) *http.Cookie {
	return &http.Cookie{ //nolint:gosec // Secure follows the connection, as said above.
		Name: s.sessions.cookieName(), Value: value, Path: "/", MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: request.TLS != nil || request.Header.Get("X-Forwarded-Proto") == "https",
	}
}

func (s *site) signedIn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		cookie, err := request.Cookie(s.sessions.cookieName())
		if err != nil || !s.sessions.valid(cookie.Value) {
			s.send(writer, request, http.StatusUnauthorized, failure{Error: "Sign in first."})

			return
		}

		next.ServeHTTP(writer, request)
	})
}
