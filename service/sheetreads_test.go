package service

import (
	"context"
	"testing"
	"testing/fstest"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/gen/go/agni/v1/checks"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
)

// geometryCopies counts the drawings a CachingLoader copies out to its callers.
type geometryCopies struct {
	*CachingLoader
	copies int
}

func (c *geometryCopies) Geometry(ctx context.Context, uri mounts.URI, layout string, faithful bool, opts ...ReadOption) (*geom.SchematicGeometry, error) {
	c.copies++
	return c.CachingLoader.Geometry(ctx, uri, layout, faithful, opts...)
}

// threeSheets is a real KiCad drawing repeated as three sheets, so a request that draws one sheet
// and copies the drawing copies all three.
func threeSheets(t *testing.T) *geom.SchematicGeometry {
	t.Helper()
	g, err := (&formats.Loader{}).FaithfulGeometry("../readers/kicad/testdata/orient-jetson-fet.kicad_sch")
	if err != nil {
		t.Fatal(err)
	}
	if len(g.GetSheets()) == 0 || len(g.GetSheets()[0].GetWires()) == 0 {
		t.Fatalf("the fixture draws %d sheets, want one with wires", len(g.GetSheets()))
	}
	one := g.GetSheets()[0]
	g.Sheets = nil
	for _, id := range []string{"a", "b", "c"} {
		s := proto.Clone(one).(*geom.SheetGeometry)
		s.Id = id
		g.Sheets = append(g.Sheets, s)
	}
	return g
}

// The requests that only draw a sheet read the drawing the cache keeps, and copy none of it (agni
// issue 2240). Each one used to copy every sheet's drawing to draw one.
func TestSheetReadsCopyNoDrawing(t *testing.T) {
	g := threeSheets(t)
	host := keptBoardHost{
		fake:  fakeLoader{design: &ir.Design{}, geom: g},
		files: fstest.MapFS{"b": {Data: []byte("b"), ModTime: time.Unix(1, 0)}},
	}
	l := &geometryCopies{CachingLoader: NewCachingLoader(host, NewDesignCache(100))}
	svc := NewDesignViewService(l, noNative{}, render.DefaultStyle, nil)
	snap := ingestWith(t, svc.Snapshots(), &webapi.Snapshot{Uri: "mount://m/x.kicad_sch"})
	ctx := context.Background()
	served := proto.Clone(g).(*geom.SchematicGeometry)
	net := g.GetSheets()[1].GetWires()[0].GetNet()

	steps := []struct {
		name string
		run  func() error
	}{
		{"GetSummary", func() error {
			_, err := svc.GetSummary(ctx, &webapi.GetSummaryRequest{Snapshot: snap})
			return err
		}},
		{"a packed sheet", func() error {
			_, err := svc.GetSheet(ctx, &webapi.GetSheetRequest{Snapshot: snap, Sheet: "b"})
			return err
		}},
		{"a sheet as SVG", func() error {
			_, err := svc.GetSheet(ctx, &webapi.GetSheetRequest{Snapshot: snap, Sheet: "b", Format: webapi.SheetFormat_SHEET_FORMAT_SVG})
			return err
		}},
		{"a packed highlight", func() error {
			_, err := svc.HighlightSheet(ctx, &webapi.HighlightSheetRequest{Snapshot: snap, Sheet: "b", Specs: []*geom.HighlightSpec{{Nets: []string{net}}}})
			return err
		}},
		{"a highlight in SVG", func() error {
			_, err := svc.HighlightSheet(ctx, &webapi.HighlightSheetRequest{Snapshot: snap, Sheet: "b", Format: webapi.SheetFormat_SHEET_FORMAT_SVG, Specs: []*geom.HighlightSpec{{Nets: []string{net}}}})
			return err
		}},
	}
	for _, s := range steps {
		before := l.copies
		if err := s.run(); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if n := l.copies - before; n != 0 {
			t.Errorf("%s copied the drawing %d times, want none", s.name, n)
		}
		kept, err := l.KeptGeometry(ctx, mounts.URI{Mount: "m", Path: "x.kicad_sch"}, layoutForFile("x.kicad_sch", ""), false)
		if err != nil || kept == nil {
			t.Fatalf("after %s the cache keeps no drawing (%v), so nothing was checked", s.name, err)
		}
		if !proto.Equal(kept, served) {
			t.Fatalf("%s changed the drawing the cache keeps, which every other request reads", s.name)
		}
	}
}

// The requests that locate their answers on the sheets read the drawing the cache keeps, and copy
// none of it (agni issue 2259). Checks, reports, reviews, queries, diffs, traces and walks all read it
// through BuildGeometry, snapGeometry or locateGeometry, and each copied every sheet to index them.
func TestLocatingOnSheetsCopiesNoDrawing(t *testing.T) {
	g := threeSheets(t)
	host := keptBoardHost{
		fake:  fakeLoader{design: &ir.Design{}, geom: g},
		files: fstest.MapFS{"b": {Data: []byte("b"), ModTime: time.Unix(1, 0)}},
	}
	l := &geometryCopies{CachingLoader: NewCachingLoader(host, NewDesignCache(100))}
	svc := NewDesignViewService(l, noNative{}, render.DefaultStyle, nil)
	name := ingestWith(t, svc.Snapshots(), &webapi.Snapshot{Uri: "mount://m/x.kicad_sch"})
	ctx := context.Background()
	_, snap, err := svc.projects.Snapshot(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	served := proto.Clone(g).(*geom.SchematicGeometry)
	uri := mounts.URI{Mount: "m", Path: "x.kicad_sch"}

	steps := []struct {
		name string
		run  func() (*geom.SchematicGeometry, error)
	}{
		{"LocateSubjects", func() (*geom.SchematicGeometry, error) {
			_, err := svc.LocateSubjects(ctx, &webapi.LocateSubjectsRequest{Snapshot: name, Subjects: []*checks.Subject{{Kind: "component", Ref: "R1"}}})
			return nil, err
		}},
		{"snapGeometry, as checks, queries, reviews, traces and walks read it", func() (*geom.SchematicGeometry, error) {
			g, _ := snapGeometry(ctx, l, snap)
			return g, nil
		}},
		{"locateGeometry, as a report reads it", func() (*geom.SchematicGeometry, error) {
			g, _ := locateGeometry(ctx, l, uri)
			return g, nil
		}},
		{"BuildGeometry, as a diff reads it", func() (*geom.SchematicGeometry, error) {
			return BuildGeometry(ctx, l, uri), nil
		}},
	}
	for _, s := range steps {
		before := l.copies
		got, err := s.run()
		if err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		if n := l.copies - before; n != 0 {
			t.Errorf("%s copied the drawing %d times, want none", s.name, n)
		}
		if got != nil && !proto.Equal(got, served) {
			t.Errorf("%s read a drawing other than the one the host serves", s.name)
		}
		kept, err := l.KeptGeometry(ctx, uri, layoutForFile(uri.Path, ""), false)
		if err != nil || kept == nil {
			t.Fatalf("after %s the cache keeps no drawing (%v), so nothing was checked", s.name, err)
		}
		if !proto.Equal(kept, served) {
			t.Fatalf("%s changed the drawing the cache keeps, which every other request reads", s.name)
		}
	}
}
