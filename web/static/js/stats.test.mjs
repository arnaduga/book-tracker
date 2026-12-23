import test from 'node:test';
import assert from 'node:assert/strict';
import { yearsWithReads, inYear, summarize, perMonth, perYear, paces, countBy } from './stats.js';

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

test('a book counts in its finish month', () => {
  const m = perMonth(inYear(reads, 2026), 2026);
  assert.equal(m.length, 12);
  assert.deepEqual([m[0].books, m[0].pages, m[2].books, m[2].pages, m[1].books], [2, 100, 1, 300, 0]);
});

test('per year fills the gaps', () => {
  const y = perYear(inYear(reads, null));
  assert.deepEqual(y.map((e) => [e.year, e.books]), [[2024, 1], [2025, 0], [2026, 3]]);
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
