// Theme handling. The inline script in index.html applies the saved theme before first paint
// (to avoid a flash); this module keeps it in sync afterwards.
//   preference: 'light' | 'dark' | '' (follow the system)

const root = document.documentElement;
const media = matchMedia('(prefers-color-scheme: dark)');
const listeners = new Set();
let preference = '';

export function isDark() { return root.getAttribute('data-theme') === 'dark'; }
export function currentPreference() { return preference; }

/** Calls fn whenever the effective theme changes. Returns an unsubscribe function. */
export function onThemeChange(fn) {
  listeners.add(fn);
  return () => listeners.delete(fn);
}

function paint() {
  const dark = preference ? preference === 'dark' : media.matches;
  root.setAttribute('data-theme', dark ? 'dark' : 'light');
  for (const fn of listeners) fn();
}

/** Applies a preference locally and remembers it for the next first paint. */
export function applyTheme(next) {
  preference = next === 'light' || next === 'dark' ? next : '';
  try {
    if (preference) localStorage.setItem('theme', preference);
    else localStorage.removeItem('theme');
  } catch { /* private mode */ }
  paint();
}

// With no explicit choice, follow the system live.
media.addEventListener('change', () => { if (!preference) paint(); });
