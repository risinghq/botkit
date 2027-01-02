# The azumi bot

[`cmd/azumi`](../cmd/azumi/main.go) is a bot that a group talks to by tagging
it. It answers with Claude. It has no commands: people ask in their own words,
and its operator runs it from [its website](#the-website).

It is a product of its own, not a list of [ready modules](../features). Its code
is in [`internal/azumi`](../internal/azumi).

## Start it

It runs on WhatsApp unless `BOTKIT_PLATFORMS` says otherwise. It needs an
[API key for Claude](https://platform.claude.com/settings/keys):

```bash
AZUMI_API_KEY=... mise exec -- bin/botkit-azumi run
```

To run it on a server, see [deploying a bot](deploy.md).

With [its website](#the-website) on, it also starts without the key and asks for
it there. Most of the settings below are on the website too
([how](configuration.md#settings-on-the-website)).

| Variable                      | Default                              | Meaning                                                                                                              |
| ----------------------------- | ------------------------------------ | -------------------------------------------------------------------------------------------------------------------- |
| `AZUMI_API_KEY`               | none                                 | Key of the Claude API. Without a website, the bot does not start without it.                                         |
| `AZUMI_API_URL`               | `https://api.anthropic.com`          | Address of the API.                                                                                                  |
| `AZUMI_MODEL`                 | `claude-haiku-5-5`                   | Model that answers.                                                                                                  |
| `AZUMI_TIME_ZONE`             | `UTC`                                | Time zone of the group, such as `America/Lima`.                                                                      |
| `AZUMI_PER_MINUTE`            | `1`                                  | Messages a minute that each person gets answered, at least 1.                                                        |
| `AZUMI_PER_MINUTE_GROUP`      | `20`                                 | Messages a minute that all of a group gets answered together. `0` is no limit.                                       |
| `AZUMI_CENTS_PER_DAY`         | `0`                                  | US cents that the bot may [spend on models in a day](#limits). `0` is no limit.                                      |
| `AZUMI_DIRECT_CHATS`          | `false`                              | Answer in private chats too, without a tag.                                                                          |
| `AZUMI_TIMEOUT`               | `3m`                                 | Longest time for one answer, at least 1s.                                                                            |
| `AZUMI_VOICES`                | `alloy,echo,fable,onyx,nova,shimmer` | Voices that people can ask for, by the names of the speech server.                                                   |
| `AZUMI_PER_MINUTE_SUPPORTERS` | `5`                                  | Messages a minute that a [supporter](#supporters-and-the-roadmap) gets answered. Never less than `AZUMI_PER_MINUTE`. |
| `AZUMI_CHIP_IN`               | none                                 | What the bot says to someone who wants to help, such as a link.                                                      |
| `AZUMI_STICKERS`              | none                                 | Folder with a [library of stickers](#the-library).                                                                   |
| `AZUMI_GITHUB_API_URL`        | `https://api.github.com`             | Address of the API of GitHub.                                                                                        |
| `GITHUB_APP_ID`               | none                                 | Number of the [GitHub App](assistant-bot.md#a-github-app) that the bot can act as.                                   |
| `GITHUB_APP_KEY`              | none                                 | Path of its private key. Set both or neither.                                                                        |
| `AZUMI_BOARD_URL`             | none                                 | Address of a [public vote](#the-leaderboard) that your project takes part in.                                        |
| `AZUMI_BOARD_PROJECT`         | none                                 | The `slug` of your project there. Set both or neither.                                                               |
| `AZUMI_BOARD_VOTE_URL`        | none                                 | Where people vote for it.                                                                                            |
| `AZUMI_BOARD_CUT_AFTER`       | none                                 | CSS selector of the last element that a picture of the board shows.                                                  |

The settings [shared by the bots](configuration.md#shared-by-the-bots) apply
too, except `BOTKIT_RATE_LIMIT_*`: this bot has limits of its own. Set
`BOTKIT_CHATS=website` to
[choose its groups](configuration.md#limit-the-bot-to-some-chats) by name on its
website.

## When it answers

- In a group, it answers a message that tags it or replies to it. It ignores the
  rest, except where the operator lets it [join in](#joining-in).
- Anyone can ask it to leave them alone. It then answers that person only when
  they tag it, and not when they reply to it, in every group. They undo it by
  tagging the bot and asking.
- It ignores private chats unless `AZUMI_DIRECT_CHATS` is `true`.
- It knows people by the name they set. On WhatsApp, someone whose name did not
  arrive gets the first word of their name in the contacts of the account, which
  the bot may then write in the group.
- On WhatsApp, an answer in a group is a reply to the message, so it is clear
  who it is for. It notifies the person who asked, and their message shows as
  read.
- It sends an answer of several sentences as up to three short messages. Only
  the first one is a reply.
- The log names each message for the bot that it left unanswered, with the
  reason. One that it ignores, such as a sticker, also has its kind.
- When someone edits a message within 15 minutes to tag the bot, it answers the
  new version. It ignores edits of messages it already answered.
- It answers a picture sent as a reply to it, even without text. It ignores a
  sticker sent that way.

It sees the picture or sticker of the message, or else that of the message it
replies to. It hears [voice messages](#voice-messages), and does not watch
videos: of a YouTube video it reads [the captions](#youtube). When it searched
the web, the links it used come after the answer.

It also tells the author some things with a reaction on their message, or with a
text where the chat service refuses the emoji:

| Reaction | Meaning                                                                |
| -------- | ---------------------------------------------------------------------- |
| 👀       | The answer takes longer than 4 seconds. It goes when the answer comes. |
| ⏳       | The person or the group is over its [limit](#limits).                  |
| 😴       | The bot has spent what it may today.                                   |
| ⚠️       | The answer failed. Ask again.                                          |
| ✅       | It forgot the conversation after `/reset`.                             |

### Voice messages

Set [`BOTKIT_TRANSCRIBE_URL`](configuration.md#transcription) to have the bot
hear them. There are two ways to ask with one:

- Reply to a message of the bot with a voice message. A voice message cannot tag
  anyone, so the bot ignores one that replies to nothing.
- Reply to anyone's voice message, tag the bot and write what you want to know.

In a private chat that the bot answers, any voice message works.

The bot sends no other recording to that server. It reads about the first ten
minutes, of up to 25 MB, and answers in text unless someone asks for a voice
note. The words stay in the conversation, as those of a written question do.

## Limits

Each person gets `AZUMI_PER_MINUTE` messages a minute answered, across all
chats. A supporter gets `AZUMI_PER_MINUTE_SUPPORTERS`. The operator can give one
person another limit, which comes before both. All of a group together gets
`AZUMI_PER_MINUTE_GROUP`.

Over a limit, the bot reacts ⏳ to the first message of a person in a minute and
ignores the rest.

Set `AZUMI_CENTS_PER_DAY` to stop the bot for the day once the models have cost
that much. It then reacts 😴 and does not join in until midnight in
`AZUMI_TIME_ZONE`. Reminders and summaries go on, and add to the cost. Answers
already on their way can take it a little over.

## The conversation

A chat has one conversation. The bot reads its last 10 to 20 questions and
answers: at 21 it drops all but the last 10. After six hours in which nobody
asked it anything, it starts a new conversation. Anyone starts over sooner by
tagging the bot with `/reset`.

People can go on asking about the last picture of the chat for 30 minutes. The
bot keeps that picture only in memory, so a restart or a `/reset` ends it too.
Each of those questions sends the picture to the model again.

When someone tags the bot in a group, it also reads what people wrote there just
before, so "which one is better?" needs no reply to a message, and neither does
a tag without text. It reads up to 30 messages of the last hour, each cut at 300
characters. A picture, a sticker, a video or a voice message among them shows
only that there was one. To ask about it, reply to it and tag the bot.

The bot keeps those messages only in memory, and a restart or a `/reset` ends
them. The model gets them with a question and at no other time. They are not in
the conversation or under **Answers**, though an answer can repeat what they
say.

## Review the answers

Open **Answers** on the website. It shows each question with its answer, the
newest first. **Needs a look** keeps only the marked ones. A terminal shows them
too:

```bash
docker compose exec bot bot answers      # the last 6 hours
docker compose exec bot bot answers 48h  # up to 336h
```

Both show the tools the bot used, the time it took, its cost, the version of the
[rules](#change-how-it-writes), the model and the build. A mark, or a line with
`!` in the terminal, means that an answer failed, had a tool refuse, took 20
seconds or more, or is longer than 400 characters.
[`bot report`](running.md#report) covers the bot as a whole.

The bot keeps questions and answers for 14 days, and tells whoever asks that the
operator can read them. `/reset` and deleting the chat delete them at once.
Forgetting a memory does not: the question that made it stays until then. What
the bot says when it joins in on its own is not kept here.

## Change how it writes

Open **Features**, then **rules**, and press **Add a version**. The form starts
with the rules in use: how long an answer is, its tone and its words. The next
answer follows the new version, without a restart.

- **Use** goes back to an earlier version, or to the one built into the bot.
  Only the built-in one changes with an update.
- **Edit as new** starts from any version. A saved version never changes, so an
  answer always names the text it followed.
- A version has at most 10,000 characters. The one in use cannot be deleted.
- What the bot does when someone is in danger, what it keeps private and how it
  uses its features hold in every version. They are in
  [`rules.go`](../internal/azumi/rules.go).

The rules hold in every chat. For one chat, choose a tone.

### Compare two versions

1. Under **rules**, press **Compare** on a version. It and the one in use each
   write about half of the answers.
2. Under **Answers**, press **Good** or **Bad** on each answer. Until then its
   details do not say which version wrote it.
3. Read **How the versions did** under **rules**, and press **Use** on the
   better one. That ends the comparison.

The question decides the version, not the chat or the person. Both versions
write in the same conversation, and each sees what the other said. With fewer
than 30 marked answers for each version, a difference can be chance. To compare
versions without people, run the [trials](../.github/contributing.md).

## What it keeps and does

People ask for all of these in their own words:

- **Memory.** It remembers facts about each person and about the chat
  ([who sees and changes them](assistant-bot.md#memories)).
- **Profile pictures.** In a WhatsApp group, it looks at the picture of someone
  that a question is about. It sends that picture to Claude and keeps none. It
  sees what that person shows to the account of the bot, which can be more than
  they show to the group.
- **Tone.** It sounds the way a chat chose, such as "informal, with dry humour",
  until someone changes it. In a group, only those who manage it can.
- **Checklist.** A chat has one list. Anyone adds to it, completes and reopens
  items, and removes them.
- **Reminders.** A person has one in each chat, for a time or again and again,
  every 5 minutes or more. When it is due, the bot carries it out with all that
  it can do, and says the result in the chat. Only its owner cancels it.
- **Reactions.** It reacts to the message that asks, or to the one that message
  replies to.
- **Usage report.** It says how many tokens it used and about what they cost,
  today, in the last 7 days, and in all. It counts the characters it spoke and
  the stickers it drew, but not what those cost.
- **Stickers.** It sends one of [those it keeps](#stickers), or makes one.
- **The web.** It reads the pages that people link, and searches Wikipedia and
  your news feeds. It goes to the search of Claude, which costs a cent each
  time, when those have too little ([settings](assistant-bot.md#web-search)).
- **Files.** It sends a picture, a video, a recording or a document
  [from the web](#files-and-voice-notes).
- **Voice notes.** It says something aloud.
- **Polls.** It asks the chat to vote, with 2 to 12 options.
- **Tables and charts.** It sends a long list, a comparison or numbers as a
  picture ([what fits in one](assistant-bot.md#tables-and-charts)).
- **Layouts.** It draws a timetable, a diagram or a card as a picture.
- **Screenshots.** It sends a picture of [a web page](#layouts-and-screenshots).
- **YouTube.** It finds a video, says what is in it, or sends it, its audio or a
  sticker of it ([how](#youtube)).
- **Dollar.** It says what a dollar costs in Peru: the official rate of SUNAT,
  and the best exchange houses of [perexchange](https://perexchange.vercel.app).
- **Notion.** It searches, reads and writes the pages that a chat shared with
  it. People connect their chat with a link that the bot makes
  ([how to set it up](notion-and-sheets.md#notion)).
- **Google Sheets.** It reads a public sheet from its link. It also reads, adds
  to and changes
  [those shared with its account](notion-and-sheets.md#google-sheets).
- **GitHub.** It looks up repositories and issues. It also opens issues,
  comments, commits files and publishes websites, as far as the operator
  [allows it](#github).
- **Supporters and the roadmap.** It says who helps to run it and what gets
  built next. Supporters [vote and suggest](#supporters-and-the-roadmap).
- **Leaderboard.** It says how your project stands in
  [a public vote](#the-leaderboard).

The operator can also have it send [summaries](#summaries) of a group,
[join in](#joining-in) without a tag, and tell a group when the standing in the
vote changes.

A reminder that comes due while the bot is stopped runs when it starts again.
One that runs once is tried up to 3 times, 10 minutes apart, unless the bot
already did something before it failed.

## Stickers

The bot keeps every sticker that people send in its groups, and in private chats
when `AZUMI_DIRECT_CHATS` is `true`. All chats share them. It says nothing when
it keeps one, so tell the group. Within about a minute the model looks at a new
sticker once, and gives it a name and a description. That is one paid call for
each new sticker.

It leaves out stickers of more than 2 MB and the vector animations of Telegram.
A sound of more than 1 MB stays out, and the sticker is kept without it.

The model chooses among the newest 60 and the [library](#the-library). People
ask for a new one in these ways:

- **From a message.** A picture, a GIF or a video, attached or replied to.
- **From the web.** The model searches for a file and opens its address. A page
  about one GIF, picture or sound works too: the bot takes the file that the
  page names for its preview. The file has at most 25 MB.
- **With a sound.** Up to 200 characters that it speaks, a recording from the
  web or from the chat, or the sound that a video has. Speaking needs
  [`BOTKIT_TTS_URL`](configuration.md). The silent sticker stays beside the new
  one.

All but keeping, sending and naming need `ffmpeg`.

### The library

Give a new bot stickers to start with: set `AZUMI_STICKERS` to a folder with
WebP files and this `stickers.json`.

```json
[
  {
    "picture": "stickers/red-alert.webp",
    "name": "Red alert",
    "about": "A dog looks sideways while an alarm flashes. Something went wrong."
  }
]
```

`about` says what the sticker shows and the feeling it stands for, which is what
the model picks it by. The model can always choose from all of them, and never
looks at the pictures. Each one makes every question about 40 tokens longer, and
most of those come from the cache of the API.

The bot reads the folder when it starts, and does not start when an entry is
wrong. It keeps a copy of each sticker. One that you take out of the folder
stays with the bot like those that people sent, until the operator deletes it.
Nobody renames or deletes a sticker of the library from a chat or the website.

## Files and voice notes

The bot fetches files of up to 25 MB. It converts a video so that every phone
plays it: it keeps the first 3 minutes, and makes the picture smaller until the
file has at most 16 MB. A platform that takes less, such as Discord with 10 MB,
gets a smaller one. Videos and recordings need `ffmpeg`.

A voice note has up to 4,000 characters. It needs `ffmpeg` and
[`BOTKIT_TTS_URL`](configuration.md#text-to-speech). People can ask for one of
`AZUMI_VOICES`, and for a manner of speaking. Name the voices of your server
there. The default model, `tts-1`, ignores the manner, and `gpt-4o-mini-tts`
follows it.

## Layouts and screenshots

Both need Google Chrome or Chromium on the `PATH`. The bot takes one picture at
a time, in a browser that has no logins and forgets everything after it.

The model writes the HTML of a layout. That page has no network, so all it shows
must be in the HTML. It is 720 pixels wide unless the model says otherwise, and
up to 4,000 high.

A screenshot shows the top of a page, or on request the page down to 4,000
pixels. It asks for the page in Spanish.

## YouTube

This needs `yt-dlp` on the `PATH` of the bot, and `ffmpeg` to send anything of a
video. Without `yt-dlp` the bot has none of it. Update `yt-dlp` when YouTube
starts to refuse it. The terms of YouTube forbid downloads, so switch `youtube`
off where that matters.

The bot knows what a video says from its captions. It reads up to 48,000 bytes
as they are. The model first makes notes of longer ones, one call for every
30,000 bytes, which the usage report names "reading long videos".

It also reads the description and the 20 top comments, without the names of who
wrote them. It goes by these when a video has no captions, when someone asks
what people think of it, and when a message is only its link.

It sends a video of up to 10 minutes, and the audio of one of up to an hour,
both in at most 16 MB or what the platform takes. It also makes a sticker of a
moment. Each person gets 6 of these an hour, and a restart starts the hour anew.
While it works on one, the message that asks has an ⏳.

## Supporters and the roadmap

A supporter is someone who chipped in to run the bot. The operator adds them on
[the website](#the-website), with how they helped and what their vote weighs.
The bot tells anyone who asks their names, how they helped and the note. It
never tells the weight.

To vote, a supporter needs to be known in the chats. The operator writes their
phone number, or their id on the platform, under "Who they are". A supporter
backs up to 3 open items at a time. A vote is worth 1 to 5 points. When an item
is shipped or declined, its votes are free again. A suggestion waits until the
operator approves it.

## GitHub

The operator connects one account on the `github` page of
[the website](#the-website), by its token. Use an account made for the bot: it
reads all that the token sees, and tells it to any chat that asks. The database
keeps the token encrypted with the website password. After a change of that
password, connect the account again.

Or the bot acts as a [GitHub App](assistant-bot.md#a-github-app): set
`GITHUB_APP_ID` and `GITHUB_APP_KEY`, and connect without a token. An App often
sees every private repository of an organization. So the bot reads only public
repositories and those on the operator's list, whoever asks. Each kind of change
needs a permission of the App:

| Change                               | Permission, "Read and write" |
| ------------------------------------ | ---------------------------- |
| Open issues, comment                 | Issues                       |
| Comment on pull requests             | Pull requests                |
| Commit files                         | Contents                     |
| Publish websites                     | Pages                        |
| Create repositories, change who sees | Administration               |

A new account only reads. The operator allows each kind of change on that page:

- open issues
- comment on issues and pull requests
- create repositories, and choose who sees them
- commit files
- publish websites with GitHub Pages
- let repositories be public, without which each new one is private

These hold for every change:

- It goes to a repository on the operator's list. One that the bot creates joins
  the list by itself.
- It counts for the limit of the last 24 hours, which is 10 in all chats
  together. The operator sets it from 0 to 100. A change that fails does not
  count.
- It names who asked, and in which group, where everyone who sees the repository
  can read it.
- It is in the log of the page. The log keeps the change when its chat is
  deleted, without the chat and the name.

The bot asks nobody to confirm. Anyone in the chat can ask for what is allowed,
so choose the chats where it uses GitHub when that is too many people.

A commit has up to 300 files and 40 MB, and replaces whole files. It never
overwrites a commit that someone else made at the same moment.

The bot can also put its stickers on a web page. The page takes the newest 150,
of up to 20 MB together. It counts as two changes: a commit and a publication. A
sticker that the operator deletes leaves the page the next time, but its file
stays in the repository.

GitHub publishes websites from public repositories, and from private ones only
for accounts that pay. Such a website is public either way.

## Summaries

The operator picks a group, the chat that gets its summary, and the times. The
summary says what people decided, asked and shared since the last one, and up to
4 pictures that matter follow it. The first one covers the last day, as far as
the bot kept it.

The times are five fields: minute, hour, day, month and weekday, in
`AZUMI_TIME_ZONE`. Each is `*`, a number, a range, a list or a step. Sunday is 0
or 7.

| When           | Runs                               |
| -------------- | ---------------------------------- |
| `0 9 * * *`    | Every day at 9:00.                 |
| `30 18 * * 5`  | On Fridays at 18:30.               |
| `0 9,21 * * *` | Every day at 9:00 and 21:00.       |
| `0 */6 * * *`  | At 0:00, 6:00, 12:00 and 18:00.    |
| `0 8 1 * 1`    | On the 1st and on Mondays at 8:00. |

- For this the bot reads along. In a group with a summary that is on, it keeps
  every message and picture for 14 days, tagged or not, and its own answers. It
  says so when someone asks. It does the same where it [joins in](#joining-in),
  and keeps nothing of other groups.
- Everyone in the chat that gets the summary reads what the group wrote. The
  text and pictures go to the model too.
- When nobody wrote, the summary says so. When more than 600 messages came, it
  covers the last 600 and says so.
- When one fails, the page says why, and the next one covers its time too. One
  that was due while the bot was stopped still goes out within 10 minutes.

## Joining in

In the groups that the operator picks, the bot now and then says something that
nobody asked for. It looks at what people wrote, and says something or stays
silent. These are the settings of a group:

| Setting                   | Usual         | Bounds     |
| ------------------------- | ------------- | ---------- |
| Minutes between two looks | 90            | 15 to 1440 |
| New messages it takes     | 8             | 2 to 100   |
| Quiet hours               | 23:00 to 8:00 | Any        |
| Times a day at most       | 4             | 1 to 12    |

A note says what the group is about or how to behave in it. The hours are those
of `AZUMI_TIME_ZONE`.

- It joins only a conversation whose last message is at most 25 minutes old. It
  considers each message once, and sends up to 3 short ones at a time.
- With nobody asking, it changes nothing for anyone, and reads no Notion and no
  sheets. It can look things up and send stickers, files and polls.
- For this the bot reads along, and keeps messages as it does for
  [summaries](#summaries).
- When a look fails, the page says why, and the next one covers its messages.

## Removals

In the groups that the operator picks, the bot can remove people. It has to be
an admin of the group. These are the settings of a group:

| Setting                    | Usual | Bounds   |
| -------------------------- | ----- | -------- |
| When an admin asks         | On    |          |
| On its own judgement       | Off   |          |
| Warn first                 | On    |          |
| Hours that a warning lasts | 24    | 1 to 336 |
| Removals a day at most     | 2     | 1 to 5   |

A note says what is out of line in the group.

- An admin replies to a message of the person and asks the bot to remove them.
  Naming the person is not enough. When a member who is no admin asks, the bot
  refuses. It asks for no confirmation.
- On its own judgement, the bot removes only the person it is answering, when
  they are abusive towards it. The first time it warns them. A warning does not
  count as a removal.
- It never removes an admin. On WhatsApp it removes people from that one group,
  and not from the community around it.
- The page keeps what the bot did or refused, also after the operator deletes
  the settings of the group.

## The leaderboard

The bot follows one project in one public vote. `AZUMI_BOARD_URL` is the page of
the board. The bot reads the votes from `/api/leaderboard` below it, which sends
this:

```json
{
  "updatedAt": "2027-01-31T10:00:00Z",
  "live": true,
  "projects": [{ "slug": "moss", "name": "Moss", "votes": 12 }]
}
```

`updatedAt` and `live` are optional. A project whose count is old has
`"stale": true`. Without the two settings the feature does not run, and the
website lists it as not set up.

Anyone can ask how the project stands. The groups that the operator picks also
hear it without asking. These are the settings of a group:

| Setting                        | Usual            | Bounds             |
| ------------------------------ | ---------------- | ------------------ |
| When to look                   | Every 10 minutes | A cron schedule    |
| Quiet from, to                 | 23 to 8          | Hours              |
| Times a day at most            | 6                | 1 to 48            |
| Only when the standing changed | On               |                    |
| With a picture of the board    | On               |                    |
| Language                       | Spanish          | Spanish, English   |
| Tone                           | none             | 300 characters     |
| Until                          | none             | The last day of it |

- The message has the votes, the position, and what separates the project from
  those around it. The bot calculates all of that itself. The model writes only
  the last line, and gets no figure. When that line has a figure or a link, or
  the model fails, the bot sends a line of its own.
- The standing changed when the position, the votes or the distance to the next
  place did. What changes in the quiet hours is told at the first look after
  them.
- Without Chrome, or when the picture fails, the message goes without one.
- _Send now_ asks for no change and no quiet hours. It counts for the day.

## Addresses that the model chooses

The model chooses the addresses that the bot opens. They are on the open web
only, but a page that the model read could have it open an address that carries
words of the chat. Switch `files`, `screenshots`, `sticker making` and
`sticker sound` off where that matters.

## The website

Set `BOTKIT_HTTP_ADDR` ([how](configuration.md#website)). Its address opens a
page that anyone can read: what the bot is for, what it can do now, and the
roadmap with its votes while `roadmap` is on. The page names no supporter and no
group, and has your `AZUMI_CHIP_IN`. A change shows there within ten minutes.

The operator signs in at `/dashboard`, with the password or
[a link](configuration.md#website). Overview shows what the setup still lacks,
the accounts of the bot and whether they are connected, how much it answered in
the last 14 days and where, how many memories, reminders, stickers and open
checklist items there are, and what the answers cost. Chats, Features, Move data
and Settings have a screen each. A feature that lacks a setting or a program is
listed under Features with what it needs.

The operator turns these off and on under Features:

| Feature              | While it is off                                         |
| -------------------- | ------------------------------------------------------- |
| `limits`             | Nobody has a limit.                                     |
| `quoted messages`    | The bot does not see the message someone replies to.    |
| `earlier messages`   | The bot does not see what people wrote before a tag.    |
| `profile pictures`   | The bot looks at no profile picture.                    |
| `web`                | The bot has no search of its own, and reads no links.   |
| `web search`         | The bot does not use the paid search of Claude.         |
| `memory`             | The bot neither uses nor changes what it remembers.     |
| `tone`               | The bot sounds as usual in every chat.                  |
| `checklist`          | The bot neither sees nor changes the lists.             |
| `reminders`          | Those that come due wait until it is on again.          |
| `reactions`          | The bot does not react when asked to.                   |
| `usage report`       | The bot does not say what it used. It still counts.     |
| `sticker collecting` | The bot keeps no more stickers that people send.        |
| `sticker sending`    | The bot does not send those it keeps.                   |
| `sticker making`     | The bot makes none of a file or a link.                 |
| `sticker sound`      | Every sticker is silent.                                |
| `sticker names`      | Nobody renames one by asking for it.                    |
| `files`              | The bot sends none from the web.                        |
| `listening`          | The bot hears no voice messages.                        |
| `voice notes`        | The bot does not speak.                                 |
| `polls`              | The bot asks nobody to vote.                            |
| `tables`             | The bot writes long lists and numbers as text.          |
| `layouts`            | The bot draws no timetables, diagrams or cards.         |
| `screenshots`        | The bot sends no pictures of web pages.                 |
| `youtube`            | The bot finds, reads and sends no videos of YouTube.    |
| `dollar`             | The bot looks for the exchange rate on the web.         |
| `notion`             | The bot reaches no Notion, and connects no chat.        |
| `sheets`             | The bot neither reads nor changes a Google sheet.       |
| `github`             | The bot neither reads nor changes anything on GitHub.   |
| `supporters`         | The bot does not say who helps. They keep their limit.  |
| `roadmap`            | Nobody sees it, votes or suggests.                      |
| `summaries`          | The bot sends none, and keeps no messages for them.     |
| `joining in`         | The bot speaks only when someone asks it.               |
| `removals`           | The bot removes nobody.                                 |
| `leaderboard`        | The bot neither reads the vote nor tells a group of it. |

These have a page:

- `rules` lists the versions of [how the bot writes](#change-how-it-writes).
- `limits` lists the people who wrote to the bot, with the limit and a note for
  each.
- `memory` lists what it remembers. The operator adds a fact for one chat or for
  every chat, changes one, and forgets one, those of a chat, or all.
- `tone` lists the chats that chose how the bot sounds. The operator chooses,
  changes or ends the tone of a chat.
- `reminders` lists what is planned. The operator cancels any of them.
- `usage report` shows the cost of each day, and what each model was used for.
- `sticker collecting` shows every sticker. The operator renames and deletes
  them. A deleted one comes back when someone sends it again.
- `notion` shows the connected chats and who connected them. The operator
  disconnects any, and connects chats to the workspaces of `NOTION_TOKENS`.
- `sheets` gives a sheet a name in a chat, so that people can ask for it without
  its link.
- `github` connects the account, and says what the bot may do with it, in which
  repositories and chats. It shows whether GitHub really lets the bot change
  each repository, and the last 12 changes.
- `supporters` lists who helped. The operator adds, changes and removes them.
- `roadmap` lists the suggestions, the open items with their points, and what is
  finished or declined. The operator adds items and moves them between these.
- `summaries` lists the [summaries](#summaries) with their times, when each was
  last sent and what went wrong. The operator adds, changes and deletes them.
- `joining in` lists the groups where the bot [joins in](#joining-in), whether
  it may speak now, and the last 20 things it said in them.
- `removals` lists the groups where the bot [removes people](#removals), and the
  last 20 things it did or refused, with who asked and why.
- `leaderboard` shows how the project stands in [the vote](#the-leaderboard),
  and the groups that hear of it: why the bot is silent, what it last said, and
  what went wrong.

"Move data" takes memories, checklist items, reminders and the Notion connection
of one group to another. The operator chooses the things one by one, and may
leave a copy of all but the connection, whose keys work in one group only. A
thing that does not fit stays where it is and says why: a person has one
reminder in a group, and a group has one connection. The page also lists what
never moves, such as conversations.
