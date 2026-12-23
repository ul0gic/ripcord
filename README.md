# Ripcord

[![CI](https://github.com/ul0gic/ripcord/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/ul0gic/ripcord/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/ul0gic/ripcord)](https://github.com/ul0gic/ripcord/releases/latest)

Ripcord exports text messages from one Discord channel to JSON or Markdown.
It writes the oldest message first. You can filter by author, keyword and time.

## Install

Download the [latest release](https://github.com/ul0gic/ripcord/releases/latest)
for Linux, macOS or Windows. Extract the archive and put the executable in a
directory on your `PATH`.

If you have [Go](https://go.dev/dl/), you can install Ripcord from source.

```sh
go install github.com/ul0gic/ripcord@latest
```

Run `ripcord --help` to check the installation.

## Export one author's messages

1. Set the `DISCORD_TOKEN` environment variable to your application's
   [Discord authorization value](https://docs.discord.com/developers/reference#authentication).
   Include the prefix. Ripcord does not add one.
2. In Discord, enable **Developer Mode** under **User Settings > Advanced**.
3. Right-click the channel and select **Copy Channel ID**.
4. Right-click the author and select **Copy User ID**.
5. Replace the example IDs in this command with the IDs you copied.

```sh
ripcord --channel 12345 --user 67890 --hours 24 --output messages
```

Open `messages.json` in the current directory. To include all authors, omit
`--user 67890`. Ripcord skips bots and messages without text.

Use Ripcord only where you have permission to export messages. Follow the
[Discord Developer Policy](https://support-dev.discord.com/hc/en-us/articles/8563934450327-Discord-Developer-Policy).
Discord [prohibits automation of personal accounts](https://support.discord.com/hc/en-us/articles/115002192352-Automated-User-Accounts-Self-Bots).

## Select messages

Save the 50 newest messages that contain `build` or `release` in `notes.md`.

```sh
ripcord --channel 12345 --days 7 --keyword build --keyword release --max 50 --format markdown --output notes
```

Export a fixed time range in both formats.

```sh
ripcord --channel 12345 --range "2026-01-01T00:00:00Z,2026-01-02T00:00:00Z" --format both --output archive
```

| Option | Effect |
| --- | --- |
| `--channel ID` | Select one channel. Required for each export. |
| `--hours N`, `--days N` | Look back from the current time. If you supply both, Ripcord adds them. |
| `--range START,END` | Include both RFC 3339 timestamps. This option overrides `--hours` and `--days`. |
| `--user VALUE` | Match a user ID, username or display name. Use an ID to distinguish people with the same name. |
| `--keyword TEXT` | Match text anywhere in the message. |
| `--max N` | Keep the newest N matches. The default, `0`, keeps all matches. |
| `--format FORMAT` | Select `json` (default), `markdown` (`md`) or `both`. |
| `--output PREFIX` | Set the file path without the extension. The default is `discord_<channel>_<timestamp>`. |
| `--quiet` | Show errors only. |

Specify a time range or a positive number of hours or days. Repeat `--user`
to select more authors. Repeat `--keyword` to match any listed keyword.
If you use both filters, a message must match an author and a keyword.
Matching ignores case.

Ripcord reads channel history and applies these filters locally. A search for
one author can read many messages. The terminal shows how many messages
Ripcord scanned and how many it saved.

## Read the output

`--format both --output archive` writes `archive.json` and `archive.md`.
Both files contain the same selection. Ripcord preserves URLs and emoji in
the text. It omits attachments, reactions, embeds and reply details.

```json
{
  "channel_id": "12345",
  "exported_at": "2026-01-02T00:00:00Z",
  "message_count": 1,
  "messages": [
    {
      "id": "1456255637913600000",
      "user_id": "67890",
      "username": "alex",
      "content": "The build passed.",
      "timestamp": "2026-01-01T12:00:00Z"
    }
  ]
}
```

If no messages match, `messages` is an empty array. If you used v0.1.x, read
`user_id` and `username` in place of `author.id` and `author.username`.
Read `channel_id` from the top of the export.

Use a directory you control. Ripcord replaces each file after it writes and
closes the new file. It refuses symbolic links. With `--format both`, the
JSON file remains available if the Markdown write fails.

## Store a token

To reuse the current token in other sessions, run this command in a POSIX shell.

```sh
ripcord set-token "$DISCORD_TOKEN"
```

Ripcord stores the token in `~/.discord.env` as plain text.
On Unix, the file has mode `0600` or stricter. Ripcord reads it automatically.

Ripcord uses the first nonempty value from `--token`, `DISCORD_TOKEN`,
`DISCORD_AUTH_TOKEN` and `~/.discord.env`, in that order. If you get HTTP 401,
check whether an environment variable overrides the saved token.

## Build from source

Use the Go version in [go.mod](https://github.com/ul0gic/ripcord/blob/main/go.mod)
or later. Run `make build` to create `bin/ripcord`. Use `make verify` for
`go vet`, `go test -race` and [golangci-lint](https://golangci-lint.run/).
