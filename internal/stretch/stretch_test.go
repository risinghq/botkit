package stretch_test

import (
	"encoding/hex"
	"testing"

	"github.com/risinghq/botkit/internal/stretch"
)

// Another count would lock the bots out of the keys that they already keep.
func TestABotThatRunsHashesThePasswordAsOftenAsBefore(t *testing.T) {
	t.Parallel()

	var rounds stretch.Rounds

	// PBKDF2 with SHA-256 and 600,000 rounds, by the hashlib of Python.
	const want = "2c877eb21dddb615af00b6cb58b64b391db72c148d9d62279872051e316056c2"

	if got := hex.EncodeToString(rounds.Key("the-password-of-the-site", []byte("salt"))); got != want {
		t.Errorf("Key() = %s, want %s", got, want)
	}
}
