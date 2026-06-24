# getimapunread

CLI tool for AI agents to retrieve unread email via IMAP with JSON-formatted results.

Connects to one or more IMAP accounts using app passwords (no OAuth), fetches up to 50 unread messages from INBOX, and returns structured JSON — including errors — so agents can always parse the output.

## Install

```sh
go install github.com/btafoya/getimapunread@latest
```

Or build from source:

```sh
git clone https://github.com/btafoya/getimapunread
cd getimapunread
go build -o getimapunread .
```

## Configuration

Create `~/.config/getimapunread/config.toml`:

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

`port` defaults to 993 (IMAPS) if omitted.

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
