# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/book-tracker ./cmd/book-tracker

# The binary embeds the web files and is fully static (pure-Go SQLite), so a minimal image is enough.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/book-tracker /book-tracker
ENV BT_ADDR=:8080 BT_DATA_DIR=/data
VOLUME /data
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/book-tracker"]
