package version

import "testing"

func TestString(t *testing.T) {
	oldV, oldC := Version, Commit
	defer func() { Version, Commit = oldV, oldC }()

	Version, Commit = "1.2.3", "0123456789abcdef"
	if got := String(); got != "1.2.3 (0123456)" {
		t.Errorf("String() = %q", got)
	}
	if got := CommitShort(); got != "0123456" {
		t.Errorf("CommitShort() = %q", got)
	}
}
