package wasmengine

import (
	"context"
	"errors"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"
)

func TestAppBaseIsEverythingBeforeTheStaticFolder(t *testing.T) {
	for in, want := range map[string]string{
		"http://127.0.0.1:8080/static/agni-worker.js":             "http://127.0.0.1:8080/",
		"https://example.org/agni/demo/static/agni-worker.js":     "https://example.org/agni/demo/",
		"https://example.org/agni/static/x/static/agni-worker.js": "https://example.org/agni/static/x/",
		"blob:https://example.org/1234":                           "",
	} {
		if got := AppBase(in); got != want {
			t.Errorf("AppBase(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSpecsPathEscapesEachSegment(t *testing.T) {
	if got := SpecsPath(mounts.URI{Mount: "tut", Path: "lib/my params"}); got != "specs/tut/lib/my%20params.json" {
		t.Errorf("SpecsPath = %q", got)
	}
}

// TestAFolderTheHostHasNoSnapshotOfIsLeftOutAndNoted covers a dropped zip, whose folder no host
// serves, and a service URL, which a page is never handed. Both are left out by name, and neither
// fails the run.
func TestAFolderTheHostHasNoSnapshotOfIsLeftOutAndNoted(t *testing.T) {
	open := snapshotDatasheets(func(context.Context, mounts.URI) ([]byte, error) { return nil, ErrNoSpecs })
	var noted []string
	p, err := open(context.Background(), "projects/p", []string{"mount://local/drop/params", "https://ds.example.org"}, func(u string) { noted = append(noted, u) })
	if err != nil || p != nil {
		t.Fatalf("got %v, %v; want no provider and no error", p, err)
	}
	if len(noted) != 2 {
		t.Errorf("noted %v, want both sources", noted)
	}

	broken := snapshotDatasheets(func(context.Context, mounts.URI) ([]byte, error) { return nil, errors.New("offline") })
	if _, err := broken(context.Background(), "projects/p", []string{"mount://tut/params"}, func(string) {}); err == nil {
		t.Error("a snapshot the host failed to serve was taken as no datasheets, which reads as a clean design (C24)")
	}
}
