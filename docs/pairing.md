# Pairing

Pairing links a bot to a WhatsApp account as a linked device. The device keys
live in the SQLite file named by `BOTKIT_STORE_PATH`. Each bot needs its own
file, so set a different path for each before pairing two bots.

## From the website

A bot with [a website](configuration.md#website) starts without an account. Sign
in, and link one under WhatsApp:

- Press "Show the code", and scan it with the phone that has the account.
- With only that phone, type the number of the account, press "Get a code to
  type", and type the code in WhatsApp.

The bot connects as soon as the phone accepts. When WhatsApp logs the bot out,
the same page links it again.

## From a terminal

Stop the bot first. Pair with a QR code:

```bash
mise exec -- bin/botkit-flow pair
```

Or request a pairing code for the account's phone number:

```bash
mise exec -- bin/botkit-flow pair --phone +51999999999
```

Use `bin/botkit-latex` for the latex bot.

On the phone, open WhatsApp, choose Settings, then Linked devices. For the QR
code, choose Link a device and scan it. For the pairing code, choose Link with
phone number and enter the printed code.

Once the phone accepts, WhatsApp expects the new device to log in, and removes a
device that does not. So `pair` stays connected until the login, then prints
`Paired as <jid>.` and exits with status 0.

The phone lists the bot as Chrome on Mac OS. WhatsApp stores that name when the
device is linked, so a bot paired under another name keeps it until you unlink
it and pair again.

## Refusals

`pair` refuses, with exit status 1, when:

- stdin or stdout is not a terminal.
- `--phone` is not `+` followed by 7 to 15 digits.
- the store already holds a device.
- the code expires unused, or WhatsApp ends the pairing.
- the new device does not log in within a minute, or WhatsApp refuses it.

With no device in its store and no website, `run` exits with status 78, or runs
without WhatsApp when the bot has [another platform](running.md#exit-statuses).
When WhatsApp logs the device out, the store deletes the device, so the same
file can be paired again.
