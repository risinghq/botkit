// Package azumi is a bot that a group talks to by tagging it. It answers with
// Claude, and everything else it does, it does because someone asked for it in
// their own words. So it has no commands, and its operator runs it from its
// website.
package azumi

import (
	"github.com/risinghq/botkit"
	"github.com/risinghq/botkit/discord"
	"github.com/risinghq/botkit/features/dollar"
	"github.com/risinghq/botkit/features/memory"
	"github.com/risinghq/botkit/features/notion"
	"github.com/risinghq/botkit/features/sheets"
	"github.com/risinghq/botkit/features/tables"
	"github.com/risinghq/botkit/features/tone"
	"github.com/risinghq/botkit/features/web"
	"github.com/risinghq/botkit/messaging"
	"github.com/risinghq/botkit/module"
	"github.com/risinghq/botkit/telegram"
	"github.com/risinghq/botkit/whatsapp"
)

// Bot describes the bot.
func Bot() botkit.Bot {
	return botkit.Bot{
		Name:        "azumi",
		Platforms:   []messaging.Platform{whatsapp.Platform(), discord.Platform(), telegram.Platform()},
		Modules:     []module.New{newAnswers, tone.New, memory.New, tables.New, dollar.New, notion.New, sheets.ByLink, web.New},
		Commands:    []string{},
		OwnLimits:   true,
		Site:        true,
		Subcommands: []messaging.Subcommand{reviewSubcommand()},
		Groups: []module.Group{
			{Title: "Conversation", Features: []string{limitsFeature, quotedFeature, portraitsFeature, "tone", reactionsFeature, hearingFeature, voiceFeature, joiningFeature}},
			{Title: "Everyday help", Features: []string{"memory", checklistFeature, remindersFeature, pollsFeature, "dollar"}},
			{Title: "The web and files", Features: []string{"web", searchFeature, filesFeature, videosFeature, "tables", layoutsFeature, screenshotsFeature, "notion", "sheets", githubFeature}},
			{Title: titleStickers, Features: []string{makingFeature, soundFeature, sendingFeature, collectingFeature, namesFeature}},
			{Title: "Groups", Features: []string{summariesFeature, removalsFeature, leaderboardFeature}},
			{Title: "Running the bot", Features: []string{usageFeature, supportersFeature, roadmapFeature}},
		},
	}
}
