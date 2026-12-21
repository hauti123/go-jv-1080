package version

import (
	"strings"
	"testing"
)

func TestStringUsesInjectedValues(t *testing.T) {
	oldCommit, oldBuild := Commit, BuildTime
	defer func() { Commit, BuildTime = oldCommit, oldBuild }()
	Commit = "abc1234"
	BuildTime = "2026-12-21T18:46:00Z"
	if got, want := String(), "jv1080 abc1234 built 2026-12-21T18:46:00Z"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestFallbacksAreNonEmpty(t *testing.T) {
	// Without -ldflags the values come from the VCS build info (or
	// "unknown" outside a git checkout); either way they must be
	// non-empty so the GUI/CLI always show something.
	if CommitHash() == "" {
		t.Error("CommitHash() is empty")
	}
	if BuiltAt() == "" {
		t.Error("BuiltAt() is empty")
	}
	if !strings.HasPrefix(String(), "jv1080 ") {
		t.Errorf("String() = %q, want prefix %q", String(), "jv1080 ")
	}
}
