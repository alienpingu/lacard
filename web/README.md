# LaCard web

SvelteKit 3 + Svelte 5 + Vite, built as a static SPA and served by nginx.

```bash
npm install
npm run dev      # http://localhost:5173, proxies /api and /connection
npm run check    # svelte-check
npm run lint     # Prettier + ESLint
npm test         # Vitest (metadata, date, tree filters)
npm run build    # static output in build/
```

## Routes

| Route                     | Page                             |
| ------------------------- | -------------------------------- |
| `/`                       | Landing page                     |
| `/login`, `/register`     | Auth                             |
| `/boards`                 | Board list                       |
| `/b/[boardId]`            | Board view                       |
| `/b/[boardId]/c/[cardId]` | Board + card drawer              |
| `/my`                     | Assigned cards                   |
| `/settings`               | Theme and personal access tokens |

## Typed API client

`src/lib/api/schema.d.ts` is generated from `../api/openapi.json` (repository
root) by `openapi-typescript`. Regenerate from the repository root with:

```bash
make api-types   # requires the API on :8080
```

The generated schema is excluded from Prettier and ESLint.

The OpenBridge design system is pinned to `2.1.1`; see `../docs/licenses.md`
before upgrading.
