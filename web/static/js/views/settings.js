import { h, toast } from '../dom.js';
import { put } from '../api.js';
import { t, lang, setLanguage } from '../i18n.js';

// Choices are shown in their own language so they stay readable whatever the current one is.
const CHOICES = [['', null], ['fr', 'Français'], ['en', 'English']];

export function settingsView(ctx) {
  ctx.setTitle(t('settings.title'));
  const group = h('div', { class: 'cb-segmented', role: 'group', 'aria-label': t('settings.group') });

  const paint = () => {
    for (const b of group.querySelectorAll('button')) b.setAttribute('aria-pressed', String(b.dataset.value === (ctx.me.language || '')));
  };

  for (const [value, label] of CHOICES) {
    group.append(h('button', {
      type: 'button',
      'data-value': value,
      'aria-pressed': 'false',
      onclick: async (e) => {
        if (value === (ctx.me.language || '')) return;
        const btn = e.currentTarget;
        btn.disabled = true;
        try {
          const me = await put('/api/me', { language: value });
          ctx.setMe(me); // switches the UI language and redraws the shell and this page
          toast(t('settings.saved'));
        } catch (err) {
          toast(err.message, 'error');
          btn.disabled = false;
        }
      },
    }, label ?? t('settings.langAuto')));
  }
  paint();

  ctx.main.replaceChildren(
    h('div', { class: 'page-head' }, h('h1', { class: 'display' }, t('settings.title')),
      h('p', { class: 'muted', style: 'margin:0' }, t('settings.intro'))),
    h('article', { class: 'cb-card' },
      h('section', { class: 'cb-section' },
        h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, t('settings.language'))),
        h('div', { class: 'cb-stack', style: 'padding:0' }, group,
          h('p', { class: 'cb-field__help', style: 'margin:0' }, `${t('settings.languageHelp')} (${lang.toUpperCase()})`)))));
}
