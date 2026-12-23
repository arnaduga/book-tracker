// ISBN barcode scanning with the camera.
// Uses the native BarcodeDetector when the browser has one, and otherwise the vendored ZXing
// library (loaded on demand). The camera needs a secure context (HTTPS, or localhost).

import { h, icon, modal } from './dom.js';
import { t } from './i18n.js';

/** Returns the ISBN-13 for an EAN-13 barcode text, or '' when it is not a valid ISBN barcode. */
export function isbnFromBarcode(text) {
  const d = String(text || '').trim();
  if (!/^97[89]\d{10}$/.test(d)) return '';
  let sum = 0;
  for (let i = 0; i < 12; i++) sum += Number(d[i]) * (i % 2 ? 3 : 1);
  return (10 - (sum % 10)) % 10 === Number(d[12]) ? d : '';
}

let zxingPromise;
function loadZXing() {
  if (window.ZXing) return Promise.resolve(window.ZXing);
  zxingPromise ??= new Promise((resolve, reject) => {
    const s = document.createElement('script');
    s.src = '/vendor/zxing/zxing-library.min.js';
    s.onload = () => resolve(window.ZXing);
    s.onerror = () => { zxingPromise = undefined; reject(new Error('Cannot load the barcode reader.')); };
    document.head.append(s);
  });
  return zxingPromise;
}

/**
 * Returns an async function that reads an EAN-13 barcode from an image source
 * (<video>, <canvas>, <img>, ImageBitmap) and resolves to its text, or '' if none is found.
 */
export async function createDetector() {
  if ('BarcodeDetector' in window) {
    try {
      const formats = await window.BarcodeDetector.getSupportedFormats();
      if (formats.includes('ean_13')) {
        const detector = new window.BarcodeDetector({ formats: ['ean_13'] });
        return async (source) => {
          try { return (await detector.detect(source))[0]?.rawValue || ''; } catch { return ''; }
        };
      }
    } catch { /* fall through to ZXing */ }
  }
  const Z = await loadZXing();
  const reader = new Z.MultiFormatReader();
  reader.setHints(new Map([
    [Z.DecodeHintType.POSSIBLE_FORMATS, [Z.BarcodeFormat.EAN_13]],
    [Z.DecodeHintType.TRY_HARDER, true],
  ]));
  const canvas = document.createElement('canvas');
  const ctx = canvas.getContext('2d', { willReadFrequently: true });
  return async (source) => {
    const w = source.videoWidth || source.naturalWidth || source.width;
    const hgt = source.videoHeight || source.naturalHeight || source.height;
    if (!w || !hgt) return '';
    const scale = Math.min(1, 960 / w); // keep decoding fast on phones
    canvas.width = Math.round(w * scale);
    canvas.height = Math.round(hgt * scale);
    ctx.drawImage(source, 0, 0, canvas.width, canvas.height);
    const bitmap = new Z.BinaryBitmap(new Z.HybridBinarizer(new Z.HTMLCanvasElementLuminanceSource(canvas)));
    try { return reader.decode(bitmap).getText(); } catch { return ''; }
  };
}

function cameraErrorKey(err) {
  if (!window.isSecureContext || !navigator.mediaDevices?.getUserMedia) return 'scan.errInsecure';
  switch (err?.name) {
    case 'NotAllowedError': case 'SecurityError': return 'scan.errDenied';
    case 'NotFoundError': case 'OverconstrainedError': return 'scan.errNoCamera';
    default: return 'scan.errGeneric';
  }
}

/** Opens a camera dialog; calls onIsbn(isbn13) once with the first valid ISBN barcode seen. */
export function openScanner(onIsbn) {
  const video = h('video', { class: 'scan__video', playsinline: true, muted: true, 'aria-label': t('scan.preview') });
  const status = h('p', { class: 'small muted', role: 'status', style: 'margin:0' }, t('scan.starting'));
  let stream;
  let stopped = false;

  const dlg = modal((dlg, close) => {
    dlg.classList.add('scan');
    dlg.append(
      h('h2', { class: 'cb-dialog__title' }, t('scan.title')),
      h('p', { class: 'cb-dialog__body' }, t('scan.hint')),
      h('div', { class: 'scan__frame' }, video, h('div', { class: 'scan__guide', 'aria-hidden': 'true' })),
      status,
      h('div', { class: 'cb-dialog__actions' },
        h('button', { class: 'cb-btn cb-btn--ghost', type: 'button', onclick: close }, icon('x'), t('common.cancel'))));
  });
  dlg.addEventListener('close', () => {
    stopped = true;
    stream?.getTracks().forEach((track) => track.stop());
  });

  (async () => {
    let detect;
    try {
      if (!window.isSecureContext || !navigator.mediaDevices?.getUserMedia) throw Object.assign(new Error(), { name: 'Insecure' });
      stream = await navigator.mediaDevices.getUserMedia({ video: { facingMode: { ideal: 'environment' } }, audio: false });
      if (stopped) { stream.getTracks().forEach((track) => track.stop()); return; }
      video.srcObject = stream;
      await video.play();
      detect = await createDetector();
    } catch (err) {
      if (!stopped) status.textContent = t(cameraErrorKey(err));
      return;
    }
    status.textContent = t('scan.searching');
    const tick = async () => {
      if (stopped) return;
      const isbn = isbnFromBarcode(await detect(video));
      if (stopped) return;
      if (isbn) {
        dlg.close();
        onIsbn(isbn);
        return;
      }
      setTimeout(tick, 120);
    };
    tick();
  })();
}
