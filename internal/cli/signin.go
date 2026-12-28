package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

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

	address := cfg.http.URL
	if address == "" {
		address = "http://" + cfg.http.Addr
	}

	_, err = fmt.Fprintf(out, "Open this link to sign in. It works once, for 15 minutes:\n\n%s%s\n", address, site.SignInPath(cfg.http.Password))
	if err != nil {
		return ExitFailure
	}

	return ExitOK
}
