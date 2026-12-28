import { h, icon, modal, toast, busyOverlay } from '../dom.js';
import { get, post, del, download } from '../api.js';
import { t } from '../i18n.js';

const authorsLine = (b) => (b.authors || []).join(', ');

function confirmDialog({ title, body, confirmLabel, run, onDone }) {
  modal((dlg, close) => {
    const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
    const ok = h('button', { class: 'cb-btn cb-btn--danger', type: 'button' }, confirmLabel);
    ok.addEventListener('click', async () => {
      ok.disabled = true;
      try {
        await run();
        close();
        toast(t('admin.done'));
        onDone();
      } catch (err) {
        error.textContent = err.message;
        error.hidden = false;
        ok.disabled = false;
      }
    });
    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, title),
      h('p', { class: 'cb-dialog__body' }, body),
      error,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.cancel')), ok));
  });
}

// Restore a backup: everything in the application is replaced by its content, so the user has to type a word.
function openRestoreDialog(file) {
  modal((dlg, close) => {
    const word = t('admin.restoreWord');
    const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
    const typed = h('input', { class: 'cb-input', autocomplete: 'off', 'aria-label': t('admin.restoreType', { word }), placeholder: word });
    const ok = h('button', { class: 'cb-btn cb-btn--danger', type: 'button', disabled: true }, icon('upload'), t('admin.restoreConfirm'));
    typed.addEventListener('input', () => { ok.disabled = typed.value.trim().toUpperCase() !== word; });
    ok.addEventListener('click', async () => {
      ok.disabled = true;
      error.hidden = true;
      const hideBusy = busyOverlay(t('admin.restoreBusy'), t('admin.restoreBusyDetail'));
      try {
        const r = await post('/api/admin/restore', file);
        hideBusy();
        close();
        showRestored(r);
      } catch (err) {
        hideBusy();
        error.textContent = err.message;
        error.hidden = false;
        ok.disabled = false;
      }
    });
    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, t('admin.restoreTitle')),
      h('p', { class: 'cb-dialog__body' }, t('admin.restoreWarn', { file: file.name })),
      h('label', { class: 'cb-field', style: 'margin-top:var(--space-4)' }, h('span', { class: 'cb-field__label' }, t('admin.restoreType', { word })), typed),
      error,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.cancel')), ok));
  });
}

// After a restore nobody is signed in any more: say what was restored, then go back to the sign-in page.
function showRestored(r) {
  const dlg = modal((d) => {
    d.append(
      h('h2', { class: 'cb-dialog__title' }, t('admin.restoredTitle')),
      h('p', { class: 'cb-dialog__body' }, t('admin.restoredBody', { users: r.users, books: r.books, reads: r.reads, covers: r.covers_restored })),
      r.covers_missing ? h('p', { class: 'form-error' }, t('admin.restoredMissing', { n: r.covers_missing })) : null,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--primary', type: 'button', onclick: () => location.assign('/') }, t('admin.restoredSignIn'))));
  });
  dlg.addEventListener('cancel', (e) => e.preventDefault()); // the only way out is to sign in again
}

// Merge two selected books: choose which one to keep, then confirm. The other one's reads move onto it.
function mergeDialog(pair, onDone) {
  modal((dlg, close) => {
    // No default: deleting the wrong book is not undoable, so the admin must choose explicitly.
    let keep = null;
    const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
    const body = h('p', { class: 'cb-dialog__body', 'aria-live': 'polite' });
    const ok = h('button', { class: 'cb-btn cb-btn--danger', type: 'button', disabled: true }, t('admin.mergeConfirm'));
    const drop = () => pair.find((b) => b.id !== keep.id);
    const paint = () => {
      body.textContent = keep ? t('admin.mergeBody', { from: drop().title, to: keep.title }) : t('admin.mergeChoose');
      ok.disabled = !keep;
    };

    ok.addEventListener('click', async () => {
      ok.disabled = true;
      try {
        await post(`/api/admin/books/${drop().id}/merge`, { into: keep.id });
        close();
        toast(t('admin.done'));
        onDone();
      } catch (err) {
        error.textContent = err.message;
        error.hidden = false;
        ok.disabled = false;
      }
    });

    const option = (b) => {
      const input = h('input', { type: 'radio', name: 'keep', value: String(b.id) });
      input.addEventListener('change', () => { keep = b; paint(); });
      return h('label', { class: 'cb-check merge-option' }, input,
        h('span', { class: 'admin-list__main' },
          h('span', { class: 'item__title' }, b.title),
          h('span', { class: 'small muted' }, [authorsLine(b), b.isbn13, t('admin.reads', { n: b.reads })].filter(Boolean).join(' · '))));
    };

    paint();
    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, t('admin.mergeTitle')),
      h('fieldset', { class: 'cb-fieldset' }, h('legend', { class: 'cb-field__label' }, t('admin.mergeKeep')), pair.map(option)),
      body,
      error,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.cancel')), ok));
  });
}

export async function adminView(ctx) {
  ctx.setTitle(t('admin.title'));
  const usersBox = h('div', {});
  const booksBox = h('div', {});
  const search = h('input', { class: 'cb-input', type: 'search', autocomplete: 'off', 'aria-label': t('admin.searchBooks') });

  async function loadUsers() {
    const users = await get('/api/admin/users');
    usersBox.replaceChildren(h('ul', { class: 'admin-list' }, users.map((u) => h('li', {},
      h('div', { class: 'admin-list__main' },
        h('span', { class: 'item__title' }, u.name, u.is_admin && h('span', { class: 'cb-badge cb-badge--peach', style: 'margin-left:var(--space-2)' }, t('admin.badge')),
          u.private && h('span', { class: 'cb-badge', style: 'margin-left:var(--space-2)' }, t('admin.private'))),
        h('span', { class: 'small muted' }, [u.email, t('admin.reads', { n: u.reads })].filter(Boolean).join(' · '))),
      h('a', { class: 'cb-btn cb-btn--ghost', href: u.id === ctx.me.id ? '#/' : `#/readers/${u.id}` }, icon('book'), t('admin.manageReads')),
      u.id !== ctx.me.id && h('button', {
        class: 'cb-btn cb-btn--ghost', type: 'button',
        onclick: () => confirmDialog({
          title: t('admin.deleteUser'), body: t('admin.deleteUserBody', { name: u.name, n: u.reads }), confirmLabel: t('admin.deleteUser'),
          run: () => del(`/api/admin/users/${u.id}`), onDone: loadUsers,
        }),
      }, icon('trash'), t('admin.deleteUser'))))));
  }

  // Books ticked for merging; kept across searches so the two books can be found separately.
  const selected = new Map();
  const mergeBtn = h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', disabled: true }, t('admin.mergeSelected'));
  const selectionInfo = h('p', { class: 'small muted', 'aria-live': 'polite', style: 'margin:0' });
  mergeBtn.addEventListener('click', () => mergeDialog([...selected.values()], () => { selected.clear(); loadBooks(); }));

  function paintSelection() {
    mergeBtn.disabled = selected.size !== 2;
    selectionInfo.textContent = selected.size === 0
      ? t('admin.selectHint')
      : t('admin.selectedList', { titles: [...selected.values()].map((b) => `« ${b.title} »`).join(', ') });
    for (const box of booksBox.querySelectorAll('input[type=checkbox]')) {
      box.disabled = selected.size >= 2 && !box.checked;
    }
  }

  async function loadBooks() {
    const books = await get(`/api/admin/books?q=${encodeURIComponent(search.value)}`);
    booksBox.replaceChildren(books.length
      ? h('ul', { class: 'admin-list' }, books.map((b) => {
        const box = h('input', { type: 'checkbox', checked: selected.has(b.id), 'aria-label': t('admin.select', { title: b.title }) });
        box.addEventListener('change', () => {
          if (box.checked) selected.set(b.id, b); else selected.delete(b.id);
          paintSelection();
        });
        return h('li', {},
          h('label', { class: 'cb-check' }, box),
          h('div', { class: 'admin-list__main' },
            h('a', { class: 'item__title', href: `#/book/${b.id}` }, b.title),
            h('span', { class: 'small muted' }, [authorsLine(b), t('admin.reads', { n: b.reads }), b.added_by && t('admin.addedBy', { name: b.added_by })].filter(Boolean).join(' · '))),
          h('button', {
            class: 'cb-btn cb-btn--ghost', type: 'button', disabled: b.reads > 0, title: b.reads > 0 ? t('admin.inUseHint') : undefined,
            onclick: () => confirmDialog({
              title: t('admin.deleteBook'), body: t('admin.deleteBookBody', { title: b.title }), confirmLabel: t('admin.deleteBook'),
              run: () => del(`/api/admin/books/${b.id}`), onDone: () => { selected.delete(b.id); loadBooks(); },
            }),
          }, icon('trash'), t('admin.deleteBook')));
      }))
      : h('p', { class: 'muted' }, t('add.noMatch')));
    // Books of the selection that are not in the current results keep their place in the count.
    paintSelection();
  }

  let timer;
  search.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(() => loadBooks().catch((e) => toast(e.message, 'error')), 250); });

  // Downloads a backup file served by the API.
  const downloadButton = (label, path, variant) => {
    const btn = h('button', { class: `cb-btn ${variant}`, type: 'button' }, icon('download'), label);
    btn.addEventListener('click', async () => {
      btn.disabled = true;
      const hideBusy = busyOverlay(t('admin.backupBusy'), t('admin.backupBusyDetail'));
      try {
        const { blob, filename } = await download(path);
        const url = URL.createObjectURL(blob);
        const a = h('a', { href: url, download: filename });
        document.body.append(a);
        a.click();
        a.remove();
        setTimeout(() => URL.revokeObjectURL(url), 10000);
        toast(t('admin.backupDone', { name: filename }));
      } catch (err) {
        toast(err.message, 'error');
      } finally {
        hideBusy();
        btn.disabled = false;
      }
    });
    return btn;
  };
  const backupBtn = downloadButton(t('admin.backupButton'), '/api/admin/backup/database', 'cb-btn--secondary');
  const archiveBtn = downloadButton(t('admin.archiveButton'), '/api/admin/backup/archive', 'cb-btn--primary');

  // Restore: pick a file, then confirm by typing a word, since it replaces everything.
  const restoreInput = h('input', { class: 'cb-input', type: 'file', accept: '.zip,.db,application/zip,application/vnd.sqlite3,application/octet-stream', 'aria-label': t('admin.restoreFile') });
  const restoreBtn = h('button', { class: 'cb-btn cb-btn--danger', type: 'button' }, icon('upload'), t('admin.restoreButton'));
  restoreBtn.addEventListener('click', () => {
    const file = restoreInput.files[0];
    if (!file) { restoreInput.focus(); toast(t('admin.restoreNoFile'), 'error'); return; }
    openRestoreDialog(file);
  });

  const section = (title, ...kids) => h('article', { class: 'cb-card' },
    h('section', { class: 'cb-section' }, h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, title)), ...kids));

  ctx.main.replaceChildren(
    h('div', { class: 'page-head' }, h('h1', { class: 'display' }, t('admin.title')), h('p', { class: 'muted' }, t('admin.intro'))),
    h('div', { class: 'stack-4' },
      section(t('admin.users'), usersBox),
      section(t('admin.backup'), h('p', { class: 'muted', style: 'margin:0 0 var(--space-3)' }, t('admin.backupIntro')),
        h('div', { class: 'cb-row', style: 'padding:0;flex-wrap:wrap' }, archiveBtn, backupBtn),
        h('hr', { class: 'cb-divider' }),
        h('h3', { class: 'cb-section__title', style: 'font-size:var(--text-md,1rem)' }, t('admin.restore')),
        h('p', { class: 'muted', style: 'margin:0 0 var(--space-3)' }, t('admin.restoreIntro')),
        h('div', { class: 'stack-4', style: 'gap:var(--space-3)' }, restoreInput, h('div', {}, restoreBtn))),
      section(t('admin.books'), h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, t('admin.searchBooks')), search),
        h('div', { class: 'admin-toolbar' }, mergeBtn, selectionInfo), booksBox)));
  await Promise.all([loadUsers(), loadBooks()]);
}
