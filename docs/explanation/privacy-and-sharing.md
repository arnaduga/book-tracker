# Privacy and sharing

## What is shared by default

The catalog is **shared and open to editing**: any signed-in reader can add a book or correct a sheet, because
duplicate and wrong sheets are best fixed by whoever notices. Reads are **per reader**, but sharing is the default, since
comparing and discovering books is the purpose of a multi-reader log.

## Opting out

Each reader can stop sharing their reads. The setting removes them from the readers list and makes their reads and
statistics unavailable to others. The check is made by the server on every request, so knowing the address does not
help.

What stays visible: the books themselves, since they belong to the shared catalog (a private reader's books are not
listed against their name, but a catalog entry is a catalog entry), and everything to the reader and to administrators.

## Why administrators see everything

Administrators repair data: a wrong date, a read on the wrong book, a departing user. That requires access to private
reads. The alternative, administrators who cannot see what they manage, would push them to work around the application,
which is worse for privacy. The rule is stated openly on the settings page instead.

## What is stored about a person

A provider identifier, a display name, an email if the provider gives one, their settings and their reads. Nothing is
sent to third parties except ISBNs, to the metadata sources. Sign-in cookies hold a random token; only its hash is kept.
