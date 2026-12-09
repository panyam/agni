package service

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
	"google.golang.org/protobuf/proto"
)

// partsCheckHost is the Jetson cut's board behind a persisted cache, so writing the parts drops the
// parsed board, with a check service and a design service sharing one resolver.
func partsCheckHost(t *testing.T, parts bool) (*CheckService, *DesignViewService, *DesignCache, *atomic.Int64, string) {
	t.Helper()
	b, err := (&formats.Loader{}).BoardGeometry("../examples/cross-probe-project/boards/jetson-cut/jetson-cut.kicad_pcb")
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{"b": {Data: []byte("b"), ModTime: time.Unix(1, 0)}}
	host := countedBoardHost{keptBoardHost: keptBoardHost{
		fake: fakeLoader{
			design: &ir.Design{Components: []*ir.Component{{RefDes: b.GetPlacements()[0].GetRefDes()}}},
			geom:   &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "graph"}}},
		},
		files: files,
		board: b,
	}, parses: &atomic.Int64{}}
	cache := NewDesignCache(100)
	cache.Persist(&mapStore{m: map[string][]byte{}}, func(fp []byte) (*formats.Touched, bool) {
		return formats.CheckFingerprint(files, fp)
	}, "test")
	l := NewCachingLoader(host, cache)
	pr := &ProjectResolver{}
	view := NewDesignViewService(l, noNative{}, render.DefaultStyle, pr).ServeFromParts(parts)
	checks := NewCheckService(l, check.DefaultCatalog(), nil, "", nil, pr)
	if parts {
		checks.WithBoardParts(view)
	}
	return checks, view, cache, host.parses, schematicWithBoard(t, view)
}

// On a server that serves the board from parts, a check builds its model over the board's analysis
// parts and parses no board (agni issue 2302). It answers what a check of the parsed board answers.
func TestACheckOverPartsReadsTheAnalysisParts(t *testing.T) {
	ctx := context.Background()
	checks, view, cache, parses, snap := partsCheckHost(t, true)
	if _, err := view.GetBoardCatalog(ctx, &webapi.GetBoardCatalogRequest{Snapshot: snap}); err != nil {
		t.Fatal(err)
	}
	got, err := checks.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap})
	if err != nil {
		t.Fatal(err)
	}
	if n := parses.Load(); n != 1 {
		t.Errorf("%d board parses, want the one that wrote the parts", n)
	}
	if built, _ := cache.Tally("analysispart"); built == 0 {
		t.Error("the check decoded no analysis part, so it read the board some other way")
	}

	plain, _, _, _, psnap := partsCheckHost(t, false)
	want, err := plain.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: psnap})
	if err != nil {
		t.Fatal(err)
	}
	if len(want.GetVerdicts()) == 0 {
		t.Fatal("the parsed board's check answered no verdicts; the comparison proves nothing")
	}
	if !proto.Equal(&webapi.CheckDesignResponse{Findings: got.GetFindings(), Verdicts: got.GetVerdicts()}, &webapi.CheckDesignResponse{Findings: want.GetFindings(), Verdicts: want.GetVerdicts()}) {
		t.Errorf("a check over parts answered %d findings and %d verdicts; the parsed board's %d and %d", len(got.GetFindings()), len(got.GetVerdicts()), len(want.GetFindings()), len(want.GetVerdicts()))
	}
}
