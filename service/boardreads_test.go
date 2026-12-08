package service

import (
	"context"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/gen/go/agni/v1/checks"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
)

// keptBoardHost serves the Jetson cut's board from a file it reads through the request's recorder,
// so a CachingLoader keeps it and can lend it. Its other reads are fakeLoader's.
type keptBoardHost struct {
	CacheableLoader
	fake  fakeLoader
	files fstest.MapFS
	board *geom.BoardGeometry
}

func (h keptBoardHost) Design(ctx context.Context, u mounts.URI, o ...ReadOption) (*ir.Design, error) {
	return h.fake.Design(ctx, u, o...)
}

func (h keptBoardHost) Geometry(ctx context.Context, u mounts.URI, layout string, faithful bool, o ...ReadOption) (*geom.SchematicGeometry, error) {
	return h.fake.Geometry(ctx, u, layout, faithful, o...)
}

func (h keptBoardHost) DesignHash(ctx context.Context, u mounts.URI) (string, error) {
	return h.fake.DesignHash(ctx, u)
}

func (h keptBoardHost) BoardProject(ctx context.Context, d *ir.Design, u mounts.URI) error {
	return h.fake.BoardProject(ctx, d, u)
}

func (keptBoardHost) Convention(context.Context, mounts.URI) (*configpb.NamingConvention, error) {
	return nil, nil
}

func (h keptBoardHost) Board(ctx context.Context, _ mounts.URI) (*geom.BoardGeometry, error) {
	if _, err := LoaderIn(ctx, &formats.Loader{FS: h.files}).ReadFile("b"); err != nil {
		return nil, err
	}
	return proto.Clone(h.board).(*geom.BoardGeometry), nil
}

// Every request that only reads the board reads the one the cache keeps, with no copy of it, and
// leaves it as it was (agni issue 2207). On a 112 MB pour board a copy is about 450 MB, and Measure
// asks for the board's features on every cursor move.
func TestTheBoardsReadOnlyRequestsCopyNoBoard(t *testing.T) {
	b, err := (&formats.Loader{}).BoardGeometry("../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	host := keptBoardHost{
		fake: fakeLoader{
			design: &ir.Design{Components: []*ir.Component{{RefDes: b.GetPlacements()[0].GetRefDes()}}},
			geom:   &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "graph"}}},
		},
		files: fstest.MapFS{"b": {Data: []byte("b"), ModTime: time.Unix(1, 0)}},
		board: b,
	}
	// The host serves a clone, and a clone drops a -0 the file read, as Jetson's pads have, so the
	// kept board is compared with a clone too.
	served := proto.Clone(b).(*geom.BoardGeometry)
	l := &copyCounter{CachingLoader: NewCachingLoader(host, NewDesignCache(100))}
	svc := NewDesignViewService(l, noNative{}, render.DefaultStyle, nil)
	snap := schematicWithBoard(t, svc)
	ctx := context.Background()
	net := b.GetNets()[0].GetNet()
	ref := b.GetPlacements()[0].GetRefDes()

	var cat *webapi.GetBoardCatalogResponse
	steps := []struct {
		name string
		run  func() error
	}{
		{"GetBoardGeometry", func() error {
			_, err := svc.GetBoardGeometry(ctx, &webapi.GetBoardGeometryRequest{Snapshot: snap})
			return err
		}},
		{"the board as SVG", func() error {
			_, err := svc.GetSheet(ctx, &webapi.GetSheetRequest{Snapshot: snap, Sheet: boardSheetID, Format: webapi.SheetFormat_SHEET_FORMAT_SVG})
			return err
		}},
		{"the packed board", func() error {
			_, err := svc.GetSheet(ctx, &webapi.GetSheetRequest{Snapshot: snap, Sheet: boardSheetID})
			return err
		}},
		{"a highlight in SVG", func() error {
			_, err := svc.HighlightSheet(ctx, &webapi.HighlightSheetRequest{Snapshot: snap, Sheet: boardSheetID, Format: webapi.SheetFormat_SHEET_FORMAT_SVG, Specs: []*geom.HighlightSpec{{Nets: []string{net}}}})
			return err
		}},
		{"GetBoardCatalog", func() error {
			cat, err = svc.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap})
			return err
		}},
		{"GetBoardFeatures", func() error {
			_, err := svc.GetBoardFeatures(ctx, &webapi.GetBoardFeaturesRequest{GeometryKey: cat.GetGeometryKey(), Layers: []string{"F.Cu", "Through"}})
			return err
		}},
		{"MeasureNetLengths", func() error {
			_, err := svc.MeasureNetLengths(ctx, &webapi.MeasureNetLengthsRequest{Snapshot: snap, Nets: []string{net}})
			return err
		}},
		{"the schematic against the board", func() error {
			resp, err := NewDiffService(l, svc.projects).DiffDesigns(ctx, &webapi.DiffDesignsRequest{ViewsSnapshot: snap})
			if err == nil && resp.GetViews().GetNotCompared() != "" {
				t.Errorf("the views were not compared, so the board was not read: %s", resp.GetViews().GetNotCompared())
			}
			return err
		}},
		{"LocateSubjects on the board", func() error {
			_, err := svc.LocateSubjects(ctx, &webapi.LocateSubjectsRequest{Snapshot: snap, Board: true, Subjects: []*checks.Subject{{Kind: "component", Ref: ref}}})
			return err
		}},
	}
	for _, s := range steps {
		before := l.copies
		if err := s.run(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if n := l.copies - before; n != 0 {
			t.Errorf("%s copied the board %d times, want none", s.name, n)
		}
		kept, _, err := l.KeptBoard(ctx, mounts.URI{Mount: "m", Path: "x.kicad_pcb"})
		if err != nil || kept == nil {
			t.Fatalf("after %s the cache keeps no board (%v), so nothing was checked", s.name, err)
		}
		if !proto.Equal(kept, served) {
			t.Fatalf("%s changed the board the cache keeps, which every other request reads", s.name)
		}
	}
}
