# Versioning and releases reference

## Scheme

The application follows [Semantic Versioning 2.0.0](https://semver.org/). While the major version is `0`, minor
versions may contain breaking changes.

| Version | Meaning |
| --- | --- |
| `X.Y.Z-dev` | Development after release `X.Y.(Z-1)`, or work towards `X.Y.Z`. This is the state of the main branch between releases. |
| `X.Y.Z` | A release. Has a dated section in `CHANGELOG.md` and a git tag `vX.Y.Z`. |

## Single source of truth

The file `VERSION` at the repository root holds one line, the version, for example `0.1.0-dev`. Everything else derives
from it:

| Consumer | How |
| --- | --- |
| Binary (`make run`, `make build`) | `-ldflags "-X .../internal/version.Version=$(cat VERSION)"` in the Makefile. |
| Container image | The `Dockerfile` runs `cat VERSION` in the build stage. Pass `--build-arg COMMIT=<sha>` to record the commit. |
| Startup log | `book-tracker 0.1.0-dev (29555bd) listening on :8080 ...` |
| `GET /api/config` | Fields `version` and `commit`. |
| Page footer | `v0.1.0-dev (29555bd)`; a click opens the release notes. |
| `CHANGELOG.md` | Detailed technical history. Section headings `## [X.Y.Z] - YYYY-MM-DD`. |
| `WHATS_NEW.md` | Short release notes shown in the app, same headings and layout as the changelog. |

A binary built without the flags reports the version `dev`. The commit comes from the build flag, or from the VCS
information Go embeds when building inside a git checkout.

## Consistency check

`cmd/book-tracker/version_test.go` (part of `make test`) fails when:

- `VERSION` is not valid Semantic Versioning;
- `CHANGELOG.md` or `WHATS_NEW.md` has no `## [Unreleased]` section;
- `VERSION` has no `-dev` suffix but one of those files has no `## [VERSION] - YYYY-MM-DD` section.

## Commands

| Command | Effect |
| --- | --- |
| `make version` | Prints the content of `VERSION`. |

## Related endpoints

| Endpoint | Description |
| --- | --- |
| `GET /api/config` | `{"dev_login": bool, "oidc": bool, "version": "0.1.0-dev", "commit": "29555bd"}`, public. |
| `GET /api/changelog` | `WHATS_NEW.md` embedded in the binary, as `text/markdown`, public. |

To publish a release, follow [Release a new version](../how-to/release-a-new-version.md).
