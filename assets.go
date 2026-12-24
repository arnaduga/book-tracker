// Package booktracker holds files from the repository root that the binary embeds.
package booktracker

import _ "embed"

// WhatsNew is WHATS_NEW.md, the short, user-friendly release notes shown from the version in the page footer.
// The detailed technical history stays in CHANGELOG.md, which is not embedded.
//
//go:embed WHATS_NEW.md
var WhatsNew string
