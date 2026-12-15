package service

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// failingLookup answers every lookup with an error that is not NotFound.
type failingLookup struct{}

func (failingLookup) Design(context.Context, string) (*webapi.Design, error) {
	return nil, errors.New("the catalog is down")
}

// A snapshot that names a stored design's current entry by its path, and nothing else, reads as the
// design by name, so a serve replica finds the parts ingest prepared for it (agni issue 2627). Every
// other definition reads as it was written.
func TestASnapshotOfADesignsEntryPathReadsTheDesign(t *testing.T) {
	ctx := context.Background()
	const entry = "mount://uploads/jb-1.1.2/e25e49f57472/schematic/jb.kicad_sch"
	r := &ProjectResolver{Designs: lookupDesigns{"designs/jb-1.1.2": entry, "designs/moved": "mount://uploads/moved/aaaa/x.kicad_sch"}}
	overlay := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{RuleUris: []string{"mount://m/rules"}}}

	got := r.nameStoredEntry(ctx, &webapi.Snapshot{Uri: entry, Overlay: overlay, FlattenHierarchy: true, RuleSets: []string{"rulesets/a"}})
	want := &webapi.Snapshot{Design: "designs/jb-1.1.2", Overlay: overlay, FlattenHierarchy: true, RuleSets: []string{"rulesets/a"}}
	if !proto.Equal(got, want) {
		t.Errorf("the entry's path = %v; want %v", got, want)
	}

	same := []struct {
		what string
		r    *ProjectResolver
		def  *webapi.Snapshot
	}{
		{"another file of the design", r, &webapi.Snapshot{Uri: "mount://uploads/jb-1.1.2/e25e49f57472/board/jb.kicad_pcb"}},
		{"an older view of the design", r, &webapi.Snapshot{Uri: "mount://uploads/jb-1.1.2/0000aaaa0000/schematic/jb.kicad_sch"}},
		{"a design whose entry moved", r, &webapi.Snapshot{Uri: "mount://uploads/moved/bbbb/x.kicad_sch"}},
		{"a folder that is no design", r, &webapi.Snapshot{Uri: "mount://boards/gw/gw.kicad_sch"}},
		{"a folder no design id can name", r, &webapi.Snapshot{Uri: "mount://m/Some Folder/x.kicad_sch"}},
		{"a file at a mount's root", r, &webapi.Snapshot{Uri: "mount://m/x.kicad_sch"}},
		{"the entry with a board named", r, &webapi.Snapshot{Uri: entry, BoardUri: "mount://m/b.kicad_pcb"}},
		{"the entry as named", r, &webapi.Snapshot{Uri: entry, AsNamed: true}},
		{"the entry with its files sent", r, &webapi.Snapshot{Uri: entry, Files: []*webapi.SnapshotFile{{Path: "jb.kicad_sch"}}}},
		{"a design already named", r, &webapi.Snapshot{Design: "designs/other"}},
		{"a lookup that fails", &ProjectResolver{Designs: failingLookup{}}, &webapi.Snapshot{Uri: entry}},
		{"no lookup", &ProjectResolver{}, &webapi.Snapshot{Uri: entry}},
	}
	for _, tc := range same {
		if got := tc.r.nameStoredEntry(ctx, tc.def); !proto.Equal(got, tc.def) {
			t.Errorf("%s: %v became %v; want it as written", tc.what, tc.def, got)
		}
	}
	if len(same) != 12 {
		t.Fatalf("checked %d definitions, want 12", len(same))
	}
}
