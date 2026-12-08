# Licenses

## LaCard

LaCard is licensed under **AGPL-3.0-only**. The full text is in [`../LICENSE`](../LICENSE).

## OpenBridge Web Components

| Field | Value |
| --- | --- |
| Package | `@oicl/openbridge-webcomponents` |
| Pinned version | `2.1.1` |
| Published | 2026-11-12 |
| Apache-2.0 change date | 2027-05-11 (180 days after publication) |
| License before change date | AGPL-3.0-only |
| Source | <https://github.com/Ocean-Industries-Concept-Lab/openbridge-webcomponents> |

The version is pinned exactly in `web/package.json`. The UI footer links to the
LaCard source repository, which satisfies the AGPL network-use source offer for
the application source.

If the project ever needs a permissive license, the options are:

1. Keep the pinned version until its change date, after which it is also
   available under Apache-2.0.
2. Replace OpenBridge with an in-house token/component layer (no AGPL
   obligation from that dependency, but more UI work).

## Other dependencies

All other dependencies retain their own licenses. Notably:

- Go modules: see `go.sum` and each module's LICENSE.
- npm packages: see `web/package-lock.json` and each package's LICENSE.
- Noto Sans is distributed under the SIL Open Font License.
- PostgreSQL, Centrifugo, nginx, and Node.js have their own licenses.
