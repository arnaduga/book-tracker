// Package booktracker holds files from the repository root that the binary embeds.
package booktracker

import _ "embed"

// Changelog is CHANGELOG.md, shown to users from the version in the page footer.
//
//go:embed CHANGELOG.md
var Changelog string
