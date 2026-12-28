import test from 'node:test';
import assert from 'node:assert/strict';
import { isbnFromBarcode } from './scan.js';

test('accepts valid ISBN-13 barcodes only', () => {
  assert.equal(isbnFromBarcode('9782070612758'), '9782070612758');
  assert.equal(isbnFromBarcode(' 9780306406157 '), '9780306406157');
  assert.equal(isbnFromBarcode('9782070612759'), ''); // bad check digit
  assert.equal(isbnFromBarcode('3017620422003'), ''); // valid EAN, but not a book (no 978/979 prefix)
  assert.equal(isbnFromBarcode('978207061275'), '');
  assert.equal(isbnFromBarcode(''), '');
  assert.equal(isbnFromBarcode(undefined), '');
});

// ---- Decoding pipeline, on generated barcode images ----
import { createRequire } from 'node:module';
import { stretchLuminance, decodeLuminance } from './scan.js';

const Z = createRequire(import.meta.url)('../vendor/zxing/zxing-library.min.js');

const L = ['0001101', '0011001', '0010011', '0111101', '0100011', '0110001', '0101111', '0111011', '0110111', '0001011'];
const G = ['0100111', '0110011', '0011011', '0100001', '0011101', '0111001', '0000101', '0010001', '0001001', '0010111'];
const R = ['1110010', '1100110', '1101100', '1000010', '1011100', '1001110', '1010000', '1000100', '1001000', '1110100'];
const PARITY = ['LLLLLL', 'LLGLGG', 'LLGGLG', 'LLGGGL', 'LGLLGG', 'LGGLLG', 'LGGGLL', 'LGLGLG', 'LGLGGL', 'LGGLGL'];

/** RGBA image of an EAN-13 (module = px per bar), `dark` and `contrast` degrade it like a dim room would. */
function ean13Image(code, { module = 3, height = 120, dark = 1, contrast = 1, noise = 0 } = {}) {
  const par = PARITY[Number(code[0])];
  let bits = '101';
  for (let i = 0; i < 6; i++) bits += (par[i] === 'L' ? L : G)[Number(code[1 + i])];
  bits += '01010';
  for (let i = 0; i < 6; i++) bits += R[Number(code[7 + i])];
  bits += '101';
  const quiet = 12 * module;
  const w = bits.length * module + 2 * quiet;
  const rgba = new Uint8ClampedArray(w * height * 4);
  let seed = 7;
  const rnd = () => ((seed = (seed * 1103515245 + 12345) & 0x7fffffff) / 0x7fffffff) - 0.5;
  for (let y = 0; y < height; y++) {
    for (let x = 0; x < w; x++) {
      const bar = x >= quiet && x < w - quiet && bits[Math.floor((x - quiet) / module)] === '1';
      let v = bar ? 20 : 235;
      v = 128 + (v - 128) * contrast; // flatten the contrast
      v = v * dark + rnd() * noise; // darken, add sensor noise
      const o = (y * w + x) * 4;
      rgba[o] = rgba[o + 1] = rgba[o + 2] = v;
      rgba[o + 3] = 255;
    }
  }
  return { rgba, w, h: height };
}

function readerFor() {
  const reader = new Z.MultiFormatReader();
  reader.setHints(new Map([[Z.DecodeHintType.POSSIBLE_FORMATS, [Z.BarcodeFormat.EAN_13]], [Z.DecodeHintType.TRY_HARDER, true]]));
  return reader;
}

test('the generator itself produces readable barcodes', () => {
  const { rgba, w, h } = ean13Image('9782070612758');
  const { lum } = stretchLuminance(rgba);
  assert.equal(decodeLuminance(Z, readerFor(), lum, w, h), '9782070612758');
});

test('a dim, flat, noisy image is read after the contrast stretch', () => {
  const img = ean13Image('9782253098058', { dark: 0.28, contrast: 0.35, noise: 6 });
  const { lum, mean } = stretchLuminance(img.rgba);
  assert.ok(mean < 70, `the test image must be dark (mean ${mean})`);
  // Without the stretch ZXing finds nothing in this image: that is the gain being tested.
  const raw = new Uint8ClampedArray(img.w * img.h);
  for (let i = 0; i < raw.length; i++) raw[i] = img.rgba[i * 4];
  assert.equal(decodeLuminance(Z, readerFor(), raw, img.w, img.h), '');
  assert.equal(decodeLuminance(Z, readerFor(), lum, img.w, img.h), '9782253098058');
});

test('stretchLuminance reports brightness and keeps a flat image untouched', () => {
  const flat = new Uint8ClampedArray(4 * 100).fill(100);
  const { lum, mean } = stretchLuminance(flat);
  assert.equal(Math.round(mean), 100);
  assert.equal(lum[0], 100);
});
