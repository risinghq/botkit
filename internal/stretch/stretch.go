// Package stretch makes a key from a password that a person chose. The key takes
// long to compute, so whoever has a copy of what it signed or sealed must pay for
// each guess.
package stretch

import (
	"crypto/pbkdf2"
	"crypto/sha256"
)

// full is the count for a bot that runs.
const full = 600_000

// Rounds is how often the password is hashed. The zero value is the count for a bot
// that runs; tests set 1.
type Rounds int

// Key returns 32 bytes.
func (r Rounds) Key(password string, salt []byte) []byte {
	if r == 0 {
		r = full
	}

	key, err := pbkdf2.Key(sha256.New, password, salt, int(r), sha256.Size)
	if err != nil {
		panic(err) // the length is a constant that it takes.
	}

	return key
}
