// Package sampletest helps a test that reads the sample corpus under tools/samples.
package sampletest

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// RemoteOrSkip skips t when path, a file or folder the remote-boards set fetches, is absent on
// Windows. The Windows CI job doesn't fetch that set: its 235 downloads from the publishers' repos
// ran past the job's timeout (agni issue 2585). Elsewhere it does nothing, so the caller's own check
// still fails a corpus that should be there, rather than reading its absence as a pass.
func RemoteOrSkip(t testing.TB, path string) {
	t.Helper()
	remoteOrSkip(t, path, runtime.GOOS)
}

func remoteOrSkip(t testing.TB, path, goos string) {
	t.Helper()
	if goos != "windows" {
		return
	}
	if _, err := os.Stat(path); err == nil {
		return
	}
	t.Skipf("%s comes from the remote-boards set, which the Windows job doesn't fetch (agni issue 2585)", filepath.ToSlash(path))
}
