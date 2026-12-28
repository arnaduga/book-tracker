# HTTP API reference

The front-end uses this JSON API; it is not a public, versioned API and may change between releases. All routes are
relative to the application root. Request and response bodies are JSON unless stated otherwise; request bodies are
limited to 64 KiB.

## Authentication

Sessions use an HttpOnly cookie. "User" routes need a valid session; "admin" routes need an administrator session that is less than 24 hours old (otherwise `403 admin_reauth`: sign in
again). Browser requests that change data must come from the same origin, otherwise they get `403`.

| Status | Meaning |
| --- | --- |
| 401 `unauthenticated` | No valid session. |
| 403 `forbidden` | Signed in but not an administrator. |
| 429 `rate_limited` | Too many lookups, cover uploads or book edits; wait for `Retry-After` seconds. |

## Errors

Errors have the shape `{"code": "<code>", "error": "<English message>"}` with the status below. The front-end translates
each code and ignores the message.

| Code | Status | Raised when |
| --- | --- | --- |
| `invalid_json` | 400 | The body cannot be parsed. |
| `title_required` | 400 | A book has no title. |
| `text_too_long` | 400 | Title or description too long. |
| `isbn_invalid` | 400 | The ISBN has a wrong length or checksum. |
| `published_date_invalid` | 400 | Not `YYYY`, `YYYY-MM` or `YYYY-MM-DD`. |
| `pages_invalid` | 400 | Pages outside 1–20000. |
| `series_number_invalid` | 400 | Negative series number. |
| `too_many_authors` | 400 | Too many authors. |
| `invalid_user` | 400 | Unknown reader. |
| `start_date_invalid`, `end_date_invalid` | 400 | Not a valid day. |
| `end_before_start` | 400 | End date before start date. |
| `date_in_future` | 400 | A date after today. |
| `cover_invalid` | 400 | The image is not JPEG, PNG or WebP. |
| `language_invalid`, `theme_invalid` | 400 | Unsupported setting value. |
| `same_book` | 400 | Merging a book into itself. |
| `cannot_delete_self` | 409 | An administrator deleting their own account. |
| `reads_private` | 403 | Reading the reads of a reader who does not share them. |
| `forbidden` | 403 | Administrator rights required. |
| `not_found` | 404 | Unknown resource. |
| `isbn_not_found` | 404 | No metadata source knows the ISBN. |
| `duplicate_isbn` | 409 | Another book already has this ISBN. |
| `book_in_use` | 409 | Deleting a book that has reads. |
| `cover_too_large` | 413 | Cover above 5 MiB. |
| `unauthenticated` | 401 | No valid session. |
| `internal` | 500 | Unexpected server error. |

## Public routes

| Route | Description |
| --- | --- |
| `GET /healthz` | `200 ok`, or `503` when the database does not answer within 2 s. |
| `GET /api/config` | `{"dev_login", "oidc", "version", "commit"}`. |
| `GET /api/changelog` | The release notes (`WHATS_NEW.md`) as `text/markdown`. |
| `GET /covers/{name}` | A cover image. |
| `GET /auth/login` | Starts the OIDC flow (when enabled). |
| `GET /auth/callback` | OIDC redirect target. |
| `GET /auth/dev?name=` | Development login (only with `BT_DEV_LOGIN=1`). |
| `POST /auth/logout` | Ends the session. |

## Current user

| Route | Description |
| --- | --- |
| `GET /api/me` | `{id, name, email, language, theme, is_admin, share_reads}`. `language` and `theme` are empty when following the browser or system. |
| `PUT /api/me` | Updates `language` (`fr`, `en`, or an empty string to follow the browser), `theme` (`light`, `dark`, or an empty string to follow the system) and `share_reads` (boolean). Fields left out are unchanged. |
| `GET /api/users` | Readers with their counts. Readers who do not share their reads are omitted, except the caller. |

## Books

| Route | Description |
| --- | --- |
| `GET /api/books?q=` | Search by title, author, series or ISBN; at most 30 results. An empty `q` returns the most recent. |
| `GET /api/books/{id}` | One book. |
| `POST /api/books` | Creates a book. |
| `PUT /api/books/{id}` | Updates a book. |
| `PUT /api/books/{id}/cover` | Uploads a cover (image body). |
| `DELETE /api/books/{id}/cover` | Removes the cover. |
| `GET /api/lookup?isbn=` | Looks an ISBN up. |

A book body has: `isbn13`, `title`, `subtitle`, `authors` (array of strings), `series`, `series_number`, `publisher`,
`published_date`, `pages`, `language`, `description`, and `cover_url` (an address the server downloads from an allowed
host; see [Configuration](configuration.md#fixed-limits-not-configurable)).

`GET /api/lookup` answers either `{"existing": <book>}` when the ISBN is already in the catalog, or
`{"metadata": {isbn13, title, subtitle, authors, series, series_number, publisher, published_date, pages, language,
description, cover_url, sources}}` where `sources` lists the providers that answered (`BnF`, `Google Books`,
`Open Library`), plus `cover_file`: the name of the cover the server found and already stored (served at
`/covers/{name}`), or `""` when no source has one. Sending that name as `cover_file` when creating or updating the book
attaches it; a name that is not a stored cover is ignored.

| Route | Description |
| --- | --- |
| `POST /api/import/resolve` | Used by the CSV import: the body is one row (`title`, `authors`, `isbn13`, `publisher`, `published_date`, `series`, `series_number`, `language`). Answers `{status, existing?, draft?, candidates}`: `status` is `existing` (the catalog book), `found` (a `draft` book, cover included, to post to `/api/books`), `candidates` (several editions, none certain) or `manual` (nothing found, the `draft` is the row alone). Writes nothing. |
| `GET /api/lookup/search?q=` | Searches the online sources by title: `{"results": [metadata...]}`, up to 15 editions, each with an `isbn13`. Rate limited like the lookup. |
| `GET /api/covers/search?isbn=` | Looks for a cover for this ISBN: `{"cover_file": name}`, or `404 cover_not_found`. Rate limited like the lookup. |

## Reads

| Route | Description |
| --- | --- |
| `GET /api/reads?user={id}` | A reader's reads, newest first. Default: the caller. `403 reads_private` for a private reader (administrators excepted). |
| `POST /api/reads` | `{book_id, started_on, finished_on?}`. The read belongs to the caller. |
| `PUT /api/reads/{id}` | Updates dates. Owner only. |
| `DELETE /api/reads/{id}` | Owner only. |

Dates are `YYYY-MM-DD`. `finished_on` is empty or absent while the book is being read.

## Administration

| Route | Description |
| --- | --- |
| `GET /api/admin/users` | All users with counts and role. |
| `DELETE /api/admin/users/{id}` | Deletes a user and their reads. |
| `POST /api/admin/users/{id}/reads` | Adds a read for that reader. Same body as `POST /api/reads`; `404` if the reader or the book does not exist. |
| `GET /api/admin/backup/archive` | Downloads a zip: `book-tracker.db` (users, books, reads, settings; no sessions), the cover images the books use (`covers/`) and `manifest.json`. |
| `POST /api/admin/restore` | Replaces everything with an uploaded backup (the raw zip or `.db` as the request body, 2 GiB at most). Answers `{users, books, reads, covers_restored, covers_missing}` and signs everyone out. Errors: `restore_invalid` (400), `restore_too_new` (409), `restore_too_large` (413). All or nothing. |
| `GET /api/admin/backup/database` | Downloads a consistent copy of the SQLite database (`application/vnd.sqlite3`, attachment). Sessions and pending sign-ins are removed from the copy. Limited to 3 downloads, then 1 per minute. |
| `PUT /api/admin/reads/{id}` | Updates any reader's read. |
| `DELETE /api/admin/reads/{id}` | Deletes any reader's read. |
| `GET /api/admin/books?q=` | Catalog books with their read counts. |
| `DELETE /api/admin/books/{id}` | Deletes a book; `409 book_in_use` if it has reads. |
| `POST /api/admin/books/{id}/merge` | `{"into": <id>}`: moves the reads onto the other book and deletes this one. |
