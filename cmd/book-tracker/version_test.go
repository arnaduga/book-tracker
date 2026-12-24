package main

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// semver is the official Semantic Versioning 2.0.0 expression.
var semver = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)

// TestVersionMatchesChangelog keeps the VERSION file, CHANGELOG.md and WHATS_NEW.md consistent:
// the version is valid SemVer, the changelog always has an Unreleased section, and a version without the "-dev"
// suffix (a release) has its own dated section.
func TestVersionMatchesChangelog(t *testing.T) {
	raw, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	version := strings.TrimSpace(string(raw))
	if !semver.MatchString(version) {
		t.Fatalf("VERSION %q is not a valid Semantic Version", version)
	}
	for _, name := range []string{"CHANGELOG.md", "WHATS_NEW.md"} {
		raw, err := os.ReadFile("../../" + name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(raw)
		if !strings.Contains(text, "## [Unreleased]") {
			t.Errorf("%s must keep an [Unreleased] section", name)
		}
		if !strings.HasSuffix(version, "-dev") {
			heading := regexp.MustCompile(`(?m)^## \[` + regexp.QuoteMeta(version) + `\] - \d{4}-\d{2}-\d{2}$`)
			if !heading.MatchString(text) {
				t.Errorf("VERSION %s is a release but %s has no \"## [%s] - YYYY-MM-DD\" section", version, name, version)
			}
		}
	}
}
