# Roadmap

| # | Milestone | Scope | Status |
| --- | --- | --- | --- |
| 0 | Skeleton | repo, compose, config, health, migrations, SvelteKit shell, CI | done |
| 1 | Identity | users, sessions, PATs, boards, membership, ACL | done |
| 2 | Board core | columns, cards, sub-cards, checklists, tags, due dates, snapshot | done |
| 3 | Web v1 | login, board view, card drawer, accessible DnD, filters | done |
| 4 | Realtime | connection/subscription tokens, publish, version gating, presence | done |
| 5 | CLI | auth, boards, cards, checklist, move, due, tags, `--json` | done |
| 6 | MCP | board, column, card, checklist, and tag tools; stdio + optional HTTP, annotations | done |
| 7 | Production | distroless, nginx, non-root, limits, seed, backups | planned |
| 8 | Polish | e2e, ADRs, OpenAPI committed, demo seed, metrics | planned |

## v1 non-goals

Comments and mentions, attachments, email/push notifications, OAuth/SSO,
multiple workspaces, i18n, offline-first, mobile apps, Redis clustering,
Kubernetes manifests, webhooks, import/export, markdown rendering, audit log.
