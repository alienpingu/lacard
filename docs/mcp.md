# MCP

LaCard ships a Model Context Protocol server in the same binary. It calls the
REST API with a personal access token, so tools follow the same board ACL and
owner/member rules as the web UI and CLI.

## Run over stdio

```bash
lacard mcp
```

Stdio uses the stored CLI credential. Resolve the API and token with
`--url`/`--token`, `LACARD_URL`/`LACARD_TOKEN`, or `lacard auth login`.
Keep stdout clean: the MCP transport owns it.

### OpenCode

```jsonc title="opencode.jsonc"
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "servers": {
      "lacard": {
        "type": "local",
        "command": ["lacard", "mcp"],
      },
    },
  },
}
```

To point at a non-default server or pass a token without the config file:

```jsonc
{
  "mcp": {
    "servers": {
      "lacard": {
        "type": "local",
        "command": ["lacard", "mcp"],
        "environment": {
          "LACARD_URL": "https://lacard.example.com",
          "LACARD_TOKEN": "{env:LACARD_TOKEN}",
        },
      },
    },
  },
}
```

## Run over HTTP

```bash
lacard mcp --http 127.0.0.1:8090
```

HTTP mode uses the MCP Streamable HTTP transport. Every session must send a
personal access token:

```http
Authorization: Bearer lacard_pat_...
```

Unlike stdio, HTTP mode never falls back to the stored CLI token, so an
unauthenticated request cannot act as the logged-in user. Bind it to loopback
unless you put it behind an authenticating reverse proxy.

### OpenCode

```jsonc title="opencode.jsonc"
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "servers": {
      "lacard": {
        "type": "remote",
        "url": "http://127.0.0.1:8090/",
        "oauth": false,
        "headers": {
          "Authorization": "Bearer {env:LACARD_TOKEN}",
        },
      },
    },
  },
}
```

## Tools

| Tool | Kind | Purpose |
| --- | --- | --- |
| `list_boards` | read | Boards the account belongs to |
| `get_board` | read | Board snapshot: members, columns, card tree, tags |
| `create_board` | add | Create a board |
| `rename_board` | write | Rename a board (owner) |
| `delete_board` | delete | Delete a board and all content (owner) |
| `add_board_member` | add | Add an existing account by email (owner) |
| `remove_board_member` | delete | Remove a member (owner) |
| `list_columns` | read | Columns in display order |
| `create_column` | add | Append a column |
| `update_column` | write | Rename and/or move a column |
| `delete_column` | delete | Delete an empty column |
| `search_cards` | read | Card search with column, parent, assignee, tag, text, done, and due filters |
| `my_cards` | read | Cards assigned to the account |
| `get_card` | read | Card with tags, checklist, comments, sub-cards, and estimate rollup |
| `create_card` | add | Top-level card (`column_id`) or sub-card (`parent_id`), with start date, estimate, and blocker |
| `update_card` | write | Title, description, start/due dates, estimate, blocking card, assignee, completion |
| `move_card` | write | Change column and/or position |
| `delete_card` | delete | Delete a card and its subtree |
| `list_tags` | read | Board tags |
| `create_tag` | add | Create a board tag |
| `update_tag` | write | Rename or recolor a tag |
| `delete_tag` | delete | Delete a tag from the board and cards |
| `set_card_tags` | write | Replace a card's tags (empty list clears) |
| `list_checklist` | read | Card checklist |
| `add_checklist_item` | add | Append a checklist item |
| `update_checklist_item` | write | Change text and/or completion |
| `delete_checklist_item` | delete | Remove a checklist item |
| `list_comments` | read | Card comments in creation order |
| `add_comment` | add | Append a plain-text card comment |
| `update_comment` | write | Edit a comment (author or board owner) |
| `delete_comment` | delete | Delete a comment (author or board owner) |

Read tools carry `readOnlyHint`. Additive tools set
`destructiveHint=false`; writes and deletes set `destructiveHint=true`.
`set_card_tags` is marked idempotent. All tools are closed-world
(`openWorldHint=false`).

Tools return JSON text content. Validation and API failures come back as tool
errors (`isError: true`) whose text includes the problem title and detail, so an
agent can correct the arguments and retry.

## Example flow

1. `list_boards`
2. `get_board` with a board UUID to learn column, tag, and member UUIDs
3. `create_card` with `board_id`, `column_id`, and `title`
4. `add_checklist_item` and `set_card_tags`
5. `move_card` with `before_id` or `after_id` to order it

Due dates accept RFC3339, `YYYY-MM-DDTHH:MM`, or `YYYY-MM-DD` (end of day,
local time). Start dates accept the same formats, but a date with no time means
the start of day. Pass `none` or `clear_start_at` / `clear_due_at` to remove one.
Estimates are non-negative points. `blocked_by_card_id` must reference a card on
the same board; pass `none` or `clear_blocked_by` to remove it.
