# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project intends to adhere
to [Semantic Versioning](https://semver.org/spec/v2.0.0.html). The current version is in the `VERSION` file; see
[Versioning and releases](docs/reference/versioning-and-releases.md).

## [Unreleased]

Nothing has been released or deployed yet: everything below was built and tested locally (2026-12-23 and 2026-12-24).
When the first version is cut, this section becomes `## [0.1.0] - <date>` and a new empty `Unreleased` is added above it.

### Added

- Application version: the `VERSION` file is the single source (injected into the binary and the image, shown in the
  startup log and in `/api/config`). A test checks that it is valid Semantic Versioning and matches this changelog.
- Page footer with the version and commit; clicking the version opens a dialog showing this changelog
  (served by `/api/changelog`, embedded in the binary).
- Documentation organized with Diátaxis: a tutorial, how-to guides, reference and explanation pages under `docs/`, and a
  shorter README that links to them.
- Reading log: reads with editable start and end dates, "finish today", delete; several reads per book.
- Shared book catalog editable by any reader: search by title, author, series or ISBN; manual creation, also without ISBN.
- Book sheet: cover, title, subtitle, series and number, authors, publisher, publication date, pages, language,
  description, ISBN-13 (ISBN-10 converted, checksum verified).
- ISBN lookup merging BnF, Google Books (with an API key) and Open Library, BnF first; covers downloaded and stored locally.
- Manual cover upload (resized in the browser) and removal.
- Camera ISBN scanning with `BarcodeDetector` and a vendored ZXing fallback.
- Statistics page for a year or all time: books, pages, reading pace, average days and pages per book; charts by
  month or year, pace dot plot, languages, most-read authors; tooltips and table views.
- Readers page and read-only consultation of other readers' reads and statistics.
- Setting "Share my reads" (Settings > Privacy): private readers are hidden and refused to other readers.
- French and English interface following the browser language (French by default), with a per-user override.
- Per-user settings page: language and theme (system, light, dark), stored on the server.
- Sign-in with pocket-id (OpenID Connect, authorization code with PKCE, state and nonce), server-side sessions.
- Administrator role from the pocket-id group named by `BT_ADMIN_GROUP`, and an Administration page: list and delete
  users, edit or delete any user's reads, search and delete unused books, merge duplicate books.
- Busy overlay with an animated book during ISBN lookups and when saving a book.
- Installable app (PWA): web manifest, icons, service worker.
- Optional passwordless dev login (`BT_DEV_LOGIN=1`) for local testing; the dev user `admin` is an administrator.
- Optional built-in HTTPS (`BT_TLS_CERT`, `BT_TLS_KEY`) for local phone tests, with a guide.
- Dockerfile (distroless, non-root) and a Kubernetes manifest: one pod, `Recreate`, Longhorn volume, ConfigMap and Secret.
- Documentation: README, pocket-id client setup guide, local HTTPS guide, and specifications in `docs/specs/`.
- Automated tests for the store, the API, administrator rights, the OIDC flow against a fake provider, lookup parsers,
  translations, scanning helpers, statistics and chart ticks (`make test`).

### Changed

- The "Add a book" page and menu entry are now **Library** (`#/library`; `#/add` still works).
- Menu order: My reads, Statistics, Library, Readers, Settings; Administration is set apart at the bottom.
- The user's name comes from the pocket-id `display_name` claim first.
- The dev login is opt-in through `.env` instead of being forced by `make run`.
- `make run` reads `BT_ADDR` from `.env` when set.

### Fixed

- Pages no longer print the text "false" when an optional block is absent (new `show()` helper next to the DOM helpers).
- The page footer stays at the bottom of the window on short pages, including the sign-in page, without adding a scrollbar.
- Search field stretched in height on the Library page.
- Stale styles after an update: static files are now sent with `Cache-Control: no-cache`.
- Focus ring around the page title after navigation.
- Publication dates such as `c1993` and series such as `Discworld, #4` are parsed correctly.
- Month labels overlapping on narrow charts.

### Security

- Sessions store only a SHA-256 hash of the token; cookies are HttpOnly and `Secure` when the public URL is https.
- Administrator rights are checked on the server for every `/api/admin/*` call, and refreshed at each sign-in.
- Cover downloads are limited to an allowlist of hosts over https, with size and image-type checks.
- Secrets (Google Books key, OIDC client secret) are read from the environment or a git-ignored `.env`, never committed.
