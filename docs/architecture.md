# Architecture

## Layers

```
cmd/lacard
└─ internal/cli                    Cobra commands (thin)
   ├─ internal/domain              entities and invariants
   ├─ internal/app                 use cases + ports (interfaces)
   ├─ internal/adapter/httpapi     chi + Huma (transport)
   ├─ internal/adapter/postgres    pgx + goose (persistence)
   ├─ internal/adapter/centrifugo  tokens + publish client (M4)
   ├─ internal/adapter/apiclient   HTTP client used by the CLI (and MCP)
   └─ internal/adapter/mcp         MCP server (stdio + Streamable HTTP)

internal/platform   config, logging, build info, HTTP lifecycle
```

Dependency direction is `adapter → app → domain`. Nothing in `domain` imports
`app` or an adapter. Ports are declared where they are consumed, and adapters
are constructed in `cmd/lacard`.

## Request flow

1. nginx terminates the public HTTP surface and routes `/api/` to the Go API.
2. The HTTP adapter validates and maps the request into an `app` command.
3. The use case authorizes the user, runs one transaction through a
   `UnitOfWork` port, and returns a domain result.
4. After commit, the use case asks the `Publisher` port to publish a change
   event. Publishing is best-effort: a failure is logged and never fails the
   write.
5. The adapter maps domain errors to HTTP problem+json, CLI exit codes, or MCP
   `isError` results.

## Realtime contract

- `board:<uuid>` for board changes; `user:<uuid>` for personal events.
- Connection and subscription JWTs are issued by the API after membership
  checks (15 and 10 minutes respectively).
- Each board mutation increments `boards.version` in the same transaction as
  the write.
- Event envelope: `{v, type, board_id, board_version, actor_id, at, data}`.
- Clients treat a newer `board_version` as a resync hint: ignore `<= last`,
  debounce the next version, and refetch immediately on a gap or reconnect.
- This makes delivery at-most-once acceptable: REST repairs any lost hint.

## Web UI

- SvelteKit 3 + Svelte 5 runes + Vite, `adapter-static`, `ssr = false`.
- OpenBridge palettes and tokens (`bright`, `day`, `dusk`, `night`).
- `openapi-typescript` generates `web/src/lib/api/schema.d.ts` from
  `api/openapi.json`; `openapi-fetch` provides the typed client.
- The active board snapshot is held in a runes store; mutations reload it and
  the closed card modal loads its own detail copy, comments included.
- Board filters live in the board store so opening a card does not reset them.
- `svelte-dnd-action` handles card ordering; drag mode is paused while filters
  are active.
- See [ui.md](ui.md).

## Scaling path

The default deployment runs one Centrifugo node with its memory engine. To scale
out, switch Centrifugo to the Redis engine. For atomic writes plus publishes,
Centrifugo's PostgreSQL broker provides `cf_stream_publish()` inside the
business transaction; that is a small adapter change, not a rewrite.

## Security boundaries

- Only nginx is published. Postgres, the Go API, and Centrifugo's server API are
  reachable only on Docker networks.
- Centrifugo verifies client JWTs and channel subscription JWTs.
- REST uses an HttpOnly session cookie for the browser and hashed personal
  access tokens for CLI/MCP.
- `/internal/` is blocked at nginx even if an internal endpoint is added later.

See [identity.md](identity.md) for the account, session, PAT, and board ACL
model, and [content.md](content.md) for columns, cards, checklists, tags,
ordering, and due filters.
