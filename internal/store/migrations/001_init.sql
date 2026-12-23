CREATE TABLE users (
    id          INTEGER PRIMARY KEY,
    oidc_sub    TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    email       TEXT,
    created_at  TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

-- Session tokens are stored hashed (SHA-256, hex).
CREATE TABLE sessions (
    token_hash  TEXT PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at  TEXT NOT NULL
);
CREATE INDEX sessions_expires_idx ON sessions(expires_at);

CREATE TABLE authors (
    id    INTEGER PRIMARY KEY,
    name  TEXT NOT NULL UNIQUE COLLATE NOCASE
);

-- Shared catalog: one row per book, editable by any user.
CREATE TABLE books (
    id              INTEGER PRIMARY KEY,
    isbn13          TEXT UNIQUE CHECK (isbn13 IS NULL OR length(isbn13) = 13),
    title           TEXT NOT NULL,
    subtitle        TEXT,
    series          TEXT,
    series_number   REAL,
    publisher       TEXT,
    published_date  TEXT,   -- ISO 8601, may be partial: YYYY, YYYY-MM or YYYY-MM-DD
    pages           INTEGER CHECK (pages IS NULL OR pages > 0),
    language        TEXT,   -- ISO 639-1, e.g. fr, en
    description     TEXT,
    cover_file      TEXT,   -- file name under the covers directory
    source          TEXT,   -- where the metadata came from (google, openlibrary, bnf, manual)
    created_by      INTEGER REFERENCES users(id) ON DELETE SET NULL,
    created_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at      TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);
CREATE INDEX books_title_idx ON books(title COLLATE NOCASE);
CREATE INDEX books_series_idx ON books(series COLLATE NOCASE);

CREATE TABLE book_authors (
    book_id    INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    author_id  INTEGER NOT NULL REFERENCES authors(id) ON DELETE CASCADE,
    position   INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (book_id, author_id)
);
CREATE INDEX book_authors_author_idx ON book_authors(author_id);

-- Per-user reading log. Dates are plain days (YYYY-MM-DD) and freely editable.
-- finished_on is NULL while the book is still being read.
CREATE TABLE reads (
    id           INTEGER PRIMARY KEY,
    user_id      INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id      INTEGER NOT NULL REFERENCES books(id) ON DELETE RESTRICT,
    started_on   TEXT NOT NULL CHECK (started_on GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    finished_on  TEXT CHECK (finished_on IS NULL OR finished_on GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
    created_at   TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    CHECK (finished_on IS NULL OR finished_on >= started_on)
);
CREATE INDEX reads_user_idx ON reads(user_id, finished_on);
CREATE INDEX reads_book_idx ON reads(book_id);
