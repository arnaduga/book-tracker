# Architecture

Book tracker is a single Go program that serves a JSON API and a static web front-end, backed by one SQLite file. The
choices below follow from one constraint: it runs at home, on a homelab cluster, for a handful of readers, and must be
cheap to operate.

## The shape of the system

```text
 browser ── HTTPS ──> ingress ──> book-tracker (one pod) ──> SQLite file + covers  (Longhorn volume)
    │                                  │
    └── sign-in redirect ──> pocket-id ┘   metadata lookups ──> BnF, Google Books, Open Library
```

- **One binary.** The front-end files, the migrations and the release notes (`WHATS_NEW.md`) are embedded in the executable, so the image
  contains nothing else (a distroless image, no shell, no runtime).
- **One database file.** SQLite in WAL mode, with a single connection. Writes are serialized, which is more than enough
  for a reading log, and there is no database server to run, upgrade or back up separately.
- **One replica.** A consequence of the previous point: a second writer on the same file would be unsafe. The
  deployment uses the `Recreate` strategy so that two pods never overlap.

## Why SQLite and not a database server

The workload is tiny and mostly reads. A database server would add a second thing to deploy, secure and back up for no
benefit. The price is the single replica, which for a personal tool is an acceptable trade: a restart takes seconds.
Pure-Go SQLite (`modernc.org/sqlite`) keeps the build static and free of C toolchains.

## Why a front-end without a build step

The interface is plain ES modules, hand-written CSS from a design system, and a small `h()` helper that builds DOM
nodes. Nothing is compiled or bundled, so a change is a file edit and a reload, and the project has no package
manager to maintain. Text is always inserted as text nodes, which removes a whole class of injection mistakes. The
trade-off is that there is no component framework: views are functions that rebuild their part of the page.

The only third-party browser code is the ZXing barcode decoder, vendored as a fallback for browsers without a native
`BarcodeDetector`.

## Layers

| Layer | Location | Responsibility |
| --- | --- | --- |
| Entry point | `cmd/book-tracker` | Reads the environment, wires everything, handles shutdown. |
| HTTP | `internal/server` | Routes, sessions, OIDC, validation, error codes, cover download. |
| Storage | `internal/store` | SQL, migrations, all queries. The HTTP layer never writes SQL. |
| Metadata | `internal/lookup` | The BnF, Google Books and Open Library providers and their merge. |
| Version | `internal/version` | Version and commit set at build time. |
| Front-end | `web/static` | Router, views, i18n, theme, charts, scanning, service worker. |

## Rules the server enforces, not the browser

Validation (dates not in the future, ISBN checksums, sizes), privacy (who may read whose reads) and roles are decided
on the server. The front-end only mirrors them to avoid pointless round trips; a hand-written request gets the same
answer.

## Installable app

The service worker caches the application shell and covers, fetches the API and sign-in routes straight from the
network, and prefers the network for code so that updates are picked up immediately. See
[Install as an app](../how-to/install-as-an-app.md).
