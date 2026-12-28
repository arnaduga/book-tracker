import { h, icon, toast } from '../dom.js';
import { t, lang } from '../i18n.js';
import { currentPreference, onThemeChange } from '../theme.js';

// Language names are shown in their own language so they stay readable whatever the current one is.
const LANGUAGE_CHOICES = [['', () => t('settings.langAuto')], ['fr', () => 'Français'], ['en', () => 'English']];
const THEME_CHOICES = [['', () => t('settings.themeSystem')], ['light', () => t('settings.themeLight')], ['dark', () => t('settings.themeDark')]];

// A segmented control for a setting that applies immediately.
function segmented({ label, choices, getValue, save }) {
  const group = h('div', { class: 'cb-segmented', role: 'group', 'aria-label': label });
  const paint = () => {
    for (const b of group.querySelectorAll('button')) b.setAttribute('aria-pressed', String(b.dataset.value === getValue()));
  };
  for (const [value, text] of choices) {
    group.append(h('button', {
      type: 'button',
      'data-value': value,
      'aria-pressed': 'false',
      onclick: async (e) => {
        if (value === getValue()) return;
        const btn = e.currentTarget;
        btn.disabled = true;
        try {
          await save(value);
          toast(t('settings.saved'));
        } catch (err) {
          toast(err.message, 'error');
        } finally {
          btn.disabled = false;
          paint();
        }
      },
    }, text()));
  }
  paint();
  return { group, paint };
}

export function settingsView(ctx) {
  ctx.setTitle(t('settings.title'));
  // Changing the language redraws the whole app (including this page), so each paint reads fresh values.
  const values = { language: ctx.me.language || '', theme: ctx.me.theme || '', shareReads: ctx.me.share_reads !== false };

  const language = segmented({
    label: t('settings.group'),
    choices: LANGUAGE_CHOICES,
    getValue: () => values.language,
    save: async (v) => { values.language = (await ctx.saveSettings({ language: v })).language; },
  });
  const theme = segmented({
    label: t('settings.themeGroup'),
    choices: THEME_CHOICES,
    getValue: () => values.theme,
    save: async (v) => { values.theme = (await ctx.saveSettings({ theme: v })).theme; },
  });

  // Privacy: a checkbox that applies immediately.
  const share = h('input', { type: 'checkbox', checked: values.shareReads, id: 'share-reads' });
  share.addEventListener('change', async () => {
    share.disabled = true;
    try {
      values.shareReads = (await ctx.saveSettings({ share_reads: share.checked })).share_reads;
      toast(t('settings.saved'));
    } catch (err) {
      share.checked = values.shareReads;
      toast(err.message, 'error');
    } finally {
      share.disabled = false;
    }
  });
  const shareControl = h('label', { class: 'cb-check', for: 'share-reads' }, share, t('settings.shareLabel'));

  // The header toggle can also change the theme while this page is open: keep the control in sync.
  const stop = onThemeChange(() => {
    if (!theme.group.isConnected) return stop();
    values.theme = currentPreference();
    theme.paint();
  });

  const section = (title, control, help) => h('section', { class: 'cb-section' },
    h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, title)),
    h('div', { class: 'cb-stack', style: 'padding:0' }, control, h('p', { class: 'cb-field__help', style: 'margin:0' }, help)));

  ctx.main.replaceChildren(
    h('div', { class: 'page-head' }, h('h1', { class: 'display' }, t('settings.title')),
      h('p', { class: 'muted', style: 'margin:0' }, t('settings.intro'))),
    h('article', { class: 'cb-card' },
      section(t('settings.language'), language.group, `${t('settings.languageHelp')} (${lang.toUpperCase()})`),
      h('hr', { class: 'cb-divider' }),
      section(t('settings.theme'), theme.group, t('settings.themeHelp')),
      h('hr', { class: 'cb-divider' }),
      section(t('settings.privacy'), shareControl, t('settings.shareHelp')),
      h('hr', { class: 'cb-divider' }),
      section(t('settings.import'), h('div', {}, h('a', { class: 'cb-btn cb-btn--secondary', href: '#/settings/import' }, icon('upload'), t('settings.importButton'))), t('settings.importHelp'))));
}
