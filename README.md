# Book tracker

Web app to log the books you have read and compare reading stats with other users.
Go backend (SQLite, no CGO), vanilla HTML/CSS/JS frontend, "Crème brutaliste" design system.

Specifications (functional, UI, technical, decision log, status): [docs/specs/](docs/specs/README.md). Release notes: [CHANGELOG.md](CHANGELOG.md).

## Run locally

```sh
make run     # http://localhost:8080, data in ./data
make test
```

Sign-in goes through pocket-id (see below). For local work without an identity provider, an optional
passwordless dev login exists: add `BT_DEV_LOGIN=1` to `.env`, then the login page shows a name field
(any name works; the user is created on first use), handy to test the multi-user side in several browsers.
It is off by default and must never be enabled in production.

## Book lookup by ISBN

`GET /api/lookup?isbn=...` checks the shared catalog first, then queries BnF, Google Books and Open Library
in parallel and merges the answers (BnF wins for French editions). Covers are downloaded by the server
(allowlisted hosts only, images only, max 5 MB) into `BT_DATA_DIR/covers` and served from `/covers/`.

Google Books needs an API key (anonymous requests have a zero quota). Put it in a git-ignored `.env`
file (see `.env.example`) for `make run`, or in `GOOGLE_BOOKS_API_KEY` / `BT_GOOGLE_BOOKS_API_KEY`.
Without it, that source is skipped and the other two still work.

## Statistics

`#/stats` (and `#/readers/<id>/stats` for another reader) shows, for a year or all time: books finished,
pages read, reading pace (pages per day, weighted over books that have a page count), average days per book,
and charts by month or year, a pace dot plot with the average, languages and most-read authors. Computation is
in `web/static/js/stats.js` (pure functions, unit-tested); charts are hand-made SVG in `charts.js` and use only
design tokens. Every chart has a tooltip (hover and keyboard focus) and a table view.

## Covers

Covers come from the ISBN lookup, or from a file chosen in the book form (useful for books without an
ISBN). Uploaded images are resized in the browser (900 px, JPEG) and validated by the server (JPEG, PNG or
WebP, 5 MB max). The form can also remove a cover.

## Barcode scanning

The add page and the book form have a **Scan a barcode** button. It uses the browser's native
`BarcodeDetector` when available (Chrome, Android) and otherwise the vendored ZXing library
(`web/static/vendor/zxing`, loaded on demand; Safari, Firefox). The camera only works on a secure page:
HTTPS, or `localhost`. To test from a phone against your dev machine, use an HTTPS tunnel or the
cluster deployment.

## Languages

The UI is available in French and English. By default it follows the browser language (`navigator.languages`)
and falls back to French. Each user can override it in Settings (stored on their account). Translations live in `web/static/js/i18n.js`; add every key to both
dictionaries (`make test` checks that they match). The API returns stable error codes
(`{"code": "isbn_invalid", ...}`) that the front-end translates.

## Theme

Light, dark or system. The choice is stored on the user's account (Settings page, or the toggle in the
header) and mirrored in `localStorage` so the right theme is applied before the first paint.

## Configuration (environment variables)

| Variable | Default | Purpose |
| --- | --- | --- |
| `BT_ADDR` | `:8080` | Listen address |
| `BT_DATA_DIR` | `./data` | SQLite database and covers |
| `BT_WEB_DIR` | unset | Serve the front-end from this directory instead of the embedded copy (development) |
| `GOOGLE_BOOKS_API_KEY` | unset | Enables the Google Books source (`BT_GOOGLE_BOOKS_API_KEY` also works) |
| `BT_DEV_LOGIN` | unset | `1` enables the passwordless dev login (`/auth/dev`); local use only |
| `BT_TLS_CERT`, `BT_TLS_KEY` | unset | Serve HTTPS directly (local phone tests, see docs/local-https.md); set both |
| `BT_SECURE_COOKIES` | unset | `1` sets the Secure flag on the session cookie (use behind HTTPS) |

## Layout

- `cmd/book-tracker`: entry point
- `internal/store`: SQLite access and migrations (`migrations/NNN_name.sql`, applied at startup)
- `internal/server`: HTTP routing, sessions, JSON API
- `web/static`: the frontend, embedded in the binary

## Sign-in with pocket-id (OIDC)

Step-by-step client creation: [docs/pocket-id-setup.md](docs/pocket-id-setup.md).

The app uses authorization code + PKCE; sessions are server-side (HttpOnly cookie). In pocket-id, create an
OIDC client with the callback URL `https://<your-app-url>/auth/callback`, then set:

| Variable | Meaning |
|---|---|
| `BT_OIDC_ISSUER` | pocket-id base URL, e.g. `https://id.example.org` |
| `BT_OIDC_CLIENT_ID` | client id |
| `BT_OIDC_CLIENT_SECRET` | client secret (omit for a public client) |
| `BT_PUBLIC_URL` | public URL of this app; if `https://`, cookies are `Secure` |
| `BT_ADMIN_GROUP` | name of the pocket-id group whose members are administrators (e.g. `books-tracker-admin`); empty: nobody |

**Administrators.** The app asks for the `groups` scope; a user whose `groups` claim contains `BT_ADMIN_GROUP` is an
administrator and gets an *Administration* page (users and their reads, catalog: delete, merge duplicates). The role is re-read at every
sign-in, so removing someone from the group takes effect at their next login. The check is also made on the server for
every `/api/admin/*` call. With the dev login, the user named `admin` is an administrator.

Each reader can switch off "Share my reads" in Settings: they then disappear from the readers list and their reads/statistics
return 403 `reads_private` to other readers. Administrators can still reach them (they manage reads).

Users are matched on the OIDC `sub` claim; the display name comes from `display_name` (pocket-id "Display name"), `name`, `preferred_username` or the email.
`BT_DEV_LOGIN=1` can stay on locally next to OIDC (the page then offers both); never set it in production.

## Deploy

```sh
docker build -t <registry>/book-tracker:latest . && docker push <registry>/book-tracker:latest
# edit the CHANGE_ME values in deploy/k8s/book-tracker.yaml, then:
kubectl -n book-tracker create secret generic book-tracker \
  --from-literal=BT_OIDC_CLIENT_SECRET=... --from-literal=GOOGLE_BOOKS_API_KEY=...
kubectl apply -f deploy/k8s/book-tracker.yaml
```

One replica with `Recreate` (SQLite has a single writer); data and covers live on the Longhorn volume at `/data`.
The manifest has no Ingress: expose the `book-tracker` service with your usual ingress/route over HTTPS.

## Install as an app (PWA)

The app ships a web manifest, icons and a small service worker (`web/static/manifest.webmanifest`, `icons/`, `sw.js`),
so Chrome (Android) offers **Install app**, and Safari (iPhone) **Add to Home Screen**. It then opens full screen with
its own icon. It needs HTTPS (or `localhost`), see [docs/local-https.md](docs/local-https.md) for local tests.

- The service worker never touches `/api` or `/auth`; static files are network-first (a new release is never masked by
  stale code) and only serve as a fallback when the server is unreachable. There is no offline data: the data lives on the server.
- Icons are generated by `python3 scripts/make-icons.py` (Pillow) from the design tokens.
- When changing the caching rules in `sw.js`, bump `CACHE` so old caches are dropped.
