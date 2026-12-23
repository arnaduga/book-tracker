# Book tracker

Web app to log the books you have read and compare reading stats with other users.
Go backend (SQLite, no CGO), vanilla HTML/CSS/JS frontend, "Crème brutaliste" design system.

## Run locally

```sh
make run     # http://localhost:8080, data in ./data
make test
```

`make run` enables the dev login: open <http://localhost:8080/auth/dev?name=alice> to
sign in as `alice` (any name works; the user is created on first use). Use several names
(in different browsers or private windows) to test the multi-user side.
The dev login is off unless `BT_DEV_LOGIN=1` and must never be enabled in production.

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
| `BT_DEV_LOGIN` | unset | `1` enables `/auth/dev` |
| `BT_SECURE_COOKIES` | unset | `1` sets the Secure flag on the session cookie (use behind HTTPS) |

## Layout

- `cmd/book-tracker`: entry point
- `internal/store`: SQLite access and migrations (`migrations/NNN_name.sql`, applied at startup)
- `internal/server`: HTTP routing, sessions, JSON API
- `web/static`: the frontend, embedded in the binary
