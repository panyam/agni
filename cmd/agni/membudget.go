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
