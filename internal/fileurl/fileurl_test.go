package fileurl

import "testing"

// A Windows path's URL puts the drive after the third slash, and reading it back gives the drive
// path. A Unix path reads back unchanged, on Windows too, and a relative path stays relative both
// ways (agni issue 2585).
func TestADrivePathRoundTripsThroughItsURL(t *testing.T) {
	writes := map[string]string{
		"C:/Users/agni/params": "file:///C:/Users/agni/params",
		"/srv/agni":            "file:///srv/agni",
		"../../params":         "file://../../params",
	}
	for p, want := range writes {
		if got := fromSlash(p); got != want {
			t.Errorf("fromSlash(%q) = %q, want %q", p, got, want)
		}
	}
	reads := []struct{ rest, goos, want string }{
		{"/C:/Users/agni/params", "windows", "C:/Users/agni/params"},
		{"/d:/a", "windows", "d:/a"},
		{"/srv/agni", "windows", "/srv/agni"},
		{"./params", "windows", "./params"},
		{"/C:/Users/agni/params", "linux", "/C:/Users/agni/params"},
		{"/srv/agni", "linux", "/srv/agni"},
	}
	for _, r := range reads {
		if got := pathFor(r.rest, r.goos); got != r.want {
			t.Errorf("pathFor(%q, %s) = %q, want %q", r.rest, r.goos, got, r.want)
		}
	}
	if len(writes) != 3 || len(reads) != 6 {
		t.Fatalf("ran %d writes and %d reads, want 3 and 6", len(writes), len(reads))
	}
}
