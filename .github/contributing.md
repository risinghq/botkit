# Contributing

Read [docs/architecture.md](../docs/architecture.md) for the package map and the
boundaries. [AGENTS.md](../AGENTS.md) holds the rules every change follows.

## Set up

Follow [Install](../readme.md#install) in the README. `mise install` installs
the versions pinned in [`mise.toml`](../mise.toml), including Zig and Node. Zig
is the C compiler for `go test -race`, which needs cgo, so a clean host needs no
`gcc`; Node runs oxfmt, the Markdown formatter. The latex tests also need
`prlimit` from util-linux on `PATH`.

## Tasks

| Task                         | Does                                                                          |
| ---------------------------- | ----------------------------------------------------------------------------- |
| `mise run install`           | Downloads the Go modules.                                                     |
| `mise run lint`              | Checks Go formatting and lint rules, and the Markdown.                        |
| `mise run fix`               | Formats the Go code and the documents, applies lint fixes.                    |
| `mise run test`              | Runs the tests with `-race` and Zig as the C compiler.                        |
| `mise run test:discord`      | Checks the bot in a real Discord server. See [Tests](#tests).                 |
| `mise run test:answers`      | Scores Azumi's answers. See [below](#compare-azumis-answers).                 |
| `mise run build`             | Builds each bot as `bin/botkit-<bot>`.                                        |
| `mise run check`             | Runs `lint`, `test`, `build` and each `check:` task. Changes no tracked file. |
| `mise run sql`               | Writes the Go code of the queries in the `.sql` files.                        |
| `mise run check:sql`         | Checks the queries against the tables, and the Go code against the queries.   |
| `mise run install:bin`       | Builds and installs the bots into `$PREFIX/bin`.                              |
| `mise run install:units`     | Installs the systemd units into `$UNIT_DIR`.                                  |
| `mise run env:example`       | Rewrites `.env.example` from the settings the bots read.                      |
| `mise run check:env-example` | Checks `.env.example` against the settings the bots read.                     |
| `mise run dev:community`     | Runs the community bot from source, loading `.env`.                           |
| `mise run dev:team`          | Runs the team bot from source, loading `.env`.                                |
| `mise run dev:flow`          | Runs the flow bot from source, loading `.env`.                                |
| `mise run dev:latex`         | Runs the latex bot from source, loading `.env`.                               |

`install:bin` installs into `$PREFIX/bin` (default `/usr/local/bin`) and
`install:units` into `$UNIT_DIR` (default `/etc/systemd/system`).

Run `mise run check` before you open a pull request. GitHub Actions runs
`mise run install` and `mise run check`.

## Tests

Tests run the real apps over SQLite and the in-memory transport in
`internal/bot/fake`, and never connect to a messaging service. The tests of
`internal/discord` run its real client against a local server that speaks
Discord's protocol. The latex tests run the real `typst`.

Two tasks are the exception, and `mise run check` runs neither. Each works in a
real Discord server, where it changes nothing but the channels it makes, and
deletes those when it fails too:

- `mise run test:discord`: run it after you change how the bot makes or deletes
  channels. The community bot makes channels, the check reads them back from
  Discord, and the bot deletes them.
- `mise run test:call`: run it after you change how the bot listens to a call,
  or update disgo, godave or dave-go. The bot listens to a voice channel where
  another bot speaks. A second one joins, and both speak at once. The check
  compares the sound that arrives with the sound they sent. The two speakers
  encrypt with Discord's own library, as the apps of people do. mise downloads
  it. The task runs on Linux x64 and needs `gcc` and `pkg-config`.

They need these in `.env`:

- `DISCORD_TOKEN`: the token of a bot that is in the server.
  [docs/discord.md](../docs/discord.md) says how to make one and how to invite
  it.
- `DISCORD_TEST_SERVER`: the server's ID. Use a server made for tests.
- `DISCORD_TEST_SPEAKERS`, only for `test:call`: the tokens of the two bots that
  speak, with a comma between them. They must be in the server too, and need
  View Channel, Connect and Speak.

## Compare Azumi's answers

```bash
mise run test:answers before         # on master
mise run test:answers after before   # with your change
```

Run it before and after you change Azumi's [rules](../internal/azumi/rules.go),
tools or model. It asks the real model what
[the trials](../internal/azumi/live_trials_test.go) say, and prints how often
each answer was right, next to the earlier scores, with every wrong answer. It
fails when an answer breaks a check marked `must`, such as naming a helpline to
someone in danger. The scores stay in `bin/eval`, next to a file ending in
`-said.txt` with every answer. Read it: no check hears whether an answer is
cold.

The trials also cover the tone of a group, pictures, stickers and voice
messages. The words of a voice message are given, so they do not test how well
it hears.

It needs `AZUMI_API_KEY` in `.env` and `ffmpeg`, and costs about 10 US cents.
`AZUMI_MODEL` picks another model. `AZUMI_EVAL_RUNS` is how often it runs each
trial, 3 unless you set it. The model varies, so one more or one less right
answer in a trial means nothing: run it again with more runs.

When people get a wrong answer in a real chat, add a trial for it. Make up the
words: this repository is public.

## Settings

A bot's settings come from the code that reads them. After you add or change
one, give it an explanation in
[`internal/envfile`](../internal/envfile/envfile.go), run
`mise run env:example`, and update
[docs/configuration.md](../docs/configuration.md). `mise run check:env-example`
fails while `.env.example` is out of date.

## Documentation

oxfmt formats Markdown to 80 columns, as [`.oxfmtrc.json`](../.oxfmtrc.json)
sets. `mise run fix` rewrites the files; `mise run lint` reports the ones that
differ.
