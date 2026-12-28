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

// withPassword returns cfg with the password of its website: the one in the
// environment, or the one that the first start of the bot made beside the store.
func withPassword(cfg configuration) (configuration, error) {
	cfg.password = cfg.http.Password
	if !cfg.site || cfg.password != "" {
		return cfg, nil
	}

	path := cfg.shared.Store + passwordSuffix

	made, err := makePassword(path)
	if err == nil {
		cfg.password, cfg.isFirstStart = made, true

		return cfg, nil
	}

	if !errors.Is(err, fs.ErrExist) {
		return cfg, fmt.Errorf("make the password of the website: %w", err)
	}

	kept, err := os.ReadFile(path) // #nosec G304 -- the operator names the store.
	if err != nil {
		return cfg, fmt.Errorf("read the password of the website: %w", err)
	}

	cfg.password = strings.TrimSpace(string(kept))
	if len(cfg.password) < config.MinSecret {
		return cfg, fmt.Errorf("%s: %w: delete the file to get a new password", path, config.ErrWeakToken)
	}

	return cfg, nil
}

// makePassword fails with fs.ErrExist when path has a password.
func makePassword(path string) (string, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, onlyOwner) // #nosec G304 -- the operator names the store.
	if err != nil {
		return "", err //nolint:wrapcheck // withPassword wraps it.
	}

	password := rand.Text()
	_, err = file.WriteString(password + "\n")

	return password, errors.Join(err, file.Close())
}
