# Status

Last updated: 2026-12-24.

## Done

Reads and catalog; ISBN lookup (BnF, Open Library; Google Books coded); covers (download and upload); camera scan
code; statistics with charts; readers and privacy switch; settings (language, theme, privacy); French/English UI;
OIDC sign-in with pocket-id (works locally with the real provider); administrator role from groups and the
Administration page (users, user reads, catalog delete/merge); Dockerfile and Kubernetes manifest (without Ingress);
PWA files; busy overlay; Library rename and menu order; Diátaxis documentation; application version, footer and
changelog dialog.

## Verification level

| Area | Verified how |
| --- | --- |
| Go logic, API, admin rights, OIDC | automated tests (`make test`) |
| UI flows | manual, in Chrome, on a scratch server with scratch data |
| Real pocket-id sign-in | by the owner, locally |
| Admin group from the real pocket-id | **not yet**: tested with a fake provider only |
| Google Books provider | **not yet** against the real API (fixture only) |
| Camera scan, PWA install, mobile layout | **not yet** on a real phone (HTTPS postponed); decoders tested on a generated barcode |
| Docker image | built and smoke-tested read-only locally |
| Kubernetes manifest | YAML parsed only; never applied |

## Open items

1. **Deployment**: public URL, image registry and ingress controller are needed to write the Ingress and the final
   ConfigMap values; the pocket-id callback URL for the final address must be added.
2. Confirm in pocket-id that the `groups` claim carries `books-tracker-admin` (the app logs the configured admin group
   at startup; the menu "Administration" must appear for an admin).
3. Test Google Books with the real key.
4. Real phone tests (camera, install) once HTTPS is back on the table (`docs/how-to/use-local-https.md`).
5. Admin ideas not decided: general settings, audit log, adding a read for a user, orphaned cover clean-up,
   blocking a user.
6. Unchecked UI details: sidebar at the largest sizes in light theme, edit-book form beyond the cover.
