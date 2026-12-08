# CLI

The `lacard` binary is both the server and the client. CLI commands talk to a
running API over HTTP with a personal access token, so they use the same
authorization model as the web UI and MCP. See [mcp.md](mcp.md) for the MCP
server, which reuses the stored token in stdio mode.

## Install

```bash
go build -o lacard ./cmd/lacard
# or, inside Docker, use the same image as the API
```

## Log in

```bash
lacard auth login --url https://lacard.example.com --email you@example.com
```

The command prompts for the password (or reads it with `--password-stdin`) and
stores a personal access token in the user config directory
(`$XDG_CONFIG_HOME/lacard/config.json`, usually `~/.config/lacard/config.json`)
with `0600` permissions. The raw token is shown only when it is created.

```bash
lacard auth status    # account and credential kind
lacard auth logout    # remove the stored token
```

Credentials are resolved in this order: `--token`, `LACARD_TOKEN`, the config
file. The API origin resolves from `--url`, `LACARD_URL`, the config file, then
`http://localhost:8080`. Set `--config` or `LACARD_CONFIG` to use another config
file.

## Commands

All list commands accept `--json` for machine-readable output.

```text
lacard auth login|logout|status

lacard boards list
lacard boards create <name>
lacard boards get <board>
lacard boards rename <board> <name>
lacard boards delete <board> --yes

lacard members list <board>
lacard members add <board> <email>
lacard members remove <board> <user-id> --yes

lacard columns list <board>
lacard columns create <board> <title>
lacard columns rename <column> <title>
lacard columns move <column> [--before <id> | --after <id>]
lacard columns delete <column> --yes

lacard cards list <board> [filters]
lacard cards mine [filters]
lacard cards get <card>
lacard cards create <board> --title <title> (--column <id> | --parent <id>) [--start <date>] [--due <date>] [--estimate <points>] [--blocked-by <card>]
lacard cards update <card> [--title|--description|--start|--no-start|--due|--no-due|--estimate|--no-estimate|--blocked-by|--no-blocked-by|--assignee|--no-assignee|--done|--undone]
lacard cards move <card> [--column <id>] [--before <id> | --after <id>]
lacard cards tag <card> [tag-id...] | [--clear]
lacard cards delete <card> --yes

lacard checklist list <card>
lacard checklist add <card> <text>
lacard checklist update <item> [--text <text>|--done|--undone]
lacard checklist delete <item> --yes

lacard comments list <card>
lacard comments add <card> <body>
lacard comments update <comment> --body <body>
lacard comments delete <comment> --yes

lacard tags list <board>
lacard tags create <board> <name> [--color '#36b37e']
lacard tags update <tag> [--name <name>|--color '#36b37e']
lacard tags delete <tag> --yes
```

Card filters: `--column`, `--parent`, `--assignee`, `--tag`, `--query`/`-q`,
`--due overdue|today|week|none`, `--tz`, `--limit`, `--offset`, `--done`, and
`--undone`. `cards mine` uses the same filters without a board.

## Examples

```bash
# Create a board, a column, and a card
board=$(lacard --json boards create "Roadmap" | jq -r .id)
column=$(lacard --json columns create "$board" "Todo" | jq -r .id)
card=$(lacard --json cards create "$board" --title "Ship CLI" --column "$column" | jq -r .id)

# Due dates accept a date, a local date-time, or RFC3339
lacard cards update "$card" --due 2026-12-31
lacard cards update "$card" --due 2026-12-31T18:00
lacard cards update "$card" --due none

# Plan work: start date, points estimate, and one blocking card
lacard cards update "$card" --start 2026-12-10 --due 2026-12-20 --estimate 3
lacard cards update "$card" --blocked-by "$other_card"
lacard cards update "$card" --no-blocked-by

# Complete a checklist item
item=$(lacard --json checklist add "$card" "Write tests" | jq -r .id)
lacard checklist update "$item" --done

# Discuss the card
lacard comments add "$card" "Looks ready to me"
lacard comments list "$card"

# Everything assigned to you, overdue first-class filters included
lacard cards mine --due today
```

Destructive commands require `--yes`; they do not prompt, which keeps scripts
predictable. API errors are printed with the problem title and detail, and the
process exits with status 1.
