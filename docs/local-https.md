# Test the camera scan on a phone (local HTTPS)

Browsers only give the camera to secure origins: `https://...` or `http://localhost`. A phone opening
`http://192.168.x.x:8080` is refused, so the scan button cannot work there. The app can serve HTTPS itself
for local tests, using a development certificate.

## 1. Pick an address and make a certificate

You need a stable name or IP for the Mac. Find the IP with `ipconfig getifaddr en0` (reserve it on your router
so that it does not change).

Install [mkcert](https://github.com/FiloSottile/mkcert) (a local certificate authority for development):

```sh
brew install mkcert
mkcert -install                       # trusts the local CA on this Mac
mkdir -p .certs                       # git-ignored
mkcert -cert-file .certs/dev.pem -key-file .certs/dev-key.pem localhost 127.0.0.1 <mac-ip>
```

## 2. Let the phone trust the local CA

The phone must trust the mkcert CA, otherwise it shows a certificate warning (and some features stay blocked).
Find the CA file with `mkcert -CAROOT` (file `rootCA.pem`) and send it to the phone (AirDrop, email to yourself).

- **iPhone:** open the file, install the profile (Settings > General > VPN & Device Management), then enable it in
  Settings > General > About > Certificate Trust Settings.
- **Android:** Settings > Security > Encryption & credentials > Install a certificate > CA certificate.

Keep `rootCA-key.pem` on the Mac only. Remove the CA from the phone when you no longer need it.

## 3. Run the app over HTTPS

Add to `.env`:

```sh
BT_TLS_CERT=.certs/dev.pem
BT_TLS_KEY=.certs/dev-key.pem
BT_ADDR=:8443
BT_PUBLIC_URL=https://<mac-ip>:8443
```

`make run` listens on `:8080` unless `.env` sets `BT_ADDR`. The app then answers HTTPS only on that port, so
`http://localhost:8080` stops working while the certificate is configured (use `https://localhost:8443`).

In pocket-id, add `https://<mac-ip>:<port>/auth/callback` to the client's callback URLs. Then open
`https://<mac-ip>:<port>` on the phone. Cookies are `Secure` automatically when `BT_PUBLIC_URL` starts with `https://`.

## Alternatives

- **Android only, quick and dirty:** in Chrome open `chrome://flags/#unsafely-treat-insecure-origin-as-secure`,
  add `http://<mac-ip>:8080`, enable the flag and relaunch. No certificate needed.
- **No phone setup at all:** deploy to the cluster behind its HTTPS ingress and test there.
- Never set `BT_TLS_CERT` in the cluster: TLS is terminated by the ingress.
