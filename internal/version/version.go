// Package version reports the engine build's identity, so an artifact the engine writes can name
// what produced it.
//
// A check-result document outlives the run that made it (WS3-103), and a report read weeks later
// is only interpretable once you know which build produced it.
package version

import (
	"regexp"
	"runtime/debug"
	"sync"
)

// stamped is the release identity a distribution build sets, e.g.
//
//	go build -ldflags "-X github.com/panyam/agni/internal/version.stamped=v0.4.1"
//
// It wins over the VCS metadata below.
var stamped string

var resolve = sync.OnceValue(func() string {
	if stamped != "" {
		return stamped
	}
	info, ok := debug.ReadBuildInfo()
	return fromBuildInfo(info, ok)
})

// fromBuildInfo names a build from what Go recorded in it, for a binary nobody stamped.
func fromBuildInfo(info *debug.BuildInfo, ok bool) string {
	if !ok || info == nil {
		return "unknown"
	}
	var rev string
	var dirty bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if rev == "" {
		// A `go run` build, or a module consumed as a dependency, where the module version is the
		// only identity available ("(devel)" for a local build).
		if v := info.Main.Version; v != "" {
			return v
		}
		return "unknown"
	}
	if !dirty && IsRelease(info.Main.Version) {
		// Go stamps the tag into Main.Version for a clean checkout sitting on it (agni 2187). The
		// tag names that commit, and a caller fetching release assets needs the tag.
		return info.Main.Version
	}
	if len(rev) > 12 {
		rev = rev[:12]
	}
	if dirty {
		// An uncommitted tree is not a reproducible build, so a bare commit would be wrong provenance.
		return rev + "+dirty"
	}
	return rev
}

// Version returns the engine build identity. A distribution build returns the release it was stamped
// with. A clean build at a release tag returns that tag. Any other build with VCS metadata returns
// the 12-character revision, suffixed "+dirty" when the tree had uncommitted changes. A build with no
// VCS metadata returns the module version, else "unknown". It never returns the empty string, so a caller writing provenance
// always has something to write. Resolved once and cached.
func Version() string { return resolve() }

// releaseTag matches the only version shape an agni release has. A pseudo-version
// (v0.15.15-0.20261201-abc123) or a dirty tagged build (v0.15.14+dirty) never matches.
var releaseTag = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

// IsRelease reports whether v names a published release, so a caller may fetch that release's
// assets. Version returns such a string for a stamped release build, a clean build at a release
// tag, and a `go install ...@vX.Y.Z` binary.
func IsRelease(v string) bool { return releaseTag.MatchString(v) }
