package storeurl

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// UploadsCacheUse reports what a bucket --uploads' local copies hold, the bound the sweep trims
// them to, and the volume's free space, and has nothing to report for a folder --uploads (agni
// issue 2305).
func TestUploadsCacheUseReportsTheCopiesAndTheirBound(t *testing.T) {
	cache := t.TempDir()
	blob := filepath.Join(cache, "blobs", "sha256", "ab", "cdef")
	if err := os.MkdirAll(filepath.Dir(blob), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blob, make([]byte, 1234), 0o600); err != nil {
		t.Fatal(err)
	}
	dir, held, max, free, err := UploadsCacheUse("s3://bucket/agni", WithUploadsCache(cache), WithUploadsCacheMax(5000))
	if err != nil {
		t.Fatal(err)
	}
	if dir != cache || held != 1234 || max != 5000 {
		t.Errorf("UploadsCacheUse = %s, %d held, %d max; want %s, 1234 and 5000", dir, held, max, cache)
	}
	if free <= 0 {
		t.Errorf("free = %d; want the volume's free bytes", free)
	}
	if _, _, half, f, _ := UploadsCacheUse("s3://bucket/agni", WithUploadsCache(cache)); half < (f+1234)/2-(1<<20) || half > (f+1234)/2+(1<<20) {
		t.Errorf("the default bound is %d; want about half the copies plus the free space, %d", half, (f+1234)/2)
	}
	if _, _, none, _, _ := UploadsCacheUse("s3://bucket/agni", WithUploadsCache(cache), WithUploadsCacheMax(0)); none != 0 {
		t.Errorf("--uploads-cache-max-bytes 0 gives a bound of %d; want none", none)
	}
	if _, _, _, _, err := UploadsCacheUse("file:///srv/agni/files"); !errors.Is(err, ErrNotChecked) {
		t.Errorf("a folder --uploads gives %v; want ErrNotChecked", err)
	}
}
