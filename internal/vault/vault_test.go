package vault_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/risinghq/botkit/internal/sqlite"
	"github.com/risinghq/botkit/internal/vault"
)

const (
	password = "the-password-of-the-site"
	use      = "garden key"
	secret   = "water-lilies"
)

// vaultOf is the vault of a bot that starts with password on the
// database at path.
func vaultOf(t *testing.T, path, password string) *vault.Vault {
	t.Helper()

	database, err := sqlite.Open(t.Context(), path, sqlite.WithoutSync())
	if err != nil {
		t.Fatal(err)
	}

	safe, err := vault.New(t.Context(), database, password, 1)

	err = errors.Join(err, database.Close())
	if err != nil {
		t.Fatal(err)
	}

	return safe
}

func TestAVaultOpensAfterARestartWithTheSamePassword(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "bot.db")

	sealed, err := vaultOf(t, path, password).Seal(use, secret)
	if err != nil || strings.Contains(sealed, secret) {
		t.Fatalf("Seal() = %q, %v", sealed, err)
	}

	tests := []struct {
		name, password, use, sealed string
		want                        error
	}{
		{"the same", password, use, sealed, nil},
		{"another password", password + "!", use, sealed, vault.ErrSealed},
		{"another use", password, "pond key", sealed, vault.ErrSealed},
		{"not sealed", password, use, secret, vault.ErrSealed},
		{"nothing", password, use, "", vault.ErrSealed},
	}

	for _, test := range tests {
		got, err := vaultOf(t, path, test.password).Open(test.use, test.sealed)
		if !errors.Is(err, test.want) || (err == nil) != (got == secret) {
			t.Errorf("%s: Open() = %q, %v, want %v", test.name, got, err, test.want)
		}
	}
}

func TestABotWithoutAPasswordHasNoVault(t *testing.T) {
	t.Parallel()

	if vaultOf(t, filepath.Join(t.TempDir(), "bot.db"), "") != nil {
		t.Error("there is a vault that anybody could open")
	}
}
