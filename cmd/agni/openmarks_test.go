package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// agni open keeps a project's marks in a folder of the user's own, so they survive a restart with
// no flag (agni issue 1594). Two projects of one name elsewhere on the disk get two folders.
func TestOpenKeepsEachProjectsMarksInAUserFolder(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	a, err := defaultMarksDir("/work/one/cross-probe")
	if err != nil {
		t.Fatal(err)
	}
	again, _ := defaultMarksDir("/work/one/cross-probe/")
	b, _ := defaultMarksDir("/work/two/cross-probe")
	if !strings.HasPrefix(a, filepath.Join(state, "agni", "marks")+string(filepath.Separator)) {
		t.Errorf("marks folder %s is not under %s/agni/marks", a, state)
	}
	if a != again || a == b {
		t.Errorf("folders %s, %s and %s: want one per project root, the same each run", a, again, b)
	}
}

func TestAMarksFolderKeepsMarksWithNoStore(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "marks")
	ms, err := markStoreFor(viewerOpts{marksDir: dir})
	if err != nil || ms == nil {
		t.Fatalf("markStoreFor a marks folder gave %v, %v; want a store", ms, err)
	}
	ctx := context.Background()
	key := service.SeriesKey("mount://probe#jetson-cut")
	m, err := ms.Create(ctx, key, &webapi.Mark{Note: "suspect"})
	if err != nil {
		t.Fatal(err)
	}
	reopened, _ := markStoreFor(viewerOpts{marksDir: dir})
	list, err := reopened.List(ctx, key)
	if err != nil || len(list) != 1 || list[0].GetName() != m.GetName() {
		t.Errorf("after reopening the folder it lists %v, %v; want the one mark", list, err)
	}
	if none, _ := markStoreFor(viewerOpts{}); none != nil {
		t.Errorf("with no store and no folder, marks are kept in %v; want nowhere", none)
	}
}
