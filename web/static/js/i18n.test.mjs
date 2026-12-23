// Run with: node --test web/static/js/
import test from 'node:test';
import assert from 'node:assert/strict';
import { DICTS, detectLang, setLanguage, lang, t } from './i18n.js';

test('both languages define exactly the same keys', () => {
  const fr = Object.keys(DICTS.fr).sort();
  const en = Object.keys(DICTS.en).sort();
  assert.deepEqual(fr, en);
});

test('language detection: French by default, English only when preferred', () => {
  assert.equal(detectLang([]), 'fr');
  assert.equal(detectLang(['de-DE', 'es']), 'fr');
  assert.equal(detectLang(['en-US', 'fr']), 'en');
  assert.equal(detectLang(['fr-CA', 'en']), 'fr');
  assert.equal(detectLang(['de', 'en-GB']), 'en');
});

test('placeholders are filled and plurals picked', () => {
  assert.equal(t('delete.body', { title: 'Dune' }).includes('Dune'), true);
  assert.match(t('unit.day', { n: 1 }), /^1 (jour|day)$/);
  assert.match(t('unit.day', { n: 12 }), /^12 (jours|days)$/);
});

test('every translation keeps the same placeholders in both languages', () => {
  const ph = (s) => (s.match(/\{\w+\}/g) || []).sort().join();
  for (const k of Object.keys(DICTS.fr)) assert.equal(ph(DICTS.fr[k]), ph(DICTS.en[k]), k);
});

test('setLanguage overrides the browser and can fall back to it', () => {
  setLanguage('fr');
  assert.equal(lang, 'fr');
  assert.equal(t('nav.settings'), 'Réglages');
  setLanguage('en');
  assert.equal(lang, 'en');
  assert.equal(t('nav.settings'), 'Settings');
  setLanguage('');
  assert.ok(['fr', 'en'].includes(lang));
});
