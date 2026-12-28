package cli

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"github.com/risinghq/botkit/internal/bot"
	"github.com/risinghq/botkit/internal/config"
	"github.com/risinghq/botkit/internal/linking"
	"github.com/risinghq/botkit/internal/ratelimit"
	"github.com/risinghq/botkit/internal/sqlite"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
)

// errAgain ends a run that the operator wants to start again from the website.
var errAgain = errors.New("the operator starts the bot again")

// Run is the run subcommand with the environment and the logger supplied. It
// returns what the bot returned, for ExitStatus. The bot talks through what open
// returns, or through its own platforms when open is nil. Each start from the
// website builds the whole bot again, as a new process would.
func Run(ctx context.Context, cmd Command, env *config.Env, log *slog.Logger, open messaging.OpenClient) error {
	for {
		cfg, err := readSettings(cmd, env)
		if err != nil {
			return err
		}

		through := open
		if through == nil {
			through = join(cfg.links)
		}

		err = run(ctx, cfg, log, through)
		if !errors.Is(err, errAgain) {
			return err
		}

		log.InfoContext(ctx, "starting again", "why", err)
	}
}

// run builds the bot from cfg and runs it until ctx is done or the bot's
// session ends.
func run(ctx context.Context, cfg settings, log *slog.Logger, open messaging.OpenClient) (err error) {
	ready, err := prepare(ctx, cfg, log)
	if err != nil {
		return err
	}

	defer func() { err = errors.Join(err, ready.close()) }()

	client, err := open(ctx, ready.database, log)
	if err != nil {
		return fmt.Errorf("set up connection: %w", err)
	}

	return runBot(ctx, client, ready.built, ready.limiter, cfg, log)
}

type prepared struct {
	database *sql.DB
	built    module.Built
	// limiter is nil for a bot whose modules limit its users.
	limiter *ratelimit.Limiter
}

func (p prepared) close() error {
	return errors.Join(p.built.Close(), p.database.Close())
}

func prepare(ctx context.Context, cfg settings, log *slog.Logger) (prepared, error) {
	database, err := sqlite.Open(ctx, cfg.shared.Store, cfg.store...)
	if err != nil {
		return prepared{}, fmt.Errorf("open store: %w", err)
	}

	built, err := module.Build(ctx, host(cfg, database, log), cfg.setup.Modules...)
	if err != nil {
		return prepared{}, errors.Join(fmt.Errorf("set up the bot: %w", err), database.Close())
	}

	if cfg.ownLimits {
		return prepared{database: database, built: built}, nil
	}

	limiter, err := ratelimit.NewLimiter(cfg.shared.RateLimit.Requests, cfg.shared.RateLimit.Period, cfg.shared.RateLimit.Cooldown)
	if err != nil {
		return prepared{}, errors.Join(fmt.Errorf("set up rate limit: %w", err), built.Close(), database.Close())
	}

	return prepared{database: database, built: built, limiter: limiter}, nil
}

// host is what cfg and the open store give the modules.
func host(cfg settings, database *sql.DB, log *slog.Logger) module.Host {
	return module.Host{
		URL:      cfg.http.URL,
		Password: cfg.http.Password,
		Database: database,
		Log:      log,
		Prefix:   cmp.Or(cfg.setup.Prefix, defaultPrefix),
		Commands: cfg.setup.Commands,
		Speech:   cfg.setup.Speech,
		TTS:      cfg.setup.TTS,
		Site:     cfg.site,
		Env:      module.NewEnv(cfg.lookup),
		Owns: func(_ context.Context, user messaging.Address) (bool, error) {
			return slices.Contains(cfg.shared.Owners, user), nil
		},
	}
}

// runBot runs the bot, its jobs, its hooks and its website. All of them stop
// before it returns, so none uses the store after run closes it. It returns
// errAgain when the operator wants another start.
func runBot(ctx context.Context, client messaging.Transport, built module.Built, limiter *ratelimit.Limiter, cfg settings, log *slog.Logger) error {
	options := bot.Options{
		OwnMessages: cfg.shared.OwnMessages,
		AllowOnly:   cfg.shared.AllowOnly,
		Chats:       cfg.shared.Chats,
		Limiter:     limiter,
		MaxInFlight: cfg.shared.MaxInFlight,
		AfterFunc:   cfg.afterFunc,
	}
	if cfg.chosen != nil {
		options.Chosen = cfg.chosen.Has
	}

	runtime := bot.New(client, built.App, log, options)

	round, end := context.WithCancelCause(ctx)
	defer end(nil)

	desk := linking.New(round, client, func() { end(errAgain) }, log)

	stopListening, err := listen(ctx, cfg.http, requestHandler(client, built, desk, cfg, log), log)
	if err != nil {
		return err
	}

	jobCtx, stopJobs := context.WithCancel(round)
	defer stopJobs()

	waitForJobs := cfg.startJobs(jobCtx, client, built, log)

	err = runtime.Run(round)

	stopJobs()
	waitForJobs()

	ended, isOver := errors.AsType[*messaging.SessionEndedError](err)
	if isOver && cfg.site && ctx.Err() == nil {
		desk.End(ended)
		log.WarnContext(ctx, "the website stays up for the operator to connect the bot again")
		<-round.Done()

		err = ctx.Err()
	}

	stopListening()
	end(nil)
	desk.Wait()

	if ctx.Err() == nil && errors.Is(context.Cause(round), errAgain) {
		return errAgain
	}

	return err //nolint:wrapcheck // ExitStatus reads the runtime's own errors.
}
