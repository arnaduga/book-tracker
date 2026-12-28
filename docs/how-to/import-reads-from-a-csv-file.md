# Import reads from a CSV file

Goal: add many reads at once, from another service or a spreadsheet, creating the books that are not in the catalog yet
(with their covers).

Open **Settings**, section **Import reads**, then **Import a CSV file**.

## The file

One line per read. The first line holds the column names (any order, upper or lower case; unknown columns are ignored,
so you can keep a `comment` column). **Download a model file** on the import page gives you a ready-to-edit example.

| Column | Meaning |
| --- | --- |
| `title` | Title of the book. Required, unless there is an `isbn13`. |
| `authors` | Authors, separated by `\|` (or `;`). |
| `isbn13` | ISBN-13 or ISBN-10, with or without hyphens. Optional, but it makes the match certain. |
| `publisher`, `published_date` | Help to pick the right edition. The date can be `2022`, `2022-05` or `2022-05-17`. |
| `series`, `series_number` | Series and number in the series (`Blackwater`, `4`; the title is then the volume's own title, `La guerre`). |
| `language` | `fr`, `en`... |
| `started_on` | Day you started. Required. `2026-12-24` or `24/12/2026`. |
| `finished_on` | Day you finished. Leave it empty for a book you are still reading. |

French headers work too (`titre`, `auteurs`, `éditeur`, `série`, `tome`, `début`, `fin`...). The delimiter can be a
comma, a semicolon (what a French spreadsheet saves) or a tab; save the file as UTF-8.

## What happens

1. **Analysis.** Nothing is written yet. For each line, the application looks for the book:
   - with an ISBN: in the catalog, then in the online sources;
   - without: in the catalog (same title or same series and number, and a common author), then by title in the online
     sources, ranking the editions by title, authors, publisher and year.
2. **Review.** Every line shows what was found, with its cover:
   - *Already in the catalog*: the read is attached to that book;
   - *Found online*: the book will be created with its data and cover;
   - *Several editions possible*: choose one in the list (or "none of these"); a line the application cannot place at
     all is created as written in your file;
   - *Line to fix*: a missing title or an invalid date; correct the file and analyse it again.

   Untick the lines you do not want.
3. **Import.** The missing books are created, then the reads. A read that you already have (same book, same dates) is
   skipped, so importing the same file twice does no harm.

## Good to know

- Lookups pause between requests (the BnF cuts off clients that go too fast), so 40 lines take a couple of minutes at
  most. Keep the page open until the analysis is over.
- At most 500 lines per file.
- Books are created for everybody (the catalog is shared); reads are yours.
- Covers fetched during the analysis for lines you then leave out are deleted after a day.
