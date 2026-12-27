# syntax=docker/dockerfile:1
# Always built natively and cross-compiled (pure Go, no cgo): `docker buildx build --platform linux/amd64,linux/arm64` is fast.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# VERSION is read from the file; COMMIT is optional (the build context has no .git): --build-arg COMMIT=$(git rev-parse HEAD)
ARG COMMIT=""
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
    -ldflags="-s -w -X github.com/arnaud/book-tracker/internal/version.Version=$(cat VERSION) -X github.com/arnaud/book-tracker/internal/version.Commit=${COMMIT}" \
    -o /out/book-tracker ./cmd/book-tracker

# The binary embeds the web files and is fully static (pure-Go SQLite), so a minimal image is enough.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/book-tracker /book-tracker
ENV BT_ADDR=:8080 BT_DATA_DIR=/data
VOLUME /data
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/book-tracker"]
