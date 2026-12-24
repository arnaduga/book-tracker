# Set up pocket-id for Book tracker

How to create the OIDC client that Book tracker signs in with. Written for pocket-id at `https://id.zgurl.fr`;
menu names may differ slightly between pocket-id versions.

## 1. Create the OIDC client

1. Sign in to pocket-id as an administrator.
2. Open **Administration → OIDC Clients** and click **Add OIDC Client**.
3. Fill in the form:

| Field | Value |
|---|---|
| Name | `Book tracker` |
| Callback URLs | `http://localhost:8080/auth/callback` (local tests) and, once known, `https://<app-url>/auth/callback` |
| Logout callback URLs | leave empty (the app signs out on its side only) |
| Client type | **Confidential** ("uses a client secret, for apps with a backend"). Book tracker has a backend that keeps the secret. Do not pick "Public": that one is for apps without a secret. |
| PKCE | the app always sends it, even with a secret; turn the option on if your version offers it |
| Re-authentication | off |
| Logo | optional |

4. Save. pocket-id shows the **Client ID** and **Client secret**. Copy the secret now: it may not be shown again
   (you can generate a new one later).

The callback URL must match exactly, including the scheme, the port and the `/auth/callback` path. Several
callback URLs can coexist, so the local one can stay.

## 2. Choose who may sign in

In the client's settings, look at **Allowed user groups**:

- Leave it empty to let every pocket-id user sign in. Fine for a private pocket-id instance.
- Or create a group (for example `readers`) under **User Groups**, add the people who may use the app, and select
  that group on the client. Everyone else is refused by pocket-id, and Book tracker shows "Sign-in was denied".

### Administrator group

Create a second group for administrators (this project uses `books-tracker-admin`) and add the admins to it **and** to
the users group. Select both groups as allowed groups on the client. Set `BT_ADMIN_GROUP=books-tracker-admin`
(`.env`, or the ConfigMap in the cluster). Use the group's *name*, not its display label; it is case-sensitive.
The app requests the `groups` scope itself; the role is refreshed at each sign-in.

Book tracker creates a reader automatically the first time someone signs in. The display name is taken from the
`name` claim, then `preferred_username`, then the email.

## 3. Configure Book tracker locally

Put the values in `.env` at the project root (it is git-ignored; never commit it and never paste the secret in a chat):

```sh
BT_OIDC_ISSUER=https://id.zgurl.fr
BT_OIDC_CLIENT_ID=<client id>
BT_OIDC_CLIENT_SECRET=<client secret>
BT_PUBLIC_URL=http://localhost:8080
```

Then run `make run` and open <http://localhost:8080>. The login page shows **Sign in with pocket-id**
(next to the development login, which only exists locally).

## 4. Configure the cluster

1. Edit `deploy/k8s/book-tracker.yaml`: set `BT_PUBLIC_URL` (the final HTTPS address) and `BT_OIDC_CLIENT_ID`.
   `BT_OIDC_ISSUER` is already `https://id.zgurl.fr`.
2. Add the final callback URL to the pocket-id client if you have not yet (step 1).
3. Put the secret in a Kubernetes Secret, not in the manifest:

```sh
kubectl -n book-tracker create secret generic book-tracker \
  --from-literal=BT_OIDC_CLIENT_SECRET='<client secret>' \
  --from-literal=GOOGLE_BOOKS_API_KEY='<books api key>'
```

Do not set `BT_DEV_LOGIN` in the cluster.

## Troubleshooting

| Symptom | Likely cause |
|---|---|
| pocket-id says "invalid redirect URI" | The callback URL on the client differs from `BT_PUBLIC_URL` + `/auth/callback` (scheme, host, port or trailing slash). |
| "The identity service is unreachable" | The app cannot reach `BT_OIDC_ISSUER` (DNS or network from the pod). Check the pod logs for `oidc discovery`. |
| "Sign-in failed" right after pocket-id | Wrong client secret, or the client is Public while a secret is configured (or Confidential while none is set). The pod logs show the exact reason (`code exchange`, `invalid ID token`). |
| "Sign-in was denied" | The user is not in an allowed group, or declined the consent screen. |
| Signed in but the session is lost on every request | `BT_PUBLIC_URL` is `https://` (cookies are `Secure`) but you browse over plain HTTP. Use the same scheme everywhere. |
| No "Sign in with pocket-id" button | `BT_OIDC_ISSUER`, `BT_OIDC_CLIENT_ID` or `BT_PUBLIC_URL` is missing; the app refuses to start with a partial configuration, so check the startup log line `OIDC sign-in enabled`. |

## What the app asks pocket-id for

Scopes `openid profile email`, response type `code`, PKCE method `S256`, plus a `state` bound to the browser by
a cookie and a `nonce` checked in the ID token. Nothing else is stored from the provider besides the `sub`,
the display name and the email.
