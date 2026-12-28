// Reads the release notes (WHATS_NEW.md, Keep a Changelog layout, served at /api/changelog) and shows them in a dialog. Everything is built from text nodes.

import { h, modal } from './dom.js';
import { t } from './i18n.js';

/**
 * Parses the subset of Markdown used by Keep a Changelog.
 * Returns releases: [{ version, date, notes: [paragraph], groups: [{ name, items: [text] }] }], newest first as written.
 */
export function parseChangelog(text) {
  const releases = [];
  let release = null;
  let group = null;
  let item = null;
  let paragraph = null;
  const endParagraph = () => { if (paragraph && release) release.notes.push(paragraph); paragraph = null; };

  for (const raw of String(text).split('\n')) {
    const line = raw.replace(/\s+$/, '');
    let m;
    if ((m = line.match(/^## \[([^\]]+)\](?:\s+-\s+(\d{4}-\d{2}-\d{2}))?/))) {
      endParagraph();
      release = { version: m[1], date: m[2] || '', notes: [], groups: [] };
      releases.push(release);
      group = null; item = null;
    } else if (!release) {
      continue; // the title and the introduction before the first release
    } else if ((m = line.match(/^### (.+)/))) {
      endParagraph();
      group = { name: m[1], items: [] };
      release.groups.push(group);
      item = null;
    } else if ((m = line.match(/^- (.+)/)) && group) {
      endParagraph();
      item = m[1];
      group.items.push(item);
    } else if (/^\s+\S/.test(line) && group && group.items.length) {
      group.items[group.items.length - 1] += ` ${line.trim()}`; // wrapped list item
    } else if (line.trim() === '') {
      endParagraph();
      item = null;
    } else if (!group) {
      paragraph = paragraph ? `${paragraph} ${line.trim()}` : line.trim();
    }
  }
  endParagraph();
  return releases;
}

/** Splits inline Markdown into parts: text, `code`, **bold** and [links](https://...). */
export function inlineParts(text) {
  const parts = [];
  const re = /`([^`]+)`|\*\*([^*]+)\*\*|\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g;
  let last = 0;
  let m;
  while ((m = re.exec(text))) {
    if (m.index > last) parts.push({ type: 'text', text: text.slice(last, m.index) });
    if (m[1] !== undefined) parts.push({ type: 'code', text: m[1] });
    else if (m[2] !== undefined) parts.push({ type: 'strong', text: m[2] });
    else parts.push({ type: 'link', text: m[3], href: m[4] });
    last = re.lastIndex;
  }
  if (last < text.length) parts.push({ type: 'text', text: text.slice(last) });
  return parts;
}

function inline(text) {
  return inlineParts(text).map((p) => {
    if (p.type === 'code') return h('code', {}, p.text);
    if (p.type === 'strong') return h('strong', {}, p.text);
    if (p.type === 'link') return h('a', { class: 'cb-link', href: p.href, target: '_blank', rel: 'noopener noreferrer' }, p.text);
    return p.text;
  });
}

function releaseView(r) {
  const title = r.version.toLowerCase() === 'unreleased' ? t('changelog.unreleased') : `v${r.version}`;
  return h('section', { class: 'changelog__release' },
    h('h3', { class: 'changelog__title' }, title, r.date && h('span', { class: 'changelog__date' }, r.date)),
    r.notes.map((n) => h('p', { class: 'small muted' }, inline(n))),
    r.groups.map((g) => h('div', {},
      h('h4', { class: 'changelog__group' }, g.name),
      h('ul', { class: 'changelog__items' }, g.items.map((i) => h('li', {}, inline(i)))))));
}

let cached = null;

/** Opens the changelog dialog; the text is fetched once per page load. */
export function openChangelog(version) {
  modal((dlg, close) => {
    const body = h('div', { class: 'changelog__body' }, h('div', { class: 'cb-skeleton', style: 'height:160px' }));
    dlg.classList.add('changelog');
    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, t('changelog.title'), version && h('span', { class: 'changelog__date' }, `v${version}`)),
      h('p', { class: 'small muted', style: 'margin:0' }, t('changelog.note')),
      body,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, t('common.dismiss'))));
    (cached ? Promise.resolve(cached) : fetch('/api/changelog').then((r) => { if (!r.ok) throw new Error(r.status); return r.text(); }))
      .then((text) => {
        cached = text;
        // Right after a release, "Unreleased" is empty: do not show a bare heading.
        const releases = parseChangelog(text).filter((r) => r.groups.length || r.notes.length);
        body.replaceChildren(...(releases.length ? releases.map(releaseView) : [h('p', { class: 'muted' }, t('changelog.error'))]));
      })
      .catch(() => body.replaceChildren(h('p', { class: 'form-error', role: 'alert' }, t('changelog.error'))));
  });
}
