# LaCard

~Minimal~ Trello-like boards with one Go core and three interfaces: a REST API,
a CLI, and an MCP server. Real-time updates are delivered over Centrifugo.

**Status: milestone 6.** The web UI, CLI, and MCP server all share the same REST
API and permission model.

## Architecture

```
 browser ──HTTP──▶ nginx ──/────────────▶ static SPA
    │                ├─/api/────────────▶ lacard serve ──pgx──▶ PostgreSQL
    │                └─/connection/─────▶ Centrifugo
    │ WebSocket                               ▲
    ▼                                         │ HTTP publish
 Centrifugo ◀─────────────────────────────────┘
    ▲
 CLI / MCP ── HTTP /api (PAT) ──▶ nginx ──▶ lacard serve
```

- PostgreSQL is the source of truth.
- Centrifugo only fans out change events; clients can always resync from REST.
- The CLI and MCP server reuse the same application layer over HTTP, so there is
  one permission model and one behaviour.
- Every mutation bumps `boards.version`; realtime events carry it so clients can
  detect gaps and refetch without history/recovery.

## Implemented

- Local accounts with Argon2id password hashing, invite-only onboarding, board invite links, and an admin user-management section.
- Shared-membership spaces grouping boards, with a multi-board space mode.
- HttpOnly session cookies for the browser and scoped bearer tokens for CLI/MCP.
- Board create, list, get, rename, and delete.
- Owner/member membership with owner-only board management; a missing membership
  returns 403 without revealing whether the board exists.
- Columns, cards, nested sub-cards, checklist items, tags, start/due dates, point
  estimates, and card blocking.
- Gap-based ordering with automatic rebalancing across columns and cards.
- Board snapshot, card search, due filters, and per-card tag replacement.
- Rate-limited auth endpoints, CSRF origin checks, and per-board ACL tests.
- Svelte 5 web UI on Vite, themed with OpenBridge (bright/day/dusk/night) and
  thirteen classic editor palettes.
- Drag-and-drop card ordering across columns; filters pause drag mode.
- Trello-style centered card modal for description, schedule, estimate,
  blocking, assignee, tags, checklist, sub-cards, comments, completion, and deletion.
- Grouped child cards with recursive estimate/comment rollups on parents.
- Comments with author/owner edit and delete, in the web UI, CLI, and MCP.
- Board, spreadsheet (`obc-table`), multi-view calendar (month, week, day), and
  statistics views.
- Cross-board card copy, per-board Meet call links, and branded LaCard logo/PWA icons.
- Collapsible sidebar with a persisted arrow toggle.
- Board filters (text, mine, tag, due) persisted per board session.
- Centrifugo connection/subscription tokens, board channels, live resync, and
  online presence.
- My Cards page and a PAT management UI for CLI/MCP credentials.
- Typed API client generated from the OpenAPI document.
- `lacard` CLI with token login, human-readable tables, and `--json` output.
- MCP server over stdio or Streamable HTTP with 31 annotated tools.

See [docs/identity.md](docs/identity.md), [docs/content.md](docs/content.md),
[docs/ui.md](docs/ui.md), [docs/cli.md](docs/cli.md), and [docs/mcp.md](docs/mcp.md).

## Quickstart

```bash
cp .env.example .env
# Replace every change-me value, e.g.:
#   openssl rand -hex 32      (URL-safe, use for Postgres)

docker compose up --build
```

Open <http://localhost:8080>. Then log the CLI in:

```bash
lacard auth login --url http://localhost:8080 --email you@example.com
lacard boards list
```

The MCP server is available from the same binary:

```bash
lacard mcp                 # stdio for an MCP client
lacard mcp --http 127.0.0.1:8090   # Streamable HTTP with bearer auth
```

Check the API:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

### First account

Public registration is disabled. Configure a bootstrap admin once
(`LACARD_BOOTSTRAP_ADMIN_EMAIL` and `LACARD_BOOTSTRAP_ADMIN_PASSWORD`) or
promote an existing account with `LACARD_ADMIN_EMAILS`, then sign in at
<http://localhost:8080>. Admins create users and invite links; board owners can
also invite collaborators and share copyable invite URLs.

```bash
curl -sS -c cookies.txt -H 'Content-Type: application/json' \
  -d '{"email":"you@example.com","password":"a long password"}' \
  http://localhost:8080/api/v1/auth/login

curl -sS -b cookies.txt -H 'Content-Type: application/json' \
  -d '{"name":"Roadmap"}' http://localhost:8080/api/v1/boards
```

Interactive API documentation: <http://localhost:8080/api/docs>.

Only the web service is published. Postgres, the API, and Centrifugo stay on
internal Docker networks; nginx proxies `/api/` and `/connection/`.

## Local development

```bash
make dev-db     # Postgres :5432 + Centrifugo :8000 (host-reachable)
make dev-api    # Go API on :8080 with auto-migrations
make dev-web    # Vite dev server on :5173
```

The dev targets use fixed development secrets. The Docker stack uses `.env`.

## Commands

| Command | Purpose |
| --- | --- |
| `lacard auth login` | Store a personal access token for CLI use |
| `lacard boards/cards/...` | Manage boards and content (see `docs/cli.md`) |
| `lacard mcp` | Run the MCP server over stdio or HTTP (see `docs/mcp.md`) |
| `lacard serve` | Run the HTTP API |
| `lacard migrate up\|down\|status` | Manage database migrations |
| `lacard healthcheck` | Probe a running instance (used by Docker) |
| `lacard version` | Print build information |
| `make up` | Build and run the full stack |
| `make test` | Go + frontend tests |
| `make test-integration` | Start the dev stack and run database-backed Go tests |
| `make api-types` | Re-export the OpenAPI spec and regenerate the typed web client |
| `make lint` | `go vet` + frontend lint |
| `make check` | Tests + Svelte type check |
| `make build` | Build the API and web app |

## Repository layout

```
cmd/lacard/            single binary entrypoint
internal/domain/       entities and invariants
internal/app/          use cases and ports
internal/adapter/      postgres, httpapi, centrifugo, apiclient, mcp
internal/platform/     config, logging, build info, HTTP lifecycle
internal/testsupport/  shared database test harness
db/migrations/         embedded goose migrations
api/                   exported OpenAPI document
web/                   SvelteKit + Svelte 5 + Vite; typed client in src/lib/api
deploy/                Centrifugo and nginx configuration
docker/                multi-stage Dockerfiles
```

## License

LaCard is licensed under **AGPL-3.0-only**. The UI uses the OpenBridge design
system, pinned to `@oicl/openbridge-webcomponents@2.1.1`; see
[`docs/licenses.md`](docs/licenses.md) for the version's 180-day Apache-2.0
change date. The source repository URL is intentionally a single constant
(`web/src/lib/app.ts`) so the AGPL source link is easy to update.
