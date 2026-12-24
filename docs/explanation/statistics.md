# How statistics are computed

## What counts

Statistics are computed in the browser from the reader's reads, for one year or for all time. A book counts in the period
in which it was **finished**. A read still in progress appears in the "reading" count but not in the totals, because its
length is not known yet.

## Reading pace

Pace is **pages per day**. For one read, the duration is the number of days from the start day to the finish day,
inclusive, so a book started and finished the same day took one day.

Across several books, the pace is **weighted**: total pages divided by total days, rather than the average of each book's
pace. The difference matters: a 100-page book read in one day and a 1,000-page book read over 100 days average
50.5 pages per day if each pace counts equally, but the real pace over the period is 1,100 / 101, about 11. The weighted
figure answers the question people actually ask, "how fast do I read?", and is not distorted by a few short books.

Books without a page count are left out of page and pace figures but still count as books.

## Charts

Charts are drawn as SVG by a small purpose-made module, without a charting library. They show books and pages per month
(per year for all time), and each book's pace as a dot. Every chart has a tooltip for pointer and keyboard users, and a
text table with the same numbers, so nothing depends on seeing colors or hovering.

## Whose statistics

Each reader sees their own. Other readers' statistics are read-only and available only if that reader shares their
reads: see [Privacy and sharing](privacy-and-sharing.md).
