package service

import (
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// TestAnnotateBusLocateReason checks the WS7-042c annotation. A bus finding whose bus is drawn gets
// its sheet(s) and keeps UNSPECIFIED, so it highlights. A bus finding with no drawn bus of that name
// gets BUS_NOT_DRAWN. The server decides that reason, and the viewer shows it instead of silently
// doing nothing.
func TestAnnotateBusLocateReason(t *testing.T) {
	g := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{
		Id: "root",
		Wires: []*geom.WireGeometry{
			{Kind: geom.WireGeometry_KIND_BUS, Net: "DATA[7:0]", Polylines: []*geom.Polyline{{Points: []*geom.Point{{X: 0, Y: 0}, {X: 100, Y: 0}}}}},
		},
	}}}
	drawn := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindBus, Ref: "DATA[7:0]"}, Rule: "bus-not-modeled"}
	undrawn := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindBus, Ref: "ADDR"}, Rule: "bus-not-modeled"}

	AnnotateSheets([]*checkspb.Finding{drawn, undrawn}, g, nil)

	if len(drawn.GetSheets()) == 0 {
		t.Error("drawn bus got no sheet badge")
	}
	if drawn.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_UNSPECIFIED {
		t.Errorf("drawn bus reason = %v, want UNSPECIFIED (it highlights)", drawn.GetLocateReason())
	}
	if len(undrawn.GetSheets()) != 0 {
		t.Errorf("undrawn bus got sheets %v, want none", undrawn.GetSheets())
	}
	if undrawn.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_BUS_NOT_DRAWN {
		t.Errorf("undrawn bus reason = %v, want BUS_NOT_DRAWN", undrawn.GetLocateReason())
	}

	// A non-bus finding never gets the bus reason, even with no sheets.
	comp := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindComponent, Ref: "R99"}}
	AnnotateSheets([]*checkspb.Finding{comp}, g, nil)
	if comp.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_UNSPECIFIED {
		t.Errorf("component reason = %v, want UNSPECIFIED", comp.GetLocateReason())
	}
}

// A finding whose subject cannot be located has to say WHY, for every subject kind and not only for
// buses.
//
// The classifier this uses already existed and was wired to the query-result path alone, so
// clicking a query cell for a net explained itself and clicking the FINDING for the same net did
// nothing at all. UNSPECIFIED is not a neutral default here. Its own contract says the entity IS
// drawn and is expected to highlight, so leaving it on an undrawn subject actively tells the viewer
// to say nothing.
func TestAnnotateExplainsEveryUnlocatableSubject(t *testing.T) {
	// A rail distributed by taps. It is in the netlist and carries a power role, and no wire on any
	// sheet is labelled with it. A decoupling-present finding names a net of this shape.
	d := &ir.Design{
		Nets: []*ir.Net{
			{Name: "VDD_3V3", Roles: classify.ConventionRoles(ir.Role_ROLE_RAIL)},
			{Name: "SDA"},
		},
		Components: []*ir.Component{{RefDes: "U1"}},
	}
	m := check.NewModel(d)
	// Geometry that draws SDA and nothing else, so SDA is the drawn control.
	g := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{
		Id:    "root",
		Wires: []*geom.WireGeometry{{Net: "SDA", Polylines: []*geom.Polyline{{Points: []*geom.Point{{X: 0, Y: 0}, {X: 10, Y: 0}}}}}},
	}}}

	rail := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "VDD_3V3"}, Rule: "decoupling-present"}
	drawn := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "SDA"}, Rule: "i2c-pull-up"}
	ghost := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "NOT_A_NET"}, Rule: "x"}
	absent := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindComponent, Ref: "R99"}, Rule: "y"}

	AnnotateSheets([]*checkspb.Finding{rail, drawn, ghost, absent}, g, m)

	if rail.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_POWER_RAIL_NO_WIRE {
		t.Errorf("undrawn rail reason = %v, want POWER_RAIL_NO_WIRE", rail.GetLocateReason())
	}
	// The control for the rest. A subject that WILL highlight must keep UNSPECIFIED, or
	// the viewer shows an explanation over a working click.
	if drawn.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_UNSPECIFIED {
		t.Errorf("drawn net reason = %v, want UNSPECIFIED", drawn.GetLocateReason())
	}
	if ghost.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_NOT_IN_DESIGN {
		t.Errorf("unknown net reason = %v, want NOT_IN_DESIGN", ghost.GetLocateReason())
	}
	if absent.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_NOT_IN_DESIGN {
		t.Errorf("unknown component reason = %v, want NOT_IN_DESIGN", absent.GetLocateReason())
	}
}

// With no model there is nothing to classify against, so an unlocatable subject keeps UNSPECIFIED
// rather than being guessed at. This is the CLI's nil-source path and the pre-existing behaviour.
func TestAnnotateWithoutAModelExplainsNothing(t *testing.T) {
	g := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "root"}}}
	f := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "ANY"}}
	AnnotateSheets([]*checkspb.Finding{f}, g, nil)
	if f.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_UNSPECIFIED {
		t.Errorf("reason = %v, want UNSPECIFIED with no model to ask", f.GetLocateReason())
	}
}

// With neither a geometry nor a model there is nothing to annotate from, so both passes return early
// rather than asking a nil source for its nets (agni issue 756).
func TestAnnotateWithNoSourceIsANoOp(t *testing.T) {
	f := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "ANY"}}
	AnnotateSheets([]*checkspb.Finding{f}, nil, nil)
	if len(f.GetSheets()) != 0 || f.GetLocateReason() != checkspb.LocateReason_LOCATE_REASON_UNSPECIFIED {
		t.Errorf("finding = %v, want it untouched", f)
	}
	tr := &webapi.Trace{Nets: []*webapi.TraceNet{{Name: "SDA"}}}
	AnnotateTraceSheets(tr, nil, nil)
	if len(tr.GetNets()[0].GetSheetIds()) != 0 {
		t.Errorf("trace net sheets = %v, want none", tr.GetNets()[0].GetSheetIds())
	}
}

// A trace was the third consumer of the sheet index and the only one that never asked, so a route
// drew on the design's first sheet whatever it crossed (agni issue 657). These tests pin the two
// lookups that differ from a finding's. They also pin the outcome that is easiest to leave unfilled.
func TestAnnotateTraceSheets(t *testing.T) {
	// Two sheets, and the parts are on the SECOND. A one-sheet fixture cannot tell "found the right
	// sheet" from "returned the first one", and the bug returned the first one.
	g := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{
		{Id: "contents"},
		{Id: "page2", Placements: []*geom.SymbolPlacement{{RefDes: "U1"}, {RefDes: "R1"}}},
	}}
	tr := &webapi.Trace{
		From: &webapi.TraceEnd{Endpoint: &webapi.TraceEndpoint{RefDes: "U1", Pin: "3"}, Net: "SDA"},
		To:   &webapi.TraceEnd{Endpoint: &webapi.TraceEndpoint{RefDes: "R1", Pin: "1"}, Net: "VCC"},
		Nets: []*webapi.TraceNet{{Name: "SDA"}, {Name: "VCC"}},
	}
	AnnotateTraceSheets(tr, g, nil)

	// An endpoint resolves by PLACEMENT, not by its net, because it is a pin on a part. A reader opens
	// the sheet where that part is drawn. Resolving by net first put a route on a sheet
	// carrying the middle net and none of the parts.
	if got := tr.GetFrom().GetSheetIds(); len(got) != 1 || got[0] != "page2" {
		t.Errorf("from endpoint sheets = %v, want [page2] from U1's placement", got)
	}
	if got := tr.GetTo().GetSheetIds(); len(got) != 1 || got[0] != "page2" {
		t.Errorf("to endpoint sheets = %v, want [page2] from R1's placement", got)
	}
}

// Imagine a field filled only on success. A no-route answer would leave it empty. A reader most
// wants a picture in that case, since the two nets that do NOT join are still drawn somewhere.
func TestAnnotateTraceSheetsFillsANoRoute(t *testing.T) {
	g := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{
		{Id: "contents"},
		{Id: "page2", Placements: []*geom.SymbolPlacement{{RefDes: "U1"}}},
	}}
	tr := &webapi.Trace{
		Outcome: webapi.TraceOutcome_TRACE_OUTCOME_NO_ROUTE,
		From:    &webapi.TraceEnd{Endpoint: &webapi.TraceEndpoint{RefDes: "U1", Pin: "3"}, Net: "SDA"},
		To:      &webapi.TraceEnd{Endpoint: &webapi.TraceEndpoint{RefDes: "J9", Pin: "1"}, Net: "FAR"},
	}
	AnnotateTraceSheets(tr, g, nil)

	if got := tr.GetFrom().GetSheetIds(); len(got) != 1 || got[0] != "page2" {
		t.Errorf("a no-route still has a drawn FROM: sheets = %v, want [page2]", got)
	}
	// The other end is genuinely not drawn, and empty must mean that rather than "nobody looked".
	if got := tr.GetTo().GetSheetIds(); len(got) != 0 {
		t.Errorf("an undrawn endpoint got sheets %v, want none", got)
	}
}

// A net finding names its net by id, and only KiCad's geometry stamps an id on a wire, so an EDIF
// finding on a drawn net used to read as drawn nowhere while a query cell on the same net located
// (agni issue 1230). Geometry that stamps no wire ids resolves the net by name.
func TestANetFindingLocatesOnGeometryWithoutWireIDs(t *testing.T) {
	g := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{
		{Id: "P1", Wires: []*geom.WireGeometry{{Net: "SCL"}}},
		{Id: "P2", Wires: []*geom.WireGeometry{{Net: "SCL"}}},
	}}
	f := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "SCL", NetId: "6188ff3d154d"}}
	AnnotateSheets([]*checkspb.Finding{f}, g, nil)
	if got := f.GetSheets(); len(got) != 2 || got[0] != "P1" || got[1] != "P2" {
		t.Errorf("sheets = %v, want [P1 P2]", got)
	}
}

// Where wires do carry ids, a net whose id is drawn nowhere is still drawn nowhere, rather than taking
// the sheets of another net sharing its name (WS9).
func TestANetFindingDoesNotBorrowASameNamedNetsSheets(t *testing.T) {
	g := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{
		{Id: "A", Wires: []*geom.WireGeometry{{Net: "GND", NetId: "x"}}},
	}}
	f := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "GND", NetId: "y"}}
	AnnotateSheets([]*checkspb.Finding{f}, g, nil)
	if got := f.GetSheets(); len(got) != 0 {
		t.Errorf("sheets = %v, want none, since net y is not drawn", got)
	}
}

// Two nets share the name DUP, one drawn on P1 and one on P2, and the drawing's wires carry no id.
// Each wire ends on a pin of its own net, so a finding on one DUP net badges its own sheet alone
// (agni issue 1208). A wire touching no pin keeps the name join, so a finding on a third DUP net
// drawn that way still badges every sheet drawing the name.
func TestASharedNetNameBadgesTheSheetItsPinsAreOn(t *testing.T) {
	conn := func(ref, pin string) *ir.Connection { return &ir.Connection{ComponentRef: ref, PinRef: pin} }
	d := &ir.Design{Nets: []*ir.Net{
		{Id: "dup-1", Name: "DUP", Connections: []*ir.Connection{conn("R1", "1")}},
		{Id: "dup-2", Name: "DUP", Connections: []*ir.Connection{conn("R2", "1")}},
	}}
	sym := &geom.SymbolDef{CellRef: "Res", Pins: []*geom.PinPoint{{PortRef: "1", Loc: &geom.Point{}}}}
	sheet := func(id, ref string, x int64) *geom.SheetGeometry {
		return &geom.SheetGeometry{
			Id:         id,
			Placements: []*geom.SymbolPlacement{{RefDes: ref, CellRef: "Res", Transform: &geom.Transform{Origin: &geom.Point{X: x}}}},
			Wires:      []*geom.WireGeometry{{Net: "DUP", Polylines: []*geom.Polyline{{Points: []*geom.Point{{X: x}, {X: x + 100}}}}}},
		}
	}
	g := &geom.SchematicGeometry{Symbols: []*geom.SymbolDef{sym}, Sheets: []*geom.SheetGeometry{sheet("P1", "R1", 0), sheet("P2", "R2", 500)}}
	f1 := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "DUP", NetId: "dup-1"}}
	f2 := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "DUP", NetId: "dup-2"}}
	AnnotateSheets([]*checkspb.Finding{f1, f2}, g, check.NewModel(d))
	if got := f1.GetSheets(); len(got) != 1 || got[0] != "P1" {
		t.Errorf("dup-1 badges %v; want [P1], the sheet its pin is on", got)
	}
	if got := f2.GetSheets(); len(got) != 1 || got[0] != "P2" {
		t.Errorf("dup-2 badges %v; want [P2], the sheet its pin is on", got)
	}

	d.Nets = append(d.Nets, &ir.Net{Id: "dup-3", Name: "DUP", Connections: []*ir.Connection{conn("R9", "1")}})
	f3 := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindNet, Ref: "DUP", NetId: "dup-3"}}
	AnnotateSheets([]*checkspb.Finding{f3}, g, check.NewModel(d))
	if got := f3.GetSheets(); len(got) != 2 {
		t.Errorf("dup-3, whose pins no wire touches, badges %v; want both sheets by its name", got)
	}
}
