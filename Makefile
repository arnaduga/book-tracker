.PHONY: run test build

# Local run: dev login enabled, data in ./data (git-ignored).
run:
	BT_DEV_LOGIN=1 BT_WEB_DIR=./web/static BT_ADDR=:8080 BT_DATA_DIR=./data go run ./cmd/book-tracker

test:
	go vet ./... && go test ./... && node --test web/static/js/i18n.test.mjs

build:
	CGO_ENABLED=0 go build -o bin/book-tracker ./cmd/book-tracker
