import { h, icon, show } from '../dom.js';
import { get } from '../api.js';
import { t, locale } from '../i18n.js';
import { barChart, dotChart, hBarChart, tableView, fmtNumber } from '../charts.js';
import { findReader } from './reads.js';
import { yearsWithReads, inYear, finishedReads, summarize, perMonth, perYear, paces, countBy } from '../stats.js';

const LANG_KEYS = ['fr', 'en', 'es', 'de', 'it'];
const langName = (code) => (LANG_KEYS.includes(code) ? t(`lang.${code}`) : code.toUpperCase());

function tile(label, value, unit = '') {
  return h('div', { class: 'cb-tile' },
    h('div', { class: 'cb-tile__label' }, label),
    h('div', { class: 'cb-tile__value' }, value == null ? '—' : `${value}${unit}`));
}

// A chart card: title, optional note, the plot and its table view. One card per chart, never nested.
function chartCard(title, note, plot, table, wide = false) {
  return h('article', { class: wide ? 'cb-card charts__wide' : 'cb-card' },
    h('section', { class: 'cb-section' },
      h('div', { class: 'cb-section__head' }, h('h2', { class: 'cb-section__title' }, title)),
      note && h('p', { class: 'small muted', style: 'margin:0' }, note),
      plot,
      table));
}

export async function statsView(ctx, userId, name) {
  const mine = userId === ctx.me.id;
  const reads = await get(`/api/reads?user=${userId}`);
  const years = yearsWithReads(reads);
  const now = new Date().getFullYear();
  let year = years.includes(now) ? now : years[0] ?? null; // null = all time

  const title = mine ? t('stats.title') : t('stats.titleOf', { name });
  ctx.setTitle(title);

  const select = h('select', { class: 'cb-select', id: 'stats-year', style: 'width:auto;min-width:160px' },
    h('option', { value: '' }, t('stats.allTime')),
    years.map((y) => h('option', { value: String(y) }, String(y))));
  select.value = year == null ? '' : String(year);
  select.addEventListener('change', () => { year = select.value === '' ? null : Number(select.value); paint(); });

  const body = h('div', { class: 'stack-4' });
  ctx.main.replaceChildren(
    h('div', { class: 'page-head' },
      !mine && h('a', { class: 'cb-link small', href: `#/readers/${userId}` }, t('stats.backToReads', { name })),
      h('h1', { class: 'display' }, title),
      h('div', { class: 'cb-row', style: 'padding:0' },
        h('label', { class: 'cb-field__label', for: 'stats-year' }, t('stats.period')), select)),
    body);

  function paint() {
    const rs = inYear(reads, year);
    if (!rs.length) {
      body.replaceChildren(h('div', { class: 'cb-empty' },
        h('p', { class: 'cb-empty__title' }, t('stats.emptyTitle')),
        h('p', {}, mine ? t('stats.emptyMine') : t('stats.emptyOther')),
        mine && h('a', { class: 'cb-btn cb-btn--primary', href: '#/library' }, icon('plus'), t('nav.add'))));
      return;
    }
    const sum = summarize(rs);
    // Pages are spread over the days of reading, so a book started last December counts partly in last year: the
    // figures of a year are computed on all finished reads, not only on those finished that year.
    const finished = finishedReads(reads);
    const monthly = year == null ? null : perMonth(finished, year);
    const pagesInPeriod = year == null ? perYear(finished).reduce((s, e) => s + e.pages, 0) : monthly.reduce((s, e) => s + e.pages, 0);
    const tiles = h('div', { class: 'cb-tiles' },
      tile(t('stats.booksFinished'), fmtNumber(sum.books)),
      tile(t('stats.pagesRead'), fmtNumber(pagesInPeriod)),
      tile(t('stats.pacePerDay'), sum.pagesPerDay == null ? null : fmtNumber(sum.pagesPerDay, 1), ` ${t('stats.unitPagesDay')}`),
      tile(t('stats.avgDays'), sum.avgDays == null ? null : fmtNumber(sum.avgDays, 1), ` ${t('stats.unitDays')}`),
      tile(t('stats.avgPages'), sum.avgPages == null ? null : fmtNumber(sum.avgPages)));

    // Per month inside a year, per year over all time.
    const monthName = new Intl.DateTimeFormat(locale, { month: 'long' });
    const monthShort = new Intl.DateTimeFormat(locale, { month: window.innerWidth < 640 ? 'narrow' : 'short' });
    const period = year == null
      ? perYear(finished).map((e) => ({ label: String(e.year), full: String(e.year), books: e.books, pages: e.pages }))
      : monthly.map((e) => ({
        label: monthShort.format(new Date(year, e.month - 1, 1)),
        full: `${monthName.format(new Date(year, e.month - 1, 1))} ${year}`,
        books: e.books, pages: e.pages,
      }));
    const scope = year == null ? t('stats.perYear') : t('stats.perMonth', { year });

    const booksPlot = h('div', {});
    const pagesPlot = h('div', {});
    const pacePlot = h('div', {});
    const cards = [
      chartCard(`${t('stats.chartBooks')} · ${scope}`, null, booksPlot, tableView({
        summary: t('stats.viewTable'), headers: [t('stats.period'), t('stats.booksFinished')], rows: period.map((p) => [p.full, p.books]) })),
      chartCard(`${t('stats.chartPages')} · ${scope}`, t('stats.pagesNote'), pagesPlot, tableView({
        summary: t('stats.viewTable'), headers: [t('stats.period'), t('stats.pagesRead')], rows: period.map((p) => [p.full, fmtNumber(p.pages)]) })),
    ];

    const pace = paces(rs);
    if (pace.length) {
      cards.push(chartCard(t('stats.chartPace'), t('stats.paceNote'), pacePlot, tableView({
        summary: t('stats.viewTable'),
        headers: [t('stats.book'), t('stats.finishedOn'), t('stats.pagesRead'), t('stats.unitDays'), t('stats.unitPagesDay')],
        rows: pace.map((p) => [p.title, p.date, fmtNumber(p.pages), p.days, fmtNumber(p.pace, 1)]) }), true));
    }

    const langs = countBy(rs, (r) => r.book.language).slice(0, 6);
    const authors = countBy(rs, (r) => r.book.authors).slice(0, 5);
    const langPlot = h('div', {});
    const authorPlot = h('div', {});
    const rankCard = (title, plot, data) => chartCard(title, null, plot, tableView({
      summary: t('stats.viewTable'), headers: [title, t('stats.booksFinished')], rows: data.map((d) => [d.label, d.value]) }));
    const langData = langs.map((l) => ({ label: langName(l.key), value: l.count, tip: t('stats.tipBooks', { period: langName(l.key), n: l.count }) }));
    const authorData = authors.map((a) => ({ label: a.key, value: a.count, tip: t('stats.tipBooks', { period: a.key, n: a.count }) }));
    const rankings = [];
    if (langData.length) rankings.push(rankCard(t('stats.chartLanguages'), langPlot, langData));
    if (authorData.length) rankings.push(rankCard(t('stats.chartAuthors'), authorPlot, authorData));

    show(body,
      tiles,
      h('div', { class: 'charts' }, cards),
      rankings.length && h('div', { class: 'charts' }, rankings));

    // Charts measure their container, so they are drawn once it is in the page.
    barChart(booksPlot, {
      integer: true, color: 'var(--mint)', ariaLabel: `${t('stats.chartBooks')} · ${scope}`,
      data: period.map((p) => ({ label: p.label, value: p.books, tip: t('stats.tipBooks', { period: p.full, n: p.books }) })),
    });
    barChart(pagesPlot, {
      color: 'var(--sky)', ariaLabel: `${t('stats.chartPages')} · ${scope}`,
      data: period.map((p) => ({ label: p.label, value: p.pages, tip: t('stats.tipPages', { period: p.full, n: fmtNumber(p.pages) }) })),
    });
    if (pace.length) {
      dotChart(pacePlot, {
        color: 'var(--lavender)', ariaLabel: t('stats.chartPace'),
        points: pace.map((p) => ({
          date: p.date, value: p.pace,
          tip: t('stats.tipPace', { title: p.title, pace: fmtNumber(p.pace, 1), pages: fmtNumber(p.pages), days: p.days }),
        })),
        reference: sum.pagesPerDay == null ? null : { value: sum.pagesPerDay, label: t('stats.average', { n: fmtNumber(sum.pagesPerDay, 1) }) },
      });
    }
    if (langData.length) hBarChart(langPlot, { data: langData, color: 'var(--peach)', ariaLabel: t('stats.chartLanguages') });
    if (authorData.length) hBarChart(authorPlot, { data: authorData, color: 'var(--peach)', ariaLabel: t('stats.chartAuthors') });
  }

  paint();
}

export async function readerStatsView(ctx, id) {
  if (id === ctx.me.id) return statsView(ctx, id, ctx.me.name);
  const u = await findReader(ctx, id);
  return statsView(ctx, id, u.name);
}
