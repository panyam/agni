//go:build !unix && !windows

package memwatch

import "time"

// CPU is 0 where the platform gives no process CPU time, as in the browser engine.
func CPU() time.Duration { return 0 }
