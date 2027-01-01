# Running

Give the bot an account on each platform it runs on: [pair](pairing.md) it with
WhatsApp, or create its user on [Discord](discord.md) or
[Telegram](telegram.md). The community, the team, the assistant, the bouncer,
the helpdesk, the lighthouse and the jukebox bot run on Discord and the others
on WhatsApp, unless [`BOTKIT_PLATFORMS`](configuration.md#shared-by-the-bots)
says otherwise. Then start it:

```bash
mise exec -- bin/botkit-community run
mise exec -- bin/botkit-team run
mise exec -- bin/botkit-assistant run
mise exec -- bin/botkit-bouncer run
mise exec -- bin/botkit-helpdesk run
mise exec -- bin/botkit-lighthouse run
mise exec -- bin/botkit-jukebox run
mise exec -- bin/botkit-azumi run
mise exec -- bin/botkit-flow run
mise exec -- bin/botkit-latex run
```

`run` is the default subcommand. The `mise run dev:<bot>` tasks, such as
`mise run dev:community`, run the source tree instead of the binary. A binary
started without mise does not read `.env`; see
[configuration](configuration.md).

The latex bot runs `typst` and `prlimit`. It looks `typst` up on `PATH` unless
`LATEX_TYPST_BIN` names the binary ([configuration](configuration.md)), and it
exits at start when it cannot find it. `mise install` provides `typst`; the
[README](../readme.md#install) lists what else the bot needs. Install `prlimit`
with the operating system's util-linux package.

Run one bot process for each `BOTKIT_STORE_PATH`. The flow bot's per-user lock
lives in the process, and WhatsApp ends a session that a second process connects
with the same keys. The operator commands below are the exception: they run in a
second process, beside the running bot.

## Operator commands

`user`, `group`, and `handoff` change the bot's database while the bot runs. The
latex bot has `user` and `group` ([latex bot](latex-bot.md#access)); the flow
bot has `handoff` ([flow bot](flow-bot.md#fallbacks-and-hand-off)). Each prints
what it did and exits with status 0, 1 when it fails, or 2 for bad arguments.
Every bot with a website also has `sign-in`, which prints
[a link that signs in](configuration.md#website) and opens no database.

The others open an existing database only. When `BOTKIT_STORE_PATH`, or the
default `botkit.db` in the current directory, names no file, the command fails
with `store does not exist` and the path, and creates nothing. Run them in the
bot's working directory or with the bot's environment. For the shipped unit:

```bash
sudo -u botkit sh -c 'cd /var/lib/botkit-latex && set -a && . /etc/botkit/latex.env && botkit-latex user list'
```

## Report

```bash
bot report      # the last 6 hours
bot report 48h  # up to 336h
```

The website shows the same on the page **Report**, for the last hour up to the
last 14 days, and says what to do about each problem.

The report begins with what needs a look: crashes, messages the bot took and
never finished, failed or slow answers, errors, and time without a connection.
Then come the messages, the calls to the model with their cost, the connection,
a line for each build that ran, and the warnings and errors with how often each
came.

The bot keeps this record in its database for 14 days, across restarts and
updates. It holds the log from level `info` up and the times of each message the
bot took. It leaves out what people wrote, who wrote it and in which chat, and
hides numbers of eight digits or more.

The errors that need a look leave out those that a lost connection explains: the
ones from 4 minutes before the bot noticed the loss until it was connected
again. The list of warnings and errors still holds them, and the time without a
connection has its own line.

A message counts as never finished when the bot stopped before the end of its
answer, or 10 minutes after the bot took it.

## Alerts

A bot with [a website](configuration.md#website) can tell you when something is
wrong. On its website, open **Features**, then **Alerts**, press **Turn on** and
follow the steps there. They set up [ntfy](https://ntfy.sh), a free app for
Android and iPhone. To get mails instead, use
[an alert service](#alert-service).

| Alert            | When                                                                               |
| ---------------- | ---------------------------------------------------------------------------------- |
| is not connected | The bot runs, and has had no connection for 5 minutes.                             |
| is down          | The bot has not run, or its computer has had no internet, for 15 to 45 minutes.    |
| works again      | The connection is back after one of those two.                                     |
| needs a look     | Something failed that the [report](#report) would name. At most one alert an hour. |

An alert says how many things failed and since when. It leaves out what people
wrote, who wrote it and in which chat. With ntfy, whoever knows the name that
the page shows can read the alerts, so keep it to yourself.

The alert that the bot is down waits at the service, and the bot puts it off
every 30 minutes. This takes 48 of the 250 messages that ntfy.sh accepts from
one address in a day, so at most five bots can share an address. To use a server
of your own, set [`BOTKIT_ALERTS_URL`](configuration.md#website).

### Alert service

With several bots, or bots beside other services, use
[status.rising.sh](https://github.com/risinghq/status.rising.sh). It is a small
service for Cloudflare Workers that you deploy on your own domain. It mails you
once for each cause: when a computer goes down, all its bots are in one mail.

Set these in each bot. The alerts are then on, and you install nothing:

| Setting               | Value                                                                       |
| --------------------- | --------------------------------------------------------------------------- |
| `BOTKIT_ALERTS_URL`   | The address of the service, such as `https://alerts.example.org`.           |
| `BOTKIT_ALERTS_TOKEN` | The token that the service gave your bots.                                  |
| `BOTKIT_ALERTS_HOST`  | A name for the computer. All services on it must give the service the same. |

The bot reports every minute that it runs, whether it is connected, whether its
last three answers or more all failed, and how many things failed in the last
day. The service decides
[what becomes a mail](https://github.com/risinghq/status.rising.sh/blob/master/docs/incidents.md),
so the table above does not apply. To see that the mail reaches you, open
**Features**, then **Alerts**, and press **Send a test**.

If a bot already sends alerts to the ntfy app, first press **Turn off** on its
page. Otherwise the app says once that the bot is down.

## Shutdown and logs

The bot stops on SIGINT and SIGTERM. It first finishes the answers it owes, for
up to 60 seconds. Then it cancels what still runs and waits up to 10 seconds for
it to return. A second signal ends it at once. A service manager must allow it
80 seconds.

On WhatsApp, a message that arrives while the bot stops or is down reaches it
after the next start.

The bot saves each message it takes and forgets it once it is done with it.
After a crash, or a stop that cut answers off, the next start takes up what is
left, one message at a time:

- It tries each message once more. If the bot stops again before the answer is
  out, the message is given up, with an error in the log.
- It gives up on a message older than a day.
- When the crash came just after the answer, people get the answer twice.
- A pressed button is not saved, nor is a message that a feature such as `spam`
  had not checked yet.

The bot reconnects on its own after a temporary disconnect.

Logs are text records on stderr. `BOTKIT_LOG_LEVEL` sets their level.

## Service manager

Two tasks install the bots as services. As root, or with `PREFIX` and `UNIT_DIR`
set to writable directories:

```bash
mise run install:bin     # bin/botkit-* into $PREFIX/bin, default /usr/local/bin
mise run install:units   # contrib/systemd/*.service into $UNIT_DIR, default /etc/systemd/system
```

To run a bot on a server in a container, see [deploying a bot](deploy.md).

[`contrib/systemd`](../contrib/systemd) holds one unit for each bot. Each runs
`/usr/local/bin/botkit-<bot> run` as the `botkit` user, which must exist, with
`WorkingDirectory=/var/lib/botkit-<bot>` that systemd creates through
`StateDirectory=`, and `EnvironmentFile=/etc/botkit/<bot>.env`. Create the
environment file. On Discord, the community and the team bot need only
`DISCORD_TOKEN` in it. On Telegram, a bot needs `TELEGRAM_TOKEN`, and
`BOTKIT_PLATFORMS=telegram`. A file that holds a token must be readable by root
alone. A bot on WhatsApp must [pair](pairing.md) as the `botkit` user, from the
working directory and with the unit's environment file, so the session lands in
the database that the service opens. The shell inside the quotes loads the file,
because `sudo` does not pass your environment on. Then enable the unit:

```bash
sudo install -d -o botkit /var/lib/botkit-latex
sudo -u botkit sh -c 'cd /var/lib/botkit-latex && set -a && . /etc/botkit/latex.env && botkit-latex pair'
sudo systemctl enable --now botkit-latex
```

The default `BOTKIT_STORE_PATH` and `FLOW_VOUCHER_DIR` are relative, so they
land in `WorkingDirectory`. Make `prlimit` available on the service's `PATH`. A
mise shim for `typst` fails with "config files are not trusted" when the service
runs with another `HOME`, so set `LATEX_TYPST_BIN` in the environment file to
the path of the `typst` binary itself.

## Exit statuses

| Status | Meaning                                                                |
| ------ | ---------------------------------------------------------------------- |
| 0      | The process stopped after SIGINT or SIGTERM, or the command completed. |
| 1      | Configuration, database, connection, pairing, or application failure.  |
| 2      | An unknown subcommand, flag, or positional argument.                   |
| 78     | The session ended and needs the operator.                              |

Status 78 means the session ended for one of these reasons. The error log names
it and says what to do.

| Reason       | Cause                                                                                                      | Remedy                                 |
| ------------ | ---------------------------------------------------------------------------------------------------------- | -------------------------------------- |
| `not_paired` | WhatsApp: the store holds no device. Discord and Telegram: the token is empty.                             | Run `pair`, or set the token.          |
| `logged_out` | WhatsApp: the device was unlinked from the account. Discord and Telegram: the token is wrong or was reset. | Run `pair`, or copy a new token.       |
| `replaced`   | WhatsApp: another process uses this session. Telegram: another process or a webhook uses the token.        | Stop the other process, then start.    |
| `banned`     | WhatsApp banned the account for now.                                                                       | Start after the ban expires.           |
| `outdated`   | The service rejected this client version.                                                                  | Update the bot.                        |
| `refused`    | The service refused the connection otherwise. On Discord, most often an intent that is off.                | Follow the log line, then start again. |

`RestartPreventExitStatus=78` keeps systemd from restarting a bot that only the
operator can fix.

A bot with [a website](configuration.md#website) does not exit with status 78.
It stops answering, keeps its website up, and shows the remedy there. The
operator [links a WhatsApp account](pairing.md#from-the-website) on that page,
or solves the cause and presses "Connect again". The bot then starts its session
again in the same process. A new token or client version still needs a restart
of the process.

A bot on several platforms keeps running while one of them has a session. It
logs the same reason and remedy for the one that ended, at level `error`, and
leaves it out. Without a website, fix it, then restart the bot. The last session
to end counts as the end of a bot on one platform.
