// Package version holds the application version.
//
// The single source of truth is the VERSION file at the repository root (Semantic Versioning, "-dev" suffix between
// releases). The Makefile and the Dockerfile inject it at build time:
//
//	-ldflags "-X github.com/arnaud/book-tracker/internal/version.Version=$(cat VERSION)"
//
// The commit comes from the same mechanism (Commit), or from the build information Go stamps into binaries built
// inside a git checkout.
package version

import "runtime/debug"

// Version is the application version; "dev" when the binary was built without the VERSION file.
var Version = "dev"

// Commit is the git commit the binary was built from, when known.
var Commit = ""

// CommitShort returns the first 7 characters of the commit, or "".
func CommitShort() string {
	c := Commit
	if c == "" {
		if info, ok := debug.ReadBuildInfo(); ok {
			for _, s := range info.Settings {
				if s.Key == "vcs.revision" {
					c = s.Value
				}
			}
		}
	}
	if len(c) > 7 {
		c = c[:7]
	}
	return c
}

// String is the version with the commit when there is one, for logs: "0.1.0 (a1b2c3d)".
func String() string {
	if c := CommitShort(); c != "" {
		return Version + " (" + c + ")"
	}
	return Version
}
