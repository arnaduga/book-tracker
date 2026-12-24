# Commands reference

## Make targets

| Command | Description |
| --- | --- |
| `make run` | Runs the server from source. Loads `.env` if present, serves the front-end from `./web/static` (edits show on reload), keeps data in `./data`, listens on `$BT_ADDR` or `:8080`. |
| `make test` | `go vet`, `go test ./...` and the front-end tests (`node --test web/static/js/*.test.mjs`). |
| `make build` | Builds a static binary into `bin/book-tracker`, with the version injected. |
| `make version` | Prints the content of `VERSION`. |

## Binary

`book-tracker` takes no arguments; see [Configuration](configuration.md). It stops gracefully on `SIGINT` and
`SIGTERM`.

## Container image

```sh
docker build [--build-arg COMMIT=<sha>] -t <image> .
```

Distroless, non-root, no shell. Listens on `:8080`, data in `/data`.

## Scripts

| Script | Description |
| --- | --- |
| `scripts/make-icons.py` | Regenerates the PWA icons in `web/static/icons/` (needs Pillow). |

## Tests

| Where | What |
| --- | --- |
| `internal/store`, `internal/server`, `internal/lookup` | Go tests, including a fake OIDC provider. |
| `cmd/book-tracker/version_test.go` | `VERSION` and `CHANGELOG.md` consistency. |
| `web/static/js/*.test.mjs` | Translation parity, barcode parsing, statistics, chart ticks, changelog parsing. |
