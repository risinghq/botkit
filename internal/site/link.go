package site

import (
	"crypto/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/risinghq/botkit/internal/stretch"
)

const (
	// linkMark keeps a link from passing as a cookie, and a cookie as a link.
	linkMark = "link."
	// linkLasts is how long a link can wait to be opened.
	linkLasts = 15 * time.Minute
)

// SignInPath makes the path of the website that signs in who opens it, once,
// at a Bot with this password and rounds. What signs in is in the fragment, which a
// browser never sends, so it is in no log, and a preview of the link does not use it
// up.
func SignInPath(password string, rounds stretch.Rounds) string {
	return "/dashboard#" + newSessions(password, rounds).issueLink()
}

func (s *sessions) issueLink() string {
	signed := linkMark + strconv.FormatInt(s.now().Add(linkLasts).Unix(), 10) + "." + rand.Text()

	return signed + "." + s.sign(signed)
}

// openLink reports whether link signs in, and uses it up. Nobody can guess one, so
// it needs no turn as a password does.
func (s *sessions) openLink(link string) bool {
	rest, isLink := strings.CutPrefix(link, linkMark)
	if !isLink || !s.isSigned(link) {
		return false
	}

	end, isRunning := s.endOf(rest)

	return isRunning && s.used.add(link, end, s.now())
}

// usedLinks are the links that somebody opened, until they end. A restart forgets
// them, so a link that is still running works once more after it.
type usedLinks struct {
	mu   sync.Mutex
	ends map[string]time.Time
}

// add reports whether link was not there.
func (u *usedLinks) add(link string, end, now time.Time) bool {
	u.mu.Lock()
	defer u.mu.Unlock()

	for other, itsEnd := range u.ends {
		if !now.Before(itsEnd) {
			delete(u.ends, other)
		}
	}

	if _, isUsed := u.ends[link]; isUsed {
		return false
	}

	if u.ends == nil {
		u.ends = map[string]time.Time{}
	}

	u.ends[link] = end

	return true
}
