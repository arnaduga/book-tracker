# Functional specification

## Purpose

A web application, comfortable on desktop and mobile, to log the books one has read and to compute reading
statistics. Several people use the same instance (a private, self-hosted installation); each person keeps their own
reading log on top of a shared book catalog.

## Roles

- **Reader**: any person who signs in. Has their own reads and settings.
- **Administrator**: a reader who belongs to the identity provider group named by `BT_ADMIN_GROUP`
  (`books-tracker-admin` in this installation). The role is re-read at every sign-in.

Access to the application itself is controlled by the identity provider (allowed groups on the OIDC client). Users
are created automatically at their first sign-in.

## Reads

- A **read** links a user to a book with a **start date** and an optional **end date** (empty while still reading).
- Dates are plain days (`YYYY-MM-DD`), **freely editable** at any time: users often fill them in a day or two late.
  Validation: valid day, end not before start, nothing in the future (2 days of slack for time zones).
- Actions: start a read, edit dates, "finish today", delete. A book can be read several times.
- Views: "My reads" (in progress first, then finished by most recent end date).

## Book catalog (shared)

- One shared catalog: a book added by one reader is available to all.
- **Any reader can edit any book sheet** (series data from online sources is unreliable).
- Sheet fields: cover, title, subtitle, series, number in series, authors (several), publisher, publication date
  (partial dates allowed: year, year-month, full), page count, language, description, ISBN-13.
- ISBN-10 input is converted to ISBN-13; invalid checksums are rejected. ISBN is unique in the catalog.
- Books **without ISBN** can be created manually.
- Languages: books are mostly French, some English. No comics or manga for now.

### Adding a book (Library page)

1. **Search the catalog** (title, author, series or ISBN, in any written form: hyphens, ISBN-10). An empty search lists
   the most recently added books.
2. If absent, **add it** from what was typed: a title offers "Add « title »", which searches the online sources by
   title (BnF, Google Books, Open Library) and lets the user pick the edition in a dialog when there are several (the
   sheet and cover are then filled in from its ISBN); an ISBN field and a "fill in by hand" link remain available. An
   ISBN offers the online lookup directly. The ISBN can
   also be **scanned with the camera**.
3. ISBN lookup queries **BnF** (SRU/UNIMARC), **Google Books** and **Open Library** concurrently and merges the
   results: BnF first (books are mostly French), empty fields filled from the next source. The form is pre-filled and
   stays editable. If the catalog already has the ISBN, the existing sheet is offered instead.
4. **Covers** are searched online as soon as the lookup runs (BnF, Epagine, Open Library, Google Books, Amazon, tried
   in parallel in that order of preference), stored by the server (not hot-linked) and **shown in the form before
   saving**; if none is found the user is told. A **Find online** button repeats the search for an existing sheet. A
   cover can also be uploaded by hand (resized in the browser) or removed.
5. Slow operations (online lookup, saving a book with its cover) show a **busy overlay** with an animated book.

## Statistics

Per user, for one year or all time (`#/stats`, and another reader's when they share):

- Tiles: books finished, pages read, reading pace (pages per day, weighted over books that have a page count), average
  days per book, average pages per book.
- Charts: books and pages per month (year view) or per year (all time), a pace dot plot with the average, languages,
  most-read authors. Each chart has tooltips (hover and keyboard) and a table view.
- Rules: a book counts in its finish month, but its pages are spread over its reading days (so a book read from
  25 May to 15 June gives pages to May and June); only finished reads count; books without page count are left out of page
  and pace statistics. Nothing else (no rankings, no goals) for now.

## Readers and sharing

- The **Readers** page lists the readers who share their reads, with their counts; their reads and statistics can be
  consulted (read-only, no comparison or ranking features).
- Each reader can switch off **Share my reads** (Settings > Privacy). Then they disappear from the readers list and
  their reads and statistics are refused to other readers (`reads_private`). Default: shared.
- Administrators can still reach private reads, because they manage them. The settings page says so.
- Books a private reader added stay in the shared catalog.

## Settings (per user, stored on the server so they follow the user across devices)

- **Language**: Browser (default) / Français / English.
- **Theme**: System (default) / Light / Dark. The header toggle changes the same setting.
- **Privacy**: share reads (see above).

## Internationalisation

French and English only. The language follows the browser; **French is the default** (English only if the browser
prefers English). A user's explicit choice overrides the browser. Every key exists in both languages (tested).

## Administration (administrators only)

- **Users**: list with read counts, admin and private badges; delete a user (their reads and sessions go; books they
  added stay; they get a fresh empty account if they sign in again; an admin cannot delete themself).
- **User reads**: open any user's reads in an "administrator mode" notice, edit dates, finish, delete, and **add a read
  on their behalf** (button "Add a read": pick a catalog book, then the dates).
- **Import** (Settings): a CSV file of reads (title or ISBN, authors, publisher, series, start and end days...). Each line
  is matched with the catalog or the online sources, covers included; the user reviews and corrects the matches, then
  the missing books and the reads are created. A second import of the same file adds nothing.
- **Backup**: a button downloads a **full backup** (zip: users, books, reads, settings and the cover images), another one
  the database alone (SQLite file); neither holds sessions. **Restore**: upload a backup to replace everything (typed
  confirmation; all or nothing; everyone signs in again; the previous database is kept on the server).
- **Catalog**: search; delete a book that has no reads; **merge duplicates**: tick exactly two books (the merge button
  is only enabled then), then explicitly choose the book to keep (no default; confirm disabled until chosen). Reads
  move to the kept book, the other is deleted, and the kept book adopts its cover if it had none.
- Enforced on the server for every `/api/admin/*` call, not only by hiding the menu.
- Not done yet: general settings (nothing decided), audit log of admin actions.

## Installable app (PWA)

The app can be installed on a phone (manifest, icons, service worker). There is no offline data: the server holds the
data, the service worker only keeps the app shell as a fallback.

## Version and changelog

- The page footer, on every page including sign-in, shows the application name, version and short commit.
- Clicking the version opens a dialog titled "What's new" (releases newest first), fed by `WHATS_NEW.md`: short, plain-language release notes.
  They are written in English whatever the interface language. The detailed technical history is `CHANGELOG.md`
  (not shown in the app).

## Non-goals (for now)

Comic/manga specifics, rankings or social features, reading goals, import/export, e-mail notifications, a native app,
password-based login (the identity provider only offers passkeys).
