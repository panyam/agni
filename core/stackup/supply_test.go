package stackup

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

func table(t *testing.T, s string) []Row {
	t.Helper()
	rows, err := ReadTable(strings.NewReader(s))
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// The four-layer stack below the F.Cu dielectric gives no epsilon_r, and the silk no thickness, as a
// board file often leaves them.
func boardWithGaps() *geom.BoardGeometry {
	return &geom.BoardGeometry{UnitNm: 1, Stackup: &geom.Stackup{Layers: []*geom.StackLayer{
		{Name: "F.SilkS", Kind: "silk"},
		{Name: "F.Cu", Kind: "copper", Layer: "F.Cu", Thickness: n(35_000)},
		{Name: "dielectric 1", Kind: "dielectric", Thickness: n(100_000), EpsilonR: f(4.2), Material: "FR4"},
		{Name: "B.Cu", Kind: "copper", Layer: "B.Cu", Thickness: n(35_000)},
		{Name: "dielectric 2", Kind: "dielectric", Thickness: n(200_000)},
	}}}
}

// A supplied table fills each empty cell and marks it, and leaves every value the file states, with
// a note where the table disagrees (agni issue 2030).
func TestSupplyFillsOnlyTheEmptyCells(t *testing.T) {
	b := boardWithGaps()
	err := Supply(b, table(t, "layer,kind,thickness_mm,material,epsilon_r,loss_tangent\n"+
		"F.SilkS,silk,0.01,,,\n"+
		"Dielectric 1,dielectric,0.12,FR4,4.5,0.02\n"+
		"dielectric 2,,,PR2116,4.1,0.02\n"), "jetson.kicad_pcb.stackup.csv")
	if err != nil {
		t.Fatal(err)
	}
	l := b.GetStackup().GetLayers()
	if l[0].GetThickness() != 10_000 || !reflect.DeepEqual(l[0].GetSupplied(), []string{"thickness"}) {
		t.Errorf("F.SilkS = %v supplied %v, want 0.01 mm supplied", l[0].Thickness, l[0].GetSupplied())
	}
	if l[2].GetThickness() != 100_000 || l[2].GetEpsilonR() != 4.2 || l[2].GetLossTangent() != 0.02 {
		t.Errorf("dielectric 1 = %v, want the file's 0.1 mm and 4.2 kept and the loss tangent filled", l[2])
	}
	if !reflect.DeepEqual(l[2].GetSupplied(), []string{"loss_tangent"}) {
		t.Errorf("dielectric 1 supplied %v, want [loss_tangent]", l[2].GetSupplied())
	}
	if l[4].GetMaterial() != "PR2116" || l[4].GetEpsilonR() != 4.1 || !reflect.DeepEqual(l[4].GetSupplied(), []string{"material", "epsilon_r", "loss_tangent"}) {
		t.Errorf("dielectric 2 = %v, want PR2116, 4.1 and 0.02 supplied", l[4])
	}
	if l[1].GetSupplied() != nil || l[3].GetSupplied() != nil {
		t.Errorf("copper rows the table does not name were marked supplied")
	}
	var notes []string
	for _, rn := range b.GetReadNotes() {
		notes = append(notes, rn.GetField()+"="+rn.GetValue())
	}
	if want := []string{"Dielectric 1 thickness=0.12 mm", "Dielectric 1 epsilon_r=4.5"}; !reflect.DeepEqual(notes, want) {
		t.Errorf("read notes = %v, want %v: the file's values stand and the table's differing ones are noted", notes, want)
	}
}

// A KiCad stack names a dielectric's sublayers alike, so rows of one name fill the stack's rows of
// that name in order.
func TestSupplyMatchesSublayersInOrder(t *testing.T) {
	b := &geom.BoardGeometry{UnitNm: 1, Stackup: &geom.Stackup{Layers: []*geom.StackLayer{
		{Name: "dielectric 1", Kind: "dielectric"},
		{Name: "dielectric 1", Kind: "dielectric"},
	}}}
	if err := Supply(b, table(t, "layer,epsilon_r\ndielectric 1,3.96\ndielectric 1,4.1\n"), "t.csv"); err != nil {
		t.Fatal(err)
	}
	if l := b.GetStackup().GetLayers(); l[0].GetEpsilonR() != 3.96 || l[1].GetEpsilonR() != 4.1 {
		t.Errorf("sublayers = %v and %v, want 3.96 then 4.1", l[0].GetEpsilonR(), l[1].GetEpsilonR())
	}
	err := Supply(b, table(t, "layer,epsilon_r\ndielectric 1,3.96\ndielectric 1,4.1\ndielectric 1,4.2\n"), "t.csv")
	if err == nil || !strings.Contains(err.Error(), `line 4: the board's stack has only 2 layer(s) named "dielectric 1"`) {
		t.Errorf("a third dielectric 1 = %v, want it refused", err)
	}
}

// A table naming a layer the stack lacks, or giving a layer the wrong kind, fails rather than
// supplying nothing quietly.
func TestSupplyRefusesALayerTheStackLacks(t *testing.T) {
	for _, c := range []struct{ csv, want string }{
		{"layer,epsilon_r\ndielectric 9,4.1\n", `line 2: the board's stack has no layer "dielectric 9"`},
		{"layer,kind\nF.Cu,dielectric\n", "line 2: names F.Cu a dielectric layer, and the board's file says copper"},
	} {
		err := Supply(boardWithGaps(), table(t, c.csv), "t.csv")
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Supply(%q) = %v, want %q", c.csv, err, c.want)
		}
	}
}

// A board whose file states no stack takes the table as its stack, and each row says the table
// supplied it.
func TestSupplyBuildsTheStackWhenTheFileHasNone(t *testing.T) {
	b := &geom.BoardGeometry{UnitNm: 1, Layers: []*geom.BoardLayer{{Name: "F.Cu"}, {Name: "B.Cu"}}}
	err := Supply(b, table(t, "layer,kind,thickness_mm,epsilon_r\nF.Cu,copper,0.035,\ncore,dielectric,1.5,4.5\nB.Cu,copper,0.035,\n"), "t.csv")
	if err != nil {
		t.Fatal(err)
	}
	l := b.GetStackup().GetLayers()
	if len(l) != 3 || l[0].GetLayer() != "F.Cu" || l[1].GetLayer() != "" || l[1].GetThickness() != 1_500_000 || l[1].GetEpsilonR() != 4.5 {
		t.Fatalf("stack = %v, want F.Cu, a 1.5 mm core of er 4.5, B.Cu", l)
	}
	for _, r := range l {
		if !reflect.DeepEqual(r.GetSupplied(), []string{"row"}) {
			t.Errorf("%s supplied %v, want [row]", r.GetName(), r.GetSupplied())
		}
	}
	if err := Supply(&geom.BoardGeometry{}, table(t, "layer,thickness_mm\ncore,1.5\n"), "t.csv"); err == nil || !strings.Contains(err.Error(), "needs its kind") {
		t.Errorf("a row with no kind for a board with no stack = %v, want it refused", err)
	}
}

// ReadTable refuses an unknown column and a value that is not a number, naming the line.
func TestReadTableNamesTheLineItCannotRead(t *testing.T) {
	for _, c := range []struct{ csv, want string }{
		{"layer,er\nF.Cu,4\n", `line 1: column "er" is not one of`},
		{"kind\ncopper\n", "line 1: the header names no layer column"},
		{"layer,epsilon_r\nF.Cu,four\n", `line 2: epsilon_r "four" is not a number`},
		{"layer,thickness_mm\n,0.1\n", "line 2: the row names no layer"},
	} {
		if _, err := ReadTable(strings.NewReader(c.csv)); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("ReadTable(%q) = %v, want %q", c.csv, err, c.want)
		}
	}
}

// WriteTable writes the stack with its gaps left empty, and reading it back supplies nothing new.
func TestWriteTableRoundTrips(t *testing.T) {
	b := boardWithGaps()
	var buf bytes.Buffer
	if err := WriteTable(&buf, b.GetStackup(), 1); err != nil {
		t.Fatal(err)
	}
	want := "layer,kind,thickness_mm,material,type,epsilon_r,loss_tangent\n" +
		"F.SilkS,silk,,,,,\n" +
		"F.Cu,copper,0.035,,,,\n" +
		"dielectric 1,dielectric,0.1,FR4,,4.2,\n" +
		"B.Cu,copper,0.035,,,,\n" +
		"dielectric 2,dielectric,0.2,,,,\n"
	if buf.String() != want {
		t.Fatalf("table =\n%s\nwant\n%s", buf.String(), want)
	}
	if err := Supply(b, table(t, buf.String()), "t.csv"); err != nil {
		t.Fatal(err)
	}
	for _, l := range b.GetStackup().GetLayers() {
		if l.GetSupplied() != nil {
			t.Errorf("%s supplied %v from its own export, want nothing", l.GetName(), l.GetSupplied())
		}
	}
	if len(b.GetReadNotes()) != 0 {
		t.Errorf("read notes %v from its own export, want none", b.GetReadNotes())
	}
}
