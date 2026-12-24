# Book tracker

A self-hosted reading log for a small group of readers. Record the books you read with their start and end dates,
follow your pace in charts, and see what the others are reading.

- **Reading log** with editable dates, several reads per book, and a "finish today" shortcut.
- **Shared catalog**: search it, add a book by ISBN (typed or scanned with the camera) or by hand. Metadata comes from
  BnF, Google Books and Open Library, covers are stored locally.
- **Statistics** by year or all time: books, pages, pace, charts, most-read authors and languages.
- **Several readers**, with the option to keep your reads private.
- **Sign-in with your own OpenID Connect provider** (built for pocket-id); administrators come from a provider group.
- **French and English**, light and dark themes, installable as an app (PWA).

Go backend with SQLite (no CGO, one binary), vanilla HTML/CSS/JS front-end with no build step.

## Quick start

```sh
cp .env.example .env
echo BT_DEV_LOGIN=1 >> .env     # passwordless dev login, local use only
make run                         # http://localhost:8080, data in ./data
```

The [getting-started tutorial](docs/tutorials/getting-started.md) walks through the first ten minutes.
`make test` runs the Go and front-end tests.

## Documentation

The documentation follows the [Diátaxis](https://diataxis.fr/) framework. Start from the [index](docs/README.md).

| I want to… | Read |
| --- | --- |
| Learn by doing | [Tutorial: log your first book](docs/tutorials/getting-started.md) |
| Solve a task | [How-to guides](docs/README.md#how-to-guides): connect pocket-id, deploy, back up, release… |
| Look something up | [Reference](docs/README.md#reference): configuration, HTTP API, data model, commands, versioning |
| Understand why | [Explanation](docs/README.md#explanation): architecture, authentication, sources, statistics, privacy |
| Know what is planned or decided | [Specifications](docs/specs/README.md) |
| See what changed | [WHATS_NEW.md](WHATS_NEW.md), shown from the version in the app's footer; technical details in [CHANGELOG.md](CHANGELOG.md) |

## Project layout

```text
cmd/book-tracker/   entry point
internal/server/    HTTP API, sessions, OIDC, covers
internal/store/     SQLite storage and migrations
internal/lookup/    BnF, Google Books, Open Library
internal/version/   version injected at build time
web/static/         front-end (ES modules, CSS design system, service worker)
deploy/k8s/         Kubernetes manifest
docs/               documentation
VERSION             the application version (Semantic Versioning)
```

## Status

Everything runs locally and is covered by tests. The Kubernetes manifest has not yet been applied to a real cluster, and
the camera scan and app installation have not yet been tried on a phone. See [docs/specs/05-status.md](docs/specs/05-status.md).
