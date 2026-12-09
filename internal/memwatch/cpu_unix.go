//go:build unix

package memwatch

import (
	"syscall"
	"time"
)

// CPU is the CPU time the process has used since it started, user and system together, as the OS
// counts it, or 0 when the OS will not say.
func CPU() time.Duration {
	var ru syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &ru) != nil {
		return 0
	}
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}
