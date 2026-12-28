# How statistics are computed

## What counts

Statistics are computed in the browser from the reader's reads, for one year or for all time. A book counts as a book
in the period in which it was **finished**, but its **pages** are spread over the days it was read (see below). A read
still in progress appears in the "reading" count but not in the totals, because its length is not known yet.

## Pages per month and per year

A book is not read on the day it is finished. The pages of a read are shared evenly between its days, the first and the
last included, and each month (or year) gets the share of its days. A book read from 25 May to 15 June lasts 22 days,
7 in May and 15 in June: at 10 pages a day, 70 pages count in May and 150 in June. The shares are whole numbers that
add up exactly to the book's pages. The "Pages read" figure of a year follows the same rule, so it equals the sum of the
bars of that year's chart: a book started in December and finished in January adds pages to both years.

This assumes a steady pace, which is the only thing the application knows: it records the first and the last day, not
what was read each day.

## Reading pace

Pace is **pages per day**. For one read, the duration is the number of days from the start day to the finish day,
inclusive, so a book started and finished the same day took one day.

Across several books, the pace is **weighted**: total pages divided by total days, rather than the average of each book's
pace. The difference matters: a 100-page book read in one day and a 1,000-page book read over 100 days average
50.5 pages per day if each pace counts equally, but the real pace over the period is 1,100 / 101, about 11. The weighted
figure answers the question people actually ask, "how fast do I read?", and is not distorted by a few short books.

Books without a page count are left out of page and pace figures but still count as books.

## Charts

Charts are drawn as SVG by a small purpose-made module, without a charting library. They show books (by finish month) and pages (spread over the reading days) per month
(per year for all time), and each book's pace as a dot. Every chart has a tooltip for pointer and keyboard users, and a
text table with the same numbers, so nothing depends on seeing colors or hovering.

## Whose statistics

Each reader sees their own. Other readers' statistics are read-only and available only if that reader shares their
reads: see [Privacy and sharing](privacy-and-sharing.md).
