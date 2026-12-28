package cli

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/risinghq/botkit/internal/config"
)

const (
	// passwordSuffix makes the name of the password's file from that of the store. A
	// copy of the store alone does not open what the vault keeps in it.
	passwordSuffix = ".password"
	// onlyOwner lets nobody else on the machine read the file.
	onlyOwner = 0o600
)

// sitePassword returns the password of the website: the one in the environment, or
// the one that the first start of the bot makes beside the store. It is empty for a
// bot without a website.
func sitePassword(cfg configuration) (password string, isNew bool, err error) {
	if !cfg.site || cfg.http.Password != "" {
		return cfg.http.Password, false, nil
	}

	path := cfg.shared.Store + passwordSuffix

	password, err = makePassword(path)
	if errors.Is(err, fs.ErrExist) {
		password, err = readPassword(path)

		return password, false, err
	}

	if err != nil {
		return "", false, fmt.Errorf("make the password of the website: %w", err)
	}

	return password, true, nil
}

// makePassword fails with fs.ErrExist when path has a password.
func makePassword(path string) (string, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, onlyOwner) // #nosec G304 -- the operator names the store.
	if err != nil {
		return "", err //nolint:wrapcheck // sitePassword wraps it.
	}

	password := rand.Text()
	_, err = file.WriteString(password + "\n")

	return password, errors.Join(err, file.Close())
}

func readPassword(path string) (string, error) {
	kept, err := os.ReadFile(path) // #nosec G304 -- the operator names the store.
	if err != nil {
		return "", fmt.Errorf("read the password of the website: %w", err)
	}

	password := strings.TrimSpace(string(kept))
	if len(password) < config.MinSecret {
		return "", fmt.Errorf("%s: %w: delete the file to get a new password", path, config.ErrWeakToken)
	}

	return password, nil
}
