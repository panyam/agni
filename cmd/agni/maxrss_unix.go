//go:build unix

package main

import (
	"runtime"
	"syscall"
)

// maxRSS is the most resident memory the process has held since it started, as the OS counts it,
// or 0 when the OS will not say. A pod's memory limit is measured against this number.
func maxRSS() int64 {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) != nil {
		return 0
	}
	// Darwin and the BSDs count bytes, and Linux counts kilobytes.
	if runtime.GOOS == "linux" {
		return int64(ru.Maxrss) << 10
	}
	return int64(ru.Maxrss)
}
