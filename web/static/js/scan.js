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
 * Grey levels (0-255) of an RGBA image, stretched so that the 2nd..98th percentiles fill the whole range. In a dim
 * room the bars and the paper differ by a few levels only; stretching restores the contrast the binarizer needs.
 * Returns the luminances and the mean brightness of the original image (0-255), to tell the user when it is too dark.
 */
export function stretchLuminance(rgba) {
  const n = rgba.length / 4;
  const lum = new Uint8ClampedArray(n);
  const hist = new Uint32Array(256);
  let total = 0;
  for (let i = 0, p = 0; i < n; i++, p += 4) {
    const y = (rgba[p] * 77 + rgba[p + 1] * 150 + rgba[p + 2] * 29) >> 8;
    lum[i] = y;
    hist[y]++;
    total += y;
  }
  const at = (frac) => {
    let acc = 0;
    for (let v = 0; v < 256; v++) { acc += hist[v]; if (acc >= n * frac) return v; }
    return 255;
  };
  const lo = at(0.02);
  const hi = at(0.98);
  if (hi - lo >= 8) {
    const k = 255 / (hi - lo);
    for (let i = 0; i < n; i++) lum[i] = (lum[i] - lo) * k; // Uint8ClampedArray clamps
  }
  return { lum, mean: n ? total / n : 0 };
}

/** Decodes an EAN-13 from grey levels with ZXing, trying both binarizers (they fail on different images). */
export function decodeLuminance(Z, reader, lum, width, height) {
  for (const Binarizer of [Z.HybridBinarizer, Z.GlobalHistogramBinarizer]) {
    try {
      return reader.decode(new Z.BinaryBitmap(new Binarizer(new Z.RGBLuminanceSource(lum, width, height)))).getText();
    } catch { /* not found with this binarizer */ }
  }
  return '';
}

/**
 * Returns an async function that reads an EAN-13 barcode from an image source
 * (<video>, <canvas>, <img>, ImageBitmap) and resolves to its text, or '' if none is found.
 * The function's `brightness` property is the mean brightness (0-255) of the last frame it analysed, when known.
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
  const detect = async (source) => {
    const w = source.videoWidth || source.naturalWidth || source.width;
    const hgt = source.videoHeight || source.naturalHeight || source.height;
    if (!w || !hgt) return '';
    // Only the middle of the frame (where the on-screen guide is) is decoded, at full resolution: a barcode is
    // small in a wide frame, and fewer pixels also means a faster decode on a phone.
    const sx = Math.round(w * 0.1), sy = Math.round(hgt * 0.25), sw = Math.round(w * 0.8), sh = Math.round(hgt * 0.5);
    const scale = Math.min(1, 1280 / sw);
    canvas.width = Math.round(sw * scale);
    canvas.height = Math.round(sh * scale);
    ctx.drawImage(source, sx, sy, sw, sh, 0, 0, canvas.width, canvas.height);
    const { lum, mean } = stretchLuminance(ctx.getImageData(0, 0, canvas.width, canvas.height).data);
    detect.brightness = mean;
    return decodeLuminance(Z, reader, lum, canvas.width, canvas.height);
  };
  return detect;
}

function cameraErrorKey(err) {
  if (!window.isSecureContext || !navigator.mediaDevices?.getUserMedia) return 'scan.errInsecure';
  switch (err?.name) {
    case 'NotAllowedError': case 'SecurityError': return 'scan.errDenied';
    case 'NotFoundError': case 'OverconstrainedError': return 'scan.errNoCamera';
    default: return 'scan.errGeneric';
  }
}

/**
 * Asks the camera for what helps reading a barcode: continuous autofocus and exposure, and a flashlight button when
 * the device has one (the main fix for dim rooms). Every capability is optional: unsupported ones are skipped.
 */
async function tuneCamera(track, torchSlot, status) {
  const caps = track?.getCapabilities?.() ?? {};
  const advanced = {};
  if (caps.focusMode?.includes('continuous')) advanced.focusMode = 'continuous';
  if (caps.exposureMode?.includes('continuous')) advanced.exposureMode = 'continuous';
  if (caps.whiteBalanceMode?.includes('continuous')) advanced.whiteBalanceMode = 'continuous';
  // A moderate zoom makes the barcode bigger in the frame and lets the user hold the phone beyond the minimum
  // focus distance, which is the other common reason for a blurry, unreadable image.
  if (caps.zoom?.max >= 2) advanced.zoom = Math.max(caps.zoom.min ?? 1, 1.5);
  if (Object.keys(advanced).length) await track.applyConstraints({ advanced: [advanced] }).catch(() => {});
  if (caps.torch) {
    let on = false;
    const btn = h('button', { class: 'cb-btn cb-btn--secondary', type: 'button', 'aria-pressed': 'false' }, icon('sun'), t('scan.torch'));
    btn.addEventListener('click', async () => {
      on = !on;
      try {
        await track.applyConstraints({ advanced: [{ torch: on }] });
        btn.setAttribute('aria-pressed', String(on));
      } catch { on = !on; status.textContent = t('scan.torchFailed'); }
    });
    torchSlot.append(btn);
  }
}

/** Opens a camera dialog; calls onIsbn(isbn13) once with the first valid ISBN barcode seen. */
export function openScanner(onIsbn) {
  const video = h('video', { class: 'scan__video', playsinline: true, muted: true, 'aria-label': t('scan.preview') });
  const status = h('p', { class: 'small muted', role: 'status', style: 'margin:0' }, t('scan.starting'));
  const torchSlot = h('span');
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
        torchSlot,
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
      // The default camera stream is often 640x480, too coarse for an EAN-13 held at a reading distance.
      stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode: { ideal: 'environment' }, width: { ideal: 1920 }, height: { ideal: 1080 }, frameRate: { ideal: 30 } },
        audio: false,
      });
      if (stopped) { stream.getTracks().forEach((track) => track.stop()); return; }
      video.srcObject = stream;
      await video.play();
      await tuneCamera(stream.getVideoTracks()[0], torchSlot, status);
      detect = await createDetector();
    } catch (err) {
      if (!stopped) status.textContent = t(cameraErrorKey(err));
      return;
    }
    status.textContent = t('scan.searching');
    let dark = 0;
    // Wait for a fresh camera frame instead of polling blindly: no wasted decode on an image already analysed.
    const nextFrame = () => new Promise((resolve) => {
      if (video.requestVideoFrameCallback) { video.requestVideoFrameCallback(() => resolve()); setTimeout(resolve, 500); } else setTimeout(resolve, 100);
    });
    const tick = async () => {
      if (stopped) return;
      const isbn = isbnFromBarcode(await detect(video));
      if (stopped) return;
      if (isbn) {
        dlg.close();
        onIsbn(isbn);
        return;
      }
      // Several dark frames in a row: say so, since this is the usual reason for a scan that never succeeds.
      dark = detect.brightness < 70 ? dark + 1 : 0;
      status.textContent = t(dark > 15 ? (torchSlot.childElementCount ? 'scan.darkTorch' : 'scan.dark') : 'scan.searching');
      await nextFrame();
      tick();
    };
    tick();
  })();
}
