import test from 'node:test';
import assert from 'node:assert/strict';
import { parseCSV, parseDay, rowsFromCSV, templateCSV, COLUMNS } from './csv.js';

test('parseCSV handles quotes, doubled quotes, newlines in cells, CRLF and a BOM', () => {
  const t = '\uFEFFa,b,c\r\n"x, y","say ""hi""","two\nlines"\r\n1,2,3\r\n';
  assert.deepEqual(parseCSV(t), [['a', 'b', 'c'], ['x, y', 'say "hi"', 'two\nlines'], ['1', '2', '3']]);
});

test('the delimiter is detected: semicolon (French Excel) and tab', () => {
  assert.deepEqual(parseCSV('a;b\n1;"2;3"'), [['a', 'b'], ['1', '2;3']]);
  assert.deepEqual(parseCSV('a\tb\n1\t2'), [['a', 'b'], ['1', '2']]);
});

test('blank lines are ignored and the last line needs no newline', () => {
  assert.deepEqual(parseCSV('a,b\n\n1,2'), [['a', 'b'], ['1', '2']]);
});

test('parseDay accepts ISO and French days, rejects impossible ones', () => {
  assert.equal(parseDay('2026-01-02'), '2026-01-02');
  assert.equal(parseDay('2/1/2026'), '2026-01-02');
  assert.equal(parseDay('24/12/2026'), '2026-12-24');
  assert.equal(parseDay(''), '');
  assert.equal(parseDay('31/02/2026'), null);
  assert.equal(parseDay('2026-13-01'), null);
  assert.equal(parseDay('yesterday'), null);
});

test('rowsFromCSV maps columns, French headers and validates rows', () => {
  const csv = [
    'Titre;Auteurs;ISBN;Éditeur;Date publication;Série;Tome;Langue;Début;Fin',
    'La guerre;Michael McDowell|Autre Auteur;978-2-07-061275-8;MTL;05/2022;Blackwater;4;FR;24/12/2026;26/12/2026',
    ';;;;;;;;2026-01-01;',
    'Mauvaise date;;;;;;;;2026-02-30;',
    'À l envers;;;;;;;;2026-03-10;2026-03-01',
    'En cours;;;;;;;;2026-03-10;',
  ].join('\n');
  const { rows, error } = rowsFromCSV(csv);
  assert.equal(error, '');
  assert.deepEqual(rows[0], {
    line: 2, title: 'La guerre', authors: ['Michael McDowell', 'Autre Auteur'], isbn13: '9782070612758', publisher: 'MTL',
    published_date: '2022-05', series: 'Blackwater', series_number: 4, language: 'fr', started_on: '2026-12-24', finished_on: '2026-12-26', errors: [],
  });
  assert.deepEqual(rows[1].errors, ['title']);
  assert.deepEqual(rows[2].errors, ['start']);
  assert.deepEqual(rows[3].errors, ['order']);
  assert.deepEqual(rows[4].errors, []); // a book still being read has no end
  assert.equal(rows[4].finished_on, '');
});

test('files that cannot be used are reported', () => {
  assert.equal(rowsFromCSV('').error, 'empty');
  assert.equal(rowsFromCSV('title\n').error, 'empty');
  assert.equal(rowsFromCSV('foo,bar\n1,2').error, 'noTitle');
});

test('the template is itself a valid file', () => {
  const { rows, error } = rowsFromCSV(templateCSV());
  assert.equal(error, '');
  assert.equal(rows.length, 2);
  assert.ok(rows.every((r) => r.errors.length === 0));
  assert.deepEqual(templateCSV().split('\r\n')[0].split(','), COLUMNS);
});
