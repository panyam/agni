package service

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// Backfill queues a design with no manifest, one with an entry still building or failed, one an
// earlier producer version made, and a board prepared before its class layer was a producer of its own,
// and leaves a current one alone (agni issues 2274, 2501).
func TestBackfillQueuesADesignWhoseManifestIsMissingOrStale(t *testing.T) {
	ctx := context.Background()
	manifests := NewMemoryManifests()
	put := func(name string, entries ...*webapi.PartsEntry) {
		t.Helper()
		if _, err := manifests.Put(ctx, name, &webapi.PartsManifest{Name: manifestName(name), Entries: entries}, ""); err != nil {
			t.Fatal(err)
		}
	}
	done := func(p partProducer) *webapi.PartsEntry {
		return &webapi.PartsEntry{Producer: p.name(), Version: p.version(), State: webapi.PartsState_PARTS_STATE_DONE}
	}
	put("designs/current", done(boardParts{}), done(sheetParts{}), done(boardClassParts{}))
	// A board prepared before its class layer was a producer of its own (agni issue 2501).
	put("designs/no-class-layer", done(boardParts{}), done(sheetParts{}))
	put("designs/no-parts")
	building := done(boardParts{})
	building.State = webapi.PartsState_PARTS_STATE_BUILDING
	put("designs/building", building)
	failed := done(sheetParts{})
	failed.State = webapi.PartsState_PARTS_STATE_FAILED
	put("designs/failed", failed)
	old := done(boardParts{})
	old.Version = "an earlier pack"
	put("designs/old", old, done(sheetParts{}))
	gone := &webapi.PartsEntry{Producer: "a producer this build lacks", State: webapi.PartsState_PARTS_STATE_FAILED}
	put("designs/dropped-producer", gone, done(boardParts{}), done(boardClassParts{}))

	listed := []string{"designs/current", "designs/never", "designs/no-parts", "designs/building", "designs/failed", "designs/old", "designs/dropped-producer", "designs/no-class-layer"}
	// A Preparer with no snapshot service fails each prepare it runs, which this test does not wait on.
	p := NewPreparer(ctx, nil, nil, nil, nil).WithManifests(manifests, nil)
	p.Close()
	queued, err := p.Backfill(ctx, func(context.Context) ([]string, error) { return listed, nil })
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"designs/never", "designs/building", "designs/failed", "designs/old", "designs/no-class-layer"}
	if !slices.Equal(queued, want) {
		t.Errorf("Backfill queued %v, want %v", queued, want)
	}
}
