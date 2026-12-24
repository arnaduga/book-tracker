# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html); the version is in the `VERSION` file
([details](docs/reference/versioning-and-releases.md)).

## [Unreleased]

Nothing is released yet. This section becomes `## [0.1.0] - <date>` at the first release.

### Added

- Reading log with editable start and end dates, several reads per book.
- Shared book catalog: search, add by ISBN (typed or camera-scanned) or by hand.
- ISBN lookup merging BnF, Google Books and Open Library; covers stored locally, or uploaded.
- Statistics by year or all time, with charts.
- Readers page, and a setting to keep your reads private.
- French and English interface; light and dark themes.
- Sign-in with pocket-id (OpenID Connect); administrators come from a provider group and get an Administration page
  (users, reads, book deletion and merge).
- Installable app (PWA).
- Page footer showing the version; clicking it opens this changelog.
- Dockerfile and Kubernetes manifest.
- Documentation following Diátaxis, in `docs/`.

### Security

- Only a hash of the session token is stored; cookies are HttpOnly, and Secure over https.
- Administrator rights are checked on the server and refreshed at each sign-in.
- Cross-origin requests that change data are refused (CSRF); over https the session cookie is `__Host-` prefixed.
- Content Security Policy, Permissions-Policy and HSTS headers; the front-end no longer uses inline scripts.
- Administrator actions need a sign-in less than 24 hours old, so removing someone from the admin group takes effect within a day.
- The dev login cannot be enabled together with an https public URL.
- Per-user rate limits on ISBN lookups, cover uploads and book edits.
- Replaced or removed covers are deleted from disk; data directory and cover files are no longer world-readable.
- Kubernetes manifest: image pinned by version instead of `latest`, and a NetworkPolicy limiting traffic.
- Length limits on all book text fields; an unknown reader ID looks the same as a private reader.
- Cover downloads are limited to allowed hosts, over https, with size and type checks.
