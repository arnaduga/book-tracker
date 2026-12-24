import { h, icon, modal, toast } from '../dom.js';
import { get, post, del } from '../api.js';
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

// Merge a duplicate into the book to keep: step 1 pick the book to keep, step 2 confirm.
function mergeDialog(source, onDone) {
  modal((dlg, close) => {
    const input = h('input', { class: 'cb-input', type: 'search', autocomplete: 'off', 'aria-label': t('admin.mergeSearch') });
    const results = h('div', { class: 'cb-stack', style: 'padding:0' });
    const error = h('p', { class: 'form-error', role: 'alert', hidden: true });
    let timer;

    async function search() {
      const found = (await get(`/api/admin/books?q=${encodeURIComponent(input.value)}`)).filter((b) => b.id !== source.id);
      results.replaceChildren(found.length
        ? h('ul', { class: 'admin-list' }, found.map((b) => h('li', {},
          h('div', { class: 'admin-list__main' },
            h('span', { class: 'item__title' }, b.title),
            h('span', { class: 'small muted' }, [authorsLine(b), b.isbn13].filter(Boolean).join(' · '))),
          h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', onclick: () => confirmStep(b) }, t('admin.keepThis')))))
        : h('p', { class: 'muted' }, t('add.noMatch')));
    }
    input.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(() => search().catch(() => {}), 250); });

    function confirmStep(target) {
      const ok = h('button', { class: 'cb-btn cb-btn--danger', type: 'button' }, t('admin.mergeConfirm'));
      ok.addEventListener('click', async () => {
        ok.disabled = true;
        try {
          await post(`/api/admin/books/${source.id}/merge`, { into: target.id });
          close();
          toast(t('admin.done'));
          onDone();
        } catch (err) {
          error.textContent = err.message;
          error.hidden = false;
          ok.disabled = false;
        }
      });
      dlg.replaceChildren(
        h('h2', { class: 'cb-dialog__title' }, t('admin.mergeTitle')),
        h('p', { class: 'cb-dialog__body' }, t('admin.mergeBody', { from: source.title, to: target.title })),
        error,
        h('div', { class: 'cb-dialog__actions' },
          h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.cancel')), ok));
    }

    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, t('admin.mergePick', { title: source.title })),
      h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, t('admin.mergeSearch')), input),
      results,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.cancel'))));
    search().catch(() => {});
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
        h('span', { class: 'item__title' }, u.name, u.is_admin && h('span', { class: 'cb-badge cb-badge--peach', style: 'margin-left:var(--space-2)' }, t('admin.badge'))),
        h('span', { class: 'small muted' }, [u.email, t('admin.reads', { n: u.reads })].filter(Boolean).join(' · '))),
      u.id !== ctx.me.id && h('button', {
        class: 'cb-btn cb-btn--ghost', type: 'button',
        onclick: () => confirmDialog({
          title: t('admin.deleteUser'), body: t('admin.deleteUserBody', { name: u.name, n: u.reads }), confirmLabel: t('admin.deleteUser'),
          run: () => del(`/api/admin/users/${u.id}`), onDone: loadUsers,
        }),
      }, icon('trash'), t('admin.deleteUser'))))));
  }

  async function loadBooks() {
    const books = await get(`/api/admin/books?q=${encodeURIComponent(search.value)}`);
    booksBox.replaceChildren(books.length
      ? h('ul', { class: 'admin-list' }, books.map((b) => h('li', {},
        h('div', { class: 'admin-list__main' },
          h('a', { class: 'item__title', href: `#/book/${b.id}` }, b.title),
          h('span', { class: 'small muted' }, [authorsLine(b), t('admin.reads', { n: b.reads }), b.added_by && t('admin.addedBy', { name: b.added_by })].filter(Boolean).join(' · '))),
        h('div', { class: 'cb-row', style: 'padding:0' },
          h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: () => mergeDialog(b, loadBooks) }, t('admin.merge')),
          h('button', {
            class: 'cb-btn cb-btn--ghost', type: 'button', disabled: b.reads > 0, title: b.reads > 0 ? t('admin.inUseHint') : undefined,
            onclick: () => confirmDialog({
              title: t('admin.deleteBook'), body: t('admin.deleteBookBody', { title: b.title }), confirmLabel: t('admin.deleteBook'),
              run: () => del(`/api/admin/books/${b.id}`), onDone: loadBooks,
            }),
          }, icon('trash'), t('admin.deleteBook'))))))
      : h('p', { class: 'muted' }, t('add.noMatch')));
  }

  let timer;
  search.addEventListener('input', () => { clearTimeout(timer); timer = setTimeout(() => loadBooks().catch((e) => toast(e.message, 'error')), 250); });

  const section = (title, ...kids) => h('article', { class: 'cb-card' },
    h('section', { class: 'cb-section' }, h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, title)), ...kids));

  ctx.main.replaceChildren(
    h('div', { class: 'page-head' }, h('h1', { class: 'display' }, t('admin.title')), h('p', { class: 'muted' }, t('admin.intro'))),
    h('div', { class: 'stack-4' },
      section(t('admin.users'), usersBox),
      section(t('admin.books'), h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, t('admin.searchBooks')), search), booksBox)));
  await Promise.all([loadUsers(), loadBooks()]);
}
