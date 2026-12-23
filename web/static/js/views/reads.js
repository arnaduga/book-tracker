import { h, icon, toast, modal, today, fmtDay, daysBetween, initials } from '../dom.js';
import { get, post, put, del } from '../api.js';

export function coverEl(book, large = false) {
  const el = h('div', { class: `cover${large ? ' cover--lg' : ''}`, 'aria-hidden': 'true' });
  if (book.cover_file) el.append(h('img', { src: `/covers/${encodeURIComponent(book.cover_file)}`, alt: '', loading: 'lazy' }));
  else el.append(initials(book.title));
  return el;
}

export function authorsLine(book) {
  return book.authors && book.authors.length ? book.authors.join(', ') : 'Unknown author';
}

export function seriesBadge(book) {
  if (!book.series) return null;
  const n = book.series_number != null ? ` #${book.series_number}` : '';
  return h('span', { class: 'cb-badge cb-badge--lavender' }, `${book.series}${n}`);
}

// Dialog to start a reading or edit the dates of an existing one.
export function openReadDialog({ book, read, onSaved }) {
  modal((dlg, close) => {
    const start = h('input', { class: 'cb-input', type: 'date', name: 'started_on', required: true, value: read ? read.started_on : today(), max: today() });
    const end = h('input', { class: 'cb-input', type: 'date', name: 'finished_on', value: read ? read.finished_on || '' : '', max: today() });
    const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
    const save = h('button', { class: 'cb-btn cb-btn--primary', type: 'submit' }, read ? 'Save dates' : 'Add this read');
    const form = h('form', { method: 'dialog' },
      h('h2', { class: 'cb-dialog__title' }, read ? 'Edit the dates' : 'Add this read'),
      h('p', { class: 'cb-dialog__body' }, book.title),
      h('div', { class: 'form-grid form-grid--2', style: 'margin-top:var(--space-4)' },
        h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, 'Started on'), start),
        h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, 'Finished on'), end,
          h('span', { class: 'cb-field__help' }, 'Leave empty while you are still reading.'))),
      h('p', { class: 'cb-field__help', style: 'margin:var(--space-3) 0 0' }, 'A day or two off is fine. You can change the dates later.'),
      error,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, 'Cancel'), save));
    form.addEventListener('submit', async (e) => {
      e.preventDefault();
      error.hidden = true;
      save.disabled = true;
      save.setAttribute('aria-busy', 'true');
      const body = { book_id: book.id, started_on: start.value, finished_on: end.value };
      try {
        if (read) await put(`/api/reads/${read.id}`, body);
        else await post('/api/reads', body);
        close();
        toast(read ? 'Dates updated.' : 'Read added.');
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

function confirmDelete(read, onDone) {
  modal((dlg, close) => {
    const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
    const ok = h('button', { class: 'cb-btn cb-btn--danger', type: 'button' }, 'Delete this read');
    ok.addEventListener('click', async () => {
      ok.disabled = true;
      try {
        await del(`/api/reads/${read.id}`);
        close();
        toast('Read deleted.');
        onDone();
      } catch (err) {
        error.textContent = err.message;
        error.hidden = false;
        ok.disabled = false;
      }
    });
    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, 'Delete this read?'),
      h('p', { class: 'cb-dialog__body' }, `Your reading of "${read.book.title}" will be removed. The book stays in the catalog.`),
      error,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, 'Cancel'), ok));
  });
}

function readItem(read, mine, reload) {
  const b = read.book;
  const done = !!read.finished_on;
  const badges = h('div', { class: 'cb-row' },
    h('span', { class: `cb-badge ${done ? 'cb-badge--mint' : 'cb-badge--sky'}` }, done ? 'Finished' : [h('span', { class: 'cb-dot' }), ' Reading']),
    seriesBadge(b));
  if (done) {
    const days = daysBetween(read.started_on, read.finished_on);
    badges.append(h('span', { class: 'cb-badge cb-badge--peach' }, `${days} ${days === 1 ? 'day' : 'days'}`));
    if (b.pages) badges.append(h('span', { class: 'cb-badge cb-badge--peach' }, `${Math.round(b.pages / days)} pages/day`));
  } else if (b.pages) {
    badges.append(h('span', { class: 'cb-badge cb-badge--peach' }, `${b.pages} pages`));
  }
  const li = h('li', { class: 'item' },
    coverEl(b),
    h('div', { class: 'item__body' },
      h('a', { class: 'item__title', href: `#/book/${b.id}` }, b.title),
      h('span', { class: 'small muted' }, authorsLine(b)),
      badges,
      h('span', { class: 'small' }, done ? `${fmtDay(read.started_on)} to ${fmtDay(read.finished_on)}` : `Started ${fmtDay(read.started_on)}`)));
  if (mine) {
    const actions = h('div', { class: 'item__actions' });
    if (!done) {
      actions.append(h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', onclick: async (e) => {
        e.currentTarget.disabled = true;
        try {
          await put(`/api/reads/${read.id}`, { book_id: b.id, started_on: read.started_on, finished_on: today() < read.started_on ? read.started_on : today() });
          toast('Marked as finished.');
          reload();
        } catch (err) { toast(err.message, 'error'); e.currentTarget.disabled = false; }
      } }, icon('check'), 'Finish today'));
    }
    actions.append(
      h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: () => openReadDialog({ book: b, read, onSaved: reload }) }, icon('edit'), 'Edit dates'),
      h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: () => confirmDelete(read, reload) }, icon('trash'), 'Delete'));
    li.append(actions);
  }
  return li;
}

function readsCard(reads, mine, reload) {
  if (!reads.length) {
    return mine
      ? h('div', { class: 'cb-empty' },
          h('p', { class: 'cb-empty__title' }, 'No books logged yet'),
          h('p', {}, 'Add the first book you have read or are reading.'),
          h('a', { class: 'cb-btn cb-btn--primary', href: '#/add' }, icon('plus'), 'Add a book'))
      : h('div', { class: 'cb-empty' }, h('p', { class: 'cb-empty__title' }, 'No books logged yet'));
  }
  const reading = reads.filter((r) => !r.finished_on);
  const finished = reads.filter((r) => r.finished_on);
  const card = h('article', { class: 'cb-card' });
  const section = (title, list) => h('section', { class: 'cb-section' },
    h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, title), h('span', { class: 'cb-section__meta' }, String(list.length))),
    h('ul', { class: 'items' }, list.map((r) => readItem(r, mine, reload))));
  if (reading.length) card.append(section('Reading now', reading));
  if (reading.length && finished.length) card.append(h('hr', { class: 'cb-divider' }));
  if (finished.length) card.append(section('Finished', finished));
  return card;
}

function head(title, eyebrow, meta) {
  return h('div', { class: 'page-head' },
    eyebrow && h('p', { class: 'small muted', style: 'margin:0' }, eyebrow),
    h('h1', { class: 'display' }, title),
    meta);
}

async function renderReads(ctx, userId, mine, name) {
  const reload = () => renderReads(ctx, userId, mine, name);
  const reads = await get(`/api/reads?user=${userId}`);
  const finished = reads.filter((r) => r.finished_on).length;
  const reading = reads.length - finished;
  const title = mine ? 'My reads' : `${name}'s reads`;
  ctx.setTitle(title);
  ctx.main.replaceChildren(
    head(title, mine ? null : h('a', { href: '#/readers', class: 'cb-link' }, 'Readers'), h('div', { class: 'cb-tiles' },
      h('div', { class: 'cb-tile' }, h('div', { class: 'cb-tile__label' }, 'Finished'), h('div', { class: 'cb-tile__value' }, String(finished))),
      h('div', { class: 'cb-tile' }, h('div', { class: 'cb-tile__label' }, 'Reading now'), h('div', { class: 'cb-tile__value' }, String(reading))))),
    readsCard(reads, mine, reload));
}

export function myReadsView(ctx) {
  return renderReads(ctx, ctx.me.id, true, ctx.me.name);
}

export async function readerView(ctx, id) {
  if (id === ctx.me.id) { location.hash = '#/'; return; }
  const users = await get('/api/users');
  const u = users.find((x) => x.id === id);
  if (!u) throw Object.assign(new Error('This reader does not exist.'), { status: 404 });
  return renderReads(ctx, id, false, u.name);
}

export async function readersView(ctx) {
  const users = await get('/api/users');
  ctx.setTitle('Readers');
  const rows = users.map((u) => h('tr', {},
    h('td', {}, h('a', { class: 'cb-link', href: u.id === ctx.me.id ? '#/' : `#/readers/${u.id}` }, u.name, u.id === ctx.me.id ? ' (you)' : '')),
    h('td', { class: 'cb-num' }, String(u.finished)),
    h('td', { class: 'cb-num' }, String(u.reading))));
  ctx.main.replaceChildren(
    head('Readers', null, h('p', { class: 'muted', style: 'margin:0' }, 'Everyone can see what the others have read.')),
    h('article', { class: 'cb-card', style: 'overflow-x:auto' },
      h('table', { class: 'cb-table' },
        h('thead', {}, h('tr', {}, h('th', {}, 'Reader'), h('th', { class: 'cb-num' }, 'Finished'), h('th', { class: 'cb-num' }, 'Reading'))),
        h('tbody', {}, rows))));
}
