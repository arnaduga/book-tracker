import { h, icon, toast } from './dom.js';
import { t, setLanguage, hasKey } from './i18n.js';
import { settingsView } from './views/settings.js';
import { importView } from './views/importer.js';
import { statsView, readerStatsView } from './views/stats.js';
import { adminView } from './views/admin.js';
import { openChangelog } from './changelog.js';
import { applyTheme, isDark, onThemeChange } from './theme.js';
import { get, post, put, ApiError } from './api.js';
import { myReadsView, readersView, readerView } from './views/reads.js';
import { addBookView, bookFormView, bookSheetView } from './views/books.js';

const app = document.getElementById('app');
const state = { me: null, version: '', commit: '' };

// Page footer: the application name and its version (from /api/config).
function footer() {
  const v = state.version ? `v${state.version}${state.commit ? ` (${state.commit})` : ''}` : '';
  return h('footer', { class: 'app-footer' }, t('app.name.a') + t('app.name.b'),
    v && h('button', { class: 'app-footer__version', type: 'button', 'aria-label': t('footer.changelog', { version: state.version }), onclick: () => openChangelog(state.version) }, v));
}

const ROUTES = [
  [/^#?\/?$/, () => myReadsView(ctx())],
  [/^#\/(library|add)$/, () => addBookView(ctx())], // #/add: old address, kept so bookmarks and the installed app still work
  [/^#\/book\/new$/, () => bookFormView(ctx(), null)],
  [/^#\/book\/(\d+)$/, (m) => bookSheetView(ctx(), Number(m[1]))],
  [/^#\/book\/(\d+)\/edit$/, (m) => bookFormView(ctx(), Number(m[1]))],
  [/^#\/stats$/, () => statsView(ctx(), state.me.id, state.me.name)],
  [/^#\/readers\/(\d+)\/stats$/, (m) => readerStatsView(ctx(), Number(m[1]))],
  [/^#\/settings$/, () => settingsView(ctx())],
  [/^#\/settings\/import$/, () => importView(ctx())],
  [/^#\/admin$/, () => adminView(ctx())],
  [/^#\/readers$/, () => readersView(ctx())],
  [/^#\/readers\/(\d+)$/, (m) => readerView(ctx(), Number(m[1]))],
];

const NAV = [
  { href: '#/', label: 'nav.myReads', icon: 'book', match: /^#?\/?$/ },
  { href: '#/stats', label: 'nav.stats', icon: 'chart', match: /^#\/stats/ },
  { href: '#/library', label: 'nav.catalog', icon: 'search', match: /^#\/(library|add|book\/)/ },
  { href: '#/readers', label: 'nav.readers', icon: 'users', match: /^#\/readers/ },
  { href: '#/settings', label: 'nav.settings', icon: 'settings', match: /^#\/settings/ },
  // Administrators only, set apart from the everyday entries.
  { href: '#/admin', label: 'nav.admin', icon: 'shield', match: /^#\/admin/, admin: true, apart: true },
];

let main;
let navs = [];

function ctx() {
  return { me: state.me, main, setTitle, setMe, saveSettings };
}

// Remember the language so the sign-in screen (before we know the user) can use it too.
function applyLanguage(language) {
  setLanguage(language);
  try {
    if (language) localStorage.setItem('lang', language);
    else localStorage.removeItem('lang');
  } catch { /* private mode */ }
}

// Called when the user's profile changed (e.g. language): redraw everything in the new language.
function setMe(me) {
  state.me = me;
  applyLanguage(me.language);
  renderShell();
  route();
}

function setTitle(title) {
  document.title = title ? `${title} · ${t('title.suffix')}` : t('title.suffix');
}

// Saves a partial settings change ({ language } and/or { theme }) and applies it.
async function saveSettings(patch) {
  const me = await put('/api/me', patch);
  state.me = me;
  if ('theme' in patch) applyTheme(me.theme);
  if ('language' in patch) setMe(me); // redraws everything in the new language
  return me;
}

function themeButton() {
  const btn = h('button', { class: 'cb-btn cb-btn--icon', type: 'button' });
  const paint = () => {
    btn.replaceChildren(icon(isDark() ? 'sun' : 'moon'));
    btn.setAttribute('aria-label', isDark() ? t('theme.toLight') : t('theme.toDark'));
  };
  btn.addEventListener('click', async () => {
    const next = isDark() ? 'light' : 'dark';
    applyTheme(next); // instant
    try { await saveSettings({ theme: next }); } catch (err) { toast(err.message, 'error'); }
  });
  paint();
  const stop = onThemeChange(() => { if (btn.isConnected) paint(); else stop(); });
  return btn;
}

function navList() {
  const ul = h('ul', { class: 'cb-nav' });
  const links = NAV.filter((n) => !n.admin || state.me.is_admin).map((n) => {
    const a = h('a', { class: 'cb-nav__item', href: n.href }, icon(n.icon), t(n.label));
    ul.append(h('li', { class: n.apart ? 'cb-nav__apart' : '' }, a));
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
  return h('nav', { class: `cb-sidebar ${extraClass}`.trim(), 'aria-label': t('nav.main') },
    h('div', {}, h('p', { class: 'cb-nav__group' }, t('nav.library')), navList()));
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
  const menuBtn = h('button', { class: 'cb-btn cb-btn--icon menu-btn', type: 'button', 'aria-label': t('nav.openMenu') }, icon('menu'));
  menuBtn.addEventListener('click', () => openDrawer(menuBtn));
  app.replaceChildren(
    h('header', { class: 'cb-appbar' },
      menuBtn,
      h('a', { class: 'cb-appbar__brand', href: '#/' }, t('app.name.a'), h('span', { class: 'cb-mark' }, t('app.name.b'))),
      h('span', { class: 'cb-appbar__spacer' }),
      h('span', { class: 'user-chip' }, h('span', { class: 'cb-avatar', 'aria-hidden': 'true' }, state.me.name.slice(0, 2).toUpperCase()), state.me.name),
      h('button', { class: 'cb-btn cb-btn--icon', type: 'button', 'aria-label': t('nav.signOut'), onclick: signOut }, icon('logout')),
      themeButton()),
    h('div', { class: 'shell' }, sidebar(), main),
    footer());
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
        h('p', { class: 'cb-empty__title' }, err instanceof ApiError && err.status === 404 ? t('err.notFound') : t('err.loadFailed')),
        h('p', {}, err.message),
        h('a', { class: 'cb-btn cb-btn--primary', href: '#/' }, t('err.goHome'))));
    }
    window.scrollTo(0, 0);
    const h1 = main.querySelector('h1');
    if (h1) { h1.setAttribute('tabindex', '-1'); h1.focus({ preventScroll: true }); }
    return;
  }
  location.hash = '#/';
}

function showLogin(config = { dev_login: false, oidc: false }) {
  state.me = null;
  setTitle(t('login.title'));
  const card = h('article', { class: 'cb-card' },
    h('h1', { class: 'cb-card__title' }, t('app.name.a'), h('span', { class: 'cb-mark' }, t('app.name.b'))),
    h('p', { class: 'cb-card__text' }, t('login.intro')));
  // The provider redirects back with ?login_error=<code>; show it once and clean the address bar.
  const failure = new URLSearchParams(location.search).get('login_error');
  if (failure) {
    history.replaceState(null, '', location.pathname + location.hash);
    card.append(h('p', { class: 'cb-field__error', role: 'alert' }, t(hasKey(`login.err.${failure}`) ? `login.err.${failure}` : 'login.err.failed')));
  }
  if (config.oidc) {
    card.append(h('div', { style: 'padding:var(--space-4) 0 0' },
      h('a', { class: `cb-btn ${config.dev_login ? 'cb-btn--secondary' : 'cb-btn--primary'}`, href: '/auth/login' }, t('login.oidc'))));
  }
  if (config.dev_login) {
    const input = h('input', { class: 'cb-input', name: 'name', value: 'alice', autocomplete: 'off', required: true });
    card.append(h('form', { class: 'cb-stack', style: 'padding:var(--space-4) 0 0', method: 'get', action: '/auth/dev' },
      h('label', { class: 'cb-field' }, h('span', { class: 'cb-field__label' }, t('login.devUser')), input,
        h('span', { class: 'cb-field__help' }, t('login.devHelp'))),
      h('button', { class: `cb-btn ${config.oidc ? 'cb-btn--secondary' : 'cb-btn--primary'}`, type: 'submit' }, t('login.submit'))));
  }
  if (!config.dev_login && !config.oidc) {
    card.append(h('p', { class: 'cb-field__error' }, t('login.notConfigured')));
  }
  app.replaceChildren(h('main', { class: 'login' }, card), footer());
}

async function boot() {
  let config = { dev_login: false, oidc: false };
  try { config = await get('/api/config'); } catch { /* keep defaults */ }
  state.version = config.version || '';
  state.commit = config.commit || '';
  try { setLanguage(localStorage.getItem('lang')); } catch { /* private mode */ }
  try {
    state.me = await get('/api/me');
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) return showLogin(config);
    app.replaceChildren(h('main', { class: 'login' }, h('div', { class: 'cb-empty' },
      h('p', { class: 'cb-empty__title' }, t('err.serverDown')), h('p', {}, err.message))));
    return;
  }
  applyLanguage(state.me.language);
  applyTheme(state.me.theme);
  renderShell();
  addEventListener('hashchange', route);
  route();
}

boot().catch((e) => { console.error(e); toast(t('err.startFailed'), 'error'); });
