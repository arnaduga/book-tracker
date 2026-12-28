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

const DAY = 86400000;
const utc = (iso) => Date.UTC(Number(iso.slice(0, 4)), Number(iso.slice(5, 7)) - 1, Number(iso.slice(8, 10)));

/**
 * The pages of one read, spread over the calendar months of its reading days (the first and the last day included):
 * [{ year, month, pages }]. A book read from 25 May to 15 June is 22 days, 7 in May and 15 in June, so a third of its
 * pages go to May. Shares are whole numbers that add up exactly to the book's pages (the leftover pages go to the
 * months with the biggest remainders). A book without a page count has none.
 */
export function pageShares(r) {
  const pages = r.book.pages || 0;
  if (!pages || !r.finished_on) return [];
  const start = utc(r.started_on);
  const end = utc(r.finished_on);
  const total = Math.round((end - start) / DAY) + 1;
  const segments = [];
  let y = Number(r.started_on.slice(0, 4));
  let m = Number(r.started_on.slice(5, 7));
  while (Date.UTC(y, m - 1, 1) <= end) {
    const from = Math.max(start, Date.UTC(y, m - 1, 1));
    const to = Math.min(end, Date.UTC(y, m, 1) - DAY);
    const days = Math.round((to - from) / DAY) + 1;
    const exact = (pages * days) / total;
    segments.push({ year: y, month: m, pages: Math.floor(exact), rest: exact - Math.floor(exact) });
    if (++m > 12) { m = 1; y++; }
  }
  let left = pages - segments.reduce((s, x) => s + x.pages, 0);
  [...segments].sort((a, b) => b.rest - a.rest).forEach((x) => { if (left > 0) { x.pages++; left--; } });
  return segments.map(({ year, month, pages: p }) => ({ year, month, pages: p }));
}

/**
 * Books and pages in each month (1-12) of a year, from the finished reads. A book counts once, in the month it is
 * finished; its pages are spread over the months it was read in (see pageShares).
 */
export function perMonth(rs, year) {
  const out = Array.from({ length: 12 }, (_, i) => ({ month: i + 1, books: 0, pages: 0 }));
  for (const r of rs) {
    if (yearOf(r.finished_on) === year) out[monthOf(r.finished_on) - 1].books += 1;
    for (const s of pageShares(r)) if (s.year === year) out[s.month - 1].pages += s.pages;
  }
  return out;
}

/** Books and pages per year, from the first to the last year with reads (gaps filled with zero). Pages as in perMonth. */
export function perYear(rs) {
  if (!rs.length) return [];
  const first = Math.min(...rs.map((r) => yearOf(r.started_on)));
  const last = Math.max(...rs.map((r) => yearOf(r.finished_on)));
  const out = [];
  for (let y = first; y <= last; y++) out.push({ year: y, books: 0, pages: 0 });
  for (const r of rs) {
    out[yearOf(r.finished_on) - first].books += 1;
    for (const s of pageShares(r)) out[s.year - first].pages += s.pages;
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
