import test from 'node:test';
import assert from 'node:assert/strict';
import { yearsWithReads, inYear, finishedReads, summarize, perMonth, perYear, pageShares, paces, countBy } from './stats.js';

const read = (started_on, finished_on, pages, extra = {}) => ({ started_on, finished_on, book: { title: 'B', pages, ...extra } });
const reads = [
  read('2026-01-01', '2026-01-10', 100, { language: 'fr', authors: ['A', 'B'] }), // 10 days, 10 p/day
  read('2026-01-20', '2026-03-10', 300, { language: 'en', authors: ['A'] }),      // 50 days, 6 p/day
  read('2025-12-30', '2026-01-01', undefined, { language: 'fr', authors: ['C'] }), // 3 days, no pages
  read('2024-05-01', '2024-05-01', 50),                                            // 1 day
  { started_on: '2026-04-01', finished_on: '', book: { pages: 999 } },             // still reading: ignored
];

test('years and selection ignore unfinished reads', () => {
  assert.deepEqual(yearsWithReads(reads), [2026, 2024]);
  assert.equal(inYear(reads, 2026).length, 3);
  assert.equal(inYear(reads, null).length, 4);
});

test('summary: pace is weighted and skips books without pages', () => {
  const s = summarize(inYear(reads, 2026));
  assert.equal(s.books, 3);
  assert.equal(s.pages, 400);
  assert.equal(s.pagesPerDay, 400 / 60); // 100/10 days + 300/50 days; the 3-day book has no pages
  assert.equal(s.avgPages, 200);
  assert.equal(s.avgDays, (10 + 50 + 3) / 3);
  assert.deepEqual(summarize([]), { books: 0, pages: 0, avgDays: null, pagesPerDay: null, avgPages: null });
});

test('a book counts once, in its finish month; its pages follow its days', () => {
  const m = perMonth(finishedReads(reads), 2026);
  assert.equal(m.length, 12);
  // Books: by finish month. Pages: Jan 1-10 (100) + Jan 20-31 of the 50-day book (12 days of 300 = 72);
  // Feb is the full 28 days (168); Mar 1-10 is 10 days (60).
  assert.deepEqual(m.map((e) => e.books).slice(0, 4), [2, 0, 1, 0]);
  assert.deepEqual(m.map((e) => e.pages).slice(0, 4), [172, 168, 60, 0]);
  assert.equal(m.reduce((s, e) => s + e.pages, 0), 400);
});

test('a book read from 25 May to 15 June gives its pages to both months', () => {
  const r = read('2026-05-25', '2026-06-15', 220); // 22 days, 10 pages a day: 7 days in May, 15 in June
  assert.deepEqual(pageShares(r), [{ year: 2026, month: 5, pages: 70 }, { year: 2026, month: 6, pages: 150 }]);
  const m = perMonth([r], 2026);
  assert.deepEqual([m[4].pages, m[5].pages, m[4].books, m[5].books], [70, 150, 0, 1]);
});

test('shares are whole numbers that always add up to the pages', () => {
  const r = read('2026-01-30', '2026-02-02', 10); // 4 days: 2 + 2
  assert.deepEqual(pageShares(r).map((s) => s.pages), [5, 5]);
  const odd = read('2026-01-31', '2026-03-01', 101); // 1 + 28 + 1 days
  const shares = pageShares(odd);
  assert.equal(shares.length, 3);
  assert.equal(shares.reduce((s, x) => s + x.pages, 0), 101);
  assert.deepEqual(pageShares(read('2026-01-01', '2026-01-01', 30)), [{ year: 2026, month: 1, pages: 30 }]);
  assert.deepEqual(pageShares(read('2026-01-01', '2026-01-03', undefined)), []);
  assert.deepEqual(pageShares({ started_on: '2026-04-01', finished_on: '', book: { pages: 999 } }), []);
});

test('a book that crosses new year is split between the two years', () => {
  const r = read('2025-12-30', '2026-01-02', 100); // 4 days: 2 + 2
  const y = perYear([r]);
  assert.deepEqual(y.map((e) => [e.year, e.books, e.pages]), [[2025, 0, 50], [2026, 1, 50]]);
  assert.equal(perMonth([r], 2025)[11].pages, 50);
  assert.equal(perMonth([r], 2026)[0].pages, 50);
});

test('per year fills the gaps', () => {
  const y = perYear(finishedReads(reads));
  assert.deepEqual(y.map((e) => [e.year, e.books]), [[2024, 1], [2025, 0], [2026, 3]]);
  assert.equal(y.reduce((s, e) => s + e.pages, 0), 450);
});

test('paces are ordered by finish date', () => {
  const p = paces(inYear(reads, null));
  assert.deepEqual(p.map((e) => e.date), ['2024-05-01', '2026-01-10', '2026-03-10']);
  assert.equal(p[1].pace, 10);
});

test('countBy handles arrays and skips empty keys', () => {
  assert.deepEqual(countBy(inYear(reads, 2026), (r) => r.book.authors), [
    { key: 'A', count: 2 }, { key: 'B', count: 1 }, { key: 'C', count: 1 },
  ]);
  assert.deepEqual(countBy(inYear(reads, null), (r) => r.book.language), [{ key: 'fr', count: 2 }, { key: 'en', count: 1 }]);
});
