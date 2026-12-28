// Reading the CSV file of the import. Pure functions (no DOM), tested in csv.test.mjs.
//
// Columns (header names are case-insensitive; French names work too; unknown columns are ignored):
//   title, authors (separated by | or ;), isbn13, publisher, published_date, series, series_number, language,
//   started_on, finished_on (YYYY-MM-DD or DD/MM/YYYY; finished_on may be empty for a book being read).
// The delimiter (comma, semicolon or tab) is detected from the header line.

export const COLUMNS = ['title', 'authors', 'isbn13', 'publisher', 'published_date', 'series', 'series_number', 'language', 'started_on', 'finished_on'];

const ALIASES = {
  titre: 'title', auteur: 'authors', auteurs: 'authors', author: 'authors', isbn: 'isbn13', isbn_13: 'isbn13',
  editeur: 'publisher', 'éditeur': 'publisher', date_publication: 'published_date', parution: 'published_date', published: 'published_date',
  serie: 'series', 'série': 'series', tome: 'series_number', numero: 'series_number', 'numéro': 'series_number', series_no: 'series_number',
  langue: 'language', lang: 'language', debut: 'started_on', 'début': 'started_on', date_debut: 'started_on', 'date_début': 'started_on', start: 'started_on', started: 'started_on',
  fin: 'finished_on', date_fin: 'finished_on', end: 'finished_on', finished: 'finished_on',
};

/** Splits CSV text into rows of cells (RFC 4180: quoted cells, doubled quotes, newlines inside quotes). */
export function parseCSV(text) {
  const src = String(text).replace(/^\uFEFF/, '');
  const firstLine = src.split(/\r?\n/, 1)[0];
  const count = (c) => firstLine.split(c).length - 1;
  const delim = [';', '\t', ','].reduce((best, c) => (count(c) > count(best) ? c : best), ',');
  const rows = [];
  let row = [];
  let cell = '';
  let quoted = false;
  for (let i = 0; i < src.length; i++) {
    const ch = src[i];
    if (quoted) {
      if (ch === '"' && src[i + 1] === '"') { cell += '"'; i++; } else if (ch === '"') quoted = false; else cell += ch;
    } else if (ch === '"' && cell === '') quoted = true;
    else if (ch === delim) { row.push(cell); cell = ''; }
    else if (ch === '\n' || ch === '\r') {
      if (ch === '\r' && src[i + 1] === '\n') i++;
      row.push(cell); cell = '';
      rows.push(row); row = [];
    } else cell += ch;
  }
  if (cell !== '' || row.length) { row.push(cell); rows.push(row); }
  return rows.filter((r) => r.some((c) => c.trim() !== ''));
}

/** Returns an ISO day for YYYY-MM-DD or D/M/YYYY, '' for an empty cell and null for anything else (or an impossible day). */
export function parseDay(s) {
  const v = String(s ?? '').trim();
  if (v === '') return '';
  let y; let m; let d;
  let r = /^(\d{4})-(\d{1,2})-(\d{1,2})$/.exec(v);
  if (r) [, y, m, d] = r;
  else if ((r = /^(\d{1,2})[/.-](\d{1,2})[/.-](\d{4})$/.exec(v))) [, d, m, y] = r;
  else return null;
  const date = new Date(Date.UTC(+y, +m - 1, +d));
  if (date.getUTCFullYear() !== +y || date.getUTCMonth() !== +m - 1 || date.getUTCDate() !== +d) return null;
  return `${y}-${String(m).padStart(2, '0')}-${String(d).padStart(2, '0')}`;
}

/** "2022", "2022-05" and "2022-05-17" are kept; "05/2022" and "17/05/2022" are converted; anything else is dropped. */
function parsePublished(s) {
  const v = String(s ?? '').trim();
  if (/^\d{4}(-\d{2}(-\d{2})?)?$/.test(v)) return v;
  let r = /^(\d{1,2})[/.-](\d{4})$/.exec(v);
  if (r) return `${r[2]}-${r[1].padStart(2, '0')}`;
  if ((r = /^(\d{1,2})[/.-](\d{1,2})[/.-](\d{4})$/.exec(v))) return `${r[3]}-${r[2].padStart(2, '0')}-${r[1].padStart(2, '0')}`;
  return '';
}

/**
 * Turns CSV text into import rows. Returns { rows, error }: `error` is a code ('empty', 'noTitle') when the file cannot
 * be used at all. Each row has the fields of COLUMNS (authors as an array) plus `line` and `errors`, a list of codes
 * ('title', 'start', 'end', 'order') for what is wrong with that row.
 */
export function rowsFromCSV(text) {
  const table = parseCSV(text);
  if (table.length < 2) return { rows: [], error: 'empty' };
  const header = table[0].map((c) => {
    const k = c.trim().toLowerCase().replace(/[\s-]+/g, '_');
    return ALIASES[k] || k;
  });
  if (!header.includes('title') && !header.includes('isbn13')) return { rows: [], error: 'noTitle' };
  const rows = table.slice(1).map((cells, i) => {
    const get = (name) => (cells[header.indexOf(name)] ?? '').trim();
    const row = {
      line: i + 2,
      title: get('title'),
      authors: get('authors').split(/[|;]/).map((a) => a.trim()).filter(Boolean),
      isbn13: get('isbn13').replace(/[\s-]/g, ''),
      publisher: get('publisher'),
      published_date: parsePublished(get('published_date')),
      series: get('series'),
      series_number: null,
      language: get('language').toLowerCase().slice(0, 2),
      started_on: parseDay(get('started_on')),
      finished_on: parseDay(get('finished_on')),
      errors: [],
    };
    const n = Number(get('series_number').replace(',', '.'));
    if (get('series_number') !== '' && Number.isFinite(n) && n >= 0) row.series_number = n;
    if (!row.title && !row.isbn13) row.errors.push('title');
    if (row.started_on === null || row.started_on === '') row.errors.push('start');
    if (row.finished_on === null) row.errors.push('end');
    if (row.started_on && row.finished_on && row.finished_on < row.started_on) row.errors.push('order');
    return row;
  });
  return { rows, error: '' };
}

/** The file offered as a model. */
export function templateCSV() {
  return `${COLUMNS.join(',')}\r\n`
    + 'Le petit prince,Antoine de Saint-Exupéry,9782070612758,Gallimard,2007,,,fr,2026-01-02,2026-01-20\r\n'
    + 'Blackwater: La crue,Michael McDowell,,Monsieur Toussaint Louverture,2022-04,Blackwater,1,fr,2026-02-01,\r\n';
}
