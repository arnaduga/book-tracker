import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { parseChangelog, inlineParts } from './changelog.js';

// changelog.js imports the DOM helpers, which need a document only when they are called.
const sample = `# Changelog

Intro text.

## [Unreleased]

Note line one
note line two.

### Added

- First item with \`code\`.
- Second item that wraps
  onto a second line.

### Fixed

- A fix.

## [0.1.0] - 2026-12-24

### Changed

- Something.
`;

test('parses releases, groups, wrapped items and notes', () => {
  const r = parseChangelog(sample);
  assert.deepEqual(r.map((x) => [x.version, x.date]), [['Unreleased', ''], ['0.1.0', '2026-12-24']]);
  assert.deepEqual(r[0].notes, ['Note line one note line two.']);
  assert.deepEqual(r[0].groups.map((g) => g.name), ['Added', 'Fixed']);
  assert.equal(r[0].groups[0].items[1], 'Second item that wraps onto a second line.');
  assert.equal(r[1].groups[0].items[0], 'Something.');
});

test('inline parts: code, bold and https links only', () => {
  assert.deepEqual(inlineParts('a `b` **c** [d](https://x.org/y) e'), [
    { type: 'text', text: 'a ' }, { type: 'code', text: 'b' }, { type: 'text', text: ' ' }, { type: 'strong', text: 'c' },
    { type: 'text', text: ' ' }, { type: 'link', text: 'd', href: 'https://x.org/y' }, { type: 'text', text: ' e' },
  ]);
  // javascript: links are never turned into links
  assert.deepEqual(inlineParts('[x](javascript:alert(1))'), [{ type: 'text', text: '[x](javascript:alert(1))' }]);
});

test('the real CHANGELOG.md parses and has an Unreleased section', () => {
  const r = parseChangelog(readFileSync(new URL('../../../CHANGELOG.md', import.meta.url), 'utf8'));
  assert.ok(r.length >= 1);
  assert.equal(r[0].version, 'Unreleased');
  // Right after a release the section is empty; once it has entries, none of its groups may be.
  assert.ok(r[0].groups.every((g) => g.items.length > 0));
  // The latest release is never empty.
  const latest = r.find((x) => x.version !== 'Unreleased');
  assert.ok(latest && latest.groups.length >= 1 && latest.groups.every((g) => g.items.length > 0));
});
