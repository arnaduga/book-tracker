// Pure statistics over a user's reads (as returned by /api/reads). No DOM here, so it is unit-tested.
// A "read" is { started_on, finished_on, book: { pages, language, authors } }; only finished reads count.

import { daysBetween } from './dom.js';

const yearOf = (iso) => Number(iso.slice(0, 4));
const monthOf = (iso) => Number(iso.slice(5, 7));

export const finishedReads = (reads) => reads.filter((r) => r.finished_on);
export const daysOf = (r) => daysBetween(r.started_on, r.finished_on);

/** Years that have at least one finished read, most recent first. */
export function yearsWithReads(reads) {
  return [...new Set(finishedReads(reads).map((r) => yearOf(r.finished_on)))].sort((a, b) => b - a);
}

/** Finished reads of a year (all finished reads when year is null). */
export function inYear(reads, year) {
  return finishedReads(reads).filter((r) => year == null || yearOf(r.finished_on) === year);
}

/**
 * Headline numbers. Page-based figures ignore books without a page count:
 * pagesPerDay = pages / days over the books that have pages (a weighted pace, not a mean of paces).
 */
export function summarize(rs) {
  const withPages = rs.filter((r) => r.book.pages);
  const pages = withPages.reduce((s, r) => s + r.book.pages, 0);
  const days = rs.reduce((s, r) => s + daysOf(r), 0);
  const daysWithPages = withPages.reduce((s, r) => s + daysOf(r), 0);
  return {
    books: rs.length,
    pages,
    avgDays: rs.length ? days / rs.length : null,
    pagesPerDay: daysWithPages ? pages / daysWithPages : null,
    avgPages: withPages.length ? pages / withPages.length : null,
  };
}

/** Books and pages finished in each month (1-12) of a year. A book counts in its finish month. */
export function perMonth(rs, year) {
  const out = Array.from({ length: 12 }, (_, i) => ({ month: i + 1, books: 0, pages: 0 }));
  for (const r of rs) {
    if (yearOf(r.finished_on) !== year) continue;
    const m = out[monthOf(r.finished_on) - 1];
    m.books += 1;
    m.pages += r.book.pages || 0;
  }
  return out;
}

/** Books and pages per year, from the first to the last year with reads (gaps filled with zero). */
export function perYear(rs) {
  if (!rs.length) return [];
  const ys = rs.map((r) => yearOf(r.finished_on));
  const out = [];
  for (let y = Math.min(...ys); y <= Math.max(...ys); y++) out.push({ year: y, books: 0, pages: 0 });
  for (const r of rs) {
    const e = out[yearOf(r.finished_on) - out[0].year];
    e.books += 1;
    e.pages += r.book.pages || 0;
  }
  return out;
}

/** Reading pace of each finished book that has a page count, ordered by finish date. */
export function paces(rs) {
  return rs
    .filter((r) => r.book.pages)
    .map((r) => ({ date: r.finished_on, title: r.book.title, pages: r.book.pages, days: daysOf(r), pace: r.book.pages / daysOf(r) }))
    .sort((a, b) => (a.date < b.date ? -1 : a.date > b.date ? 1 : 0));
}

/** Counts reads by the keys keyFn returns (a string or an array of strings), biggest first. */
export function countBy(rs, keyFn) {
  const counts = new Map();
  for (const r of rs) {
    for (const k of [].concat(keyFn(r))) if (k) counts.set(k, (counts.get(k) || 0) + 1);
  }
  return [...counts].map(([key, count]) => ({ key, count })).sort((a, b) => b.count - a.count || a.key.localeCompare(b.key));
}
