// Package version holds the build identity of the binaries: the git
// commit and the build date/time (issue #35). Both are embedded at link
// time via
//
//	go build -ldflags "-X go-jv-1080/internal/version.Commit=<sha> -X go-jv-1080/internal/version.BuildTime=<ts>" ...
//
// (scripts/build.ps1 does exactly this). When the variables are left
// empty (plain `go build`), the commit and the commit time are read from
// the VCS build info that the go tool embeds automatically in a git
// checkout, so even a plain build carries the commit; only the build
// time then falls back to the commit time / "unknown".
package version

import (
	"fmt"
	"runtime/debug"
)

// Commit and BuildTime are set at link time with -ldflags -X; see
// scripts/build.ps1.
var (
	Commit    = ""
	BuildTime = ""
)

// CommitHash returns the embedded git commit (shortened), falling back
// to the VCS revision recorded by the go tool, or "unknown".
func CommitHash() string {
	if Commit != "" {
		return Commit
	}
	if rev, dirty := vcsSetting("vcs.revision"); rev != "" {
		if len(rev) > 12 {
			rev = rev[:12]
		}
		if dirty {
			rev += "-dirty"
		}
		return rev
	}
	return "unknown"
}

// BuiltAt returns the embedded build date/time (RFC 3339), falling back
// to the VCS commit time recorded by the go tool, or "unknown".
func BuiltAt() string {
	if BuildTime != "" {
		return BuildTime
	}
	if t, _ := vcsSetting("vcs.time"); t != "" {
		return t
	}
	return "unknown"
}

// String returns the one-line build identity shown by `jv1080-cli
// -version` and in the upper left corner of the GUI, e.g.
// "jv1080 00965db built 2026-12-21T18:46:00Z".
func String() string {
	return fmt.Sprintf("jv1080 %s built %s", CommitHash(), BuiltAt())
}

// vcsSetting returns the value of a build-info setting (e.g.
// "vcs.revision"); for "vcs.revision" the second return is the
// "vcs.modified" flag.
func vcsSetting(key string) (string, bool) {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return "", false
	}
	var value string
	dirty := false
	for _, s := range bi.Settings {
		switch s.Key {
		case key:
			value = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	return value, dirty
}
