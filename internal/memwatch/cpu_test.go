package memwatch

import (
	"runtime"
	"testing"
	"time"
)

// CPU grows while the process works, so a diagnostics interval can say what its requests cost.
func TestCPUGrowsWhileTheProcessWorks(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" && runtime.GOOS != "windows" {
		t.Skip("no process CPU time on " + runtime.GOOS)
	}
	// Windows charges a process's CPU in clock ticks of about 15.6 ms, so a test binary that has
	// just started may read 0. The growth below is what a diagnostics interval relies on.
	before := CPU()
	if before < 0 {
		t.Fatalf("CPU() = %v at the start, want no less than 0", before)
	}
	n := 0
	for start := time.Now(); time.Since(start) < 200*time.Millisecond; {
		n++
	}
	if after := CPU(); after-before < 50*time.Millisecond {
		t.Errorf("CPU grew by %v over 200 ms of busy work (%d spins), want at least 50 ms", after-before, n)
	}
}
