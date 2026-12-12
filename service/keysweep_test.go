package service

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// The sweep deletes a board key's record once its stored design is gone, and keeps one for a design
// that still exists or that a mounted folder holds, which the store can't see go (agni issue 2395).
func TestTheKeySweepDropsRecordsOfDeletedDesigns(t *testing.T) {
	ctx := context.Background()
	s := NewMemSnapshotStore()
	for name, design := range map[string]string{
		keySnapshotName("geometry", "gone"): "designs/old",
		keySnapshotName("geometry", "live"): "designs/gw",
		keySnapshotName("keys", "mounted"):  "",
		"snapshots/d-1234":                  "designs/old",
	} {
		def := &webapi.Snapshot{Design: design}
		if design == "" {
			def.Uri = "mount://boards/gw/gw.edn"
		}
		if err := s.Put(ctx, name, def); err != nil {
			t.Fatal(err)
		}
	}
	stored := func(_ context.Context, name string) (bool, error) { return name == "designs/gw", nil }
	n, err := SweepKeySnapshots(ctx, s, stored)
	if err != nil || n != 1 {
		t.Fatalf("SweepKeySnapshots = %d, %v; want 1 swept", n, err)
	}
	left, _ := s.List(ctx, "snapshots/")
	slices.Sort(left)
	want := []string{"snapshots/d-1234", keySnapshotName("geometry", "live"), keySnapshotName("keys", "mounted")}
	slices.Sort(want)
	if !slices.Equal(left, want) {
		t.Errorf("after the sweep the store holds %v; want %v", left, want)
	}
}
