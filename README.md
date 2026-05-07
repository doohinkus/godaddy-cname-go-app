# GoDaddy CNAME (subdomain) manager

Manage GoDaddy CNAME DNS records from the terminal — written in Go.

A port of [tui-godaddy-cname](https://github.com/doohinkus/tui-godaddy) from BubbleTea TUI → bash → Go, all preserving the same interactive flow.

## Quick start

```bash
git clone <url>
cd godaddy-cname-go-app
cp .example.env .env
# edit .env with your GoDaddy API credentials
make run
```

Or build manually:

```bash
go build -o godaddy-cname ./cmd/godaddy-cname
./godaddy-cname
```

## Configuration

Set these via environment variables or a `.env` file:

| Variable             | Description        | Default                   |
| -------------------- | ------------------ | ------------------------- |
| `GODADDY_API_KEY`    | GoDaddy API key    | —                         |
| `GODADDY_API_SECRET` | GoDaddy API secret | —                         |
| `GODADDY_BASE_URL`   | API base URL       | `https://api.godaddy.com` |

Get credentials at: https://developer.godaddy.com/keys

**OTE/testing:** Set `GODADDY_BASE_URL=https://api.ote-godaddy.com`

## Features

- List domains — pick one from a numbered menu
- View CNAME records — formatted table with name, target, TTL
- Add records — prompted for subdomain, target, TTL
- Edit records — pre-filled prompts, PATCH to update
- Delete records — confirmation prompt, GET+PUT filter removal
- API errors displayed inline with full GoDaddy error messages

## Project structure

```
├── cmd/
│   └── godaddy-cname/main.go    # entry point (5 lines)
├── internal/
│   ├── api/
│   │   ├── client.go            # GoDaddy HTTP client
│   │   └── types.go             # DNSRecord, Domain, APIError
│   ├── app/
│   │   └── app.go               # orchestration, main loop, CRUD
│   ├── config/
│   │   └── config.go            # .env parser, env vars
│   └── ui/
│       └── ui.go                # prompts, table, colors
├── .example.env                  # credentials template
├── .gitignore
├── go.mod
├── Makefile
└── README.md
```

## How it works

Uses the [GoDaddy REST API](https://developer.godaddy.com/doc/endpoint/domains) via Go's `net/http` with `encoding/json` — zero external dependencies.

| Operation         | Method    | Endpoint                                |
| ----------------- | --------- | --------------------------------------- |
| List domains      | GET       | `/v1/domains`                           |
| Get CNAME records | GET       | `/v1/domains/{domain}/records/CNAME`    |
| Add/update record | PATCH     | `/v1/domains/{domain}/records`          |
| Delete record     | GET + PUT | GET all CNAMEs, filter, PUT replacement |

## Requirements

- Go 1.21+
- curl-free, jq-free, interpreter-free — single static binary
