# Changelog

All notable changes to LaCard are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions use
semantic versioning.

## v0.1.5 — 2026-12-16

### Added

- **Spaces** — shared-membership board groups with overview page and space mode
  (multi-board panels, previous/next navigation, per-board cursors).
- **Board invite links** — expiring single-use links with preview/accept flow,
  account creation for new users, pending-invite management, and email
  suggestions for board owners.
- **Admin user management** — admin role, account create/update/disable/password
  reset, last-admin protection, and `/admin` UI.
- **Cross-board card copy** — clone card/subtree to another board with tag
  mapping and safe assignee/blocker handling.
- **Per-board Meet link** — owner-managed call URL with Join call action.
- **Branding** — LaCard logo assets, favicon, and PWA icons from the supplied
  logo pack.
- **Board UX** — sidebar/header/board-list deletion, arrow/keyboard reordering,
  and space switching arrows.

### Changed

- Onboarding is invite-only: public registration and social login were removed.
- Facilitation dot voting was removed (timer, lock, private mode, spotlight stay).
- Label terminology was unified to “tag” across UI, docs, and API descriptions.

## v0.1.4 — 2026-12-14

### Fixed

- **Board switching 500** (`release/v0.1.4`) — realtime subscriptions are now
  removed from the Centrifuge client registry when a board closes, so
  reopening a board or switching back to one no longer throws
  "Subscription to the channel ... already exists" and replaces the UI with a
  500 error page. A realtime failure can no longer blank an otherwise healthy
  board. Refs #9.

### Changed

- Bumped the web package version to 0.1.4.

## v0.1.3 — 2026-12-14

### Added

- **Multi-view board calendar** (`release/v0.1.3`) — month, week, and day views
  with start→due duration bars, an overlap-aware timed grid, an all-day lane,
  `+N more` day popovers, a current-time line, and direct links to cards.
- **Card templates** (`release/v0.1.3`) — save a card and its subtree as a
  board template and create cards from it, in REST and the web UI. Refs #10.
- **Push notifications and PWA** (`release/v0.1.3`) — VAPID web push hooked into
  the notification service, per-device subscriptions, an installable manifest,
  a service worker, and a settings toggle. Refs #11.
- **Board chat side panel** (`release/v0.1.3`) — full-height right overlay with
  backdrop, `Esc`, focus restore, and per-board drafts. Refs #12.
- **Shared facilitation focus** (`release/v0.1.3`) — opening a card during a
  session opens it for every member instead of dimming the board. Refs #13.
- **Board ordering and rename** (`release/v0.1.3`) — per-user drag-and-drop
  sidebar order and hover rename in the sidebar and board header. Refs #14,
  #15.
- **Tag management** (`release/v0.1.3`) — rename, recolor, delete, and detach a
  label from every card. Refs #16.
- **Clickable links** (`release/v0.1.3`) — URLs in card descriptions, checklist,
  comments, and chat render as safe links. Refs #17.

### Fixed

- **Request ids and retries** (`release/v0.1.3`) — `X-Request-Id` on every
  response, request ids in 5xx logs and problem bodies, GET retry with backoff,
  and 504/499/503 mappings for transient failures. Refs #18.
- **Database pool saturation** (`release/v0.1.3`) — larger pool, shorter
  connection lifetime, and fail-fast connect timeout to reduce sporadic 500s.
  Refs #9.

### Changed

- Bumped the web package version to 0.1.3.

## v0.1.2 — 2026-12-09

### Added

- **Facilitation** (`feature/realtime-collab`) — owner-controlled countdown,
  dot voting, editing lock, private mode, and spotlight, broadcast over the
  board channel. Refs #1.
- **Live cursors** (`feature/realtime-collab`) — throttled, normalized,
  permission-checked member cursors with idle/tab-hide clearing, privacy mode,
  and per-user send/receive settings. Refs #2.
- **Board chat and DMs** (`feature/communication`) — persisted board chat and
  1:1 conversations with pagination, unread cursors, participant ACL, and
  realtime delivery. Refs #3.
- **Card cloning** (`feature/cards`) — duplicate a card and its whole subtree
  with tags, checklist, dates, estimate, assignee, completion, and remapped
  internal blockers; exposed in REST, CLI, MCP, and the card modal. Refs #4.
- **Member labels and @mentions** (`feature/communication`) — owner-managed
  board labels shown on avatars and filterable, plus mention autocomplete,
  validation, rendering, and a notification hook. Refs #5.
- **In-app notifications** (`feature/communication`) — recipient-scoped
  notification center with unread badge, realtime updates, mark-read actions,
  and per-kind preferences for assignment, due, comment, mention, membership,
  and blocking events. Refs #6.
- **Social login** (`feature/identity`) — optional Google and GitHub OAuth 2.0
  / OIDC with PKCE, signed state, verified-email account linking, and
  registration gating. Refs #7.

### Changed

- Bumped the web package version to 0.1.2.
