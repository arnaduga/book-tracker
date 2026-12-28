import { h, icon, toast, fmtDay, busyOverlay, modal } from '../dom.js';
import { get, post, put, api } from '../api.js';
import { t } from '../i18n.js';
import { openScanner } from '../scan.js';
import { coverEl, authorsLine, seriesBadge, openReadDialog } from './reads.js';

function head(title, eyebrow) {
  return h('div', { class: 'page-head' },
    eyebrow && h('p', { class: 'small muted', style: 'margin:0' }, eyebrow),
    h('h1', { class: 'display' }, title));
}

// ---------- Add a book: search the shared catalog ----------

export async function addBookView(ctx) {
  ctx.setTitle(t('add.title'));
  const input = h('input', { class: 'cb-input', type: 'search', name: 'q', autocomplete: 'off', placeholder: t('add.placeholder') });
  const results = h('div', { 'aria-live': 'polite' });
  const createLink = h('a', { class: 'cb-btn cb-btn--secondary', href: '#/book/new' }, icon('plus'), t('add.createNew'));

  // A scanned barcode goes straight to the book: its sheet if the catalog has it, else the creation form.
  async function onScanned(isbn) {
    toast(t('scan.found', { isbn }));
    const hideBusy = busyOverlay(t('lookup.busy'), t('lookup.busyDetail'));
    try {
      const res = await get(`/api/lookup?isbn=${isbn}`);
      if (res.existing) { location.hash = `#/book/${res.existing.id}`; return; }
    } catch { /* the form will show the lookup error */ } finally { hideBusy(); }
    location.hash = `#/book/new?isbn=${isbn}`;
  }

  // Looks the title up online. One edition goes straight to the form (filled in from its ISBN); several open a
  // dialog to pick the right one; none falls back to a manual sheet with the typed title.
  async function searchOnline(title) {
    const hideBusy = busyOverlay(t('add.searching'), t('lookup.busyDetail'));
    let results;
    try { results = (await get(`/api/lookup/search?q=${encodeURIComponent(title)}`)).results; } catch (err) { toast(err.message, 'error'); return; } finally { hideBusy(); }
    const manual = `#/book/new?title=${encodeURIComponent(title)}`;
    if (!results.length) { toast(t('add.searchNone')); location.hash = manual; return; }
    const open = (r) => { location.hash = `#/book/new?isbn=${encodeURIComponent(r.isbn13)}`; };
    if (results.length === 1) { open(results[0]); return; }
    modal((dlg, close) => {
      dlg.classList.add('picker');
      dlg.append(
        h('h2', { class: 'cb-dialog__title' }, t('add.pickTitle', { title })),
        h('p', { class: 'cb-dialog__body' }, t('add.pickBody')),
        h('ul', { class: 'items', style: 'max-height:50vh;overflow:auto;margin:0' }, results.map((r) => h('li', { class: 'item' },
          h('div', { class: 'item__body' },
            h('strong', {}, r.title + (r.subtitle ? ` — ${r.subtitle}` : '')),
            h('span', { class: 'small muted' }, [r.authors.join(', '), r.publisher, r.published_date].filter(Boolean).join(' · ')),
            h('span', { class: 'small muted' }, `ISBN ${r.isbn13}`)),
          h('div', { class: 'item__actions' },
            h('button', { class: 'cb-btn cb-btn--primary', type: 'button', onclick: () => { close(); open(r); } }, t('add.pickThis')))))),
        h('div', { class: 'cb-dialog__actions' },
          h('a', { class: 'cb-btn cb-btn--ghost', href: manual, onclick: close }, icon('plus'), t('add.createManual')),
          h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, icon('x'), t('common.cancel'))));
    });
  }

  // Nothing matches what was typed as a title (or author, series): offer to add the book under that title, or by
  // its ISBN, which fills in the rest (the typed title is kept).
  function notFoundByTitle(title) {
    const isbn = h('input', { class: 'cb-input', inputmode: 'numeric', autocomplete: 'off', 'aria-label': t('book.isbn'), placeholder: t('add.isbnPlaceholder') });
    const goIsbn = () => {
      const digits = isbn.value.replace(/[\s-]/g, '');
      if (!/^(\d{13}|\d{9}[\dXx])$/.test(digits)) { isbn.focus(); toast(t('api.isbn_invalid'), 'error'); return; }
      location.hash = `#/book/new?isbn=${encodeURIComponent(digits)}&title=${encodeURIComponent(title)}`;
    };
    isbn.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); goIsbn(); } });
    return h('div', { class: 'cb-empty' },
      h('p', { class: 'cb-empty__title' }, t('add.noMatch')),
      h('p', {}, t('add.createOnce')),
      h('button', { class: 'cb-btn cb-btn--primary', type: 'button', onclick: () => searchOnline(title) }, icon('search'), t('add.createTitled', { title })),
      h('a', { class: 'small', style: 'display:block;margin-top:var(--space-3)', href: `#/book/new?title=${encodeURIComponent(title)}` }, t('add.createManual')),
      h('p', { class: 'small muted', style: 'margin:var(--space-3) 0 var(--space-2)' }, t('add.orIsbn')),
      h('div', { class: 'search-row' }, isbn,
        h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', onclick: goIsbn }, icon('search'), t('add.lookupIsbn'))));
  }

  let timer;
  let seq = 0;
  async function run() {
    const q = input.value.trim();
    const mine = ++seq;
    let books;
    try { books = await get(`/api/books?q=${encodeURIComponent(q)}`); } catch (err) { if (mine === seq) toast(err.message, 'error'); return; }
    if (mine !== seq) return; // a newer search is in flight
    createLink.href = q ? `#/book/new?title=${encodeURIComponent(q)}` : '#/book/new';
    const digits = q.replace(/[\s-]/g, '');
    const looksLikeIsbn = /^(\d{13}|\d{9}[\dXx])$/.test(digits);
    if (!books.length && looksLikeIsbn) {
      // What was typed is an ISBN: the sheet is filled in online (title, authors, cover...).
      results.replaceChildren(h('div', { class: 'cb-empty' },
        h('p', { class: 'cb-empty__title' }, t('add.noMatch')),
        h('p', {}, t('add.createOnce')),
        h('a', { class: 'cb-btn cb-btn--primary', href: `#/book/new?isbn=${encodeURIComponent(digits)}` }, icon('search'), t('add.lookupIsbn'))));
      return;
    }
    if (!books.length) {
      results.replaceChildren(q ? notFoundByTitle(q) : h('div', { class: 'cb-empty' },
        h('p', { class: 'cb-empty__title' }, t('add.catalogEmpty')),
        h('p', {}, t('add.createOnce')),
        h('a', { class: 'cb-btn cb-btn--primary', href: createLink.getAttribute('href') }, icon('plus'), t('add.createThis'))));
      return;
    }
    results.replaceChildren(h('ul', { class: 'items' }, books.map((b) => h('li', { class: 'item' },
      coverEl(b),
      h('div', { class: 'item__body' },
        h('a', { class: 'item__title', href: `#/book/${b.id}` }, b.title),
        h('span', { class: 'small muted' }, authorsLine(b)),
        h('div', { class: 'cb-row' }, seriesBadge(b), b.language && h('span', { class: 'cb-badge' }, b.language.toUpperCase()))),
      h('div', { class: 'item__actions' },
        h('button', { class: 'cb-btn cb-btn--primary', type: 'button', onclick: () => openReadDialog({ book: b, onSaved: () => { location.hash = '#/'; } }) }, t('add.addRead')))))));
  }
  input.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(run, 250); });

  ctx.main.replaceChildren(
    head(t('add.title')),
    h('article', { class: 'cb-card' },
      h('div', { class: 'cb-stack', style: 'padding:0' },
        h('form', { class: 'search-row', role: 'search', style: 'align-items:flex-end', onsubmit: (e) => { e.preventDefault(); run(); } },
          h('label', { class: 'cb-field', style: 'flex:1 1 200px' }, h('span', { class: 'cb-field__label' }, t('add.search')), input),
          h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', onclick: () => openScanner(onScanned) }, icon('scan'), t('scan.button'))),
        results,
        h('hr', { class: 'cb-divider' }),
        h('div', { class: 'cb-row', style: 'padding:0' }, h('span', { class: 'muted' }, t('add.notInCatalog')), createLink))));
  await run();
  input.focus();
}

// ---------- Book form (create or edit) ----------

const LANGS = [['fr', 'lang.fr'], ['en', 'lang.en'], ['es', 'lang.es'], ['de', 'lang.de'], ['it', 'lang.it'], ['', 'lang.other']];

export async function bookFormView(ctx, id) {
  const editing = id != null;
  const book = editing ? await get(`/api/books/${id}`) : {};
  if (!editing) {
    const params = new URLSearchParams(location.hash.split('?')[1] || '');
    if (params.get('title')) book.title = params.get('title');
    if (params.get('isbn')) book.isbn13 = params.get('isbn');
  }
  ctx.setTitle(editing ? `${t('book.editTitle')} · ${book.title}` : t('book.createTitle'));

  const f = {
    title: h('input', { class: 'cb-input', name: 'title', required: true, maxlength: 300, value: book.title || '' }),
    subtitle: h('input', { class: 'cb-input', name: 'subtitle', value: book.subtitle || '' }),
    authors: h('textarea', { class: 'cb-textarea', name: 'authors', rows: 2 }, (book.authors || []).join('\n')),
    series: h('input', { class: 'cb-input', name: 'series', value: book.series || '' }),
    series_number: h('input', { class: 'cb-input', name: 'series_number', type: 'number', step: 'any', min: 0, value: book.series_number ?? '' }),
    isbn13: h('input', { class: 'cb-input', name: 'isbn13', inputmode: 'numeric', autocomplete: 'off', value: book.isbn13 || '' }),
    publisher: h('input', { class: 'cb-input', name: 'publisher', value: book.publisher || '' }),
    published_date: h('input', { class: 'cb-input', name: 'published_date', placeholder: t('book.publishedPlaceholder'), value: book.published_date || '' }),
    pages: h('input', { class: 'cb-input', name: 'pages', type: 'number', min: 1, max: 20000, value: book.pages ?? '' }),
    language: h('select', { class: 'cb-select', name: 'language', value: book.language || (editing ? '' : 'fr') },
      LANGS.map(([v, l]) => h('option', { value: v }, t(l)))),
    description: h('textarea', { class: 'cb-textarea', name: 'description', rows: 5 }, book.description || ''),
  };
    // Manual cover: resized in the browser (phone photos are large), uploaded after the book is saved.
  let coverBlob = null;
  let removeCover = false;
  const coverPreview = h('div', { class: 'cover cover--lg' });
  const paintCover = (src) => {
    coverPreview.replaceChildren(src ? h('img', { src, alt: '' }) : h('span', { class: 'small muted', style: 'text-align:center;padding:var(--space-2)' }, t('cover.none')));
  };
  paintCover(book.cover_file ? `/covers/${encodeURIComponent(book.cover_file)}` : '');
  const coverInput = h('input', { class: 'cb-input', type: 'file', accept: 'image/jpeg,image/png,image/webp,image/*', id: 'cover-file' });
  const coverRemoveBtn = h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', hidden: !book.cover_file },
    icon('trash'), t('cover.remove'));
  coverInput.addEventListener('change', async () => {
    const file = coverInput.files[0];
    if (!file) return;
    try {
      coverBlob = await prepareCover(file);
      coverFile = '';
      removeCover = false;
      paintCover(URL.createObjectURL(coverBlob));
      coverRemoveBtn.hidden = false;
    } catch {
      coverInput.value = '';
      toast(t('cover.errImage'), 'error');
    }
  });
  coverRemoveBtn.addEventListener('click', () => {
    coverBlob = null;
    coverFile = '';
    removeCover = true;
    coverInput.value = '';
    paintCover('');
    coverRemoveBtn.hidden = true;
  });
  const coverFindSlot = h('div', {}); // filled below with the "find online" button
  const coverField = h('div', { class: 'cb-field' },
    h('label', { class: 'cb-field__label', for: 'cover-file' }, t('cover.label')),
    h('div', { class: 'cover-field' }, coverPreview,
      h('div', { class: 'cb-stack', style: 'padding:0;gap:var(--space-2)' }, coverInput, coverFindSlot, coverRemoveBtn,
        h('span', { class: 'cb-field__help' }, t('cover.help')))));

  let coverFile = ''; // cover found online by the server (already stored, shown in the preview, attached when saving)
  const lookupStatus = h('div', { 'aria-live': 'polite' });
  const lookupBtn = h('button', { class: 'cb-btn cb-btn--secondary', type: 'button' }, icon('search'), t('lookup.button'));

  function setFoundCover(name) {
    coverFile = name;
    coverBlob = null;
    removeCover = false;
    coverInput.value = '';
    paintCover(`/covers/${encodeURIComponent(name)}`);
    coverRemoveBtn.hidden = false;
  }

  // Looks for a cover by ISBN only (useful for a book that has none, or a wrong one).
  const coverFindBtn = h('button', { class: 'cb-btn cb-btn--secondary', type: 'button' }, icon('search'), t('cover.find'));
  coverFindBtn.addEventListener('click', async () => {
    const isbn = f.isbn13.value.trim();
    if (!isbn) { f.isbn13.focus(); toast(t('lookup.needIsbn'), 'error'); return; }
    coverFindBtn.disabled = true;
    const hideBusy = busyOverlay(t('cover.finding'), t('lookup.busyDetail'));
    try {
      const res = await get(`/api/covers/search?isbn=${encodeURIComponent(isbn)}`);
      setFoundCover(res.cover_file);
      toast(t('cover.foundOnline'));
    } catch (err) {
      toast(err.status === 404 ? t('cover.notFoundOnline') : err.message, 'error');
    } finally {
      hideBusy();
      coverFindBtn.disabled = false;
    }
  });

  const setIfEmpty = (el, value) => { if (value && !el.value.trim()) el.value = value; };
  let lookingUp = false;
  async function runLookup() {
    if (lookingUp) return;
    const isbn = f.isbn13.value.trim();
    lookupStatus.replaceChildren();
    if (!isbn) { f.isbn13.focus(); toast(t('lookup.needIsbn'), 'error'); return; }
    lookingUp = true;
    lookupBtn.disabled = true;
    lookupBtn.setAttribute('aria-busy', 'true');
    const hideBusy = busyOverlay(t('lookup.busy'), t('lookup.busyDetail'));
    try {
      const res = await get(`/api/lookup?isbn=${encodeURIComponent(isbn)}`);
      if (res.existing) {
        if (res.existing.id !== id) {
          lookupStatus.replaceChildren(callout(t('lookup.existing'), h('a', { class: 'cb-link', href: `#/book/${res.existing.id}` }, t('lookup.openExisting'))));
        }
        return;
      }
      const m = res.metadata;
      f.isbn13.value = m.isbn13;
      setIfEmpty(f.title, m.title);
      setIfEmpty(f.subtitle, m.subtitle);
      setIfEmpty(f.authors, (m.authors || []).join('\n'));
      setIfEmpty(f.series, m.series);
      if (m.series_number != null) setIfEmpty(f.series_number, String(m.series_number));
      setIfEmpty(f.publisher, m.publisher);
      setIfEmpty(f.published_date, m.published_date);
      if (m.pages) setIfEmpty(f.pages, String(m.pages));
      setIfEmpty(f.description, m.description);
      if (m.language) f.language.value = m.language;
      const names = m.sources.map((s) => t(`lookup.source.${s}`)).join(', ');
      // The cover is shown right away, unless the user already chose one by hand.
      let coverNote = '';
      if (!coverBlob) {
        if (res.cover_file) { setFoundCover(res.cover_file); coverNote = t('lookup.foundCover'); } else if (!book.cover_file || removeCover) coverNote = t('lookup.noCover');
      }
      lookupStatus.replaceChildren(callout(`${t('lookup.found', { sources: names })} ${coverNote}`.trim()));
    } catch (err) {
      lookupStatus.replaceChildren(h('p', { class: 'form-error', role: 'alert' }, err.message));
    } finally {
      hideBusy();
      lookingUp = false;
      lookupBtn.disabled = false;
      lookupBtn.removeAttribute('aria-busy');
    }
  }
  coverFindSlot.append(coverFindBtn);
  const scanBtn = h('button', { class: 'cb-btn cb-btn--icon', type: 'button', 'aria-label': t('scan.button') }, icon('scan'));
  scanBtn.addEventListener('click', () => openScanner((isbn) => { f.isbn13.value = isbn; toast(t('scan.found', { isbn })); runLookup(); }));
  lookupBtn.addEventListener('click', runLookup);
  f.isbn13.addEventListener('keydown', (e) => { if (e.key === 'Enter') { e.preventDefault(); runLookup(); } });

  const isbnField = h('div', { class: 'cb-field' },
    h('label', { class: 'cb-field__label', for: 'isbn' }, t('book.isbn')),
    h('div', { class: 'search-row' }, f.isbn13, scanBtn, lookupBtn),
    h('span', { class: 'cb-field__help' }, t('book.isbnHelp')));
  f.isbn13.id = 'isbn';

  const field = (label, control, help) => h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, label), control,
    help && h('span', { class: 'cb-field__help' }, help));
  const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
  const save = h('button', { class: 'cb-btn cb-btn--primary', type: 'submit' }, editing ? t('book.save') : t('book.create'));

  const form = h('form', { class: 'cb-stack', style: 'padding:0', novalidate: true },
    field(t('book.title'), f.title),
    h('div', { class: 'form-grid form-grid--2' },
      field(t('book.subtitle'), f.subtitle),
      field(t('book.authors'), f.authors, t('book.authorsHelp'))),
    h('div', { class: 'form-grid form-grid--2' },
      field(t('book.series'), f.series),
      field(t('book.seriesNumber'), f.series_number, t('book.seriesNumberHelp'))),
    h('div', { class: 'form-grid form-grid--2' },
      isbnField,
      field(t('book.language'), f.language)),
    h('div', { class: 'form-grid form-grid--2' },
      field(t('book.publisher'), f.publisher),
      field(t('book.publishedDate'), f.published_date)),
    field(t('book.pages'), f.pages),
    lookupStatus,
    coverField,
    field(t('book.description'), f.description),
    error,
    h('div', { class: 'form-actions' },
      h('a', { class: 'cb-btn cb-btn--ghost', href: editing ? `#/book/${id}` : '#/library' }, t('common.cancel')), save));

  form.addEventListener('submit', async (e) => {
    e.preventDefault();
    error.hidden = true;
    const num = (el) => (el.value.trim() === '' ? null : Number(el.value));
    const body = {
      title: f.title.value, subtitle: f.subtitle.value,
      authors: f.authors.value.split('\n').map((s) => s.trim()).filter(Boolean),
      series: f.series.value, series_number: num(f.series_number),
      isbn13: f.isbn13.value, publisher: f.publisher.value, published_date: f.published_date.value,
      pages: num(f.pages), language: f.language.value, description: f.description.value,
      cover_file: coverFile,
    };
    if (body.series_number != null && Number.isNaN(body.series_number)) body.series_number = null;
    if (body.pages != null && !Number.isInteger(body.pages)) {
      error.textContent = t('book.pagesWhole');
      error.hidden = false;
      return;
    }
    save.disabled = true;
    save.setAttribute('aria-busy', 'true');
    // Saving can download the cover on the server (and upload a picture): show progress.
    const hideBusy = busyOverlay(t('book.saving'), coverBlob ? t('book.savingCover') : '');
    try {
      const saved = editing ? await put(`/api/books/${id}`, body) : await post('/api/books', body);
      try {
        if (coverBlob) await api('PUT', `/api/books/${saved.id}/cover`, coverBlob);
        else if (removeCover && editing) await api('DELETE', `/api/books/${saved.id}/cover`);
      } catch (err) {
        toast(t('cover.uploadFailed', { reason: err.message }), 'error');
      }
      toast(editing ? t('book.updated') : t('book.created'));
      location.hash = `#/book/${saved.id}`;
    } catch (err) {
      error.textContent = err.message;
      error.hidden = false;
      save.disabled = false;
      save.removeAttribute('aria-busy');
    } finally {
      hideBusy();
    }
  });

  ctx.main.replaceChildren(
    head(editing ? t('book.editTitle') : t('book.createTitle'), editing ? book.title : t('book.createEyebrow')),
    h('article', { class: 'cb-card' }, form));
  if (!editing && book.isbn13) runLookup();
  else f.title.focus();
}

// Scales an image file down to at most 900 px on its longest side and re-encodes it as JPEG.
async function prepareCover(file) {
  const bitmap = await createImageBitmap(file);
  const scale = Math.min(1, 900 / Math.max(bitmap.width, bitmap.height));
  const canvas = document.createElement('canvas');
  canvas.width = Math.round(bitmap.width * scale);
  canvas.height = Math.round(bitmap.height * scale);
  const ctx = canvas.getContext('2d');
  ctx.fillStyle = '#fff'; // flatten transparency (PNG) instead of getting black in JPEG
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
  bitmap.close?.();
  const blob = await new Promise((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.85));
  if (!blob) throw new Error('encode failed');
  return blob;
}

function callout(text, extra) {
  return h('aside', { class: 'cb-callout' },
    h('span', { class: 'cb-callout__icon' }, icon('book')),
    h('div', {}, h('p', { style: 'margin:0' }, text), extra));
}

// ---------- Book sheet ----------

export async function bookSheetView(ctx, id) {
  const b = await get(`/api/books/${id}`);
  ctx.setTitle(b.title);
  const facts = [
    [t('book.authors'), b.authors.length ? b.authors.join(', ') : null],
    [t('book.series'), b.series ? (b.series_number != null ? t('book.seriesWithNumber', { series: b.series, n: b.series_number }) : b.series) : null],
    [t('book.publisher'), b.publisher],
    [t('book.published'), b.published_date && (fmtDay(b.published_date))],
    [t('book.pages'), b.pages],
    [t('book.language'), b.language && b.language.toUpperCase()],
    [t('book.isbn'), b.isbn13],
  ].filter(([, v]) => v != null && v !== '');

  ctx.main.replaceChildren(
    h('div', { class: 'page-head' }, h('a', { class: 'cb-link small', href: '#/library' }, t('nav.catalog'))),
    h('article', { class: 'cb-card' },
      h('div', { class: 'sheet' },
        coverEl(b, true),
        h('div', { class: 'cb-stack', style: 'padding:0' },
          h('div', {},
            h('h1', { class: 'cb-card__title', style: 'margin-bottom:var(--space-1)' }, b.title),
            b.subtitle && h('p', { class: 'h2 muted', style: 'margin:0' }, b.subtitle)),
          h('div', { class: 'cb-row', style: 'padding:0' }, seriesBadge(b)),
          h('div', { class: 'cb-row', style: 'padding:0' },
            h('button', { class: 'cb-btn cb-btn--primary', type: 'button', onclick: () => openReadDialog({ book: b, onSaved: () => { location.hash = '#/'; } }) }, t('add.addRead')),
            h('a', { class: 'cb-btn cb-btn--ghost', href: `#/book/${b.id}/edit` }, icon('edit'), t('book.editLink'))))),
      h('hr', { class: 'cb-divider' }),
      h('section', { class: 'cb-section' },
        h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, t('book.details'))),
        h('dl', { class: 'facts' }, facts.map(([k, v]) => [h('dt', {}, k), h('dd', {}, String(v))]))),
      b.description && [
        h('hr', { class: 'cb-divider' }),
        h('section', { class: 'cb-section' },
          h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, t('book.description'))),
          h('p', { class: 'prose' }, b.description))]));
}
