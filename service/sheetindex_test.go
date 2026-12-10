package service

import (
	"path/filepath"
	"reflect"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/check"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/readers/formats"
)

// The index part, written and read back, locates what indexSheets locates from the drawing, on
// every example schematic and EDIF design (agni issue 2334). It answers drawnEntities' components
// and nets too.
func TestTheIndexPartIndexesAsTheDrawingDoes(t *testing.T) {
	sch, _ := filepath.Glob("../examples/*/boards/*/*.kicad_sch")
	edn, _ := filepath.Glob("../examples/*/boards/*.edn")
	compared := 0
	for _, path := range append(sch, edn...) {
		l := &formats.Loader{}
		d, err := l.ReadDesign(path)
		if err != nil {
			continue
		}
		m := check.NewModel(d)
		g, err := l.ResolveGeometry(path, layoutForFile(path, ""), nil, formats.SymbolsFor(false))
		if err != nil || len(g.GetSheets()) == 0 {
			continue
		}
		want := indexSheets(g, m)
		b, err := proto.Marshal(sheetIndexPart(g, netNamesOf(m.Nets())))
		if err != nil {
			t.Fatal(err)
		}
		var back geom.SheetIndex
		if err := proto.Unmarshal(b, &back); err != nil {
			t.Fatal(err)
		}
		got, comps, nets := indexFromPart(&back)
		got.applyNetSheets(m)
		for _, c := range []struct {
			what      string
			got, want any
		}{
			{"components", got.comps, want.comps},
			{"pins", got.pins, want.pins},
			{"nets", got.nets, want.nets},
			{"buses", got.buses, want.buses},
			{"sheets", got.sheets, want.sheets},
			{"root", got.root, want.root},
			{"wire ids", got.wireIDs, want.wireIDs},
		} {
			if !reflect.DeepEqual(c.got, c.want) {
				t.Errorf("%s: the index part's %s are %v, want the drawing's %v", path, c.what, c.got, c.want)
			}
		}
		wantComps, wantNets := drawnEntities(g)
		delete(wantComps, "")
		if !reflect.DeepEqual(comps, wantComps) || !reflect.DeepEqual(nets, wantNets) {
			t.Errorf("%s: the index part draws %d components and %d nets, want the drawing's %d and %d", path, len(comps), len(nets), len(wantComps), len(wantNets))
		}
		compared++
	}
	if compared < 10 {
		t.Fatalf("compared %d designs, want every example's, ten or more", compared)
	}
}
