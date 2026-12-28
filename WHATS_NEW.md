# What's new

The highlights of each version of Book tracker, in plain words.
The full technical history is in [CHANGELOG.md](CHANGELOG.md).

## [Unreleased]

## [1.1.0] - 2026-12-28

### More accurate statistics

- The pages of a book are now spread over the days you read it: a book started in May and finished in June counts for both months, not only the last one.

### Bring your reads with you

- Import your reads from a CSV file, from your Settings. Books are recognised and completed online, covers included, and the ones missing from the catalog are created.
- When the import ends, a message tells you clearly whether everything went well or which lines failed.
- While the books are being looked up, a progress window shows how far it is and roughly how long is left, and lets you stop.
- You review every line before anything is added, and importing the same file twice does no harm.

## [1.0.0] - 2026-12-28

The first stable version of Book tracker.

### Covers you can see before you add a book

- Look up a book by its ISBN and its cover appears right away, before you save. If no cover is found, you are told, so you can add one yourself.
- Many more places are searched for covers, including the French National Library, which makes a big difference for French books.
- A "Find online" button looks for a cover for a book that has none.

### Backups you can restore

- Download a complete backup in one click: the readers, the books, every read and all the covers.
- Restore it whenever you need to, on this server or a new one. A copy of what was there before is kept, just in case.

### Easier to add a book

- Search the catalog by title, author, series or ISBN, written however you like (with hyphens, or the old 10-digit form).
- Not in the catalog? Click "Add" under the title you typed: the book is searched online, you pick your edition if there are several, and the sheet and cover fill themselves in.
- Scanning a barcode is faster and copes better with dim light: it zooms in, boosts the contrast, tells you when it is too dark, and has a button to switch on your phone's light.

## [0.1.0] - 2026-12-27

The first release.

### Your reading life, in one place

- Keep a log of every book you read, with the day you started and the day you finished. Change the dates whenever you like.
- Read a favourite twice? Each book can have as many reads as you want.
- See your year at a glance: books and pages per month, your reading pace, your favourite authors and languages.

### Add a book in seconds

- Scan the barcode with your phone, type the ISBN, or search the shared library.
- The title, cover, author, series and more are filled in for you from the French National Library, Google Books and Open Library.
- No ISBN? Add the book by hand and upload your own cover.

### Read together

- Browse the books other readers have finished and their statistics.
- Prefer to keep things to yourself? One switch in Settings hides your reads from everyone else.
- Available in French and English, in light and dark.

### Made to be used every day

- Sign in with your pocket-id passkey. No new password to remember.
- Install it on your phone or computer like a regular app.
- Administrators can tidy the library (merge duplicates, remove books added by mistake) add a missing read for any reader, and download a backup of the whole database.

### Safer by design

- Your session is protected against forged requests and is only valid over a secure connection.
- Administrator access is re-checked every day, so a change of role applies quickly.
- Limits on how fast books and covers can be added keep the service smooth for everyone.
