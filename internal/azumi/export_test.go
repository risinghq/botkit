package azumi

import (
	"context"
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

func botIn(world outside) botkit.Bot {
	world.allowed = func(netip.AddrPort) bool { return true }

	bot := Bot()
	bot.Modules[0] = func(ctx context.Context, host module.Host) (module.Module, error) {
		return build(ctx, host, world)
	}

	return bot
}
