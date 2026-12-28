# Technical specification

## Stack (as vanilla as possible)

- **Backend**: Go, standard library HTTP, `modernc.org/sqlite` (pure Go, no cgo), single static binary.
  `go-oidc` + `x/oauth2` for sign-in.
- **Frontend**: vanilla ES modules, hash router, no build step, no framework. The only third-party code is ZXing 0.21.3
  (Apache-2.0, vendored in `web/static/vendor/zxing`) as a barcode decoder fallback when `BarcodeDetector` is missing.
- The front end is embedded in the binary (`web/web.go`); `BT_WEB_DIR` serves it from disk during development.
  Static files are sent with `Cache-Control: no-cache`.

## Data model (SQLite, WAL, one connection)

Migrations are embedded and applied at startup (`internal/store/migrations/NNN_*.sql`).

| Migration | Adds |
| --- | --- |
| 001 | `users`, `sessions` (token hashes), `authors`, `books`, `book_authors`, `reads` (with CHECK constraints) |
| 002 | `users.language` |
| 003 | `users.theme` |
| 004 | `login_states` (in-flight OIDC logins) |
| 005 | `users.is_admin` |
| 006 | `users.share_reads` (default 1) |

Key rules: `books.isbn13` unique when present; `reads.book_id` is `ON DELETE RESTRICT` (a book with reads cannot be
deleted, merge it); deleting a user cascades to their reads and sessions; `reads` dates are validated by CHECKs.

## HTTP API

Errors are JSON `{code, error}` with stable codes, translated by the front end (`api.<code>` keys).
All `/api/*` routes need a session cookie unless noted.

| Route | Purpose |
| --- | --- |
| `GET /healthz` | liveness (no auth) |
| `GET /api/config` | `{dev_login, oidc}` (no auth) |
| `GET/PUT /api/me` | current user; partial update of `language`, `theme`, `share_reads` |
| `GET /api/users` | readers who share their reads (plus the caller) with counts |
| `GET/POST /api/books`, `GET/PUT /api/books/{id}` | catalog search and edit |
| `POST /api/import/resolve` | one CSV row -> catalog book, online edition + cover, or candidates (writes nothing; the browser creates books and reads afterwards) |
| `GET /api/lookup/search?q=` | editions by title from BnF / Google / Open Library (`lookup.Search`), merged by ISBN |
| `GET /api/covers/search?isbn=` | find and store a cover by ISBN (`{cover_file}` or 404 `cover_not_found`) |
| `PUT/DELETE /api/books/{id}/cover` | raw image body (JPEG/PNG/WebP, 5 MB max) |
| `GET /api/lookup?isbn=` | existing book, or merged online metadata |
| `GET/POST /api/reads` (`?user=ID`), `PUT/DELETE /api/reads/{id}` | reads; others' reads refused with `reads_private` |
| `GET /covers/{name}` | cover files, immutable cache |
| `GET /api/admin/users`, `DELETE /api/admin/users/{id}` | administrators only |
| `GET /api/admin/backup/archive` | zip: database snapshot + referenced covers + manifest |
| `POST /api/admin/restore` | restore from the zip or a bare `.db`: one transaction (ATTACH, empty all tables, refill common columns, `foreign_key_check`), sessions dropped, previous database kept in `pre-restore/` |
| `GET /api/admin/backup/database` | download a consistent copy of the database (VACUUM INTO a temp file next to the DB, sessions and login states stripped, removed afterwards) |
| `POST /api/admin/users/{id}/reads` | add a read for that user (same validation; 404 if the user or book is unknown) |
| `PUT/DELETE /api/admin/reads/{id}` | edit/delete any read (same validation) |
| `GET /api/admin/books`, `DELETE /api/admin/books/{id}`, `POST /api/admin/books/{id}/merge` | catalog administration |
| `GET /auth/login`, `GET /auth/callback`, `POST /auth/logout` | OIDC flow and sign-out |
| `GET /auth/dev?name=` | dev login, only when `BT_DEV_LOGIN=1` |

## Authentication and authorisation

- **OIDC with pocket-id** (`https://id.zgurl.fr`): authorization code + PKCE (S256), `state` bound to the browser by a
  cookie and stored server side (single use, 10 min), `nonce` checked in the ID token, discovery done lazily.
  Scopes: `openid profile email groups`. ID token algorithms accepted: RS256, PS256, ES256, ES384.
- The user is matched on the `sub` claim. Display name = `display_name`, else `name`, else `preferred_username`, else
  `given_name`, else the e-mail local part.
- Administrator = the `groups` claim contains `BT_ADMIN_GROUP`; refreshed at each sign-in.
- Sessions: random token in an HttpOnly, SameSite=Lax cookie (`Secure` when `BT_PUBLIC_URL` is https), only the SHA-256
  hash is stored; named `__Host-session` when Secure. Dev login sets the user named `admin` as administrator, and the
  program refuses to start with `BT_DEV_LOGIN=1` when `BT_PUBLIC_URL` is https.
- Admin routes refuse sessions older than 24 h (`403 admin_reauth`): the role is only read at sign-in.
- CSRF: `http.CrossOriginProtection` rejects cross-origin state-changing requests (Origin / Sec-Fetch-Site).
- Headers: CSP (`script-src 'self'`, no inline script; inline styles allowed), Permissions-Policy (camera for self only),
  HSTS when Secure, plus nosniff, X-Frame-Options DENY, Referrer-Policy same-origin.
- pocket-id offers passkeys only (no password, no TOTP). See `docs/how-to/connect-pocket-id.md`: Confidential client, callback
  `<BT_PUBLIC_URL>/auth/callback`, allowed groups = users and admin groups.

## Online sources and covers

- `internal/lookup`: BnF SRU (UNIMARC), Google Books (needs `GOOGLE_BOOKS_API_KEY`; skipped without it, the anonymous
  quota is 0), Open Library; run concurrently, merged by provider priority (BnF, Google, Open Library).
- BnF field `225` is the publisher's collection, **not** a series: ignored. Series only from BnF `200$h/$i` or Open
  Library `series`; always editable.
- Cover search (`lookup.CoverCandidates`, `CoverStore.Find`): candidates in order BnF (ark from the SRU record
  identifier), Epagine, Open Library by ISBN, the provider cover, Google Books by ISBN, Amazon by ISBN-10; downloaded in
  parallel, the first success in list order wins, the others are cancelled and their files deleted. `GET /api/lookup`
  returns the stored `cover_file`; books accept `cover_file` (must be an existing stored name) or `cover_url`.
  Unreferenced cover files older than 24 h are purged hourly.
- Covers are downloaded by the server from an allowlist (openlibrary.org, archive.org, books.google.com,
  googleusercontent.com, gstatic.com, catalogue.bnf.fr, images.epagine.fr, images-na.ssl-images-amazon.com), https only,
  sniffed image type, 5 MB max, images under 4 KiB rejected as placeholders, stored in
  `data/covers` under content-hash names. Deleting or merging a book removes its cover file when nothing uses it; so does replacing or removing a cover.
- Rate limits (per user, in memory, token bucket, `429 rate_limited` + `Retry-After`): lookups 20 then 1 per 3 s, cover
  uploads 10 then 1 per 6 s, book create/update 30 then 1 per 2 s. Data directory 0750, cover files 0640.

## Configuration (environment)

`BT_ADDR` (`:8080`), `BT_DATA_DIR` (`./data`), `BT_WEB_DIR`, `BT_DEV_LOGIN`, `BT_SECURE_COOKIES`, `BT_PUBLIC_URL`,
`BT_OIDC_ISSUER`, `BT_OIDC_CLIENT_ID`, `BT_OIDC_CLIENT_SECRET`, `BT_ADMIN_GROUP`, `GOOGLE_BOOKS_API_KEY`
(or `BT_GOOGLE_BOOKS_API_KEY`), `BT_TLS_CERT` + `BT_TLS_KEY` (local HTTPS only). A partial OIDC configuration stops the
program at startup. Secrets live in a git-ignored `.env` locally and in a Kubernetes Secret in the cluster, never in
the repository or in chat.

## Deployment

Self-hosted on the owner's homelab Kubernetes: one pod, `Recreate` strategy (SQLite has one writer), Longhorn PVC on
`/data`, distroless non-root image, read-only root file system, ConfigMap + Secret (`deploy/k8s/book-tracker.yaml`,
`CHANGE_ME` placeholders, no Ingress yet). Backups: Longhorn snapshots (and `sqlite3 .backup`). TLS terminates at the
ingress. Always test locally first (`make run`, `make test`); never run `kubectl` against the cluster without asking.

## PWA

`manifest.webmanifest`, icons generated by `scripts/make-icons.py` from design tokens, `sw.js`: never intercepts
`/api` or `/auth`, static files network-first with cache fallback, covers cache-first. Bump `CACHE` in `sw.js` when
the rules change.

## Testing

`make test` = `go vet` + `go test ./...` + `node --test web/static/js/*.test.mjs`. Covered: store, API flows, admin
rights, OIDC against a fake identity provider (PKCE, state replay, nonce, groups), lookup parsers on fixtures, i18n
key parity, scan helpers, statistics, chart ticks. Browser checks are done manually on a scratch server on another port
with scratch data.
