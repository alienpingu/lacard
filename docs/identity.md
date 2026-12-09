# Identity and access

## Accounts

- Email and password, stored in `users`.
- Passwords are hashed with **Argon2id** (64 MiB, 3 passes, 2 lanes) and stored
  as a PHC string. Minimum length is 12 characters.
- Emails are normalized to lowercase and unique case-insensitively.
- Self-registration is enabled by default. Set `LACARD_ALLOW_REGISTRATION=false`
  to close it (existing accounts can still sign in).

## Browser sessions

`POST /api/v1/auth/register` and `POST /api/v1/auth/login` create a session and
set the `lacard_session` cookie:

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
header using `LACARD_PUBLIC_URL`. This complements SameSite=Lax against
cross-origin state changes.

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

### CLI login

`POST /api/v1/auth/token` verifies email and password and returns a PAT. It is
rate-limited and does not create a browser session. This is the endpoint a
future `lacard auth login` command will call.

## Social login

Google and GitHub OAuth 2.0/OIDC sign-in is optional and configured by
environment:

| Variable | Meaning |
| --- | --- |
| `LACARD_OAUTH_GOOGLE_CLIENT_ID` / `_SECRET` | Enable Google when both are set |
| `LACARD_OAUTH_GITHUB_CLIENT_ID` / `_SECRET` | Enable GitHub when both are set |
| `LACARD_OAUTH_STATE_SECRET` | HMAC secret for the signed OAuth state |

A provider with only one of its two credentials fails startup. Providers whose
credentials are absent are disabled and hidden on the login page. The redirect
URI is `<LACARD_PUBLIC_URL>/api/v1/auth/oauth/{provider}/callback`.

The flow uses Authorization Code with PKCE, a signed state JWT (provider,
verifier, redirect, 10-minute expiry), and requires a provider-verified email.
An existing email/password account with the same verified email is linked
instead of duplicated; otherwise an account is created only when
`LACARD_ALLOW_REGISTRATION=true`. Linked identities live in `oauth_accounts`.

Endpoints:

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/v1/auth/oauth/providers` | Enabled provider names |
| GET | `/v1/auth/oauth/{provider}/start` | Redirect to the provider |
| GET | `/v1/auth/oauth/{provider}/callback` | Validate, link, set session, redirect |

## Rate limits

In-memory fixed-window limits per client IP:

| Endpoint | Limit |
| --- | --- |
| `POST /v1/auth/login` | 10/minute |
| `POST /v1/auth/register` | 10/minute |
| `POST /v1/auth/token` | 10/minute |
| `POST /v1/auth/tokens` | 30/minute |

This protects a single API instance. When running multiple API replicas, move
the limiter to Redis or a gateway.

The API assumes it is reachable only through nginx, which overwrites
`X-Forwarded-For` with the actual client address. Do not publish the API port
directly.

## Board access control

| Role | Read board | Edit content | Rename / delete board | Add / remove members |
| --- | --- | --- | --- | --- |
| `owner` | yes | yes | yes | yes |
| `member` | yes | yes | no | no |

- Any member may create/rename/delete columns, cards, sub-cards, checklists, and tags.
- Only the owner may rename or delete the board and manage membership.
- The creator becomes the owner. A partial unique index enforces one owner per
  board.
- Members are added by email; the account must already exist.
- Owners cannot remove themselves in v1; ownership transfer is not supported.
- Every board lookup is scoped by the caller's membership. A missing membership
  returns **403**, not 404, so board existence is not revealed.
- Board listings only include boards the caller belongs to.
- Renaming a board increments `boards.version`, which will drive realtime
  ordering in milestone 4.

## Endpoints

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| POST | `/v1/auth/register` | public | Create an account and session |
| POST | `/v1/auth/login` | public | Create a session |
| POST | `/v1/auth/logout` | optional | Delete the current session |
| GET | `/v1/auth/me` | required | Current account and credential kind |
| POST | `/v1/auth/token` | public (+rate limit) | CLI login: password → PAT |
| POST | `/v1/auth/tokens` | required | Create a PAT |
| GET | `/v1/auth/tokens` | required | List PAT metadata |
| DELETE | `/v1/auth/tokens/{tokenID}` | required | Revoke a PAT |
| GET | `/v1/boards` | required | Boards for the caller |
| POST | `/v1/boards` | required | Create a board (caller becomes owner) |
| GET | `/v1/boards/{boardID}` | member | Board plus members |
| PATCH | `/v1/boards/{boardID}` | owner | Rename |
| DELETE | `/v1/boards/{boardID}` | owner | Delete |
| POST | `/v1/boards/{boardID}/members` | owner | Add an existing user |
| DELETE | `/v1/boards/{boardID}/members/{userID}` | owner | Remove a member |

Interactive documentation is served at `/api/docs`; the OpenAPI document is at
`/api/openapi.json`.
