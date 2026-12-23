import test from 'node:test';
import assert from 'node:assert/strict';
import { isbnFromBarcode } from './scan.js';

test('accepts valid ISBN-13 barcodes only', () => {
  assert.equal(isbnFromBarcode('9782070612758'), '9782070612758');
  assert.equal(isbnFromBarcode(' 9780306406157 '), '9780306406157');
  assert.equal(isbnFromBarcode('9782070612759'), ''); // bad check digit
  assert.equal(isbnFromBarcode('3017620422003'), ''); // valid EAN, but not a book (no 978/979 prefix)
  assert.equal(isbnFromBarcode('978207061275'), '');
  assert.equal(isbnFromBarcode(''), '');
  assert.equal(isbnFromBarcode(undefined), '');
});
