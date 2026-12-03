package service

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
)

// twoSheetGeometry draws SDA on both sheets and places R9 on S2 alone.
func twoSheetGeometry() *geom.SchematicGeometry {
	wire := func(net string) *geom.WireGeometry {
		return &geom.WireGeometry{Net: net, Polylines: []*geom.Polyline{{Points: []*geom.Point{{X: 0, Y: 0}, {X: 10, Y: 0}}}}}
	}
	return &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{
		{Id: "S1", Wires: []*geom.WireGeometry{wire("SDA")}},
		{Id: "S2", Wires: []*geom.WireGeometry{wire("SDA")}, Placements: []*geom.SymbolPlacement{{RefDes: "R9", Transform: &geom.Transform{Origin: &geom.Point{X: 5, Y: 5}}}}},
	}}
}

// A verdict lists the sheets that draw its subjects, as a finding does, so the viewer can open one
// before drawing the proof (agni issue 1151). This test exists for a passing verdict, since it has no
// finding to borrow the sheets from.
func TestCheckDesignVerdictSheets(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "R9"}},
		Nets: []*ir.Net{{
			Name:        "SDA",
			Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "5"}, {ComponentRef: "U2", PinRef: "5"}},
		}},
	}
	svc := NewCheckService(fakeLoader{design: d, geom: twoSheetGeometry()}, check.DefaultCatalog(), nil, "", nil, nil)
	resp, err := svc.CheckDesign(context.Background(), &webapi.CheckDesignRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://m/x.edn")})
	if err != nil {
		t.Fatal(err)
	}
	var sda, passing int
	for _, v := range resp.GetVerdicts() {
		subs := v.GetSubjects()
		if len(subs) != 1 || subs[0].GetKind() != check.KindNet || subs[0].GetRef() != "SDA" {
			continue
		}
		sda++
		if v.GetOutcome() == checkspb.Outcome_OUTCOME_PASS {
			passing++
		}
		if !slicesEqual(v.GetSheets(), []string{"S1", "S2"}) {
			t.Errorf("verdict %s sheets = %v, want [S1 S2]", v.GetId(), v.GetSheets())
		}
	}
	if sda == 0 || passing == 0 {
		t.Fatalf("the run answered %d verdicts about SDA, %d of them passing; the test needs at least one passing", sda, passing)
	}
}

// A verdict about a tuple lists each subject's sheets in the tuple's order, and a viewer opens the
// first subject's sheet.
func TestAnnotateRunSheetsFollowsTupleOrder(t *testing.T) {
	d := &ir.Design{Nets: []*ir.Net{{Name: "SDA"}}, Components: []*ir.Component{{RefDes: "R9"}}}
	tuple := &checkspb.Verdict{Subjects: []*checkspb.Subject{{Kind: check.KindComponent, Ref: "R9"}, {Kind: check.KindNet, Ref: "SDA"}}}
	ghost := &checkspb.Verdict{Subjects: []*checkspb.Subject{{Kind: check.KindNet, Ref: "NOT_A_NET"}}}
	AnnotateRunSheets(&webapi.CheckDesignResponse{Verdicts: []*checkspb.Verdict{tuple, ghost}}, twoSheetGeometry(), check.NewModel(d))
	if !slicesEqual(tuple.GetSheets(), []string{"S2", "S1"}) {
		t.Errorf("tuple sheets = %v, want [S2 S1]", tuple.GetSheets())
	}
	if len(ghost.GetSheets()) != 0 {
		t.Errorf("an undrawn subject got sheets %v", ghost.GetSheets())
	}
}

// A wire-end verdict lists the sheet its subject names (agni issue 2043). A bare "x,y" sits on the
// hierarchy's root, or on the only sheet of a flat read. A sheet the geometry does not draw answers
// nothing, as an unknown net does.
func TestAnnotateRunSheetsPlacesWireEnds(t *testing.T) {
	end := func(ref string) *checkspb.Verdict {
		return &checkspb.Verdict{Subjects: []*checkspb.Subject{{Kind: check.KindEndpoint, Ref: ref}}}
	}
	hier := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "/"}, {Id: "/amp1", ParentId: "/"}, {Id: "/amp2", ParentId: "/"}}}
	flat := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "root"}}}
	forest := &geom.SchematicGeometry{Sheets: []*geom.SheetGeometry{{Id: "P1"}, {Id: "P2"}}}
	for _, tc := range []struct {
		name string
		g    *geom.SchematicGeometry
		ref  string
		want []string
	}{
		{"sub-sheet", hier, "/amp1@5,5", []string{"/amp1"}},
		{"second instance", hier, "/amp2@5,5", []string{"/amp2"}},
		{"root", hier, "5,5", []string{"/"}},
		{"flat read", flat, "5,5", []string{"root"}},
		{"undrawn sheet", hier, "/amp9@5,5", nil},
		{"no root to name", forest, "5,5", nil},
	} {
		v := end(tc.ref)
		AnnotateRunSheets(&webapi.CheckDesignResponse{Verdicts: []*checkspb.Verdict{v}}, tc.g, check.NewModel(&ir.Design{}))
		if !slicesEqual(v.GetSheets(), tc.want) {
			t.Errorf("%s: %s sheets = %v, want %v", tc.name, tc.ref, v.GetSheets(), tc.want)
		}
	}
}

// On a real two-sheet KiCad read, every wire-end verdict opens the sheet its subject names, and the
// ends on each sub-sheet instance open that instance (agni issue 2043).
func TestCheckDesignWireEndVerdictsOpenTheirSheet(t *testing.T) {
	const path = "../cmd/agni/testdata/conformance/twosheet.fires.kicad_sch"
	l := &formats.Loader{}
	d, err := l.ReadDesign(path)
	if err != nil {
		t.Fatal(err)
	}
	g, err := l.FaithfulGeometry(path)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewCheckService(fakeLoader{design: d, geom: g}, check.DefaultCatalog(), nil, "", nil, nil)
	resp, err := svc.CheckDesign(context.Background(), &webapi.CheckDesignRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://m/x.edn")})
	if err != nil {
		t.Fatal(err)
	}
	ends, onSheet := 0, map[string]int{}
	for _, v := range resp.GetVerdicts() {
		subs := v.GetSubjects()
		if len(subs) != 1 || subs[0].GetKind() != check.KindEndpoint {
			continue
		}
		ends++
		want := check.RootSheetID
		if i := strings.LastIndex(subs[0].GetRef(), "@"); i >= 0 {
			want = subs[0].GetRef()[:i]
		}
		if !slicesEqual(v.GetSheets(), []string{want}) {
			t.Errorf("%s %s sheets = %v, want [%s]", v.GetRule(), subs[0].GetRef(), v.GetSheets(), want)
		}
		onSheet[want]++
	}
	if ends == 0 || onSheet["/amp1"] == 0 || onSheet["/amp2"] == 0 {
		t.Fatalf("wire-end verdicts = %d, by sheet %v; the test needs ends on both sub-sheet instances", ends, onSheet)
	}
}

// A part number is drawn nowhere itself, so a finding or verdict about one lists the sheets that draw
// its instances (agni issue 370). A design subject is drawn nowhere and lists none, even when a part
// shares its name.
func TestAPartSubjectTakesItsInstancesSheets(t *testing.T) {
	d := &ir.Design{Nets: []*ir.Net{{Name: "SDA"}}, Components: []*ir.Component{{RefDes: "R9"}}}
	instance := []*checkspb.ContextSubject{{Subject: &checkspb.Subject{Kind: check.KindComponent, Ref: "R9"}, Role: check.RoleInstance}}
	part := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindPart, Ref: "RES-10K"}, Context: instance}
	verdict := &checkspb.Verdict{Subjects: []*checkspb.Subject{{Kind: check.KindPart, Ref: "RES-10K"}}, Context: instance}
	design := &checkspb.Finding{Subject: &checkspb.Subject{Kind: check.KindDesign, Ref: "R9"}}
	AnnotateRunSheets(&webapi.CheckDesignResponse{Findings: []*checkspb.Finding{part, design}, Verdicts: []*checkspb.Verdict{verdict}}, twoSheetGeometry(), check.NewModel(d))
	if !slicesEqual(part.GetSheets(), []string{"S2"}) || !slicesEqual(verdict.GetSheets(), []string{"S2"}) {
		t.Errorf("part finding sheets = %v, verdict sheets = %v, want R9's [S2] on both", part.GetSheets(), verdict.GetSheets())
	}
	if len(design.GetSheets()) != 0 {
		t.Errorf("a design subject got sheets %v", design.GetSheets())
	}
}
