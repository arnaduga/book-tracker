# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html); the version is in the `VERSION` file
([details](docs/reference/versioning-and-releases.md)).

## [Unreleased]

## [1.1.0] - 2026-12-28

### Added

- Import of reads from a CSV file, in Settings (`#/settings/import`). The browser reads the file (`csv.js`: comma,
  semicolon or tab delimiter, quoted cells, BOM, French or ISO days, English or French headers) and sends the rows one
  by one to `POST /api/import/resolve` (`importer.go`). The server returns which book a row is: already in the catalog
  (by ISBN, by title with a common author, or by series and number), found online (full metadata and cover, ready to
  be posted to `POST /api/books`), several possible editions (ranked by a score of title, authors, publisher and
  year; a volume number that differs divides the title score; `T1`/`Tome 1` in a source title is read as a number), or
  not found (created from the CSV). The user reviews every line, can pick another edition, and only then does the
  browser create the missing books and the reads with the existing endpoints. A read already present (same book and
  dates) is skipped, so a second import changes nothing. 500 lines at most.
- The import analysis shows the busy overlay with a progress bar, the line count and an estimated time left (`eta.js`: mean of the last 8 lines, rounded to 5 s or the minute), and a Cancel button that stops the analysis. `busyOverlay` returns a hide function that also has `update({message, detail, progress})`.
- `docs/how-to/import-reads-from-a-csv-file.md`.

### Changed

- Statistics: the pages of a read are spread over its reading days (first and last day included) instead of all
  counting in the finish month. A book read from 25 May to 15 June (22 days) gives 7/22 of its pages to May. Applies to
  the monthly chart, the yearly chart and the "Pages read" figure, which now equals the sum of the chart's bars; shares
  are whole numbers summing to the book's pages (`pageShares` in `stats.js`). The "books" chart still counts a book in
  its finish month.
- Requests to `catalogue.bnf.fr` (record searches and cover downloads) are spaced by at least 500 ms, process-wide.
  The catalogue resets the connections of a client that goes too fast, as a 38-line import showed.

## [1.0.0] - 2026-12-28

First stable release. It follows 0.1.0, the first deployment.

### Added

- Cover lookup by ISBN from sources that do not depend on the metadata providers (`internal/lookup/cover.go`), tried in
  parallel and kept in priority order: BnF catalogue image (through the record's ark, which the SRU response carries),
  Epagine (Hachette Livre distribution), Open Library by ISBN, the cover announced by a metadata source, Google Books by
  ISBN (no key), then the historical Amazon image server by ISBN-10 (unofficial, last resort). The first source that
  gives a real image wins and the other downloads are cancelled; files stored by the losers are deleted.
- `GET /api/lookup` now stores the cover and returns its name (`cover_file`) next to the metadata, so the form shows it
  **before** the book is saved, or tells the user that none was found. `POST`/`PUT /api/books` accept that `cover_file`
  (a name that does not match an existing stored cover is ignored); `cover_url` still works.
- `GET /api/covers/search?isbn=` and a "Find online" button in the book form, to look for a cover for a book that has
  none (rate limited like the lookup).
- Hourly cleanup of cover files that no book uses and that are older than 24 h (covers fetched by a lookup that was
  never saved) and of interrupted `.tmp` downloads.
- Catalog search finds a book by an ISBN written in any form (hyphens, ISBN-10), not only by its bare ISBN-13.
- When nothing in the catalog matches a typed title, the add page offers "Add « title »", which searches the online
  sources by title: one edition goes straight to the form (filled in from its ISBN), several open a selection dialog,
  none falls back to a manual sheet. An ISBN field (keeping the typed title) and a manual link remain available.
- `GET /api/lookup/search?q=` (rate limited like the lookup): editions found by title, each with its ISBN-13.
  `lookup.Searcher` is implemented by BnF (SRU `bib.title`, printed texts), Google Books (`intitle:`, needs the key)
  and Open Library (`search.json`, first ISBN-13 of the work); results are merged by ISBN, BnF first, 15 at most.
- Barcode scanner: asks the camera for 1920x1080 (the default stream is often 640x480), continuous focus and exposure
  when supported, a flashlight button when the device has one, and the ZXing fallback now decodes only the central
  band of the frame at full resolution.
- Barcode scanner, low light: the ZXing path stretches the grey levels (2nd to 98th percentile) before binarizing and
  tries both binarizers; the camera zooms to 1.5x when it can; the loop waits for a new video frame
  (`requestVideoFrameCallback`) instead of polling; after about 2 s of dark frames the dialog says so and points to the
  light. Tested on generated EAN-13 images (`scan.test.mjs`), including a dim, flat one that ZXing alone cannot read.

- Administration: **full backup** (`GET /api/admin/backup/archive`), a zip with `book-tracker.db` (users, books,
  authors, reads, settings; sessions and pending logins removed), the cover images the books use under `covers/`, and
  a `manifest.json`. The database-only download stays.
- Administration: **restore** (`POST /api/admin/restore`, raw body, the zip or a bare `.db`, 2 GiB at most). The data is
  copied table by table from the uploaded file (`ATTACH`, all tables emptied first because deleting users cascades,
  then refilled) in a single transaction with deferred foreign keys and a `foreign_key_check` before the commit, so a
  refused or failing restore leaves the live database untouched. Refused: not a SQLite file, failed
  `integrity_check`, missing tables, a schema newer than the application (`restore_too_new`). A backup from an older
  schema is accepted: columns it lacks take their defaults. Cover entries are only written under the name that is the
  hash of their bytes and only if they are images; any other entry is ignored. Sessions are dropped: everyone, the
  administrator included, signs in again. The previous database is kept in `<data dir>/pre-restore` (newest three).
  The UI asks to type a confirmation word.

### Changed

- Allowed cover hosts now include `catalogue.bnf.fr`, `images.epagine.fr` and `images-na.ssl-images-amazon.com`.
- Placeholder detection: any downloaded image under 4 KiB is rejected (the sources answer 200 with stock "no image"
  pictures of 1 to 3 KB, which the former 1.5 KB limit let through).
- Covers are downloaded in parallel, so the cover test double is concurrency-safe (`-race` clean).

## [0.1.0] - 2026-12-27

First release, deployed on `books.zgurl.fr`.

### Added

- Reading log: `reads` table (several reads per book), start and end dates validated as real days, end not before start,
  not in the future (2 days of slack for time zones); owners edit or delete their own reads only.
- Shared book catalog: search over title, series, ISBN and author (`LIKE` with escaping); create by ISBN or by hand;
  ISBN-13 normalised and checksum-verified, ISBN-10 converted; any signed-in user can edit a sheet or its cover.
- ISBN lookup (`GET /api/lookup`): BnF (SRU, UNIMARC), Google Books (needs `BT_GOOGLE_BOOKS_API_KEY`) and Open Library are
  queried in parallel with an 8 s timeout each and merged field by field, BnF first. The catalog is checked before any
  online call.
- Covers: downloaded server-side from an allowlist into `data/covers` under content-hash names, or uploaded
  (`PUT /api/books/{id}/cover`, resized in the browser, 5 MB maximum, type sniffed from the content).
- Camera scan: native `BarcodeDetector`, with a vendored ZXing 0.21.3 fallback (iOS).
- Statistics (`#/stats`, `#/readers/:id/stats`): per year or all time; hand-made SVG charts with tooltips and a table
  view; pure logic in `js/stats.js`.
- Readers page and per-user "share my reads" switch (`users.share_reads`, migration 006): private readers are hidden
  from the list and `GET /api/reads?user=` answers `403 reads_private`; administrators can still see them.
- French and English interface (`js/i18n.js`, key parity tested), per-user language and theme stored server-side.
- Sign-in with pocket-id: OpenID Connect code flow with PKCE (S256), state cookie plus server-side single-use state,
  nonce in the ID token, lazy provider discovery. Administrators come from the `groups` claim (`BT_ADMIN_GROUP`) and
  get an Administration page: users, any user's reads, catalog deletion and merge (two ticked books, explicit keep
  choice).
- Optional passwordless dev login (`BT_DEV_LOGIN=1`, user `admin` is an administrator) and built-in TLS
  (`BT_TLS_CERT`, `BT_TLS_KEY`) for local tests.
- Installable app (PWA): manifest, icons, `sw.js` (network-first for files, cache-first for hashed covers, never touches
  `/api` or `/auth`).
- Version in the `VERSION` file (SemVer, `-dev` between releases) injected with ldflags; the footer shows it and opens the
  release notes (`WHATS_NEW.md`, served by `GET /api/changelog`). A test keeps `VERSION`, this file and `WHATS_NEW.md`
  consistent.
- Dockerfile (distroless, non-root) and Kubernetes manifest (one pod, `Recreate`, Longhorn volume, read-only root
  filesystem, all capabilities dropped, `NetworkPolicy`).
- Documentation following Diátaxis, in `docs/`; specifications in `docs/specs/`.

### Added (administration)

- `POST /api/admin/users/{id}/reads`: an administrator can add a read for another user (same validation as the owner's;
  `404` for an unknown user or book). The reader page shows an "Add a read" button in administrator mode, with a catalog
  picker.
- `GET /api/admin/backup/database` and a "Backup" section on the Administration page: an administrator downloads a
  consistent copy of the SQLite database (`VACUUM INTO`, then `sessions` and `login_states` emptied in the copy;
  covers are not included). Rate limited (3, then 1 per minute) and logged.

### Changed

- GitHub Actions workflow (`.github/workflows/docker.yml`): runs the tests, then on every push to `main` builds the
  amd64 + arm64 image and pushes it to `ghcr.io/<owner>/book-tracker` (tags `sha-<commit>`, `main`, `VERSION`; digest in
  the job summary). Pull requests run the tests and a build without pushing.
- Dependabot (`.github/dependabot.yml`): weekly grouped pull requests for GitHub Actions and Go modules, and for the
  Dockerfile's base images.
- Dockerfile cross-compiles from the build machine's architecture, so a multi-architecture image
  (`docker buildx build --platform linux/amd64,linux/arm64`) builds without emulation.

### Security

- Sessions: random 256-bit token, only its SHA-256 is stored; cookie HttpOnly, SameSite=Lax, `Secure` and named
  `__Host-session` when `BT_PUBLIC_URL` is https; 30-day lifetime.
- CSRF: `http.CrossOriginProtection` refuses cross-origin and same-site (sibling subdomain) requests that change data,
  judging by `Origin` / `Sec-Fetch-Site`; requests without those headers (curl, tests) pass.
- Headers: Content Security Policy (`script-src 'self'`, `object-src 'none'`, `base-uri 'none'`, `frame-ancestors 'none'`;
  inline styles still allowed), Permissions-Policy (camera for self only), HSTS over https, `nosniff`,
  `X-Frame-Options: DENY`, `Referrer-Policy: same-origin`. The two inline scripts moved to `js/theme-init.js` and
  `js/sw-register.js`.
- Administrator rights are checked on the server and read from the provider at sign-in only; administrator routes
  also refuse sessions older than 24 hours (`403 admin_reauth`), so a demoted administrator loses access within a day.
- The program refuses to start with `BT_DEV_LOGIN=1` when `BT_PUBLIC_URL` is https.
- Per-user in-memory token-bucket rate limits (`429 rate_limited` with `Retry-After`): lookups 20 then 1 per 3 s,
  cover uploads 10 then 1 per 6 s, book create/update 30 then 1 per 2 s.
- Input limits: 64 KiB JSON bodies, unknown fields rejected, length caps on every book text field; an unknown user ID
  answers like a private reader, so IDs cannot be probed.
- Cover downloads: https only, allowlisted hosts (redirects included), 5 MB maximum, placeholder rejection, image type
  from magic bytes; replaced or removed cover files are deleted when no book uses them; data directory `0750`, cover
  files `0640`.
- Error log lines quote provider-supplied text (`%q`); the Google Books key is masked in logs.
- Kubernetes: image pinned by version instead of `latest`, `imagePullPolicy: IfNotPresent`, `NetworkPolicy` (DNS, HTTPS to
  public addresses only, ingress on 8080).
