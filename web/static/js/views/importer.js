import { h, icon, toast, fmtDay, busyOverlay } from '../dom.js';
import { get, post, ApiError } from '../api.js';
import { t } from '../i18n.js';
import { COLUMNS, rowsFromCSV, templateCSV } from '../csv.js';
import { coverEl } from './reads.js';
import { createEta, roundEta } from '../eta.js';

const MAX_ROWS = 500;

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// The server answers 429 when rows come faster than it allows: wait a little and try again.
async function withRetry(fn) {
  for (let attempt = 0; ; attempt++) {
    try { return await fn(); } catch (err) {
      if (!(err instanceof ApiError && err.status === 429) || attempt >= 4) throw err;
      await sleep(3000);
    }
  }
}

const rowPayload = (row, isbn13) => ({
  title: row.title, authors: row.authors, isbn13: isbn13 ?? row.isbn13, publisher: row.publisher,
  published_date: row.published_date, series: row.series, series_number: row.series_number, language: row.language,
});

// What the book would be without any online data: the CSV row alone.
function draftFromRow(row) {
  return {
    title: row.title, authors: row.authors, publisher: row.publisher, published_date: row.published_date,
    series: row.series, series_number: row.series ? row.series_number : null, language: row.language, source: 'import',
  };
}

const editionLine = (b) => [(b.authors || []).join(', '), b.publisher, (b.published_date || '').slice(0, 4), b.isbn13 && `ISBN ${b.isbn13}`].filter(Boolean).join(' · ');

/** "15 s" or "3 min" for a rounded number of seconds. */
const etaText = (s) => (s < 120 ? t('import.seconds', { n: s }) : t('import.minutes', { n: Math.round(s / 60) }));

export async function importView(ctx) {
  ctx.setTitle(t('import.title'));
  const root = h('div', { class: 'stack-4' });
  ctx.main.replaceChildren(
    h('div', { class: 'page-head' },
      h('p', { class: 'small muted', style: 'margin:0' }, h('a', { class: 'cb-link', href: '#/settings' }, t('import.back'))),
      h('h1', { class: 'display' }, t('import.title'))),
    root);
  const alive = () => root.isConnected;

  // ---- Step 1: choose the file ----
  const fileInput = h('input', { class: 'cb-input', type: 'file', accept: '.csv,text/csv,text/plain', 'aria-label': t('import.file') });
  const analyzeBtn = h('button', { class: 'cb-btn cb-btn--primary', type: 'button' }, icon('search'), t('import.analyze'));
  const templateBtn = h('button', { class: 'cb-btn cb-btn--ghost', type: 'button' }, icon('download'), t('import.template'));
  templateBtn.addEventListener('click', () => {
    const url = URL.createObjectURL(new Blob([templateCSV()], { type: 'text/csv' }));
    const a = h('a', { href: url, download: 'book-tracker-import.csv' });
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 10000);
  });
  const reviewBox = h('div', { class: 'stack-4' });
  root.append(
    h('article', { class: 'cb-card' },
      h('section', { class: 'cb-section' },
        h('div', { class: 'cb-stack', style: 'padding:0' },
          h('p', { class: 'muted', style: 'margin:0' }, t('import.intro')),
          h('p', { class: 'small muted', style: 'margin:0' }, t('import.columns'), ' ', h('code', {}, COLUMNS.join(', ')), '. ', t('import.columnsHelp')),
          h('div', {}, templateBtn),
          fileInput,
          h('div', {}, analyzeBtn)))),
    reviewBox);

  analyzeBtn.addEventListener('click', async () => {
    const file = fileInput.files[0];
    if (!file) { fileInput.focus(); toast(t('import.noFile'), 'error'); return; }
    if (file.size > 2 << 20) { toast(t('import.tooBig'), 'error'); return; }
    const { rows, error } = rowsFromCSV(await file.text());
    if (error) { toast(t(`import.err.${error}`), 'error'); return; }
    if (rows.length > MAX_ROWS) { toast(t('import.tooMany', { n: MAX_ROWS }), 'error'); return; }
    analyzeBtn.disabled = fileInput.disabled = true;
    try { await review(rows); } finally { analyzeBtn.disabled = fileInput.disabled = false; }
  });

  // ---- Step 2: identify every row, let the user check ----
  async function review(rows) {
    const items = rows.map((row) => ({ row, result: null, include: row.errors.length === 0, outcome: '', busy: false, el: null }));
    const progress = h('p', { class: 'muted', role: 'status', style: 'margin:0' });
    const importLabel = h('span');
    const importBtn = h('button', { class: 'cb-btn cb-btn--primary', type: 'button', disabled: true }, icon('upload'), importLabel);
    const summary = h('p', { class: 'muted', style: 'margin:0' });
    const list = h('ul', { class: 'items' });
    reviewBox.replaceChildren(h('article', { class: 'cb-card' }, h('section', { class: 'cb-section' },
      h('div', { class: 'cb-stack', style: 'padding:0' }, progress, summary, list, h('div', {}, importBtn)))));

    const selected = () => items.filter((i) => i.include && i.row.errors.length === 0 && i.result && !i.busy && !i.outcome);
    const refreshTotals = () => {
      const n = selected().length;
      importLabel.textContent = t('import.run', { n });
      importBtn.disabled = n === 0;
    };

    function paint(item) {
      const { row, result } = item;
      const shown = result?.existing || result?.draft || draftFromRow(row);
      const status = item.outcome ? `done.${item.outcome}` : row.errors.length ? 'invalid' : item.busy || !result ? 'pending' : result.status;
      const tone = { existing: 'mint', found: 'mint', 'done.created': 'mint', 'done.added': 'mint', candidates: 'peach', manual: 'peach', invalid: 'peach', 'done.duplicate': '', 'done.error': 'peach' }[status] ?? '';
      const include = h('input', { type: 'checkbox', checked: item.include, disabled: row.errors.length > 0 || !!item.outcome || item.busy, 'aria-label': t('import.include', { title: row.title || row.isbn13 }) });
      include.addEventListener('change', () => { item.include = include.checked; refreshTotals(); });

      const body = [
        h('strong', {}, row.title || row.isbn13),
        h('span', { class: 'small muted' }, [row.authors.join(', '), row.publisher, row.published_date && row.published_date.slice(0, 4)].filter(Boolean).join(' · ')),
        h('span', { class: 'small' }, `${row.started_on ? fmtDay(row.started_on) : '?'} → ${row.finished_on ? fmtDay(row.finished_on) : t('import.inProgress')}`),
        h('div', { class: 'cb-row' }, h('span', { class: `cb-badge${tone ? ` cb-badge--${tone}` : ''}` }, t(`import.status.${status}`))),
      ];
      if (row.errors.length) body.push(h('span', { class: 'small form-error' }, row.errors.map((e) => t(`import.rowErr.${e}`)).join(' ')));
      if (result && !row.errors.length) {
        if (result.status !== 'manual' || shown.isbn13) body.push(h('span', { class: 'small' }, `→ ${shown.title}${shown.series ? ` (${shown.series}${shown.series_number != null ? ` #${shown.series_number}` : ''})` : ''}`));
        if (result.status === 'found' || result.status === 'existing') body.push(h('span', { class: 'small muted' }, editionLine(shown)));
        if (result.candidates.length && !item.outcome) body.push(candidateSelect(item));
      }
      const li = h('li', { class: 'item import-row' }, coverEl(shown), h('div', { class: 'item__body' }, body), h('div', { class: 'item__actions' }, include));
      if (item.el) item.el.replaceWith(li);
      item.el = li;
      return li;
    }

    function candidateSelect(item) {
      const current = item.result.draft?.isbn13 || '';
      const sel = h('select', { class: 'cb-select', 'aria-label': t('import.pickEdition'), disabled: item.busy },
        h('option', { value: '' }, t(item.result.status === 'candidates' ? 'import.pickPrompt' : 'import.noEdition')),
        item.result.candidates.map((c) => h('option', { value: c.isbn13, selected: c.isbn13 === current }, `${c.title}${c.series ? ` (${c.series}${c.series_number != null ? ` #${c.series_number}` : ''})` : ''} — ${editionLine(c)}`)));
      sel.addEventListener('change', async () => {
        const previous = item.result;
        item.busy = true;
        paint(item);
        try {
          if (sel.value) item.result = { ...(await withRetry(() => post('/api/import/resolve', rowPayload(item.row, sel.value)))), candidates: previous.candidates };
          else item.result = { status: 'manual', draft: draftFromRow(item.row), candidates: previous.candidates };
        } catch (err) { toast(err.message, 'error'); item.result = previous; }
        item.busy = false;
        paint(item);
        refreshTotals();
      });
      return sel;
    }

    items.forEach((item) => list.append(paint(item)));
    refreshTotals();

    // Identify the rows one after the other: each one may query several online sources.
    let done = 0;
    let cancelled = false;
    const todo = items.filter((i) => i.row.errors.length === 0);
    const eta = createEta();
    const detail = () => {
      const left = eta.remaining(todo.length - done);
      return t('import.busyDetail', { done, total: todo.length }) + (left == null ? '' : ` ${t('import.eta', { time: etaText(roundEta(left)) })}`);
    };
    const busy = busyOverlay(t('import.busy'), detail(), 0, { onCancel: () => { cancelled = true; }, cancelLabel: t('common.cancel') });
    busy.update({ progress: 0 });
    try {
    for (const item of todo) {
      if (!alive() || cancelled) break;
      progress.textContent = t('import.progress', { done, total: todo.length });
      item.busy = true;
      paint(item);
      try {
        item.result = await withRetry(() => post('/api/import/resolve', rowPayload(item.row)));
      } catch (err) {
        item.row.errors.push('resolve');
        item.include = false;
        toast(`${item.row.title || item.row.isbn13}: ${err.message}`, 'error');
      }
      item.busy = false;
      paint(item);
      done++;
      eta.done();
      busy.update({ detail: detail(), progress: done / todo.length });
    }
    } finally { busy(); }
    if (!alive()) return;
    progress.textContent = t(cancelled ? 'import.cancelled' : 'import.analysed', { n: todo.length });
    refreshTotals();

    // ---- Step 3: create what is missing, then the reads ----
    importBtn.addEventListener('click', async () => {
      const chosen = selected();
      if (!chosen.length) return;
      importBtn.disabled = true;
      const counts = { created: 0, added: 0, duplicate: 0, error: 0 };
      let existingReads;
      try {
        existingReads = new Set((await get('/api/reads')).map((r) => `${r.book_id}|${r.started_on}|${r.finished_on || ''}`));
      } catch (err) { toast(err.message, 'error'); importBtn.disabled = false; return; }

      let n = 0;
      for (const item of chosen) {
        if (!alive()) return;
        progress.textContent = t('import.importing', { done: n++, total: chosen.length });
        item.busy = true;
        paint(item);
        try {
          const r = item.result;
          let bookId;
          if (r.status === 'existing') bookId = r.existing.id;
          else {
            try {
              bookId = (await withRetry(() => post('/api/books', r.draft))).id;
              counts.created++;
            } catch (err) {
              if (err.code !== 'duplicate_isbn') throw err;
              bookId = (await get(`/api/lookup?isbn=${encodeURIComponent(r.draft.isbn13)}`)).existing.id; // created meanwhile
            }
          }
          const key = `${bookId}|${item.row.started_on}|${item.row.finished_on || ''}`;
          if (existingReads.has(key)) { item.outcome = 'duplicate'; counts.duplicate++; } else {
            await withRetry(() => post('/api/reads', { book_id: bookId, started_on: item.row.started_on, finished_on: item.row.finished_on }));
            existingReads.add(key);
            item.outcome = 'added';
            counts.added++;
          }
        } catch (err) {
          item.outcome = 'error';
          item.errorText = err.message;
          counts.error++;
        }
        item.busy = false;
        paint(item);
        if (item.outcome === 'error') item.el.querySelector('.item__body').append(h('span', { class: 'small form-error' }, item.errorText));
      }
      progress.textContent = '';
      summary.replaceChildren(h('strong', {}, t('import.done')), ' ', t('import.summary', counts), ' ',
        h('a', { class: 'cb-link', href: '#/' }, t('import.seeReads')));
      refreshTotals();
      window.scrollTo({ top: 0, behavior: 'smooth' });
      // A clear verdict: green when every line went through, a persistent red one when some failed.
      if (counts.error) toast(t('import.toastError', counts), 'error');
      else toast(t('import.toastOk', { n: counts.added + counts.duplicate, ...counts }));
    });
  }
}
