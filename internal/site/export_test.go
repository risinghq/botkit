package site

import "time"

// Sessions are the sessions of a website, for the tests of their time.
type Sessions = sessions

// NewSessions makes the sessions of a password, with the clock of the test.
func NewSessions(password string, now func() time.Time) *Sessions {
	made := newSessions(password, 1)
	made.now = now

	return made
}

// Cookie makes the cookie of a session.
func (s *Sessions) Cookie() string { return s.issue() }

// IsCookie reports whether text is the cookie of a session.
func (s *Sessions) IsCookie(text string) bool { return s.valid(text) }

// Link makes a link that signs in.
func (s *Sessions) Link() string { return s.issueLink() }

// Open reports whether link signs in, and uses it up.
func (s *Sessions) Open(link string) bool { return s.openLink(link) }
