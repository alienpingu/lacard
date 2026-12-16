# Web UI

The SPA is built with **SvelteKit 3**, **Svelte 5 runes**, and **Vite**, with
`adapter-static` in SPA mode (`ssr = false`). nginx serves the static build and
proxies `/api/` and `/connection/`.

## Routes

| Route | Purpose |
| --- | --- |
| `/` | Public landing page; redirects signed-in users to `/boards` |
| `/login` | Sign in |
| `/invite/{token}` | Accept a board invitation |
| `/boards` | Board list and board creation |
| `/b/{boardId}` | Board view (columns, table, calendar, statistics) |
| `/b/{boardId}/c/{cardId}` | Board view with the centered card modal open |
| `/my` | Cards assigned to the current user |
| `/settings` | Profile, theme, personal access tokens |
| `/admin` | Admin user management (admins only) |
| `/s/{spaceId}` | Space overview and space mode |

The authenticated routes live under a SvelteKit route group, `(app)`, whose
layout checks `/auth/me` and redirects to `/login` when needed.

## State and API

- `openapi-typescript` generates `src/lib/api/schema.d.ts` from the committed
  `api/openapi.json`. Run `make api-types` with the API running to refresh both.
- `openapi-fetch` provides the typed client with `credentials: 'include'` and a
  `/api` base URL.
- Runes stores:
  - `session` — current user and login/logout.
  - `boards` — sidebar board list.
  - `board` — the active snapshot, mutations, and filters.
  - `theme` — OpenBridge palettes (`bright`, `day`, `dusk`, `night`) plus the
    classic editor schemes listed below.
  - `toasts` — transient success/error messages.
- Board filters live in the board store, so opening a card does not reset them.
  Switching boards resets filters.

## Board view

- Columns are horizontally scrollable; cards are ordered by `position`.
- Cards can be dragged between columns and reordered with `svelte-dnd-action`.
  Pointer drops persist once; keyboard drags commit when drag mode ends. Touch
  drags use a short start delay so scrolling a column still works. The library
  provides screen-reader instructions.
- Dragging is disabled while filters are active, because reordering a filtered
  list would be ambiguous. A hint explains this.
- Empty columns expose a larger drop target with a visual hint while dragging.
- Filters: text search, “My cards”, tag, and due (`all`, `overdue`, `today`,
  `week`). Filtering happens client-side against the snapshot.
- Column actions: rename and delete (delete requires an empty column).
- Card actions: quick complete checkbox, open the card modal.
- Child cards render grouped under their parent, with their own completion checkbox,
  due/estimate badges, and links. The group can be collapsed.
- Every card shows its own estimate plus a `+(sub-card total)` rollup; the estimate
  total always includes the full subtree.
- Board views: **Board**, **Table**, **Calendar**, and **Statistics**. Filters
  apply to every view. The active view is kept while a card is open.
- **Table** uses the OpenBridge `obc-table` component with hierarchical rows,
  sortable-friendly columns, completion toggles, comments, and rollup totals.
- **Calendar** offers month, week, and day views. Cards with dates render as
  spanning start→due bars or timed events; month cells show `+N more` for busy
  days, the week/day grid has an all-day lane, overlap-aware timed blocks, and a
  current-time line. Selecting a day header opens the day view, and clicking an
  event opens the card. The view and anchor date survive opening a card.
- **Statistics** shows completion, overdue/today/week counts, blocked and
  unassigned cards, estimate totals, comment totals, and breakdowns by column,
  assignee, and tag.

## Card modal

- Centered Trello-style modal with a two-column layout: content on the left,
  properties on the right; single column on narrow screens.
- Title and description edit on blur/Enter.
- Start and end (due) dates with native `datetime-local` inputs and clear actions.
- Numeric estimate in points, plus the sub-card rollup and combined total.
- One blocking card selected from the board; blocked state clears automatically when the
  blocker is completed.
- Assignee selector limited to board members.
- Tag toggles; new tags can be created inline.
- Checklist with progress, add, toggle, and delete.
- Sub-cards with completion, due badges, and links to their own modal.
- Comments: plain-text composer, author avatars, relative timestamps, and inline
  edit/delete for the author or board owner.
- Move to another column (top-level cards only).
- Delete with confirmation.
- Escape, the backdrop, or the close button dismiss the modal; focus is trapped
  while it is open.

## Themes

The built-in OpenBridge palettes are `bright`, `day`, `dusk`, and `night`.
Thirteen classic editor schemes are layered on top: One Dark, Material Theme
UI, Dracula, Catppuccin, Atom One, Darcula Darker, Nightfall, Hiberbee,
Gradianto, Xcode-Dark, Trash Panda, Gerry Themes, and Monokai Pro.

A classic theme sets its own raw palette on `data-theme` and maps it onto the
OpenBridge semantic tokens in `app.css`; `data-obc-theme` still supplies every
token the theme does not override, so web components keep working. The choice
is persisted in `localStorage` and exposed in both the user menu and
`/settings`.

## Shell

The sidebar collapses with an arrow toggle and remembers the choice in
`localStorage`. On mobile the existing off-canvas menu and scrim are unchanged.

## My cards and settings

- **/my** calls `/v1/me/cards` with the browser timezone for `due=today` and
  shows board name, due state, completion, estimate, start date, and blocked state.
- **/settings** manages theme, logout, and personal access tokens. Tokens are
  shown once, can be copied, and can be revoked.
- **/admin** lists/searches users and lets admins create, rename, disable,
  promote/demote, and reset passwords.
- **/invite/{token}** previews an invitation; existing accounts confirm their
  password and new accounts choose a display name and password.
- **/s/{spaceId}** shows shared space members and boards, creates/adds boards,
  and toggles **Space mode** with compact panels, previous/next arrows, and
  keyboard left/right navigation.
- Sidebar board groups support rename/delete, up/down arrow reordering and
  `Alt+↑/↓`; board headers expose delete and an optional **Join call** Meet link.
- Board owners can invite by email with suggestions, create copyable invite
  links, and revoke/regenerate pending invites.

## Realtime

- The app opens one Centrifugo WebSocket after login and subscribes to the
  active `board:<id>` channel with a short-lived subscription token.
- `board_version` hints trigger a debounced snapshot refetch; a gap or reconnect
  refetches immediately. Local mutations still reload after the write.
- Presence is shown next to board members as online avatars with a count.
- Leaving a board unsubscribes; signing out closes the connection.

## Accessibility

- OpenBridge tokens supply the palette, typography, and 48 px touch targets.
- Focus-visible rings, semantic buttons/links/forms, and labelled controls.
- Cards use a separate completion checkbox and link so keyboard users can do
  either action.
- Drag-and-drop supports keyboard via the library; filters pause drag mode.
- `prefers-reduced-motion` disables non-essential transitions.

## Known limitations (v1)

- Column reordering is available in the API/CLI but not yet in the UI.
- Checklist item reordering is not exposed; items append in creation order.
- Sub-cards cannot be reparented or promoted to top-level cards (API rule).
- Column reordering, checklist reordering, and sub-card reparenting remain
  API/CLI-only operations.
