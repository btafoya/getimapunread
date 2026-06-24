# getimapunread

[![Go Report Card](https://goreportcard.com/badge/github.com/btafoya/getimapunread)](https://goreportcard.com/report/github.com/btafoya/getimapunread)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go Version](https://img.shields.io/github/go-mod/go-version/btafoya/getimapunread)](go.mod)
[![Release](https://img.shields.io/github/v/release/btafoya/getimapunread)](https://github.com/btafoya/getimapunread/releases)

CLI tool for AI agents to retrieve unread email via IMAP with JSON-formatted results.

Connects to one or more IMAP accounts using app passwords (no OAuth), fetches up to 50 unread messages from INBOX, and returns structured JSON — including errors — so agents can always parse the output.

## Install

```sh
go install github.com/btafoya/getimapunread@latest
```

Or build and install from source:

```sh
git clone https://github.com/btafoya/getimapunread
cd getimapunread
make install          # installs to ~/.local/bin
make install-globally # installs to /usr/local/bin (requires sudo)
```

## First run

If `~/.config/getimapunread/config.toml` doesn't exist, the app will prompt you to set up your first account interactively:

```text
No config found. Let's set up your first account.

Account name (e.g. personal): personal
IMAP host (e.g. imap.gmail.com): imap.gmail.com
Port [993]:
Username / email: me@gmail.com
App password: xxxx xxxx xxxx xxxx

Config written to /home/you/.config/getimapunread/config.toml
```

The config is created with permissions `0600`. To add more accounts afterwards, edit the file directly.

## Configuration

`~/.config/getimapunread/config.toml` supports multiple named accounts:

```toml
[accounts.personal]
host = "imap.gmail.com"
port = 993
user = "you@gmail.com"
pass = "your-app-password"

[accounts.work]
host = "imap.fastmail.com"
port = 993
user = "you@work.com"
pass = "your-app-password"
```

`port` defaults to 993 if omitted.

See [`config-example.toml`](config-example.toml) for a copy-paste starting point.

### Gmail app passwords

1. Enable 2-Step Verification on your Google account
2. Go to **Google Account → Security → App passwords**
3. Generate a password for "Mail" and paste it as `pass`

### Fastmail app passwords

Go to **Settings → Privacy & Security → Passwords → App Passwords** and generate one with IMAP access.

## Usage

```sh
getimapunread <account-name>
```

```sh
getimapunread personal
getimapunread work
```

## Output

Always valid JSON on stdout. Agents should branch on `status`.

**Success:**

```json
{
  "status": "ok",
  "account": "personal",
  "messages": [
    {
      "from_name": "Alice",
      "from_email": "alice@example.com",
      "date": "2026-06-24T10:00:00Z",
      "subject": "Hello"
    }
  ]
}
```

**No unread messages:**

```json
{
  "status": "ok",
  "account": "personal",
  "messages": []
}
```

**Error:**

```json
{
  "status": "error",
  "account": "personal",
  "messages": [],
  "error": "login: [AUTH] Invalid credentials"
}
```

## Notes

- Read-only: no flags are modified, messages remain unread
- Returns the 50 oldest unread messages when there are more than 50
- Fetches envelope headers only (no body transfer) — fast even on large mailboxes
- All IMAP connections use TLS on port 993

## License

MIT — see [LICENSE](LICENSE).

## About the Author

**Brian Tafoya** — Senior Software Engineer | Systems Architect | Project Manager

Results-driven Senior Software Engineer with over 30 years of experience architecting, developing, and maintaining robust, scalable systems. Proven expertise across full-stack web development, multiple programming languages, and both Linux and Microsoft ecosystems, including development with .NET and administration of Windows Server environments. Extensive background in systems and network administration, with a strong focus on security, performance, and operational reliability. A veteran of the Internet industry since 1993, delivering end-to-end solutions to complex technical challenges with precision and efficiency.

[github.com/btafoya](https://github.com/btafoya/) · [briantafoya.com](https://briantafoya.com/) - [tafoyaventures.com](https://tafoyaventures.com/)

## Acknowledgements

Built on these open source libraries:

- [emersion/go-imap](https://github.com/emersion/go-imap) — IMAP client library for Go (MIT)
- [emersion/go-message](https://github.com/emersion/go-message) — internet message parsing (MIT)
- [emersion/go-sasl](https://github.com/emersion/go-sasl) — SASL authentication (MIT)
- [BurntSushi/toml](https://github.com/BurntSushi/toml) — TOML config parsing (MIT)
