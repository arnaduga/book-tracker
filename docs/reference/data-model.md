# Data model reference

SQLite database `book-tracker.db` in `BT_DATA_DIR`, in WAL mode, opened with a single connection. The schema is
created and upgraded at startup by the embedded migrations in `internal/store/migrations/`, applied in order and
recorded in `schema_migrations` so that each runs once.

## Tables

| Table | Purpose |
| --- | --- |
| `users` | One row per person: identity (`oidc_sub`, the provider's `sub`), name, email, `language` (`fr`/`en`/null), `theme` (`light`/`dark`/null), `is_admin`, `share_reads`. |
| `sessions` | Hash of the session token (SHA-256), user, expiry. The token itself is never stored. Indexed on expiry. |
| `login_states` | Short-lived OIDC state, nonce and PKCE verifier of sign-ins in progress. |
| `books` | The shared catalog: title, subtitle, ISBN-13 (unique when present), series and number, publisher, publication date, pages, language, description, cover file name. |
| `authors` | Author names. |
| `book_authors` | Links books to authors, in order. |
| `reads` | A reader's read of a book: `user_id`, `book_id`, `started_on`, `finished_on` (null while reading). |

Deleting a user deletes their sessions and reads. A book with reads cannot be deleted; merging moves its reads first.

## Migrations

| File | Change |
| --- | --- |
| `001_init.sql` | Users, sessions, books, authors, book authors, reads and their indexes. |
| `002_user_language.sql` | `users.language`. |
| `003_user_theme.sql` | `users.theme`. |
| `004_login_states.sql` | `login_states`. |
| `005_admin.sql` | `users.is_admin` (default 0). |
| `006_share_reads.sql` | `users.share_reads` (default 1). |

## Files outside the database

| Path | Content |
| --- | --- |
| `covers/<hash>.<ext>` | Cover images, named after the hash of their content so identical images are stored once. |

See [Back up and restore](../how-to/back-up-and-restore.md).
