# Make someone an administrator

Goal: give a reader access to the **Administration** page (users, their reads (view, edit, add), catalog clean-up).

Administrators are not stored in the application: the role comes from a **group in pocket-id** and is re-read at every
sign-in. See [Authentication and roles](../explanation/authentication-and-roles.md) for the reasoning.

## Prerequisites

- The application already signs in through pocket-id ([Connect pocket-id](connect-pocket-id.md)).
- Administrator rights in pocket-id.

## Steps

1. In pocket-id, create a user group for administrators, for example `books-tracker-admin`
   (**Administration > User Groups > Add**). Use the group's **name**, not its display label.
2. Add the people to it. Keep them in the regular users group too, so that they can sign in.
3. On the OIDC client of the application, make sure both groups are among the **allowed user groups**.
4. Tell the application which group is the admin group:

   - Locally, in `.env`: `BT_ADMIN_GROUP=books-tracker-admin`
   - In the cluster, in the ConfigMap (`BT_ADMIN_GROUP` in `deploy/k8s/book-tracker.yaml`), then restart the pod.

5. Restart the application so that it reads the setting.
6. Ask the person to **sign out and sign in again**. The role is only refreshed at sign-in.

## Check that it works

The person sees **Administration** at the bottom of the menu. At startup the log shows the configured group:

```text
OIDC sign-in enabled (issuer https://id.example.org, redirect .../auth/callback, admin group "books-tracker-admin")
```

## Remove the role

Remove the person from the group in pocket-id. They lose the role at their next sign-in (their current session keeps
it until then; sessions last up to 30 days, so ask them to sign out if it must be immediate).

## If the menu does not appear

- The name differs from `BT_ADMIN_GROUP`, which is case-sensitive.
- The person has not signed in again since being added to the group.
- The application was not restarted after the setting was added.
- The group is not exposed in the `groups` claim of the ID token: check it in pocket-id.
