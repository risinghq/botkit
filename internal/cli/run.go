package cli

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/risinghq/botkit/internal/alerts"
	"github.com/risinghq/botkit/internal/bot"
	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/internal/inbox"
	"github.com/risinghq/botkit/internal/linking"
	"github.com/risinghq/botkit/internal/ratelimit"
	"github.com/risinghq/botkit/internal/record"
	"github.com/risinghq/botkit/internal/settings"
	"github.com/risinghq/botkit/internal/sqlite"
	"github.com/risinghq/botkit/internal/vault"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// errAgain ends a round that the operator wants to start again from the website.
var errAgain = errors.New("the operator starts the bot again")

// Run is the run subcommand with the environment and the logger supplied. It
// returns what the bot returned, for ExitStatus. The bot talks through what open
// returns, or through its own platforms when open is nil. Each start from the
// website builds the whole bot again, as a new process would.
func Run(ctx context.Context, cmd Command, env *config.Env, log *slog.Logger, open messaging.OpenClient) error {
	for {
		err := round(ctx, cmd, env, log, open)
		if !errors.Is(err, errAgain) {
			return err
		}

		log.InfoContext(ctx, "starting again", "why", err)
	}
}

// round builds the bot and runs it until ctx is done, the bot's session ends or the
// operator wants another round.
func round(ctx context.Context, cmd Command, env *config.Env, log *slog.Logger, open messaging.OpenClient) (err error) {
	cfg, err := openStore(ctx, cmd, env)
	if err != nil {
		return err
	}

	ready, err := prepare(ctx, cfg, log)
	if err != nil {
		return err
	}

	defer func() {
		var failure error
		if ctx.Err() == nil && !errors.Is(err, errAgain) {
			failure = err
		}

		err = errors.Join(err, ready.close(failure))
	}()

	if open == nil {
		open = join(cfg.links)
	}

	client, err := open(ctx, cfg.database, ready.log)
	if err != nil {
		return fmt.Errorf("set up connection: %w", err)
	}

	// The link opens the website, so it stays out of the record.
	if cfg.isFirstStart {
		log.InfoContext(ctx, "open this link to set up the bot; it works once, for 15 minutes", "link", signInLink(cfg, cfg.password))
	}

	return runBot(ctx, client, ready, cfg, ready.log)
}

// openStore reads the settings of cmd: first the environment, which says where the
// store is, and then what the operator saved there on the website.
func openStore(ctx context.Context, cmd Command, env *config.Env) (configuration, error) {
	cfg, err := readSettings(cmd, env.WithSaved(nil))
	if err != nil {
		return configuration{}, err
	}

	database, err := sqlite.Open(ctx, cfg.shared.Store, cfg.store...)
	if err != nil {
		return configuration{}, fmt.Errorf("open store: %w", err)
	}

	cfg, err = fillFrom(ctx, database, cfg, cmd, env)
	if err != nil {
		return configuration{}, errors.Join(err, database.Close())
	}

	return cfg, nil
}

// fillFrom adds to cfg what the bot keeps in its store and beside it.
func fillFrom(ctx context.Context, database *sql.DB, cfg configuration, cmd Command, env *config.Env) (configuration, error) {
	password, isFirstStart, err := sitePassword(cfg)
	if err != nil {
		return configuration{}, err
	}

	safe, err := vault.New(ctx, database, password, cfg.rounds)
	if err != nil {
		return configuration{}, fmt.Errorf("open the vault: %w", err)
	}

	if cfg.site {
		cfg, err = readSaved(ctx, cmd, env, database, safe)
		if err != nil {
			return configuration{}, err
		}
	}

	cfg.database, cfg.vault = database, safe
	cfg.password, cfg.isFirstStart = password, isFirstStart

	return cfg, nil
}

func readSaved(ctx context.Context, cmd Command, env *config.Env, database *sql.DB, safe *vault.Vault) (configuration, error) {
	saved, err := settings.Open(ctx, database, safe)
	if err != nil {
		return configuration{}, fmt.Errorf("open the settings: %w", err)
	}

	values, err := saved.All(ctx)
	if err != nil {
		return configuration{}, fmt.Errorf("open the settings: %w", err)
	}

	cfg, err := readSettings(cmd, env.WithSaved(values))
	cfg.saved = saved

	return cfg, err
}

type prepared struct {
	database *sql.DB
	built    module.Built
	// limiter is nil for a bot whose modules limit its users.
	limiter *ratelimit.Limiter
	book    *record.Book
	watch   *alerts.Watch
	// log also writes to the book.
	log *slog.Logger
}

// close ends the run. failure is why the bot stopped on its own, or nil.
func (p prepared) close(failure error) error {
	err := p.built.Close()
	p.book.Close(failure)

	return errors.Join(err, p.database.Close())
}

// prepare builds the bot. It closes the store of cfg when it fails.
func prepare(ctx context.Context, cfg configuration, log *slog.Logger) (prepared, error) {
	book, err := record.Open(ctx, cfg.database, version(), log)
	if err != nil {
		return prepared{}, errors.Join(fmt.Errorf("open the record: %w", err), cfg.database.Close())
	}

	log = slog.New(book.Handler(log.Handler()))

	watch, err := alerts.Open(ctx, cfg.database, alerts.Options{
		Bot: cfg.name, Service: cfg.http.Alerts, Token: cfg.http.AlertsToken, Host: cfg.http.AlertsHost,
		Site: cfg.http.URL, Diagnose: book.Health, Log: log,
	})
	if err != nil {
		book.Close(err)

		return prepared{}, errors.Join(err, cfg.database.Close())
	}

	modules := append(slices.Clone(cfg.setup.Modules), book.Module, inbox.Module)
	if cfg.site {
		modules = append(modules, watch.Module)
	}

	built, err := module.Build(ctx, host(cfg, log), modules...)
	if err != nil {
		book.Close(err)

		return prepared{}, errors.Join(fmt.Errorf("set up the bot: %w", err), cfg.database.Close())
	}

	ready := prepared{database: cfg.database, built: built, book: book, watch: watch, log: log}
	if cfg.ownLimits {
		return ready, nil
	}

	ready.limiter, err = ratelimit.NewLimiter(cfg.shared.RateLimit.Requests, cfg.shared.RateLimit.Period, cfg.shared.RateLimit.Cooldown)
	if err != nil {
		return prepared{}, errors.Join(fmt.Errorf("set up rate limit: %w", err), ready.close(err))
	}

	return ready, nil
}

// host is what cfg gives the modules.
func host(cfg configuration, log *slog.Logger) module.Host {
	return module.Host{
		URL:      cfg.http.URL,
		Vault:    cfg.vault,
		Database: cfg.database,
		Log:      log,
		Version:  version(),
		Prefix:   cmp.Or(cfg.setup.Prefix, defaultPrefix),
		Commands: cfg.setup.Commands,
		Speech:   cfg.setup.Speech,
		TTS:      cfg.setup.TTS,
		Site:     cfg.site,
		Env:      module.EnvOf(cfg.env),
		Owns: func(_ context.Context, user messaging.Address) (bool, error) {
			return slices.Contains(cfg.shared.Owners, user), nil
		},
	}
}

// runBot runs the bot, its jobs, its hooks and its website. All of them stop
// before it returns, so none uses the store after round closes it. It returns
// errAgain when the operator wants another start.
func runBot(ctx context.Context, client messaging.Transport, ready prepared, cfg configuration, log *slog.Logger) error {
	current, end := context.WithCancelCause(ctx)
	defer end(nil)

	restart := func() { end(errAgain) }
	desks := desks{
		linking:  linking.New(current, client, restart, log),
		settings: settings.NewDesk(cfg.env, cfg.saved, restart, log),
	}

	stopListening, err := listen(ctx, cfg.http, requestHandler(client, ready.built, desks, cfg, log), log)
	if err != nil {
		return err
	}

	// The watch goes on after the session ends, to say so.
	var watching sync.WaitGroup
	if cfg.site {
		watching.Go(func() { ready.watch.Run(current) })
	}

	ended := &messaging.SessionEndedError{Remedy: "The bot connects once its settings are complete."}

	missing := settings.Missing(cfg.env)
	if len(missing) == 0 {
		err = talk(current, client, ready, cfg, log)
		ended, _ = errors.AsType[*messaging.SessionEndedError](err)
	}

	if ended != nil && cfg.site && ctx.Err() == nil {
		desks.linking.End(ended)
		log.WarnContext(ctx, "the bot does not talk; its website stays up for the operator", "why", ended.Remedy, "missing", missing)
		<-current.Done()

		err = ctx.Err()
	}

	stopListening()
	end(nil)
	desks.linking.Wait()
	watching.Wait()

	if ctx.Err() == nil && errors.Is(context.Cause(current), errAgain) {
		return errAgain
	}

	return err //nolint:wrapcheck // talk wraps its own, and the end of ctx is no failure.
}

// talk connects the bot and runs its jobs, until ctx is done or its session ends.
func talk(ctx context.Context, client messaging.Transport, ready prepared, cfg configuration, log *slog.Logger) error {
	unfinished, err := inbox.Open(ctx, ready.database, client, log)
	if err != nil {
		return fmt.Errorf("open the inbox: %w", err)
	}

	options := bot.Options{
		OwnMessages: cfg.shared.OwnMessages,
		AllowOnly:   cfg.shared.AllowOnly,
		Chats:       cfg.shared.Chats,
		Limiter:     ready.limiter,
		MaxInFlight: cfg.shared.MaxInFlight,
		AfterFunc:   cfg.afterFunc,
		Recorder:    ready.book,
		Inbox:       unfinished,
	}
	if cfg.chosen != nil {
		options.Chosen = cfg.chosen.Has
	}

	runtime := bot.New(client, ready.built.App, log, options)

	jobs, stopJobs := context.WithCancel(ctx)
	defer stopJobs()

	waitForJobs := cfg.startJobs(jobs, client, ready.built, log)

	err = runtime.Run(ctx)

	stopJobs()
	waitForJobs()

	return err //nolint:wrapcheck // ExitStatus reads the runtime's own errors.
}
