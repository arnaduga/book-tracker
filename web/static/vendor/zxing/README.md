# ZXing (vendored)

`zxing-library.min.js` is `@zxing/library` 0.21.3 (UMD build), unmodified, from
https://cdn.jsdelivr.net/npm/@zxing/library@0.21.3/umd/index.min.js. Licensed under Apache-2.0 (see `LICENSE`).

It is only loaded (lazily, by `js/scan.js`) when the browser has no native `BarcodeDetector`
(Safari, Firefox). To update: download the new UMD build, replace the file and bump the version here.
