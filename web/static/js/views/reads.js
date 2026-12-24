import { h, icon, toast, modal, today, fmtDay, daysBetween, initials, show } from '../dom.js';
import { get, post, put, del } from '../api.js';
import { t } from '../i18n.js';

export function coverEl(book, large = false) {
  const el = h('div', { class: `cover${large ? ' cover--lg' : ''}`, 'aria-hidden': 'true' });
  if (book.cover_file) el.append(h('img', { src: `/covers/${encodeURIComponent(book.cover_file)}`, alt: '', loading: 'lazy' }));
  else el.append(initials(book.title));
  return el;
}

export function authorsLine(book) {
  return book.authors && book.authors.length ? book.authors.join(', ') : t('common.unknownAuthor');
}

export function seriesBadge(book) {
  if (!book.series) return null;
  const n = book.series_number != null ? ` #${book.series_number}` : '';
  return h('span', { class: 'cb-badge cb-badge--lavender' }, `${book.series}${n}`);
}

// Dialog to start a reading or edit the dates of an existing one.
// With `admin`, edits a read that belongs to someone else through the administrator endpoint.
const readUrl = (read, admin) => (admin ? `/api/admin/reads/${read.id}` : `/api/reads/${read.id}`);

export function openReadDialog({ book, read, onSaved, admin = false, forUser = null }) {
  modal((dlg, close) => {
    const start = h('input', { class: 'cb-input', type: 'date', name: 'started_on', required: true, value: read ? read.started_on : today(), max: today() });
    const end = h('input', { class: 'cb-input', type: 'date', name: 'finished_on', value: read ? read.finished_on || '' : '', max: today() });
    const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
    const save = h('button', { class: 'cb-btn cb-btn--primary', type: 'submit' }, read ? t('readDialog.save') : t('readDialog.add'));
    const form = h('form', { method: 'dialog' },
      h('h2', { class: 'cb-dialog__title' }, read ? t('readDialog.editTitle') : t('readDialog.addTitle')),
      h('p', { class: 'cb-dialog__body' }, book.title),
      h('div', { class: 'form-grid form-grid--2', style: 'margin-top:var(--space-4)' },
        h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, t('readDialog.startedOn')), start),
        h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, t('readDialog.finishedOn')), end,
          h('span', { class: 'cb-field__help' }, t('readDialog.finishedHelp')))),
      h('p', { class: 'cb-field__help', style: 'margin:var(--space-3) 0 0' }, t('readDialog.hint')),
      error,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.cancel')), save));
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      error.hidden = true;
      save.disabled = true;
      save.setAttribute('aria-busy', 'true');
      const body = { book_id: book.id, started_on: start.value, finished_on: end.value };
      try {
        if (read) await put(readUrl(read, admin), body);
        else await post(forUser ? `/api/admin/users/${forUser}/reads` : '/api/reads', body);
        close();
        toast(read ? t('readDialog.updated') : t('readDialog.added'));
        onSaved && onSaved();
      } catch (err) {
        error.textContent = err.message;
        error.hidden = false;
        save.disabled = false;
        save.removeAttribute('aria-busy');
      }
    });
    dlg.append(form);
  });
}

// Administrators: pick a catalog book, then record a read for another reader.
function addReadForDialog(userId, name, onSaved) {
  modal((dlg, close) => {
    const input = h('input', { class: 'cb-input', type: 'search', autocomplete: 'off', 'aria-label': t('picker.search') });
    const results = h('div', { 'aria-live': 'polite', style: 'margin-top:var(--space-4);max-height:50vh;overflow-y:auto' });
    let seq = 0;
    async function run() {
      const mine = ++seq;
      let books;
      try { books = await get(`/api/books?q=${encodeURIComponent(input.value.trim())}`); } catch (err) { if (mine === seq) results.replaceChildren(h('p', { class: 'form-error', role: 'alert' }, err.message)); return; }
      if (mine !== seq) return;
      results.replaceChildren(books.length
        ? h('ul', { class: 'items', style: 'gap:var(--space-1)' }, books.map((b) => h('li', { style: 'display:flex;align-items:center;justify-content:space-between;gap:var(--space-3);padding:var(--space-2) 0' },
          h('div', { style: 'display:flex;flex-direction:column;min-width:0' }, h('span', { class: 'item__title' }, b.title), h('span', { class: 'small muted' }, authorsLine(b))),
          h('div', {},
            h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', onclick: () => { close(); openReadDialog({ book: b, forUser: userId, onSaved }); } }, t('picker.choose'))))))
        : h('p', { class: 'muted' }, t('add.noMatch')));
    }
    let timer;
    input.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(run, 250); });
    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, t('picker.title', { name })),
      h('label', { class: 'cb-field', style: 'margin-top:var(--space-4)' }, h('span', { class: 'cb-field__label' }, t('picker.search')), input),
      results,
      h('div', { class: 'cb-dialog__actions' }, h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.cancel'))));
    run();
  });
}

function confirmDelete(read, onDone, admin = false) {
  modal((dlg, close) => {
    const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
    const ok = h('button', { class: 'cb-btn cb-btn--danger', type: 'button' }, t('delete.confirm'));
    ok.addEventListener('click', async () => {
      ok.disabled = true;
      try {
        await del(readUrl(read, admin));
        close();
        toast(t('delete.done'));
        onDone();
      } catch (err) {
        error.textContent = err.message;
        error.hidden = false;
        ok.disabled = false;
      }
    });
    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, t('delete.title')),
      h('p', { class: 'cb-dialog__body' }, t(admin ? 'delete.bodyAdmin' : 'delete.body', { title: read.book.title })),
      error,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.cancel')), ok));
  });
}

function readItem(read, mine, reload, admin = false) {
  const b = read.book;
  const done = !!read.finished_on;
  const badges = h('div', { class: 'cb-row' },
    h('span', { class: `cb-badge ${done ? 'cb-badge--mint' : 'cb-badge--sky'}` }, done ? t('common.finished') : [h('span', { class: 'cb-dot' }), ' ', t('common.reading')]),
    seriesBadge(b));
  if (done) {
    const days = daysBetween(read.started_on, read.finished_on);
    badges.append(h('span', { class: 'cb-badge cb-badge--peach' }, t('unit.day', { n: days })));
    if (b.pages) badges.append(h('span', { class: 'cb-badge cb-badge--peach' }, t('unit.pagesPerDay', { n: Math.round(b.pages / days) })));
  } else if (b.pages) {
    badges.append(h('span', { class: 'cb-badge cb-badge--peach' }, t('unit.pages', { n: b.pages })));
  }
  const li = h('li', { class: 'item' },
    coverEl(b),
    h('div', { class: 'item__body' },
      h('a', { class: 'item__title', href: `#/book/${b.id}` }, b.title),
      h('span', { class: 'small muted' }, authorsLine(b)),
      badges,
      h('span', { class: 'small' }, done ? t('reads.rangeDone', { from: fmtDay(read.started_on), to: fmtDay(read.finished_on) }) : t('reads.startedOn', { from: fmtDay(read.started_on) }))));
  if (mine || admin) {
    const actions = h('div', { class: 'item__actions' });
    if (!done) {
      actions.append(h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', onclick: async (e) => {
        e.currentTarget.disabled = true;
        try {
          await put(readUrl(read, admin), { book_id: b.id, started_on: read.started_on, finished_on: today() < read.started_on ? read.started_on : today() });
          toast(t('reads.markedFinished'));
          reload();
        } catch (err) { toast(err.message, 'error'); e.currentTarget.disabled = false; }
      } }, icon('check'), t('reads.finishToday')));
    }
    actions.append(
      h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: () => openReadDialog({ book: b, read, onSaved: reload, admin }) }, icon('edit'), t('reads.editDates')),
      h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: () => confirmDelete(read, reload, admin) }, icon('trash'), t('reads.delete')));
    li.append(actions);
  }
  return li;
}

function readsCard(reads, mine, reload, admin = false) {
  if (!reads.length) {
    return mine
      ? h('div', { class: 'cb-empty' },
          h('p', { class: 'cb-empty__title' }, t('reads.emptyTitle')),
          h('p', {}, t('reads.emptyText')),
          h('a', { class: 'cb-btn cb-btn--primary', href: '#/library' }, icon('plus'), t('nav.add')))
      : h('div', { class: 'cb-empty' }, h('p', { class: 'cb-empty__title' }, t('reads.emptyTitle')));
  }
  const reading = reads.filter((r) => !r.finished_on);
  const finished = reads.filter((r) => r.finished_on);
  const card = h('article', { class: 'cb-card' });
  const section = (title, list) => h('section', { class: 'cb-section' },
    h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, title), h('span', { class: 'cb-section__meta' }, String(list.length))),
    h('ul', { class: 'items' }, list.map((r) => readItem(r, mine, reload, admin))));
  if (reading.length) card.append(section(t('reads.sectionReading'), reading));
  if (reading.length && finished.length) card.append(h('hr', { class: 'cb-divider' }));
  if (finished.length) card.append(section(t('reads.sectionFinished'), finished));
  return card;
}

function head(title, eyebrow, meta) {
  return h('div', { class: 'page-head' },
    eyebrow && h('p', { class: 'small muted', style: 'margin:0' }, eyebrow),
    h('h1', { class: 'display' }, title),
    meta);
}

// Translations are plain strings: put a marker where the name goes, then swap each marker for a <strong>.
const NAME_MARK = '\u0001';
function boldName(text, name) {
  return text.split(NAME_MARK).flatMap((part, i) => (i === 0 ? [part] : [h('strong', {}, name), part]));
}

async function renderReads(ctx, userId, mine, name) {
  const reload = () => renderReads(ctx, userId, mine, name);
  const admin = !mine && !!ctx.me.is_admin;
  const reads = await get(`/api/reads?user=${userId}`);
  const finished = reads.filter((r) => r.finished_on).length;
  const reading = reads.length - finished;
  const title = mine ? t('reads.title') : t('reads.titleOf', { name });
  ctx.setTitle(title);
  show(ctx.main,
    head(title, mine ? null : h('a', { href: '#/readers', class: 'cb-link' }, t('nav.readers')), h('div', { class: 'cb-row', style: 'padding:0' }, h('div', { class: 'cb-tiles' },
      h('div', { class: 'cb-tile' }, h('div', { class: 'cb-tile__label' }, t('reads.finishedTile')), h('div', { class: 'cb-tile__value' }, String(finished))),
      h('div', { class: 'cb-tile' }, h('div', { class: 'cb-tile__label' }, t('reads.readingTile')), h('div', { class: 'cb-tile__value' }, String(reading)))),
      h('a', { class: 'cb-btn cb-btn--secondary', href: mine ? '#/stats' : `#/readers/${userId}/stats` }, icon('chart'), t('nav.stats')),
      admin && h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', onclick: () => addReadForDialog(userId, name, reload) }, icon('plus'), t('reads.adminAdd')))),
    admin && h('aside', { class: 'cb-callout' },
      h('span', { class: 'cb-callout__icon' }, icon('shield')),
      h('div', {}, h('div', { class: 'cb-callout__label' }, t('admin.title')), h('p', {}, boldName(t('reads.adminNote', { name: NAME_MARK }), name)))),
    readsCard(reads, mine, reload, admin));
}

export function myReadsView(ctx) {
  return renderReads(ctx, ctx.me.id, true, ctx.me.name);
}

// Finds a reader by id. Readers who keep their reads private are not in the public list: administrators
// can still reach them through the administration list.
export async function findReader(ctx, id) {
  let u = (await get('/api/users')).find((x) => x.id === id);
  if (!u && ctx.me.is_admin) u = (await get('/api/admin/users')).find((x) => x.id === id);
  if (!u) throw Object.assign(new Error(t('readers.notFound')), { status: 404 });
  return u;
}

export async function readerView(ctx, id) {
  if (id === ctx.me.id) { location.hash = '#/'; return; }
  const u = await findReader(ctx, id);
  return renderReads(ctx, id, false, u.name);
}

export async function readersView(ctx) {
  const users = await get('/api/users');
  ctx.setTitle(t('readers.title'));
  const rows = users.map((u) => h('tr', {},
    h('td', {}, h('a', { class: 'cb-link', href: u.id === ctx.me.id ? '#/' : `#/readers/${u.id}` }, u.name, u.id === ctx.me.id ? ` ${t('readers.you')}` : '')),
    h('td', { class: 'cb-num' }, String(u.finished)),
    h('td', { class: 'cb-num' }, String(u.reading))));
  ctx.main.replaceChildren(
    head(t('readers.title'), null, h('p', { class: 'muted', style: 'margin:0' }, t('readers.intro'))),
    h('article', { class: 'cb-card', style: 'overflow-x:auto' },
      h('table', { class: 'cb-table' },
        h('thead', {}, h('tr', {}, h('th', {}, t('readers.reader')), h('th', { class: 'cb-num' }, t('reads.finishedTile')), h('th', { class: 'cb-num' }, t('reads.readingTile')))),
        h('tbody', {}, rows))));
}
