# Configuration reference

The application is configured with environment variables only. Locally they come from the git-ignored `.env` file
(loaded by `make run`, template in `.env.example`); in Kubernetes from the ConfigMap and Secret in
`deploy/k8s/book-tracker.yaml`.

## Server

| Variable | Default | Description |
| --- | --- | --- |
| `BT_ADDR` | `:8080` | Listen address. |
| `BT_DATA_DIR` | `./data` | Folder holding `book-tracker.db` and `covers/`. Created at startup. `/data` in the image. |
| `BT_WEB_DIR` | unset | Serve the front-end from this folder instead of the files embedded in the binary. Development only (`make run` sets `./web/static`). |
| `BT_PUBLIC_URL` | unset | Public address of the application, for example `https://books.example.org`. Used to build the OIDC redirect URL. When it starts with `https://`, session cookies are `Secure`. |
| `BT_SECURE_COOKIES` | unset | `1` forces `Secure` cookies even when `BT_PUBLIC_URL` is not https. |
| `BT_TLS_CERT`, `BT_TLS_KEY` | unset | Paths of a certificate and key: serve HTTPS directly. Both or neither; see [Use local HTTPS](../how-to/use-local-https.md). |

## Sign-in

| Variable | Default | Description |
| --- | --- | --- |
| `BT_OIDC_ISSUER` | unset | Issuer URL of the OpenID Connect provider, for example `https://id.example.org`. |
| `BT_OIDC_CLIENT_ID` | unset | Client id registered at the provider. |
| `BT_OIDC_CLIENT_SECRET` | unset | Client secret (Confidential client). |
| `BT_ADMIN_GROUP` | unset | Name of the provider group whose members are administrators. Case-sensitive. Empty: nobody is an administrator. |
| `BT_DEV_LOGIN` | unset | `1` enables the passwordless development login (`/auth/dev`). Never in production: the program refuses to start with it when `BT_PUBLIC_URL` is https. |

OIDC is enabled as soon as one of `BT_OIDC_ISSUER`, `BT_OIDC_CLIENT_ID` or `BT_OIDC_CLIENT_SECRET` is set. It then
requires `BT_OIDC_ISSUER`, `BT_OIDC_CLIENT_ID` and `BT_PUBLIC_URL`; a missing one is a fatal error at startup. The
client secret is optional (a Public client with PKCE needs none). With none of the three set, only the development
login can be used.

Requested scopes: `openid profile email groups`. Accepted ID token signature algorithms: RS256, PS256, ES256, ES384.
Redirect URL: `<BT_PUBLIC_URL>/auth/callback`.

## Metadata sources

| Variable | Default | Description |
| --- | --- | --- |
| `GOOGLE_BOOKS_API_KEY` | unset | Google Books API key. Without it the Google source is skipped. |
| `BT_GOOGLE_BOOKS_API_KEY` | unset | Same, and wins over the previous one when both are set. |

## Fixed limits (not configurable)

| Limit | Value |
| --- | --- |
| Session lifetime | 30 days |
| JSON request body | 64 KiB |
| Cover image | 5 MiB; JPEG, PNG or WebP |
| Cover download hosts | `openlibrary.org`, `archive.org`, `books.google.com`, `googleusercontent.com`, `gstatic.com`; https only |
| Time allowed to each lookup source | 8 seconds |
| Catalog search results | 30 |

## Version

The version is not an environment variable: it is the content of the `VERSION` file, injected at build time. See
[Versioning and releases](versioning-and-releases.md).
