package service

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/goapplib/storage/mounts"
)

// fsBoardLoader is fsQueryLoader that reads a board file too.
type fsBoardLoader struct{ fsQueryLoader }

func (l fsBoardLoader) Board(_ context.Context, uri mounts.URI) (*geom.BoardGeometry, error) {
	return (&formats.Loader{}).BoardGeometry(filepath.Join(l.base, uri.Path))
}

// A query that reads the board only through a Go predicate, such as board.part_distance, still
// builds its model with the board (agni issue 2227). Its only stored relation, component.net, is a
// netlist one, so the board tier came from the stored relations alone and the predicate answered
// nothing.
func TestAQueryReadingTheBoardOnlyThroughAPredicateGetsTheBoard(t *testing.T) {
	svc := NewQueryService(fsBoardLoader{fsQueryLoader{base: filepath.Join("..", "examples", "tutorial-project")}}, nil, nil)
	snap := ingestWith(t, svc.Snapshots(), &webapi.Snapshot{Uri: "mount://m/boards/gateway/gateway.edn", BoardUri: "mount://m/boards/gateway/gateway.kicad_pcb"})
	ask := func(q string) int {
		t.Helper()
		resp, err := svc.RunQuery(context.Background(), &webapi.RunQueryRequest{Snapshot: snap, Query: q, Limit: 3})
		if err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return len(resp.GetRows())
	}
	// The positive control: a stored board relation answers, so the snapshot carries the board.
	if ask(`board.track_width(?n, ?w) => ?n`) == 0 {
		t.Fatal("board.track_width answers nothing, so the snapshot carries no board")
	}
	for _, q := range []string{
		`component.net(?a, ?n), board.part_distance(?a, ?b, ?c, ?g) => ?a, ?b, ?c`,
		`component.net(?a, ?n), board.footprint_size(?a, ?l, ?w) => ?a, ?l, ?w`,
	} {
		if ask(q) == 0 {
			t.Errorf("%s: no rows, want the board's answer", q)
		}
	}
}
