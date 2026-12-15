package sampletest

import (
	"path/filepath"
	"testing"
)

// A missing remote sample skips on Windows alone. A present one never skips, and on any other OS the
// caller goes on to its own check, which fails a missing corpus.
func TestRemoteOrSkipSkipsOnlyAMissingSampleOnWindows(t *testing.T) {
	present := t.TempDir()
	missing := filepath.Join(present, "absent")
	cases := []struct {
		name, path, goos string
		skips            bool
	}{
		{"windows, missing", missing, "windows", true},
		{"windows, present", present, "windows", false},
		{"linux, missing", missing, "linux", false},
	}
	for _, c := range cases {
		reached := false
		t.Run(c.name, func(t *testing.T) {
			remoteOrSkip(t, c.path, c.goos)
			reached = true
		})
		if reached == c.skips {
			t.Errorf("%s: skipped %v, want %v", c.name, !reached, c.skips)
		}
	}
	if len(cases) != 3 {
		t.Fatalf("ran %d cases, want 3", len(cases))
	}
}
