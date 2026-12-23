// Small SVG/HTML charts in the Crème brutaliste style. No dependencies.
// Rules followed: one baseline, bars <= 24px with a 4px rounded data end, 2px lines, >= 8px markers,
// hairline solid gridlines, dashed reference line, text in text tokens (never the series color),
// colors only from design tokens (var(--...)), a tooltip on hover AND keyboard focus for every mark.

import { h } from './dom.js';
import { locale } from './i18n.js';

const NS = 'http://www.w3.org/2000/svg';
function s(tag, attrs = {}, ...kids) {
  const el = document.createElementNS(NS, tag);
  for (const [k, v] of Object.entries(attrs)) if (v != null) el.setAttribute(k, v);
  for (const kid of kids.flat()) if (kid != null) el.append(kid.nodeType ? kid : String(kid));
  return el;
}

const numberFmt = () => new Intl.NumberFormat(locale);
export const fmtNumber = (n, digits = 0) => new Intl.NumberFormat(locale, { maximumFractionDigits: digits }).format(n);

/**
 * Round-number ticks from 0 to a "nice" maximum covering `max` (about 4 intervals).
 * With `integer`, the step is a whole number (counts of books never get 0.5 gridlines).
 */
export function niceTicks(max, integer = false) {
  if (!(max > 0)) return [0, 1];
  const rough = max / 4;
  const mag = 10 ** Math.floor(Math.log10(rough));
  let step = [1, 2, 5, 10].map((m) => m * mag).find((c) => c >= rough);
  if (integer) step = Math.max(1, Math.ceil(step));
  const ticks = [];
  for (let v = 0; v < max + step * 0.999; v += step) ticks.push(Math.round(v * 1e6) / 1e6);
  return ticks;
}

// One tooltip per chart container, as a card (design system: surface, 1.5px line border, small hard shadow).
function makeTip(container) {
  const tip = h('div', { class: 'chart-tip', role: 'tooltip', hidden: true });
  container.append(tip);
  return {
    el: tip,
    show(text, clientX, clientY) {
      tip.textContent = text;
      tip.hidden = false;
      const box = container.getBoundingClientRect();
      const w = tip.offsetWidth;
      const x = Math.min(Math.max(clientX - box.left - w / 2, 0), Math.max(0, box.width - w));
      tip.style.left = `${x}px`;
      tip.style.top = `${clientY - box.top - tip.offsetHeight - 10}px`;
    },
    hide() { tip.hidden = true; },
  };
}

// Wires hover and keyboard focus of `el` to the tooltip.
function attachTip(tip, el, text) {
  el.addEventListener('mousemove', (e) => tip.show(text, e.clientX, el.getBoundingClientRect().top + 14));
  el.addEventListener('mouseleave', () => tip.hide());
  el.addEventListener('focus', () => {
    const r = el.getBoundingClientRect();
    tip.show(text, r.left + r.width / 2, r.top + Math.min(r.height / 2, 30));
  });
  el.addEventListener('blur', () => tip.hide());
  el.addEventListener('keydown', (e) => { if (e.key === 'Escape') tip.hide(); });
}

// Renders into `container` now and again whenever its width changes (text keeps its real size).
function responsive(container, render) {
  container.classList.add('chart');
  let lastWidth = 0;
  const draw = () => {
    const width = Math.floor(container.clientWidth);
    if (!width || width === lastWidth) return;
    lastWidth = width;
    container.replaceChildren();
    const tip = makeTip(container);
    container.prepend(render(width, tip));
  };
  new ResizeObserver(draw).observe(container);
  draw();
}

const TEXT = { fill: 'var(--ink-muted)', 'font-family': 'var(--font-mono)', 'font-size': 11 };

function yAxis(plot, ticks, scale, width) {
  const g = s('g');
  for (const t of ticks) {
    const y = scale(t);
    g.append(
      s('line', { x1: plot.left, x2: width - plot.right, y1: y, y2: y, stroke: 'var(--hairline)', 'stroke-width': 1 }),
      s('text', { ...TEXT, x: plot.left - 8, y: y + 4, 'text-anchor': 'end' }, fmtNumber(t)));
  }
  return g;
}

/**
 * Column chart. data: [{ label, value, tip }]. One series, one color, bars grow from the baseline.
 * Only the tallest bar carries a value label; every bar has a tooltip.
 */
export function barChart(container, { data, color, ariaLabel, height = 220, integer = false }) {
  responsive(container, (width, tip) => {
    const plot = { left: 40, right: 8, top: 22, bottom: 26 };
    const innerW = width - plot.left - plot.right;
    const innerH = height - plot.top - plot.bottom;
    const max = Math.max(...data.map((d) => d.value), 0);
    const ticks = niceTicks(max, integer);
    const y = (v) => plot.top + innerH - (v / ticks[ticks.length - 1]) * innerH;
    const band = innerW / data.length;
    const barW = Math.min(24, band * 0.62);
    const base = y(0);
    const svg = s('svg', { width, height, viewBox: `0 0 ${width} ${height}`, role: 'img', 'aria-label': ariaLabel });
    svg.append(yAxis(plot, ticks, y, width));
    svg.append(s('line', { x1: plot.left, x2: width - plot.right, y1: base, y2: base, stroke: 'var(--ink-muted)', 'stroke-width': 1 }));

    // Show every label that fits (about 6.6px per character at 11px, plus a little air), else every Nth.
    const widest = Math.max(...data.map((d) => d.label.length));
    const labelEvery = Math.max(1, Math.ceil((widest * 6.6 + 8) / band));
    const topIndex = max > 0 ? data.findIndex((d) => d.value === max) : -1;
    data.forEach((d, i) => {
      const cx = plot.left + band * i + band / 2;
      const x = cx - barW / 2;
      const top = y(d.value);
      if (d.value > 0) {
        const r = Math.min(4, base - top);
        svg.append(s('path', {
          d: `M${x},${base} V${top + r} a${r},${r} 0 0 1 ${r},${-r} H${x + barW - r} a${r},${r} 0 0 1 ${r},${r} V${base} Z`,
          fill: color, stroke: 'var(--line)', 'stroke-width': 1.5, 'stroke-linejoin': 'round',
        }));
      }
      if (i === topIndex) {
        svg.append(s('text', { ...TEXT, fill: 'var(--ink)', 'font-weight': 700, x: cx, y: top - 6, 'text-anchor': 'middle' }, fmtNumber(d.value)));
      }
      if (i % labelEvery === 0) svg.append(s('text', { ...TEXT, x: cx, y: height - 8, 'text-anchor': 'middle' }, d.label));
      // Hit area: the whole band, so thin or empty bars are still easy to reach.
      const hit = s('rect', { x: plot.left + band * i, y: plot.top, width: band, height: innerH, fill: 'transparent', tabindex: 0, 'aria-label': d.tip });
      hit.style.outline = 'none';
      hit.addEventListener('focus', () => hit.setAttribute('stroke', 'var(--focus)'));
      hit.addEventListener('blur', () => hit.removeAttribute('stroke'));
      hit.setAttribute('stroke-width', 2);
      attachTip(tip, hit, d.tip);
      svg.append(hit);
    });
    return svg;
  });
}

/**
 * Dot plot over time with an optional dashed reference line.
 * points: [{ date: 'YYYY-MM-DD', value, tip }]; reference: { value, label }.
 */
export function dotChart(container, { points, color, reference, ariaLabel, height = 220 }) {
  const day = (iso) => Date.UTC(+iso.slice(0, 4), +iso.slice(5, 7) - 1, +iso.slice(8, 10)) / 86400000;
  responsive(container, (width, tip) => {
    const plot = { left: 40, right: 12, top: 22, bottom: 26 };
    const innerW = width - plot.left - plot.right;
    const innerH = height - plot.top - plot.bottom;
    const max = Math.max(...points.map((p) => p.value), reference ? reference.value : 0);
    const ticks = niceTicks(max);
    const y = (v) => plot.top + innerH - (v / ticks[ticks.length - 1]) * innerH;
    const d0 = Math.min(...points.map((p) => day(p.date)));
    const d1 = Math.max(...points.map((p) => day(p.date)));
    const pad = 8; // keep end dots inside the plot
    const x = (d) => (d1 === d0 ? plot.left + innerW / 2 : plot.left + pad + ((d - d0) / (d1 - d0)) * (innerW - 2 * pad));
    const svg = s('svg', { width, height, viewBox: `0 0 ${width} ${height}`, role: 'img', 'aria-label': ariaLabel });
    svg.append(yAxis(plot, ticks, y, width));
    svg.append(s('line', { x1: plot.left, x2: width - plot.right, y1: y(0), y2: y(0), stroke: 'var(--ink-muted)', 'stroke-width': 1 }));

    const fmt = new Intl.DateTimeFormat(locale, { month: 'short', year: '2-digit' });
    const n = d1 === d0 ? 1 : Math.max(2, Math.min(5, Math.floor(innerW / 90)));
    for (let i = 0; i < n; i++) {
      const d = n === 1 ? d0 : d0 + ((d1 - d0) * i) / (n - 1);
      svg.append(s('text', { ...TEXT, x: x(d), y: height - 8, 'text-anchor': n === 1 ? 'middle' : i === 0 ? 'start' : i === n - 1 ? 'end' : 'middle' }, fmt.format(new Date(d * 86400000))));
    }
    if (reference) {
      const ry = y(reference.value);
      svg.append(
        s('line', { x1: plot.left, x2: width - plot.right, y1: ry, y2: ry, stroke: 'var(--ink-muted)', 'stroke-width': 1.5, 'stroke-dasharray': '6 4' }),
        // The surface-colored halo keeps the label readable where a dot passes behind it.
        s('text', { ...TEXT, fill: 'var(--ink)', stroke: 'var(--surface)', 'stroke-width': 4, 'paint-order': 'stroke', x: width - plot.right, y: ry - 6, 'text-anchor': 'end' }, reference.label));
    }
    for (const p of points) {
      const cx = x(day(p.date));
      const cy = y(p.value);
      svg.append(s('circle', { cx, cy, r: 5, fill: color, stroke: 'var(--line)', 'stroke-width': 1.5 }));
      const hit = s('circle', { cx, cy, r: 14, fill: 'transparent', tabindex: 0, 'aria-label': p.tip });
      hit.style.outline = 'none';
      hit.addEventListener('focus', () => { hit.setAttribute('stroke', 'var(--focus)'); hit.setAttribute('stroke-width', 2); });
      hit.addEventListener('blur', () => hit.removeAttribute('stroke'));
      attachTip(tip, hit, p.tip);
      svg.append(hit);
    }
    return svg;
  });
}

/** Horizontal bars as HTML rows (long labels truncate with an ellipsis). data: [{ label, value, tip }]. */
export function hBarChart(container, { data, color, ariaLabel }) {
  container.classList.add('chart', 'hbars');
  container.setAttribute('role', 'list');
  container.setAttribute('aria-label', ariaLabel);
  const tip = makeTip(container);
  const max = Math.max(...data.map((d) => d.value), 1);
  for (const d of data) {
    const bar = h('div', { class: 'hbar__bar', style: `width:${(d.value / max) * 100}%;background:${color}` });
    const row = h('div', { class: 'hbar', role: 'listitem', tabindex: 0, 'aria-label': d.tip },
      h('span', { class: 'hbar__label', title: d.label }, d.label),
      h('span', { class: 'hbar__track' }, bar),
      h('span', { class: 'hbar__value' }, numberFmt().format(d.value)));
    attachTip(tip, row, d.tip);
    container.insertBefore(row, tip.el);
  }
}

/** A collapsed "table view" of a chart's data (accessible alternative to the plot). */
export function tableView({ summary, headers, rows }) {
  return h('div', { class: 'cb-accordion' },
    h('details', {},
      h('summary', {}, summary),
      h('div', { class: 'cb-accordion__body', style: 'overflow-x:auto' },
        h('table', { class: 'cb-table' },
          h('thead', {}, h('tr', {}, headers.map((t, i) => h('th', { class: i ? 'cb-num' : '' }, t)))),
          h('tbody', {}, rows.map((r) => h('tr', {}, r.map((c, i) => h('td', { class: i ? 'cb-num' : '' }, String(c))))))))));
}
