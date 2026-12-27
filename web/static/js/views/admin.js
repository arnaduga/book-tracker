import { h, icon, modal, toast } from '../dom.js';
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

  const backupBtn = h('button', { class: 'cb-btn cb-btn--secondary', type: 'button' }, icon('download'), t('admin.backupButton'));
  backupBtn.addEventListener('click', async () => {
    backupBtn.disabled = true;
    try {
      const { blob, filename } = await download('/api/admin/backup/database');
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
      backupBtn.disabled = false;
    }
  });

  const section = (title, ...kids) => h('article', { class: 'cb-card' },
    h('section', { class: 'cb-section' }, h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, title)), ...kids));

  ctx.main.replaceChildren(
    h('div', { class: 'page-head' }, h('h1', { class: 'display' }, t('admin.title')), h('p', { class: 'muted' }, t('admin.intro'))),
    h('div', { class: 'stack-4' },
      section(t('admin.users'), usersBox),
      section(t('admin.backup'), h('p', { class: 'muted', style: 'margin:0 0 var(--space-3)' }, t('admin.backupIntro')), backupBtn),
      section(t('admin.books'), h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, t('admin.searchBooks')), search),
        h('div', { class: 'admin-toolbar' }, mergeBtn, selectionInfo), booksBox)));
  await Promise.all([loadUsers(), loadBooks()]);
}
