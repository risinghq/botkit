package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/internal/site"
)

// signInName is the subcommand of every bot with a website that prints a link
// which signs in.
const signInName = "sign-in"

var errNoSite = errors.New("the bot has no website")

// signInCommand needs neither the store nor the running bot: the password is all
// that the two share.
func signInCommand(cmd Command, args []string, out io.Writer) int {
	if len(args) > 0 {
		fmt.Fprintf(os.Stderr, "usage: %s %s\n", cmd.Name, signInName)

		return ExitUsage
	}

	cfg, _, err := setup(cmd)
	if err != nil {
		fmt.Fprintln(os.Stderr, cmd.Name+":", err)

		return ExitFailure
	}

	if !cfg.site {
		fmt.Fprintf(os.Stderr, "%s %s: %v: set %s\n", cmd.Name, signInName, errNoSite, config.KeyHTTPAddr)

		return ExitFailure
	}

	password, _, err := sitePassword(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s %s: %v\n", cmd.Name, signInName, err)

		return ExitFailure
	}

	_, err = fmt.Fprintf(out, "Open this link to sign in. It works once, for 15 minutes:\n\n%s\n", signInLink(cfg, password))
	if err != nil {
		return ExitFailure
	}

	return ExitOK
}

func signInLink(cfg configuration, password string) string {
	address := cfg.http.URL
	if address == "" {
		address = "http://" + cfg.http.Addr
	}

	// An address with only a port listens on every address of the machine.
	if strings.HasPrefix(cfg.http.Addr, ":") && cfg.http.URL == "" {
		address = "http://localhost" + cfg.http.Addr
	}

	return address + site.SignInPath(password, cfg.rounds)
}
