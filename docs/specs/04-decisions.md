# Decision log

Newest last. "Rejected" entries are as important as accepted ones.

| Date | Decision | Why |
| --- | --- | --- |
| 2026-12-23 | Go backend + vanilla ES-module front end, no build step, SQLite | "As vanilla as possible"; one static binary; easy single-pod hosting. |
| 2026-12-23 | Apply the Crème brutaliste design system as is | Owner's design system; tokens only. |
| 2026-12-23 | Single pod, `Recreate`, Longhorn PVC | SQLite allows one writer. |
| 2026-12-23 | Auth through pocket-id (OIDC, code + PKCE), server-side sessions | Owner's homelab SSO. |
| 2026-12-23 | Test locally before any cluster deploy | Owner's request. |
| 2026-12-23 | UI in French and English only; French default; browser language unless overridden | Owner's requirement. |
| 2026-12-23 | Per-user settings stored on the server (language, theme) | Follow the user across devices. |
| 2026-12-23 | BnF first, then Google Books, then Open Library, merged | Books are mostly French. |
| 2026-12-23 | BnF collection field is not a series | It is the publisher's collection (e.g. Folio junior). |
| 2026-12-23 | Covers copied locally, not hot-linked | Reliability and privacy. |
| 2026-12-23 | Google Books key comes from env/`.env` only; OAuth client id/secret are not needed | Never put secrets in chat or the repo. |
| 2026-12-23 | Hand-made SVG charts in design tokens, with tooltips and table views | No dependency; accessibility. |
| 2026-12-23 | Statistics: weighted pace (total pages / total days), skipping books without pages | Avoid small books skewing the pace. |
| 2026-12-23 | Never `pkill` by name or delete `./data`; test on another port with scratch data | The owner's dev server shares those. |
| 2026-12-24 | Dev login is opt-in (`BT_DEV_LOGIN=1` in `.env`), not forced by `make run` | Owner's request; pocket-id is the normal path. |
| 2026-12-24 | pocket-id client is Confidential; app still uses PKCE | Backend can hold a secret. |
| 2026-12-24 | Display name = pocket-id `display_name` claim first | What the owner sets in pocket-id. |
| 2026-12-24 | pocket-id is passkeys only: no password/MFA option; keep it, register several passkeys | A passkey is already multi-factor and phishing-resistant. Other IdPs (Authelia, Authentik, Keycloak) would only change three variables. |
| 2026-12-24 | Optional built-in HTTPS (`BT_TLS_*`) for local phone tests; **HTTPS/phone testing postponed** | Camera needs a secure origin; owner chose to drop it for now. |
| 2026-12-24 | PWA instead of an Android APK/Capacitor | Private use; passkeys/OIDC are fragile in a WebView. |
| 2026-12-24 | Roles from pocket-id groups: admin group `books-tracker-admin`; users group restricts access on the client | Single source of truth in the IdP; role withdrawn at next sign-in. |
| 2026-12-24 | Admin scope v1: users, catalog delete/merge, any user's reads; rest "later" | Owner: "we will complete later". |
| 2026-12-24 | Merge needs two ticked books and an explicit choice of the book to keep; no default | A default could delete the wrong book, irreversible. |
| 2026-12-24 | Reads privacy: opt-out switch, default shared; private readers hidden and refused; admins keep access | Original rule was "everything visible"; the owner wants a choice. Admins need access to manage. |
| 2026-12-24 | Busy overlay (animated book) for lookup, scan lookup and save | Perceptible latency; shown after 200 ms to avoid flashes. |
| 2026-12-24 | "Add a book" page renamed **Library**, route `#/library` (alias `#/add`), group title "Menu" | The page is mostly catalog search. |
| 2026-12-24 | Menu order: My reads, Statistics, Library, Readers, Settings; Administration set apart | Owner's request. |
| 2026-12-24 | Documentation follows Diátaxis under `docs/` (tutorials, how-to, reference, explanation); specs stay in `docs/specs/` | Owner's request; each kind of page has one job. |
| 2026-12-24 | Application version lives in the `VERSION` file (SemVer, `-dev` between releases), injected at build time; the changelog uses the same numbers; a test keeps them consistent | Owner: versioning used by the changelog and shown in the footer. |
| 2026-12-24 | Footer shows the version; clicking it opens a "What's new" dialog (`WHATS_NEW.md` embedded in the binary, served by `/api/changelog`). `CHANGELOG.md` stays the detailed technical history and is not shown in the app | Owner's request: the displayed notes must be short and plain-language. |

## Rejected or postponed

- Password + TOTP in pocket-id: not offered by pocket-id.
- Android APK/TWA/Capacitor: not needed for a private installation (revisit for the Play Store).
- Rankings, goals, social features, comics/manga: out of scope for now.
- Audit log for admin actions, adding a read on behalf of a user, general settings page: not requested yet.
