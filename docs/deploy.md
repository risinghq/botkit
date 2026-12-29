# Deploying a bot

Run a bot on a server with Docker Compose. Download its two files into a folder
for the bot, and start it:

```bash
mkdir azumi && cd azumi
curl -fLO https://raw.githubusercontent.com/risinghq/botkit/master/contrib/compose/compose.yml
curl -fLO https://raw.githubusercontent.com/risinghq/botkit/master/contrib/compose/chrome.json
docker compose up -d
docker compose logs bot
```

The log of the first start has a link that signs you in to
[the website](configuration.md#website) of the bot. Open it on the same machine.
The website asks for what the bot still lacks: its WhatsApp account, its keys
and the groups it works in.

For another link, which works once and within 15 minutes:

```bash
docker compose exec bot bot sign-in
```

## Settings

Most settings are [on the website](configuration.md#settings-on-the-website).
The others go in a file named `.env` beside `compose.yml`. Apply a change with
`docker compose up -d`.

| Variable          | Default                                | Meaning                                                                                                        |
| ----------------- | -------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| `IMAGE`           | `ghcr.io/risinghq/botkit-azumi:latest` | The bot to run. `ghcr.io/risinghq/botkit-assistant:latest` is [the assistant](assistant-bot.md).               |
| `PORT`            | `8080`                                 | Port of the website on this machine. Each bot needs its own.                                                   |
| `BOTKIT_HTTP_URL` | `http://localhost:$PORT`               | Address that people open the website at.                                                                       |
| `BOTKIT_CHATS`    | `website`                              | [The chats the bot works in](configuration.md#limit-the-bot-to-some-chats). Set it to nothing for all of them. |

The file also takes every variable in [configuration](configuration.md). Write a
value without quotes. The assistant needs its `DISCORD_TOKEN` there.

The website opens on the machine itself only. To reach it from elsewhere, put a
proxy or a tunnel that adds TLS in front of the port, and set `BOTKIT_HTTP_URL`
to its address. When that starts with `https://` and the proxy sends
`X-Forwarded-Proto`, the bot moves people from `http://` to it.

## Update

```bash
docker compose pull
docker compose up -d
```

## See how it is doing

Open **Report** on the website, or run:

```bash
docker compose exec bot bot report 6h
```

[The report](running.md#report) says what went wrong in that time, also before
the last update. Its times are in UTC unless `.env` sets `TZ`, such as
`TZ=America/Lima`.

## Back up

The volume `data` keeps the database, with the session of WhatsApp, and the
password of the website. Stop the bot while you copy them:

```bash
docker compose stop
docker compose cp bot:/data ./backup
docker compose start
```

Whoever has the copy can use the WhatsApp account, so keep it private.

## Build an image

An image holds one bot of [`cmd`](../cmd), for amd64:

```bash
docker build --build-arg BOT=azumi -t botkit-azumi .
scripts/check-image.sh botkit-azumi
```

The second command starts the image on a volume of its own, signs in, runs the
programs it needs, and deletes the volume.
