import { t, locale } from './i18n.js';

// Tiny DOM helpers. Text is always inserted as text nodes, never as HTML.

export function h(tag, props, ...kids) {
  const el = document.createElement(tag);
  let value;
  for (const [k, v] of Object.entries(props || {})) {
    if (v == null || v === false) continue;
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'class') el.className = v;
    else if (k === 'value') value = v; // set after children (needed for <select>)
    else el.setAttribute(k, v === true ? '' : v);
  }
  for (const kid of kids.flat(Infinity)) {
    if (kid == null || kid === false) continue;
    el.append(kid.nodeType ? kid : String(kid));
  }
  if (value !== undefined) el.value = value;
  return el;
}

// Replaces the children of `parent` like h() does: null, undefined and false are skipped, so `cond && h(...)` is safe.
// (The native replaceChildren() would write the text "false" or "0".)
export function show(parent, ...kids) {
  parent.replaceChildren(...kids.flat(Infinity).filter((k) => k != null && k !== false));
}

// Lucide-style 2px stroke icons (static markup only).
const ICONS = {
  menu: '<path d="M4 7h16M4 12h16M4 17h16"/>',
  moon: '<path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/>',
  sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/>',
  logout: '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9"/>',
  book: '<path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20V3H6.5A2.5 2.5 0 0 0 4 5.5z"/><path d="M4 19.5A2.5 2.5 0 0 0 6.5 22H20v-5"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  users: '<circle cx="9" cy="8" r="3.5"/><path d="M3 20a6 6 0 0 1 12 0M16 4.5a3.5 3.5 0 0 1 0 7M21 20a6 6 0 0 0-4-5.6"/>',
  edit: '<path d="M12 20h9M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4z"/>',
  trash: '<path d="M3 6h18M8 6V4h8v2M6 6l1 14h10l1-14M10 11v6M14 11v6"/>',
  check: '<path d="M5 12l5 5 9-10"/>',
  settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
  shield: '<path d="M12 3l8 3v6c0 4.5-3.2 8-8 9-4.8-1-8-4.5-8-9V6z"/>',
  chart: '<path d="M3 3v18h18M7 15v3M12 9v9M17 5v13"/>',
  scan: '<path d="M3 7V5a2 2 0 0 1 2-2h2M17 3h2a2 2 0 0 1 2 2v2M21 17v2a2 2 0 0 1-2 2h-2M7 21H5a2 2 0 0 1-2-2v-2M7 8v8M11 8v8M15 8v8M18 8v8"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="M20 20l-4-4"/>',
  x: '<path d="M6 6l12 12M18 6L6 18"/>',
  download: '<path d="M12 3v12M7 10l5 5 5-5M5 21h14"/>',
  upload: '<path d="M12 15V3M7 8l5-5 5 5M5 21h14"/>',
  back: '<path d="M19 12H5M11 18l-6-6 6-6"/>',
};

export function icon(name, size = 16) {
  const svg = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  svg.setAttribute('viewBox', '0 0 24 24');
  svg.setAttribute('width', size);
  svg.setAttribute('height', size);
  svg.setAttribute('fill', 'none');
  svg.setAttribute('stroke', 'currentColor');
  svg.setAttribute('stroke-width', '2');
  svg.setAttribute('stroke-linecap', 'round');
  svg.setAttribute('stroke-linejoin', 'round');
  svg.setAttribute('aria-hidden', 'true');
  svg.innerHTML = ICONS[name] || '';
  return svg;
}

// Toasts: success disappears after 4 s, errors stay until closed.
export function toast(message, kind = 'ok') {
  const box = document.getElementById('toasts');
  const el = h('div', { class: `cb-toast cb-toast--${kind}`, role: kind === 'error' ? 'alert' : 'status' },
    h('span', { class: 'cb-toast__icon' }, icon(kind === 'error' ? 'x' : 'check', 14)),
    h('span', {}, message));
  if (kind === 'error') {
    el.append(h('button', { class: 'cb-btn cb-btn--icon', 'aria-label': t('common.dismissToast'), onclick: () => el.remove() }, icon('x')));
  } else {
    setTimeout(() => el.remove(), 4000);
  }
  box.append(el);
}

// Modal built on the native <dialog>: focus trap, Escape to close, focus returns to the trigger.
export function modal(build) {
  const dlg = h('dialog', { class: 'cb-dialog' });
  const close = () => dlg.close();
  build(dlg, close);
  dlg.addEventListener('close', () => dlg.remove());
  document.body.append(dlg);
  dlg.showModal();
  return dlg;
}

export function today() {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
}

// "2026-01-10" -> "10 Jan 2026"; partial dates (2026, 2026-01) are shown as-is.
export function fmtDay(iso) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(iso || '')) return iso || '';
  const [y, m, d] = iso.split('-').map(Number);
  return new Date(y, m - 1, d).toLocaleDateString(locale, { day: 'numeric', month: 'short', year: 'numeric' });
}

// Inclusive number of days between two ISO days (same day = 1).
export function daysBetween(a, b) {
  const [ya, ma, da] = a.split('-').map(Number);
  const [yb, mb, db] = b.split('-').map(Number);
  return Math.round((Date.UTC(yb, mb - 1, db) - Date.UTC(ya, ma - 1, da)) / 86400000) + 1;
}

export function initials(text) {
  const words = (text || '?').split(/\s+/).filter(Boolean);
  return (words[0][0] + (words[1] ? words[1][0] : '')).toUpperCase();
}

/**
 * Full-screen "busy" overlay for slow operations (online ISBN lookup): a dimmed scrim with a small animated
 * book (lines being written) and a message. It only appears after `delay` ms, so fast answers do not flash it.
 * Returns a function that removes it.
 */
export function busyOverlay(message, detail = '', delay = 200, { onCancel, cancelLabel } = {}) {
  const NS = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(NS, 'svg');
  svg.setAttribute('viewBox', '0 0 64 64');
  svg.setAttribute('width', '72');
  svg.setAttribute('height', '72');
  svg.setAttribute('aria-hidden', 'true');
  svg.innerHTML = `
    <rect x="12" y="12" width="44" height="44" rx="5" fill="var(--ink)"/>
    <rect class="busy-book__cover" x="6" y="6" width="44" height="44" rx="5" fill="var(--mint)" stroke="var(--line)" stroke-width="2"/>
    <rect x="6" y="6" width="10" height="44" rx="5" fill="var(--peach)" stroke="var(--line)" stroke-width="2"/>
    <rect class="busy-book__line" style="--i:0" x="23" y="16" width="20" height="4" rx="2" fill="var(--ink)"/>
    <rect class="busy-book__line" style="--i:1" x="23" y="25" width="14" height="4" rx="2" fill="var(--ink)"/>
    <rect class="busy-book__line" style="--i:2" x="23" y="34" width="18" height="4" rx="2" fill="var(--ink)"/>`;
  const titleEl = h('p', { class: 'busy__title' }, message);
  const detailEl = h('p', { class: 'busy__detail small muted' }, detail);
  detailEl.hidden = !detail;
  const bar = h('div', { class: 'busy__bar', hidden: true, role: 'progressbar', 'aria-valuemin': '0', 'aria-valuemax': '100' }, h('div', { class: 'busy__fill' }));
  const cancelBtn = onCancel && h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: () => { cancelBtn.disabled = true; onCancel(); } }, cancelLabel || 'Cancel');
  const box = h('div', { class: 'busy', role: 'status', 'aria-live': 'polite' },
    h('div', { class: 'busy__card' }, svg, titleEl, bar, detailEl, cancelBtn));
  let shown = false;
  const timer = setTimeout(() => { shown = true; document.body.append(box); }, delay);
  const hide = () => { clearTimeout(timer); if (shown) box.remove(); };
  /** Changes the texts while it is displayed; `progress` (0 to 1) shows a bar. */
  hide.update = ({ message: m, detail: d, progress } = {}) => {
    if (m !== undefined) titleEl.textContent = m;
    if (d !== undefined) { detailEl.textContent = d; detailEl.hidden = !d; }
    if (progress !== undefined) {
      bar.hidden = false;
      bar.setAttribute('aria-valuenow', String(Math.round(progress * 100)));
      bar.firstChild.style.width = `${Math.round(progress * 100)}%`;
    }
  };
  return hide;
}
