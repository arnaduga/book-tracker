// Registers the service worker (a separate file because the CSP forbids inline scripts).
if ('serviceWorker' in navigator) addEventListener('load', function () { navigator.serviceWorker.register('/sw.js').catch(function () {}); });
