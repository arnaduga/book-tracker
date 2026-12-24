# Metadata sources

## The problem

Typing a book's details is tedious, and no single source knows every book. The readers here mostly read in French, with
some English.

## The approach

When someone enters an ISBN, the server asks three sources **at the same time** and merges what comes back:

| Source | Strength |
| --- | --- |
| **BnF** (Bibliothèque nationale de France) | Authoritative for French editions: titles, authors, publisher, date, series. No covers. |
| **Google Books** | Wide coverage, descriptions and covers. Needs an API key: anonymous use has no quota. |
| **Open Library** | Covers and English-language books. |

The sources are consulted in that order of trust. For each field, the first source that has a value wins, so BnF's
carefully catalogued title is not replaced by a looser one, while gaps are filled by the others. A source that fails or is
slower than 8 seconds is skipped and logged; the others still answer. Only when none of them knows the ISBN does the reader
see "not found" and fall back to filling the sheet by hand.

## Things deliberately not done

- **The merged result is a proposal, not a record.** It is shown in the form to be checked before saving, because
  catalog data is imperfect.
- **BnF's collection field is not treated as a series.** In BnF records it is the publisher's collection, which would
  create false series.
- **Covers are copied.** The server downloads the image from an allowed host and stores it, rather than linking to it,
  so that covers keep working if the source disappears and the reader's browser never contacts third parties. The allowed
  hosts and the size cap limit what a malicious address could make the server fetch.
- **No comic books for now**, which have different metadata needs.

## Scanning

The camera reads the barcode in the browser: natively where `BarcodeDetector` exists, with a bundled decoder elsewhere.
Only the resulting ISBN is sent to the server. Browsers only expose the camera on secure origins, hence
[HTTPS for local tests](../how-to/use-local-https.md).
