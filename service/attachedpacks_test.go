package service

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A snapshot naming a design reads under the packs attached to it, then the ones it names, unless it
// asks to leave the attached ones out (agni issue 2433).
func TestASnapshotLayersTheAttachedPacksUnderItsOwn(t *testing.T) {
	ctx := context.Background()
	attached := func(_ context.Context, design string) ([]string, error) {
		if design != "designs/d" {
			t.Errorf("AttachedPacks asked about %s", design)
		}
		return []string{"packs/house", "packs/team"}, nil
	}
	snaps := &SnapshotService{projects: &ProjectResolver{AttachedPacks: attached}}
	for _, tc := range []struct {
		def  *webapi.Snapshot
		want []string
	}{
		{&webapi.Snapshot{Design: "designs/d"}, []string{"packs/house", "packs/team"}},
		{&webapi.Snapshot{Design: "designs/d", Packs: []string{"packs/trial", "packs/house"}}, []string{"packs/house", "packs/team", "packs/trial"}},
		{&webapi.Snapshot{Design: "designs/d", Packs: []string{"packs/trial"}, IgnoreAttachedPacks: true}, []string{"packs/trial"}},
		{&webapi.Snapshot{Uri: "mount://m/x.edn", Packs: []string{"packs/trial"}}, []string{"packs/trial"}},
	} {
		got, err := snaps.packNamesOf(ctx, tc.def)
		if err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("packNamesOf(%v) = %v, %v; want %v", tc.def, got, err, tc.want)
		}
	}
}
