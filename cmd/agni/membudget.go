package main

import (
	"math"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
)

// The design cache's byte budget by default is a share of the memory the process may use (agni issue
// 1972), so a server's kept reads grow with its container rather than with the designs people open.
// The rest is left for the requests themselves, which hold a model's fact base and a check's
// verdicts on top of what the cache keeps.
const designCacheShare = 2

// cgroupLimitFiles name the memory limit under cgroup v2 and v1, the first that reads wins.
var cgroupLimitFiles = []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"}

// memoryLimit is the memory the process may use: GOMEMLIMIT when set, else the container's cgroup
// limit, else 0 for none known. A cgroup v1 file with no limit holds a number near 2^63, which counts
// as none.
func memoryLimit() int64 {
	if l := debug.SetMemoryLimit(-1); l > 0 && l < math.MaxInt64 {
		return l
	}
	return cgroupLimit()
}

// cgroupLimit is the container's memory limit, or 0 for none known.
func cgroupLimit() int64 {
	for _, f := range cgroupLimitFiles {
		b, err := os.ReadFile(f) // #nosec G304 -- a fixed cgroup path
		if err != nil {
			continue
		}
		v := strings.TrimSpace(string(b))
		if v == "max" {
			return 0
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n <= 0 || n >= 1<<62 {
			return 0
		}
		return n
	}
	return 0
}

// designCacheBytes is the budget --design-cache-bytes asks for. A negative value takes the default,
// a share of memoryLimit, and 0 bounds nothing. With no limit known the default bounds nothing too,
// as the cache did before it had a budget.
func designCacheBytes(flag int64) int64 {
	if flag >= 0 {
		return flag
	}
	return memoryLimit() / designCacheShare
}

// The collector's limit sits below the container's, so memory the Go heap does not count, such as
// goroutine stacks and what the runtime has not yet returned, still fits (agni issue 2195).
const (
	gcLimitPercent = 90
	gcMinHeadroom  = 64 << 20
)

// setGCLimit tells the Go collector the container's memory limit, less headroom, and returns the
// limit it set. Go otherwise collects only when the heap doubles over what is live. A server's peak
// then ran three times its live heap, past a pod's limit the collector never knew of. With GOMEMLIMIT
// set, or no container limit, it sets nothing and returns 0.
func setGCLimit() int64 {
	if l := debug.SetMemoryLimit(-1); l > 0 && l < math.MaxInt64 {
		return 0
	}
	lim := cgroupLimit()
	set := min(lim*gcLimitPercent/100, lim-gcMinHeadroom)
	if set <= 0 {
		return 0
	}
	debug.SetMemoryLimit(set)
	return set
}
