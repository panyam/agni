package service

import (
	"context"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// Ingesting a design answers once its board's parts and its sheets' default parts are written, so
// the open that follows restores them and builds nothing (agni issue 2509).
func TestIngestPreparesTheDesignsParts(t *testing.T) {
	svc, _ := jetsonPartsService(t)
	svc.ServeFromParts(true)
	cache := svc.loader.(*CachingLoader).cache
	snaps := svc.Snapshots().PreparesWith(svc.PrepareSnapshot)
	snap := ingestWith(t, snaps, &webapi.Snapshot{Uri: "mount://m/y.kicad_sch", BoardUri: "mount://m/y.kicad_pcb"})
	for _, layer := range []string{"boardparts", "sheetsparts"} {
		if built, _ := cache.Tally(layer); built != 1 {
			t.Errorf("ingest built %s %d times, want once", layer, built)
		}
	}
	if _, err := svc.GetParts(context.Background(), &webapi.GetPartsRequest{Snapshot: snap, Kind: boardKind}); err != nil {
		t.Fatal(err)
	}
	if built, _ := cache.Tally("boardparts"); built != 1 {
		t.Errorf("GetParts after the ingest built the board's parts again: %d builds, want 1", built)
	}
	// A second ingest of the same design finds the parts and builds nothing.
	ingestWith(t, snaps, &webapi.Snapshot{Uri: "mount://m/y.kicad_sch", BoardUri: "mount://m/y.kicad_pcb"})
	if built, _ := cache.Tally("boardparts"); built != 1 {
		t.Errorf("a second ingest built the board's parts again: %d builds, want 1", built)
	}
}
