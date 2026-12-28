# Changelog

All notable changes to LaCard are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions use
semantic versioning.

## v0.1.15 — 2026-12-28

### Changed

- **Board issue link edit button icon** — the owner-only issue link button next to “Issue link” now uses the warning/alert icon instead of the pencil icon so it better matches the issue-reporting action; label and behavior are unchanged. Refs LC-095.
- Bumped the web package version to 0.1.15.

## v0.1.14 — 2026-12-28

### Changed

- **OpenBridge chat and input guidelines** — chat trigger, close, and send controls now use the OpenBridge two-layer 48 px touch-target pattern with semantic action and focus tokens; mention textareas adopt OpenBridge field tokens, typography, and accessible combobox semantics across chat, comments, and card descriptions. Refs LC-092.
- Bumped the web package version to 0.1.14.

### Fixed

- **Chat input** — restored the full-width composer layout broken since the mention textarea migration, opens member suggestions above the composer so they are not clipped, sends with Enter while keeping Shift+Enter for newlines, and keeps the chat drawer open when Escape dismisses suggestions. Refs LC-092.

## v0.1.13 — 2026-12-27

### Added

- **Board issue link** — per-board custom issue link backed by additive `issue_url` migration, `PATCH /v1/boards/{boardID}` validation/clearing, board DTO/snapshot propagation, and a header button with an owner-only edit/clear form next to “Join call”. Refs LC-090.

### Changed

- Bumped the web package version to 0.1.13.

## v0.1.12 — 2026-12-27

### Added

- **Multiple assignees** — additive `card_assignees` migration with backfill, `PUT /v1/cards/{cardID}/assignees`, snapshot/card DTO `assignee_ids`, multi-assignee chips picker, avatar stacks, assignee filter/My cards coverage and copy/clone support. Refs LC-085.
- **Formula custom fields** — additive `expression` migration and `formula` field type with `{Field}` references, safe + - * / parentheses evaluator, validation/cycle rejection, computed values in snapshots/cards, read-only UI with reference picker and export/import/copy support. Refs LC-086.
- **Tag users in chat** — @ mention autocomplete in board chat and space chat using the relevant board/space member list, with mention chips and existing mention notifications. Refs LC-085.
- **Public issue form link** — “Report an issue” link to `https://pipe.solovera.work/form/lacard-issue` in the user menu and sidebar. Refs LC-087.
- **Board-level analytics** — points by board bar chart, completed vs remaining dual bar chart and points-by-board donut using board-level totals (Top 8 + Other). Refs LC-088.

### Changed

- **New LaCard logo icons** — regenerated `favicon.ico`, `icon.png`, `icon-192.png`, `icon-512.png` and `apple-touch-icon.png` (180×180) from `web/static/brand/lacard-logo.png` and updated manifest/layout links. Refs LC-088.
- Bumped the web package version to 0.1.12.

## v0.1.11 — 2026-12-23

### Changed

- **Space view** — removed the Board tab/panels from the space page (Board remains available from each board) and moved space management into a dedicated **Manage space** tab alongside Calendar and Statistics, with rename/delete actions for owners inside the tab. Refs LC-081/LC-082.
- Bumped the web package version to 0.1.11.

## v0.1.10 — 2026-12-23

### Added

- **Drag sub-cards anywhere** — sub-cards can be reordered by dragging in the card modal and board view, moved under another card, or promoted to a column. `POST /v1/cards/{cardID}/move` now accepts `parent_id` and revalidates cycles, board membership and max nesting depth. Refs #85.

### Changed

- **Dense chart handling** — both “Points by column” and “Cards by column” keep the top 8 series and aggregate the rest into `Other`; slim bar chart columns show their truncated name inside the track with full tooltip/ARIA labels; compact donut legends and breakdown lists no longer overflow. Refs #81.
- **Sub-cards hidden by default** — board view hides sub-cards by default and the “Show subcards” toggle reveals the parent/epic card with its linked sub-cards underneath, keeping the per-board preference. Refs #84.
- **Active toggle contrast** — pressed Show archived / Show subcards toggles and active filter chips use clear accent borders/backgrounds in the light and dark palettes. Refs #83.
- **Collapsed sidebar spaces** — collapsed sidebar shows only the first letter of each space with a full accessible tooltip/label. Refs #82.
- Bumped the web package version to 0.1.10.

## v0.1.9 — 2026-12-23

### Added

- **Board custom fields** — board-level text/number field definitions with a
  required flag and ordering, per-card values, card modal management, tile
  display, and snapshot/card DTO propagation. Migration
  `00020_board_custom_fields.sql`. Refs #66.
- **Installable PWA and mobile push** — versioned service worker with offline
  app-shell cache and fallback page, iOS/standalone metadata, install prompt and
  instructions in Settings, push resubscribe on startup and
  `pushsubscriptionchange`, and iOS notification caveats. Refs #68.
- **Card context menu** — right-click, keyboard and menu-button context menu on
  card tiles with copy, share link and delete actions, viewport clamping,
  outside/Escape dismissal and archived-card restore. Refs #69.
- **Column point analytics chart** — responsive OpenBridge-token bar chart with
  one bar per column and point totals including zero columns. Refs #71.
- **Card archive** — additive migration `00021_card_archive.sql`, archive and
  unarchive endpoints with subtree handling, archived cards excluded from normal
  counts/search, and a Show archived toggle with distinct archived cards and
  restore actions. Refs #72.
- **Column bulk actions** — move all cards (destination chooser), archive all
  cards and delete all cards with confirmations, transaction-safe backend
  endpoints, empty-column handling and UI tests. Refs #73.
- **Board data import/export** — JSON and CSV exports with stable schemas and
  attachment filenames; validated atomic import of columns, cards, sub-cards,
  tags, custom fields, checklists, estimates and dates; board menu data actions
  with busy/success/error feedback. Refs #76.
- **OpenBridge board menu** — nested flyout board menu with grouped board, view,
  data and danger actions, keyboard/outside/Escape support and theme-aware
  styling. Refs #75.

### Changed

- **Light and dark themes only** — removed the multi-theme system and its CSS
  classic palettes; only Light and Dark remain, mapped to OpenBridge
  bright/dusk palettes with `data-theme="dark"`, consolidated LaCard semantic
  palette tokens and centralized JS color palettes. Refs #77.
- **Space view overflow** — constrained space panel board areas and non-board
  space views with internal scrolling and wrapped long card content. Refs #70.
- Bumped the web package version to 0.1.9.

### Removed

- **My cards navigation** — removed My cards from topbar/sidebar and the unused
  `/my` page; card search now includes space-accessible boards and returns
  sub-cards with filters. Refs #67.
- **Table view** — removed the BoardTable/ObcTable components, switcher entries,
  store view mode, styles and tests. Refs #74.

### Fixed

- **External profile images** — nginx CSP now permits external `https:`/`http:`
  avatar images and avatar rerenders after URL changes. Refs #64.
- **Board/sidebar visibility without spaces** — boards accessible through direct
  membership but whose space is not accessible are shown as standalone boards.
  Refs #65.

## v0.1.8 — 2026-12-19

### Added

- **Push coverage for chat** — opt-in `board_chat` and `space_chat` notification
  preferences; board/space chat posts create notifications and push delivery for
  eligible members (author excluded), mentions use the mention preference, push
  payloads deep-link to `/b/{boardID}` or `/s/{spaceID}`, and the service worker
  references existing icon assets. Refs #57.
- **Board member removal UI** — owner-only boards members manager in the header
  and "Remove from board" in the avatar profile overlay for removable non-owner
  members, with confirmation and snapshot/presence refresh. Refs #59.
- **Profile image URL** — additive `users.avatar_url` migration,
  `PATCH /v1/auth/me`, Settings save/clear/preview UI, and image rendering with
  initials fallback across members, presence, cards, comments, chats, user menu
  and profile overlay. Refs #60.
- **Agile point caps** — owner-managed board total and per-column point caps with
  warn/block enforcement, active non-done load (Done column or `done` subtracts
  points), optional day/week/month reset or Never, usage indicators in header and
  columns, and reset-aware snapshot refresh. Refs #61.

### Changed

- **Notification overlay** — notifications panel now portals to a fixed z-index
  1000 popover beside the bell, clamped to the viewport, with outside-click and
  Escape dismissal and focus restore. Refs #58.
- **Statistics donut** — donut now shows one slice per column (card count per
  column) with the total equal to all cards across columns; completion progress
  bar remains. Refs #62.

### Fixed

- Bumped the web package version to 0.1.8.

## v0.1.7 — 2026-12-18

### Added

- **Space-level chat** — dedicated chat per space (`GET/POST /v1/spaces/{spaceID}/chat`,
  read cursor, unread count) separate from board chat, with realtime user-event
  fan-out to space members and a `SpaceChatPanel` drawer in the space view.
  Refs #55.
- **Space aggregate views** — the space page now has Board / Table / Calendar /
  Statistics tabs. Board panels stack vertically; table, calendar and statistics
  merge data from every board in the space with board-prefixed columns. Space
  management moved behind a Manage space toggle. Refs #51.
- **Avatar profile overlay** — clicking member or online-user avatars opens a
  profile popover with name and email, closing on outside click and Escape.
  Refs #53.
- **Per-board sub-card collapse preference** — toolbar toggle persisting the
  default expanded/collapsed state of sub-cards per user and board. Refs #52.
- **OpenBridge table view** — sortable columns, OpenBridge tag cells, right-aligned
  numeric columns, narrow headers, and collapsible sub-card rows. Refs #47.

### Changed

- **Sidebar refinements** — removed the duplicate bottom `Boards` label, moved
  standalone boards above spaces under the top new-board action, and split the
  space accordion into a title link to the space overview plus an arrow toggle
  for the board list. Refs #48, #49.

### Removed

- **Facilitation** — removed the facilitation panel and timer, lock, private
  mode, and spotlight APIs, state, tests, and OpenAPI paths. Refs #46.
- **Member tags** — removed the member-tag UI, API, app/domain/postgres code,
  and dropped the tables in migration `00015_drop_member_tags.sql`. Refs #50.
- **Direct messages** — removed the Messages page/route, DM API, realtime event,
  types, and dropped DM tables in migration `00016_drop_direct_messages.sql`.
  Refs #54.

### Fixed

- Bumped the web package version to 0.1.7.

## v0.1.6 — 2026-12-17

### Added

- **Space admin role** — space owners can promote and demote non-owner members
  to `admin`. Admins manage and create boards inside the space (including
  standalone boards outside any space), but cannot delete the space, change
  ownership, or manage space membership. Adds
  `PATCH /v1/spaces/{spaceID}/members/{userID}`, role selector, admin badge,
  and admin-visible new-board action. Refs #39.
- **Board copy** — `POST /v1/boards/{boardID}/copy` copies columns, cards,
  sub-cards, checklists, tags, card-tag links, and templates into another
  space or outside any space (`target_space_id` omitted), remapping internal
  blockers and keeping assignees only when they belong to the destination.
  Comments, chat, notifications, invites, members, and the Meet link are
  excluded. Adds the **Copy board** action with a destination picker
  (`No space`) in the board header and sidebar menu. Refs #41.

### Changed

- **Sidebar refactor** — spaces use OpenBridge accordions, board actions move
  into a `⋮` overlay menu, reorder arrows point in the correct direction, board
  titles have stronger contrast and larger type, and the mobile sidebar uses
  an opaque readable background at ≤820px. Refs #40.

### Fixed

- **Outside-click dismissal** — every overlay, popover, and menu (card modal,
  board chat, mobile sidebar, notifications, templates, board share, tags,
  member tags, facilitation, user menu, column menu, and the new sidebar board
  menu) closes on outside click while keeping inside clicks, Escape, and focus
  behavior intact. Refs #42.
- Bumped the web package version to 0.1.6.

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
