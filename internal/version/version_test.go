package version

import (
	"runtime/debug"
	"testing"
)

// TestVersionIsNeverEmpty pins the one property callers depend on. A results document stamps this
// into its provenance unconditionally. An empty string would produce a document that looks complete
// and names no producer build. That is worse than a document that admits it does not know.
func TestVersionIsNeverEmpty(t *testing.T) {
	if Version() == "" {
		t.Error("Version() is empty; a document would then record a producer with no build identity")
	}
}

func buildInfo(mainVersion string, settings ...string) *debug.BuildInfo {
	info := &debug.BuildInfo{Main: debug.Module{Path: "github.com/panyam/agni", Version: mainVersion}}
	for i := 0; i+1 < len(settings); i += 2 {
		info.Settings = append(info.Settings, debug.BuildSetting{Key: settings[i], Value: settings[i+1]})
	}
	return info
}

const fullRev = "1055287546bc9805fd454adb498129133bbee7e4"

func TestFromBuildInfo(t *testing.T) {
	cases := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		// agni 2187: `make install` in a clean checkout at v0.15.14 reported the hash, so it never
		// downloaded the viewer.
		{"clean build at a release tag", buildInfo("v0.15.14", "vcs.revision", fullRev, "vcs.modified", "false"), "v0.15.14"},
		{"dirty tree at a release tag", buildInfo("v0.15.14+dirty", "vcs.revision", fullRev, "vcs.modified", "true"), "1055287546bc+dirty"},
		{"clean build past a tag", buildInfo("v0.15.15-0.20261201120000-1055287546bc", "vcs.revision", fullRev, "vcs.modified", "false"), "1055287546bc"},
		{"clean build with no tag", buildInfo("(devel)", "vcs.revision", fullRev, "vcs.modified", "false"), "1055287546bc"},
		{"proxy install", buildInfo("v0.15.14"), "v0.15.14"},
		{"local go run", buildInfo("(devel)"), "(devel)"},
		{"no module version", buildInfo(""), "unknown"},
	}
	for _, c := range cases {
		if got := fromBuildInfo(c.info, true); got != c.want {
			t.Errorf("%s: fromBuildInfo = %q, want %q", c.name, got, c.want)
		}
	}
	if got := fromBuildInfo(nil, false); got != "unknown" {
		t.Errorf("no build info: fromBuildInfo = %q, want %q", got, "unknown")
	}
}

func TestIsRelease(t *testing.T) {
	for v, want := range map[string]bool{
		"v0.15.14":                               true,
		"v1.0.0":                                 true,
		"v0.15.14+dirty":                         false,
		"v0.15.15-0.20261201120000-1055287546bc": false,
		"v0.15.14-rc1":                           false,
		"1055287546bc":                           false,
		"(devel)":                                false,
		"unknown":                                false,
	} {
		if got := IsRelease(v); got != want {
			t.Errorf("IsRelease(%q) = %v, want %v", v, got, want)
		}
	}
}
