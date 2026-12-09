# Changelog

All notable changes to LaCard are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions use
semantic versioning.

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
