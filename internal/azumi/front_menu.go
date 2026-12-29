package azumi

// dish is something that people can ask for, in the words of a visitor. The
// feature that does it has an About too, which is for the operator.
type dish struct {
	Name, About string

	feature string
}

// menu is what the bot can do now, what people ask for most first.
func (f front) menu() []dish {
	var served []dish

	for _, one := range []dish{
		{"Lists", "One list for the group. Anyone adds to it or ticks things off.", checklistFeature},
		{"Reminders", "It writes back at the hour you say, once or every week.", remindersFeature},
		{"Web search", "It looks things up and says where it found them.", "web"},
		{titleStickers, "Send a picture, a GIF or a short video and get a sticker.", makingFeature},
		{"Voice messages", "Reply to it out loud. It listens too.", hearingFeature},
		{"Tables and charts", "Comparisons and numbers come as a picture you can read.", "tables"},
		{"Polls", "Let the group vote on where to eat.", pollsFeature},
		{"Memory", "Tell it once. It remembers for you or for the group.", "memory"},
		{"YouTube", "It finds a video, tells you what it says or sends it.", videosFeature},
		{"Summaries", "What the group talked about, in a few lines.", summariesFeature},
		{"Google Sheets", "It reads a shared sheet and fills it in.", "sheets"},
		{"The dollar in Peru", "Today's rate from SUNAT and the exchange houses.", "dollar"},
	} {
		if f.switches.On(one.feature) {
			served = append(served, one)
		}
	}

	return served
}
