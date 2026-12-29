package azumi

import (
	"context"
	"database/sql"
	"io"
	"net/netip"
	"time"

	"github.com/risinghq/botkit"
	"github.com/risinghq/botkit/module"
)

// LocalBot is Bot, which also opens links to this machine and has no YouTube.
func LocalBot() botkit.Bot { return VideoBot("") }

// VideoBot is LocalBot with the yt-dlp at path.
func VideoBot(path string) botkit.Bot { return botIn(outside{ytdlp: path, patience: patience}) }

// EagerBot is LocalBot, which shows almost at once that it is at work.
func EagerBot() botkit.Bot { return botIn(outside{patience: time.Millisecond}) }

// PrintAnswers is what the subcommand "answers" does.
func PrintAnswers(ctx context.Context, database *sql.DB, out io.Writer, from time.Time) error {
	return printAnswers(ctx, database, out, from)
}

// ReviewedBot is Bot, which leaves its database in database.
func ReviewedBot(database **sql.DB) botkit.Bot {
	bot := Bot()
	bot.Modules[0] = func(ctx context.Context, host module.Host) (module.Module, error) {
		*database = host.Database

		return newAnswers(ctx, host)
	}

	return bot
}

func botIn(world outside) botkit.Bot {
	world.allowed = func(netip.AddrPort) bool { return true }

	bot := Bot()
	bot.Modules[0] = func(ctx context.Context, host module.Host) (module.Module, error) {
		return build(ctx, host, world)
	}

	return bot
}
