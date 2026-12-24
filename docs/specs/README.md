# Book tracker: specifications

These files are the source of truth for what the application does and why. They were written from the product
discussions with the owner and must be updated together with the code.

| File | Content |
| --- | --- |
| [01-functional.md](01-functional.md) | What the app does: users, features, rules, non-goals |
| [02-ui.md](02-ui.md) | Navigation, pages, interaction rules, design system constraints |
| [03-technical.md](03-technical.md) | Stack, data model, API, authentication, configuration, deployment |
| [04-decisions.md](04-decisions.md) | Dated decision log (including what was decided *against*) |
| [05-status.md](05-status.md) | What is done, what was verified how, what is open |

Other documents: [`../how-to/connect-pocket-id.md`](../how-to/connect-pocket-id.md) (identity provider client),
[`../how-to/use-local-https.md`](../how-to/use-local-https.md) (HTTPS for local phone tests), [`../../README.md`](../../README.md) (overview), and the [Diátaxis documentation index](../README.md).

Every change is also recorded in [`../../CHANGELOG.md`](../../CHANGELOG.md) (detailed and technical, Keep a Changelog
format, under "Unreleased" until a version is cut), and every user-visible one in
[`../../WHATS_NEW.md`](../../WHATS_NEW.md) (short and plain-language, shown in the app).

Conventions: documentation, code comments and prompts are written in English; the user interface is translated
(French and English only). Dates are ISO 8601.
