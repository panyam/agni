package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// sheetRelLoader is locateFixture with its parts' pins declared, GND drawn on both sheets, as a ground symbol on each would
// draw it, and a counter of its drawing reads.
func sheetRelLoader() geomCountingLoader {
	d, g, b := locateFixture()
	pins := func(ns ...string) []*ir.Pin {
		var out []*ir.Pin
		for _, n := range ns {
			out = append(out, &ir.Pin{Designator: n})
		}
		return out
	}
	d.Libraries = []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "U", Pins: pins("1", "2", "3", "4", "5", "6")}, {Name: "R", Pins: pins("1", "2")}}}}
	for _, c := range d.GetComponents() {
		c.Sections = []*ir.ComponentSection{{LibraryRef: "lib", PartRef: c.GetRefDes()[:1]}}
	}
	for _, sh := range g.GetSheets() {
		sh.Wires = append(sh.Wires, &geom.WireGeometry{Net: "GND", Polylines: []*geom.Polyline{{Points: []*geom.Point{{X: 0, Y: 5}, {X: 5, Y: 5}}}}})
	}
	return geomCountingLoader{fakeLoader: fakeLoader{design: d, geom: g, board: b}, reads: new(int)}
}

// sheetRows runs text on uri and answers each row's cells joined by "|", sorted.
func sheetRows(t *testing.T, ld Loader, uri, text string) []string {
	t.Helper()
	svc := NewQueryService(ld, nil, nil)
	resp, err := svc.RunQuery(context.Background(), &webapi.RunQueryRequest{Snapshot: snapOf(t, svc.Snapshots(), uri), Query: text, OmitLocations: true})
	if err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	var out []string
	for _, row := range resp.GetRows() {
		out = append(out, strings.Join(row.GetCells(), "|"))
	}
	slices.Sort(out)
	return out
}

// Each relation answers the sheets LocateSubjects answers for the same subject, a component, a net
// and every part-type pin, so a query and a finding's badges place an entity alike (agni issue 2591).
func TestSheetRelationsAnswerWhatLocateSubjectsAnswers(t *testing.T) {
	ld := sheetRelLoader()
	const uri = "mount://m/x.kicad_sch"
	ctx := context.Background()
	m := check.NewModel(ld.design)
	var subjects []*checkspb.Subject
	for _, c := range m.Components() {
		subjects = append(subjects, part(c.GetRefDes()))
	}
	for _, n := range m.Nets() {
		subjects = append(subjects, subjectProto(check.NetEntity(n)))
	}
	for _, p := range m.Pins() {
		subjects = append(subjects, pinOf(p.Component.GetRefDes(), p.Designator))
	}
	views := NewDesignViewService(ld, noNative{}, render.Style{}, nil)
	loc, err := views.LocateSubjects(ctx, &webapi.LocateSubjectsRequest{Snapshot: snapOf(t, views.Snapshots(), uri), Subjects: subjects})
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, s := range loc.GetSubjects() {
		sub := s.GetSubject()
		for _, sheet := range s.GetSheetIds() {
			switch sub.GetKind() {
			case check.KindComponent:
				want = append(want, "component|"+sub.GetRef()+"||"+sheet)
			case check.KindNet:
				want = append(want, "net|"+sub.GetRef()+"||"+sheet)
			case check.KindPin:
				want = append(want, "pin|"+sub.GetRef()+"|"+sub.GetPin()+"|"+sheet)
			}
		}
	}
	slices.Sort(want)
	want = slices.Compact(want)
	got := sheetRows(t, ld, uri, `component.sheet(?r, ?s), ?k = "component", ?p = "" => ?k, ?r, ?p, ?s`)
	got = append(got, sheetRows(t, ld, uri, `net.sheet(?n, ?s), ?k = "net", ?p = "" => ?k, ?n, ?p, ?s`)...)
	got = append(got, sheetRows(t, ld, uri, `pin.sheet(?r, ?p, ?s), ?k = "pin" => ?k, ?r, ?p, ?s`)...)
	slices.Sort(got)
	if len(want) < 15 || len(subjects) < 10 {
		t.Fatalf("LocateSubjects placed %d subjects %d times, too few to compare", len(subjects), len(want))
	}
	if !slices.Equal(got, want) {
		t.Errorf("the relations answer\n%v\nand LocateSubjects\n%v", got, want)
	}
}

// A pin answers its own unit's sheet, its part every unit's, and a ground net every sheet with a
// ground on it.
func TestSheetRelationsPlaceUnitsAndGround(t *testing.T) {
	ld := sheetRelLoader()
	const uri = "mount://m/x.kicad_sch"
	for text, want := range map[string][]string{
		`pin.sheet("U1", "5", ?s) => ?s`:   {"S2"},
		`pin.sheet("U1", "1", ?s) => ?s`:   {"S1"},
		`component.sheet("U1", ?s) => ?s`:  {"S1", "S2"},
		`component.sheet("R1", ?s) => ?s`:  {"S1"},
		`net.sheet("GND", ?s) => ?s`:       {"S1", "S2"},
		`net.sheet("N5", ?s) => ?s`:        {"S2"},
		`component.sheet(?r, "S2") => ?r`: {"U1"},
	} {
		if got := sheetRows(t, ld, uri, text); !slices.Equal(got, want) {
			t.Errorf("%s = %v, want %v", text, got, want)
		}
	}
}

// The board is no sheet of these relations. A board-only design and a netlist with no drawing
// answer no rows, and read no drawing.
func TestSheetRelationsAnswerNothingWithoutADrawnSchematic(t *testing.T) {
	for _, uri := range []string{"mount://m/x.brd", "mount://m/x.net"} {
		ld := sheetRelLoader()
		for _, text := range []string{`component.sheet(?r, ?s) => ?r, ?s`, `net.sheet(?n, ?s) => ?n, ?s`, `pin.sheet(?r, ?p, ?s) => ?r, ?p, ?s`} {
			if got := sheetRows(t, ld, uri, text); len(got) != 0 {
				t.Errorf("%s on %s = %v, want no rows", text, uri, got)
			}
		}
		if *ld.reads != 0 {
			t.Errorf("%s read its drawing %d times, want none", uri, *ld.reads)
		}
		if got := sheetRows(t, ld, uri, `entity(?r, "component") => ?r`); len(got) != 2 {
			t.Fatalf("%s answers %d components, so the empty answers above prove nothing", uri, len(got))
		}
	}
}

// A query that names no drawing relation never reads the drawing, and one that does reads it once
// (agni issue 2591).
func TestOnlyASheetQueryReadsTheDrawing(t *testing.T) {
	ld := sheetRelLoader()
	const uri = "mount://m/x.kicad_sch"
	if got := sheetRows(t, ld, uri, `component.net(?r, ?n) => ?r, ?n`); len(got) == 0 {
		t.Fatal("the netlist query answered nothing, so it proves nothing")
	}
	if *ld.reads != 0 {
		t.Errorf("a netlist query read the drawing %d times, want none", *ld.reads)
	}
	if got := sheetRows(t, ld, uri, `component.net(?r, ?n), net.sheet(?n, ?s) => ?r, ?s`); len(got) == 0 {
		t.Fatal("the sheet query answered nothing")
	}
	if *ld.reads != 1 {
		t.Errorf("a sheet query read the drawing %d times, want once", *ld.reads)
	}
	// A rule the query defines counts as a read of what its body reads.
	*ld.reads = 0
	if got := sheetRows(t, ld, uri, "on(?r, ?s) :- component.sheet(?r, ?s).\non(?r, \"S2\") => ?r"); !slices.Equal(got, []string{"U1"}) {
		t.Errorf("a rule over component.sheet answered %v, want [U1]", got)
	}
	if *ld.reads != 1 {
		t.Errorf("a query whose rule reads component.sheet read the drawing %d times, want once", *ld.reads)
	}
}

// A drawn schematic that fails to read fails a sheet query, since an empty answer would say every
// part is drawn nowhere.
func TestAnUnreadableSchematicFailsASheetQuery(t *testing.T) {
	ld := sheetRelLoader()
	ld.geomErr = errors.New("bad schematic")
	svc := NewQueryService(ld, nil, nil)
	_, err := svc.RunQuery(context.Background(), &webapi.RunQueryRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://m/x.kicad_sch"), Query: `net.sheet(?n, ?s) => ?n, ?s`, OmitLocations: true})
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("err = %v, want unavailable", err)
	}
}
