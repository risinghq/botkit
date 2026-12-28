package azumi

import (
	"errors"
	"time"

	"github.com/risinghq/botkit/ai"
	"github.com/risinghq/botkit/module"
)

var errNoZone = errors.New("not a time zone such as America/Lima")

// offerSettings puts on the website what an operator may want to change. The Claude
// API is at address.
func offerSettings(env *module.Env, address string) {
	env.Offer("Claude", ai.KeySetting("AZUMI_API_KEY", address), ai.ModelSetting("AZUMI_MODEL"))

	env.Offer("Answering",
		module.Setting{
			Key: "AZUMI_PER_MINUTE", Title: "Answers for each person",
			About: "How many answers a person gets in a minute.",
		},
		module.Setting{
			Key: "AZUMI_PER_MINUTE_GROUP", Title: "Answers for each group",
			About: "How many answers all of a group gets together in a minute. 0 is no limit.",
		},
		module.Setting{
			Key: "AZUMI_CENTS_PER_DAY", Title: "Most to spend in a day",
			About: "In US cents. When Claude has cost this much, the bot answers nobody until midnight. 0 is no limit.",
		},
		module.Setting{
			Key: "AZUMI_DIRECT_CHATS", Title: "Answer in private chats",
			About: "Leave it off when the bot runs on your own number, or it answers everyone who writes to you.",
		},
		module.Setting{
			Key: "AZUMI_TIME_ZONE", Title: "Time zone", Check: isZone,
			About: "The bot tells the time by it and starts each day with it, such as America/Lima.",
		},
		module.Setting{
			Key: "AZUMI_TIMEOUT", Title: "Longest wait",
			About: "When the bot gives up on an answer, such as 3m.",
		},
	)

	env.Offer("Voice messages", module.Setting{
		Key: "AZUMI_VOICES", Title: "Voices to ask for",
		About: "The voices that people can ask for, by the names the service gives them.",
	})

	env.Offer("Supporters",
		module.Setting{
			Key: "AZUMI_CHIP_IN", Title: "How to chip in",
			About: "What the bot tells people who want to help pay for it. Leave it empty to ask for nothing.",
		},
		module.Setting{
			Key: "AZUMI_PER_MINUTE_SUPPORTERS", Title: "Answers for each supporter",
			About: "How many answers a person who chipped in gets in a minute.",
		},
	)

	env.Offer("Public vote",
		module.Setting{Key: "AZUMI_BOARD_URL", Title: "Address of the leaderboard", About: "The web page that shows the votes."},
		module.Setting{Key: "AZUMI_BOARD_PROJECT", Title: "Your project", About: "Its name on the leaderboard."},
		module.Setting{Key: "AZUMI_BOARD_VOTE_URL", Title: "Address to vote at", About: "The web page where people vote for your project."},
		module.Setting{
			Key: "AZUMI_BOARD_CUT_AFTER", Title: "End of the picture",
			About: "A CSS selector. A picture of the leaderboard ends below what it finds.",
		},
	)
}

func isZone(name string) error {
	_, err := time.LoadLocation(name)
	if err != nil {
		return errNoZone
	}

	return nil
}
