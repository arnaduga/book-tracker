.PHONY: run test build version

# The version comes from the VERSION file (see docs/how-to/release-a-new-version.md).
VERSION := $(shell cat VERSION)
COMMIT := $(shell git rev-parse HEAD 2>/dev/null)
LDFLAGS := -X github.com/arnaud/book-tracker/internal/version.Version=$(VERSION) -X github.com/arnaud/book-tracker/internal/version.Commit=$(COMMIT)

# Local run: data in ./data (git-ignored). Settings come from .env; see .env.example.
run:
	@set -a; [ -f .env ] && . ./.env; set +a; \
	BT_WEB_DIR=./web/static BT_ADDR=$${BT_ADDR:-:8080} BT_DATA_DIR=./data go run -ldflags "$(LDFLAGS)" ./cmd/book-tracker

test:
	go vet ./... && go test ./... && node --test web/static/js/*.test.mjs

build:
	CGO_ENABLED=0 go build -ldflags "$(LDFLAGS)" -o bin/book-tracker ./cmd/book-tracker

version:
	@echo $(VERSION)
