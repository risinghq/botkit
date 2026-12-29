// Package cli is the command line every bot binary shares. A binary describes
// its bot with a [Command] and calls [Main]:
//
//	<name> [run]          run the bot
//	<name> --repl [--owner]
//	                      chat with the bot through an in-memory transport
//	<name> sign-in        print a link that signs in to the bot's website
//
// Each [Platform] of the bot adds subcommands, such as linking an account, and
// so does the bot with [Command.Subcommands].
//
// The exit status is 0 after SIGINT or SIGTERM, 78 when the bot's session ended
// and needs the operator, 1 for any other failure and 2 for bad usage.
package cli

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/risinghq/botkit/internal/chosen"
	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/internal/settings"
	"github.com/risinghq/botkit/internal/sqlite"
	"github.com/risinghq/botkit/internal/stretch"
	"github.com/risinghq/botkit/internal/vault"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// runName is the subcommand a command line without one means.
const runName = "run"

// Command is what makes one binary its bot. Everything else, from the
// subcommands to the store and the shutdown, is the same for all.
type Command struct {
	// Name is the binary's name, which its messages start with.
	Name string
	// Platforms are the messaging services the bot can run on, at least one. The
	// operator picks among them with BOTKIT_PLATFORMS; the first is the default.
	Platforms []messaging.Platform
	// Community makes the offline REPL play in a made-up community.
	Community bool
	// HTTP lets the bot answer requests with its modules' hooks. The operator turns it
	// on with BOTKIT_HTTP_ADDR.
	HTTP bool
	// Site serves the website of the bot at the same address.
	Site bool
	// Groups are as in botkit.Bot.
	Groups []module.Group
	// RateLimit is the bot's own default for the rate-limit settings, which the
	// BOTKIT_RATE_LIMIT_* keys still override. The zero value keeps the shared
	// default.
	RateLimit config.RateLimit
	// OwnLimits is as in botkit.Bot.
	OwnLimits bool
	// Subcommands are the bot's own tasks for the operator, beside run and the
	// platforms'.
	Subcommands []messaging.Subcommand
	// Store changes how every subcommand opens the store. Nil for a bot that
	// runs; tests set sqlite.WithoutSync.
	Store []sqlite.Option
	// Rounds is how often the password of the website is hashed. Zero for a bot that
	// runs; tests set 1.
	Rounds stretch.Rounds
	// StartJobs runs the jobs of built until ctx is done, and returns how to wait
	// for them. Nil runs each on its own ticker; tests run them by hand, and open
	// the pages.
	StartJobs func(ctx context.Context, client messaging.Transport, built module.Built, log *slog.Logger) (wait func())
	// AfterFunc is the timer of the questions a module asks, as bot.Options has
	// it. Nil is time.AfterFunc.
	AfterFunc func(d time.Duration, f func()) (stop func() bool)
	// Configure reads the bot's own settings from env, together with the shared
	// ones, so one error names every bad key before anything is opened.
	Configure func(env *config.Env) Setup
}

// Setup is what a bot is made of, once its settings are read.
type Setup struct {
	Modules []module.New
	// Prefix starts a command. Empty means "!".
	Prefix string
	// Commands are as in module.Host.
	Commands []string
	// Speech and TTS are the speech servers, nil where none is set.
	Speech module.Transcriber
	TTS    module.Synthesizer
}

// configuration is everything the bot reads from the environment and the website,
// beside what its Command fixes.
type configuration struct {
	shared config.Shared
	// platforms are all the bot lists, and links the ones it runs on.
	platforms messaging.Platforms
	links     []link
	store     []sqlite.Option
	rounds    stretch.Rounds
	community bool
	ownLimits bool
	name      string
	site      bool
	groups    []module.Group
	http      config.HTTP
	setup     Setup
	// chosen are the groups that the operator chooses on the website, or nil.
	chosen    *chosen.Chats
	startJobs func(context.Context, messaging.Transport, module.Built, *slog.Logger) (wait func())
	afterFunc func(time.Duration, func()) (stop func() bool)
	// env reads the settings of the modules, and knows which ones the website offers.
	env *config.Env

	// The rest comes from openStore.

	// password opens the website and the vault.
	password string
	// isFirstStart is set when this start made the password.
	isFirstStart bool
	database     *sql.DB
	// saved and vault are nil in a bot without a website.
	saved *settings.Store
	vault *vault.Vault
}

// readSettings reads env. It fails naming every bad key of the environment.
func readSettings(cmd Command, env *config.Env) (configuration, error) {
	cfg := read(cmd, env)

	err := env.Err()
	if err != nil {
		return configuration{}, fmt.Errorf("configuration: %w", err)
	}

	return cfg, nil
}

// read reads every setting of cmd from env. Callers inspect env.Err for
// malformed values.
func read(cmd Command, env *config.Env) configuration {
	defaults := config.DefaultShared()
	if cmd.RateLimit != (config.RateLimit{}) {
		defaults.RateLimit = cmd.RateLimit
	}

	if !cmd.OwnLimits {
		env.OfferRateLimit()
	}

	all := messaging.Platforms(cmd.Platforms)

	cfg := configuration{
		shared:    env.Shared(defaults, all.ParseUser, all.ParseChat),
		platforms: all,
		links:     links(all, env),
		store:     cmd.Store,
		rounds:    cmd.Rounds,
		community: cmd.Community,
		ownLimits: cmd.OwnLimits,
		groups:    cmd.Groups,
		setup:     cmd.Configure(env),
		env:       env,
		startJobs: cmd.StartJobs,
		afterFunc: cmd.AfterFunc,
	}

	if cfg.startJobs == nil {
		cfg.startJobs = startJobs
	}

	if cmd.HTTP || cmd.Site {
		cfg.http = env.HTTP(cmd.HTTP, cmd.Site)
	}

	cfg.name, cfg.site = cmd.Name, cmd.Site && cfg.http.Addr != ""

	if cfg.shared.ChatsOnWebsite {
		cfg.chosen = new(chosen.Chats)
		cfg.setup.Modules = append(slices.Clone(cfg.setup.Modules), cfg.chosen.New)

		if !cfg.site {
			env.Reject(fmt.Errorf("%s: %w: set %s, or list the chats by address", config.KeyChats, config.ErrNoWebsite, config.KeyHTTPAddr))
		}
	}

	return cfg
}

// Describe lists every setting cmd reads, shared ones included, with the
// default cmd uses for each. It reads an empty environment, where no setting
// can be malformed.
func Describe(cmd Command) []config.Entry {
	env := config.New(func(string) (string, bool) { return "", false })

	read(cmd, env)

	return env.Entries()
}

// Main runs cmd as the process: it parses the subcommand from os.Args, stops
// the bot on SIGINT and SIGTERM, and exits with the status of the subcommand. A
// second signal ends the process without waiting for the last answers.
func Main(cmd Command) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)

	status := Execute(ctx, cmd, os.Args[1:], os.Stdout)

	stop()
	os.Exit(status)
}

// Execute runs the subcommand args name, as Main does for os.Args, and returns
// the exit status. The result of an operator subcommand goes to out.
func Execute(ctx context.Context, cmd Command, args []string, out io.Writer) int {
	if len(args) > 0 && args[0] == "--repl" {
		return replCommand(ctx, cmd, args[1:])
	}

	name, rest := runName, args
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		name, rest = args[0], args[1:]
	}

	if name == runName {
		return runCommand(ctx, cmd, rest)
	}

	if name == signInName && cmd.Site {
		return signInCommand(cmd, rest, out)
	}

	all := subcommands(cmd)

	index := slices.IndexFunc(all, func(sub messaging.Subcommand) bool { return sub.Name == name })
	if index < 0 {
		fmt.Fprintf(os.Stderr, "%s: unknown command %q; want one of %s\n", cmd.Name, name, strings.Join(commandNames(cmd, all), ", "))

		return ExitUsage
	}

	return subcommandCommand(ctx, cmd, all[index], rest, out)
}

func commandNames(cmd Command, all []messaging.Subcommand) []string {
	names := []string{runName}
	if cmd.Site {
		names = append(names, signInName)
	}

	for _, sub := range all {
		names = append(names, sub.Name)
	}

	return names
}

func replCommand(ctx context.Context, cmd Command, args []string) int {
	flags := flag.NewFlagSet(cmd.Name+" --repl", flag.ContinueOnError)
	owner := flags.Bool("owner", false, "run as the configured owner")

	err := flags.Parse(args)
	if err != nil || flags.NArg() > 0 {
		return ExitUsage
	}

	_, log, err := setup(cmd)
	if err != nil {
		fmt.Fprintln(os.Stderr, cmd.Name+" REPL:", err)

		return ExitFailure
	}

	err = repl(ctx, cmd, config.FromEnviron(), log, os.Stdin, os.Stdout, replOptions{owner: *owner})
	if err != nil {
		log.ErrorContext(ctx, cmd.Name+" REPL failed", "error", err)

		return ExitStatus(ctx, err)
	}

	return ExitOK
}

func runCommand(ctx context.Context, cmd Command, args []string) int {
	flags := flag.NewFlagSet(cmd.Name+" "+runName, flag.ContinueOnError)

	err := flags.Parse(args)
	if err != nil || flags.NArg() > 0 {
		return ExitUsage
	}

	_, log, err := setup(cmd)
	if err != nil {
		fmt.Fprintln(os.Stderr, cmd.Name+":", err)

		return ExitFailure
	}

	err = Run(ctx, cmd, config.FromEnviron(), log, nil)

	status := ExitStatus(ctx, err)
	if status == ExitFailure {
		log.ErrorContext(ctx, cmd.Name+" bot failed", "error", err)
	}

	return status
}

// setup reads the environment and builds the one logger, which writes to
// stderr at BOTKIT_LOG_LEVEL.
func setup(cmd Command) (configuration, *slog.Logger, error) {
	cfg, err := readSettings(cmd, config.FromEnviron())
	if err != nil {
		return configuration{}, nil, err
	}

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.shared.LogLevel}))

	return cfg, log, nil
}
