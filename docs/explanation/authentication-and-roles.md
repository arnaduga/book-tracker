# Authentication and roles

## Why delegate sign-in

The application stores no passwords. People already have an identity at the household's provider (pocket-id), so the
application redirects there and trusts the signed answer. This also means passkeys and any future multi-factor setup
come for free, and removing someone's access is done in one place.

The flow is OpenID Connect's authorization code flow with PKCE. The application is a **Confidential** client: its
server holds a secret, which is the more robust option when a server is involved. State and nonce protect against
forged and replayed callbacks, and the ID token's signature is checked against the provider's published keys.

## Sessions

After sign-in the application issues its own session: a random token in an HttpOnly, SameSite=Lax cookie (Secure over
HTTPS). Only a hash of the token is stored, so a copy of the database cannot be used to impersonate anyone. A session
lasts 30 days. The provider is contacted only at sign-in, which is why changes there (a removed group, a renamed
user) apply at the next sign-in rather than instantly. For administrator actions the rule is stricter: a session
older than 24 hours is refused with `admin_reauth`, so a demoted administrator loses the rights within a day and
anyone else simply signs out and in again.

Over HTTPS the cookie is named `__Host-session` (the browser then refuses any copy set by a sibling subdomain), and
requests that change data are refused when the browser says they come from another origin (CSRF protection).

A person is recognized by the provider's stable `sub`, not by name or email, so renaming them at the provider does not
create a second account. The display name is taken from the first available of `display_name`, `name`,
`preferred_username`, `given_name`, or the local part of the email, and refreshed at each sign-in.

## Roles

There are two: reader and administrator. The role is not edited inside the application. It comes from membership in a
provider group (`BT_ADMIN_GROUP`) and is recomputed at every sign-in.

The reasons:

- **One place to manage people.** Granting or removing the role is the same gesture as everything else about access.
- **No bootstrap problem.** There is no "first user becomes admin" rule and no hidden default account.
- **No drift.** The application cannot disagree with the provider about who is an administrator for longer than a
  session.

The cost is that the role needs the `groups` claim to be exposed by the provider and the group's name to be configured
exactly. See [Make someone an administrator](../how-to/make-someone-administrator.md).

## What administrators can do

Administrators manage the shared material, not people's identities: they can correct or delete any reader's reads, delete
catalog books that nobody has read, merge duplicates, and remove a user. They can also see reads of readers who keep them
private, because correcting data requires seeing it; the settings page tells readers so.

## The development login

`BT_DEV_LOGIN=1` adds a route that creates and signs in any named user, and gives administrator rights to the one named
`admin`. It exists so that the application can be tried and tested with no provider. It is off by default and logs a
warning when on; it must never be enabled where others can reach the application.
