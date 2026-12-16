# Identity and access

## Accounts

- Email and password, stored in `users`.
- Passwords are hashed with **Argon2id** (64 MiB, 3 passes, 2 lanes) and stored
  as a PHC string. Minimum length is 12 characters.
- Emails are normalized to lowercase and unique case-insensitively.
- Public self-registration is disabled. Accounts are created by accepting a
  board invite link or from the admin section.
- Bootstrap admins with `LACARD_ADMIN_EMAILS` (promotes existing accounts) or
  `LACARD_BOOTSTRAP_ADMIN_EMAIL` + `LACARD_BOOTSTRAP_ADMIN_PASSWORD` (creates
  the first admin when missing).
- Admins can disable accounts; disabled users cannot sign in or use existing
  sessions/tokens.

## Browser sessions

`POST /api/v1/auth/login` creates a session and sets the `lacard_session`
cookie:

| Attribute | Value |
| --- | --- |
| HttpOnly | yes |
| SameSite | Lax |
| Path | `/` |
| Secure | `LACARD_COOKIE_SECURE` (set `true` behind HTTPS) |
| Lifetime | `LACARD_SESSION_TTL`, default 30 days |

Only the SHA-256 hash of the session token is stored in `sessions`. Logout
deletes the session row and sends an expired cookie.

Cookie-authenticated unsafe requests are also checked against the `Origin`
header using `LACARD_PUBLIC_URL`.

## Personal access tokens

Personal access tokens (PATs) are the credential for CLI and MCP clients.

- Format: `lacard_pat_` + 32 random bytes (base64url). The raw value is shown
  **once** at creation.
- Storage: SHA-256 hash plus a display prefix such as `lacard_pat_TQDV...`.
- Scopes: `read` and/or `write`; both by default.
- Lifetime: `LACARD_TOKEN_TTL`, default 90 days. `expires_in_days: 0` means no
  expiry.
- `last_used_at` is updated at most once every five minutes per token.
- Revoking the token used by the current request is allowed; the next request
  fails with 401.

## Invitations

- Board owners create email-targeted invite links; the raw token is returned
  once in `accept_url` and only its SHA-256 hash is stored in `board_invites`.
- Invites expire after 7 days and can be listed, revoked, or regenerated.
- Accepting an invite for an existing account requires that account's
  password. Accepting for a new email creates the account (display name +
  password), signs the user in, and adds board membership atomically.
- `GET /v1/boards/{boardID}/invite-suggestions?q=` returns non-member account
  suggestions to board owners for the invite dialog.

## Admin

Admin-only endpoints live under `/v1/admin/users`:

- `GET` list/search accounts
- `POST` create an account (email, display name, password, admin flag)
- `PATCH /v1/admin/users/{userID}` update name, admin role, disabled state, or
  reset password

The last active admin cannot be disabled or demoted, and an admin cannot
disable their own account.

## Rate limits

In-memory fixed-window limits per client IP:

| Endpoint | Limit |
| --- | --- |
| `POST /v1/auth/login` | 10/minute |
| `POST /v1/auth/token` | 10/minute |
| `POST /v1/auth/tokens` | 30/minute |

## Board access control

| Role | Read board | Edit content | Rename / delete board | Add / remove members |
| --- | --- | --- | --- | --- |
| `owner` | yes | yes | yes | yes |
| `member` | yes | yes | no | no |

- Any member may create/rename/delete columns, cards, sub-cards, checklists, and tags.
- Only the owner may rename/delete the board or manage membership.
- The creator becomes the owner. A partial unique index enforces one owner per
  board.
- Members are added directly by email or through a board invite link.
- A space shares membership across all its boards: space owner = owner on every
  board in the space, space member = member on every board in the space.
  Effective access is the union of direct board membership and space membership.
- Owners cannot remove themselves in v1; ownership transfer is not supported.
- Every board lookup is scoped by the caller's membership. A missing membership
  returns **403**, not 404, so board existence is not revealed.
- Board listings include boards visible directly or through a space.

## Endpoints

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| POST | `/v1/auth/login` | public | Create a session |
| POST | `/v1/auth/logout` | optional | Delete the current session |
| GET | `/v1/auth/me` | required | Current account and credential kind |
| POST | `/v1/auth/token` | public (+rate limit) | CLI login: password → PAT |
| POST/GET | `/v1/auth/tokens` | required | Create/list PATs |
| DELETE | `/v1/auth/tokens/{tokenID}` | required | Revoke a PAT |
| GET/POST | `/v1/admin/users` | admin | List/create users |
| PATCH | `/v1/admin/users/{userID}` | admin | Update/disable/promote/reset user |
| GET/POST | `/v1/boards` | required | List/create boards (`space_id` optional) |
| GET/PATCH/DELETE | `/v1/boards/{boardID}` | member/owner | Get, rename/meet link, delete |
| GET | `/v1/boards/{boardID}/invite-suggestions` | owner | Account suggestions |
| GET/POST | `/v1/boards/{boardID}/invites` | owner | List/create invite links |
| DELETE | `/v1/boards/{boardID}/invites/{inviteID}` | owner | Revoke invite |
| POST | `/v1/boards/{boardID}/invites/{inviteID}/regenerate` | owner | New link |
| GET | `/v1/invites/{token}` | public | Preview invite |
| POST | `/v1/invites/{token}/accept` | public | Accept and start session |
| GET/POST | `/v1/spaces` | required | List/create spaces |
| GET/PATCH/DELETE | `/v1/spaces/{spaceID}` | member/owner | Space detail/rename/delete |
| POST/DELETE | `/v1/spaces/{spaceID}/members[/{userID}]` | owner | Manage shared members |
| POST/DELETE | `/v1/spaces/{spaceID}/boards[/{boardID}]` | owner | Add/remove boards |
| PUT | `/v1/spaces/{spaceID}/boards/order` | owner | Reorder space boards |

Interactive documentation is served at `/api/docs`; the OpenAPI document is at
`/api/openapi.json`.
