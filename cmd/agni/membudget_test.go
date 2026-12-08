package main

import (
	"archive/zip"
	"bytes"
	"context"
	"math"
	"os"
	"path/filepath"
	"runtime/debug"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/mountset"
)

// The default budget is half of GOMEMLIMIT, a flag of 0 bounds nothing, and a flag's own value wins
// (agni issue 1972).
func TestTheDesignBudgetDefaultsToHalfTheMemoryLimit(t *testing.T) {
	old := debug.SetMemoryLimit(1 << 30)
	t.Cleanup(func() { debug.SetMemoryLimit(old) })
	if got := designCacheBytes(-1); got != 512<<20 {
		t.Errorf("under a 1 GB GOMEMLIMIT the default budget is %d; want 512 MB", got)
	}
	if got := designCacheBytes(0); got != 0 {
		t.Errorf("--design-cache-bytes 0 gave %d; want no bound", got)
	}
	if got := designCacheBytes(7 << 20); got != 7<<20 {
		t.Errorf("--design-cache-bytes 7MB gave %d", got)
	}
	debug.SetMemoryLimit(math.MaxInt64)
	if got, lim := designCacheBytes(-1), memoryLimit(); got != lim/designCacheShare {
		t.Errorf("with no GOMEMLIMIT the default is %d; want half the cgroup limit %d", got, lim)
	}
}

// With no GOMEMLIMIT, serve tells the collector the container's limit less headroom, and the design
// cache still takes half the whole limit (agni issue 2195). GOMEMLIMIT, or no container limit, leaves
// the collector as it was.
func TestServeSetsTheCollectorsLimitFromTheContainers(t *testing.T) {
	old := debug.SetMemoryLimit(-1)
	oldFiles := cgroupLimitFiles
	t.Cleanup(func() { debug.SetMemoryLimit(old); cgroupLimitFiles = oldFiles })
	cgroup := filepath.Join(t.TempDir(), "memory.max")
	cgroupLimitFiles = []string{cgroup}
	for _, tc := range []struct {
		name, file string
		gomemlimit int64
		want       int64
	}{
		{"a 2 GiB pod", "2147483648\n", 0, 2147483648 * 9 / 10},
		{"a 256 MiB pod keeps 64 MiB", "268435456\n", 0, 192 << 20},
		{"GOMEMLIMIT set", "2147483648\n", 1 << 30, 0},
		{"no container limit", "max\n", 0, 0},
	} {
		if err := os.WriteFile(cgroup, []byte(tc.file), 0o600); err != nil {
			t.Fatal(err)
		}
		before := int64(math.MaxInt64)
		if tc.gomemlimit > 0 {
			before = tc.gomemlimit
		}
		debug.SetMemoryLimit(before)
		cache := designCacheBytes(-1)
		if got := setGCLimit(); got != tc.want {
			t.Errorf("%s: set %d, want %d", tc.name, got, tc.want)
		}
		now := debug.SetMemoryLimit(-1)
		switch {
		case tc.want > 0 && now != tc.want:
			t.Errorf("%s: the collector's limit is %d, want %d", tc.name, now, tc.want)
		case tc.want == 0 && now != before:
			t.Errorf("%s: the collector's limit moved from %d to %d", tc.name, before, now)
		}
		if tc.want > 0 && cache != cgroupLimit()/designCacheShare {
			t.Errorf("%s: the cache took %d, want half the container's %d", tc.name, cache, cgroupLimit())
		}
	}
}

// A design's input counts its sibling sheets, a folder counts every file in it, and an archive's
// members count at their expanded size.
func TestInputBytesCountsWhatADesignReads(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, n int) {
		if err := os.WriteFile(filepath.Join(dir, name), bytes.Repeat([]byte("x"), n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("root.kicad_sch", 1000)
	write("power.kicad_sch", 300)
	write("README.md", 50)
	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	w, err := zw.Create("job/design.edn")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(bytes.Repeat([]byte("(net "), 20000)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "job.zip"), zb.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	l := &osLoader{mounts: tableOf([]mounts.Mount{mountset.Folder("m", dir)}), loader: newLoader()}
	ctx := context.Background()
	for _, tc := range []struct {
		path string
		want int64
	}{
		{"root.kicad_sch", 1300},
		{"job.zip", 100000},
		{".", 1350 + 100000},
	} {
		got, err := l.InputBytes(ctx, mounts.URI{Mount: "m", Path: tc.path})
		if err != nil || got != tc.want {
			t.Errorf("InputBytes(%s) = %d, %v; want %d", tc.path, got, err, tc.want)
		}
	}
}
