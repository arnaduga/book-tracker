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
- Cover downloads are limited to allowed hosts, over https, with size and type checks.
