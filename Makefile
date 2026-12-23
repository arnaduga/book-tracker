.PHONY: run test build

# Local run: data in ./data (git-ignored). Settings come from .env; see .env.example.
run:
	@set -a; [ -f .env ] && . ./.env; set +a; \
	BT_WEB_DIR=./web/static BT_ADDR=$${BT_ADDR:-:8080} BT_DATA_DIR=./data go run ./cmd/book-tracker

test:
	go vet ./... && go test ./... && node --test web/static/js/*.test.mjs

build:
	CGO_ENABLED=0 go build -o bin/book-tracker ./cmd/book-tracker
