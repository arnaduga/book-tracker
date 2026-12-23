import { h, icon, toast } from './dom.js';
import { get, post, ApiError } from './api.js';
import { myReadsView, readersView, readerView } from './views/reads.js';
import { addBookView, bookFormView, bookSheetView } from './views/books.js';

const app = document.getElementById('app');
const state = { me: null };

const ROUTES = [
  [/^#?\/?$/, () => myReadsView(ctx())],
  [/^#\/add$/, () => addBookView(ctx())],
  [/^#\/book\/new$/, () => bookFormView(ctx(), null)],
  [/^#\/book\/(\d+)$/, (m) => bookSheetView(ctx(), Number(m[1]))],
  [/^#\/book\/(\d+)\/edit$/, (m) => bookFormView(ctx(), Number(m[1]))],
  [/^#\/readers$/, () => readersView(ctx())],
  [/^#\/readers\/(\d+)$/, (m) => readerView(ctx(), Number(m[1]))],
];

const NAV = [
  { href: '#/', label: 'My reads', icon: 'book', match: /^#?\/?$/ },
  { href: '#/add', label: 'Add a book', icon: 'plus', match: /^#\/(add|book\/new)/ },
  { href: '#/readers', label: 'Readers', icon: 'users', match: /^#\/readers/ },
];

let main;
let navs = [];

function ctx() {
  return { me: state.me, main, setTitle };
}

function setTitle(title) {
  document.title = title ? `${title} · Book tracker` : 'Book tracker';
}

function isDark() { return document.documentElement.getAttribute('data-theme') === 'dark'; }

function themeButton() {
  const btn = h('button', { class: 'cb-btn cb-btn--icon', type: 'button' });
  const paint = () => {
    btn.replaceChildren(icon(isDark() ? 'sun' : 'moon'));
    btn.setAttribute('aria-label', isDark() ? 'Switch to light theme' : 'Switch to dark theme');
  };
  btn.addEventListener('click', () => {
    const next = isDark() ? 'light' : 'dark';
    document.documentElement.setAttribute('data-theme', next);
    try { localStorage.setItem('theme', next); } catch { /* private mode */ }
    paint();
  });
  paint();
  return btn;
}

function navList() {
  const ul = h('ul', { class: 'cb-nav' });
  const links = NAV.map((n) => {
    const a = h('a', { class: 'cb-nav__item', href: n.href }, icon(n.icon), n.label);
    ul.append(h('li', {}, a));
    return { a, n };
  });
  navs.push(links);
  return ul;
}

function paintNav() {
  const hash = location.hash || '#/';
  for (const links of navs) {
    for (const { a, n } of links) {
      if (n.match.test(hash)) a.setAttribute('aria-current', 'page');
      else a.removeAttribute('aria-current');
    }
  }
}

function sidebar(extraClass = '') {
  return h('nav', { class: `cb-sidebar ${extraClass}`.trim(), 'aria-label': 'Main navigation' },
    h('div', {}, h('p', { class: 'cb-nav__group' }, 'Library'), navList()));
}

function openDrawer(trigger) {
  const backdrop = h('div', { class: 'drawer-backdrop' });
  const drawer = sidebar('cb-drawer');
  const close = () => { backdrop.remove(); drawer.remove(); document.removeEventListener('keydown', onKey); trigger.focus(); };
  const onKey = (e) => { if (e.key === 'Escape') close(); };
  backdrop.addEventListener('click', close);
  drawer.addEventListener('click', (e) => { if (e.target.closest('a')) close(); });
  document.addEventListener('keydown', onKey);
  document.body.append(backdrop, drawer);
  drawer.querySelector('a').focus();
  paintNav();
}

async function signOut() {
  try { await post('/auth/logout'); } catch { /* ignore, we reload anyway */ }
  location.hash = '';
  location.reload();
}

function renderShell() {
  navs = [];
  main = h('main', { class: 'main', id: 'main', tabindex: '-1' });
  const menuBtn = h('button', { class: 'cb-btn cb-btn--icon menu-btn', type: 'button', 'aria-label': 'Open the menu' }, icon('menu'));
  menuBtn.addEventListener('click', () => openDrawer(menuBtn));
  app.replaceChildren(
    h('header', { class: 'cb-appbar' },
      menuBtn,
      h('a', { class: 'cb-appbar__brand', href: '#/' }, 'Book ', h('span', { class: 'cb-mark' }, 'tracker')),
      h('span', { class: 'cb-appbar__spacer' }),
      h('span', { class: 'user-chip' }, h('span', { class: 'cb-avatar', 'aria-hidden': 'true' }, state.me.name.slice(0, 2).toUpperCase()), state.me.name),
      h('button', { class: 'cb-btn cb-btn--icon', type: 'button', 'aria-label': 'Sign out', onclick: signOut }, icon('logout')),
      themeButton()),
    h('div', { class: 'shell' }, sidebar(), main));
}

async function route() {
  if (!state.me) return;
  const hash = (location.hash || '#/').split('?')[0];
  paintNav();
  for (const [re, view] of ROUTES) {
    const m = hash.match(re);
    if (!m) continue;
    main.replaceChildren(h('div', { class: 'cb-card' }, h('div', { class: 'cb-skeleton', style: 'height:120px' })));
    try {
      await view(m);
    } catch (err) {
      if (err instanceof ApiError && err.status === 401) return showLogin();
      main.replaceChildren(h('div', { class: 'cb-empty' },
        h('p', { class: 'cb-empty__title' }, err instanceof ApiError && err.status === 404 ? 'This page does not exist' : 'This page could not load'),
        h('p', {}, err.message),
        h('a', { class: 'cb-btn cb-btn--primary', href: '#/' }, 'Go to my reads')));
    }
    window.scrollTo(0, 0);
    const h1 = main.querySelector('h1');
    if (h1) { h1.setAttribute('tabindex', '-1'); h1.focus({ preventScroll: true }); }
    return;
  }
  location.hash = '#/';
}

function showLogin(config = { dev_login: false }) {
  state.me = null;
  setTitle('Sign in');
  const card = h('article', { class: 'cb-card' },
    h('h1', { class: 'cb-card__title' }, 'Book ', h('span', { class: 'cb-mark' }, 'tracker')),
    h('p', { class: 'cb-card__text' }, 'Log the books you read, track your pace and compare with other readers.'));
  if (config.dev_login) {
    const input = h('input', { class: 'cb-input', name: 'name', value: 'alice', autocomplete: 'off', required: true });
    card.append(h('form', { class: 'cb-stack', style: 'padding:var(--space-4) 0 0', method: 'get', action: '/auth/dev' },
      h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, 'Development user'), input,
        h('span', { class: 'cb-field__help' }, 'Local testing only. Any name works and creates the user.')),
      h('button', { class: 'cb-btn cb-btn--primary', type: 'submit' }, 'Sign in')));
  } else {
    card.append(h('p', { class: 'cb-field__error' }, 'Sign-in is not configured yet.'));
  }
  app.replaceChildren(h('main', { class: 'login' }, card));
}

async function boot() {
  let config = { dev_login: false };
  try { config = await get('/api/config'); } catch { /* keep defaults */ }
  try {
    state.me = await get('/api/me');
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) return showLogin(config);
    app.replaceChildren(h('main', { class: 'login' }, h('div', { class: 'cb-empty' },
      h('p', { class: 'cb-empty__title' }, 'The server is not responding'), h('p', {}, err.message))));
    return;
  }
  renderShell();
  addEventListener('hashchange', route);
  route();
}

boot().catch((e) => { console.error(e); toast('The app failed to start.', 'error'); });
