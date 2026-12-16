# Board content

## Model

| Entity | Notes |
| --- | --- |
| Column | A list in a board. Ordered per board. |
| Card | Top-level cards live in a column. Sub-cards have a parent and inherit the root card's column. |
| Checklist item | Lightweight text + done state on a card. |
| Comment | Plain-text message on a card, authored by a board member. |
| Tag | Board-scoped tag with a `#RRGGBB` color; unique name per board. |
| Schedule | `start_at` and `due_at`, both `timestamptz`, stored and returned in UTC. `due_at` is the deadline/end date. |
| Estimate | Numeric effort estimate in points (`numeric(10,2)`, non-negative). |
| Blocking | One optional `blocked_by_card_id` pointing at another card on the same board. |
| Board call link | Optional `meet_url` (`http`/`https`) editable by the board owner. |
| Space | Shared-membership group of boards; space roles apply to every board in the space. |

Rules:

- Sub-cards can be nested at most **3 levels** (top-level card, sub-card, sub-sub-card).
- A card has exactly one of `column_id` (top-level) or `parent_id` (sub-card), enforced by
  the database.
- When both dates are set, `start_at` must be on or before `due_at`.
- `estimate` is a non-negative number of points, at most 1,000,000.
- A blocker must belong to the same board; a card cannot block itself and blocking cycles
  are rejected.
- `blocked` is derived: it is true when `blocked_by_card_id` is set, the card is not done,
  and the blocking card is not done. Completing the blocker automatically clears the
  derived state. Deleting the blocker nulls the link.
- Every content mutation increments `boards.version`; realtime events carry it so
  clients can detect gaps and refetch.
- Comments are plain text up to 10,000 characters. Any board writer can add one; the
  author and board owner may edit or delete it.
- Deleting a card cascades its sub-cards, checklist items, comments, and tag links.
- Deleting a tag removes it from every card.
- Descendant estimates are derived: `descendant_estimate` is the sum of every
  sub-card's estimate, and `descendant_count` is the number of cards in the subtree.
  The parent's own `estimate` is never overwritten.
- A column can only be deleted when it has no top-level cards (`409 column is not empty`).

## Ordering

Ordered lists (columns, top-level cards, sub-cards) use an integer `position`:

- Append: `max(position) + 1024`.
- Insert between two rows: midpoint `(prev + next) / 2`.
- When the gap between two neighbors is exhausted, the list is rebalanced in the same
  transaction (`1024, 2048, …`). A 12-insert-at-the-front test exercises this path.
- Move requests take `before_id` or `after_id`; neither appends.
- Concurrency is serialized with row locks: the board row for columns, the column row for
  top-level cards, and the parent card row for sub-cards.

Sub-card move rules in v1:

- A sub-card can be reordered within its parent.
- Supplying `column_id` for a sub-card returns `422`.
- Reparenting a sub-card or promoting it to a top-level card is not supported yet.

Checklist items are appended and can toggle completion. Reordering checklist items is not
exposed in v1.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/v1/boards/{boardID}/columns` | Create a column (appended) |
| GET | `/v1/boards/{boardID}/columns` | List columns |
| PATCH | `/v1/columns/{columnID}` | Rename a column |
| POST | `/v1/columns/{columnID}/move` | Reorder a column (`before_id` / `after_id`) |
| DELETE | `/v1/columns/{columnID}` | Delete an empty column |
| POST | `/v1/boards/{boardID}/cards` | Create a card or sub-card |
| GET | `/v1/boards/{boardID}/cards` | Search/filter cards |
| GET | `/v1/me/cards` | Cards assigned to the caller |
| GET | `/v1/boards/{boardID}/snapshot` | Full board tree |
| GET | `/v1/cards/{cardID}` | Card + direct children + checklist + comments + tags + rollup |
| PATCH | `/v1/cards/{cardID}` | Partial update |
| POST | `/v1/cards/{cardID}/move` | Move/reorder a card |
| DELETE | `/v1/cards/{cardID}` | Delete a card and its subtree |
| PUT | `/v1/cards/{cardID}/tags` | Replace the card's tags |
| GET/POST | `/v1/cards/{cardID}/checklist` | List / append checklist items |
| PATCH/DELETE | `/v1/checklist/{itemID}` | Update / delete a checklist item |
| GET/POST | `/v1/cards/{cardID}/comments` | List / append comments |
| PATCH/DELETE | `/v1/comments/{commentID}` | Edit / delete a comment |
| GET/POST | `/v1/boards/{boardID}/tags` | List / create tags |
| PATCH/DELETE | `/v1/tags/{tagID}` | Rename/recolor / delete a tag |

## Create / update payloads

```json
// POST /v1/boards/{boardID}/cards  (top-level)
{
  "column_id": "…",
  "title": "Write the plan",
  "description": "Optional",
  "start_at": "2026-12-10T09:00:00Z",
  "due_at": "2026-12-20T12:00:00Z",
  "estimate": 3,
  "blocked_by_card_id": "…",
  "assignee_id": "…",
  "tag_ids": ["…"]
}

// POST /v1/boards/{boardID}/cards  (sub-card)
{
  "parent_id": "…",
  "title": "Draft schema"
}
```

`PATCH /v1/cards/{cardID}` accepts `title`, `description`, `start_at`, `clear_start_at`,
`due_at`, `clear_due_at`, `estimate`, `clear_estimate`, `blocked_by_card_id`,
`clear_blocked_by`, `assignee_id`, `clear_assignee`, and `done`. Use the `clear_*` flags
to distinguish "leave unchanged" from "set to null".

The assignee must be a member of the board. Every tag and every blocking card must belong
to the same board. `start_at` must not be after `due_at`, and a blocking cycle is rejected
with `422`.

## Snapshot

`GET /v1/boards/{boardID}/snapshot?max_cards=1000` returns:

```json
{
  "board": { "id": "…", "name": "…", "role": "owner", "version": 42 },
  "members": [],
  "columns": [
    { "id": "…", "title": "Todo", "cards": [
      {
        "id": "…", "title": "…", "tags": [], "checklist": [],
        "children": [], "descendant_estimate": 8, "descendant_count": 2,
        "comment_count": 3
      }
    ]}
  ],
  "tags": [],
  "card_count": 12,
  "truncated": false
}
```

- Default cap: 1000 cards; maximum 5000. `truncated` is true when the total exceeds the cap.
- Cards are nested under their column and parent, with tags and checklist items attached.
- The snapshot is the primary payload for the web UI, CLI, and MCP.

## Search filters

`GET /v1/boards/{boardID}/cards` and `GET /v1/me/cards` accept:

| Parameter | Meaning |
| --- | --- |
| `column_id`, `parent_id`, `assignee_id`, `tag_id` | Exact filters |
| `q` | Title/description substring (case-insensitive) |
| `done` | `true` or `false` |
| `due` | `overdue`, `today`, `week`, or `none` |
| `tz` | IANA timezone used by `due=today` (default UTC) |
| `limit`, `offset` | Page size (default 100, max 500) and offset |

Due filters exclude completed cards unless `done` is explicitly set.

## Permissions

- Any board member may read and edit content (columns, cards, checklists, tags).
- Only the owner may rename/delete the board or manage members.
- A read-only token can read content but receives `403` on every mutation.
- A non-member receives `403` for board content endpoints.
