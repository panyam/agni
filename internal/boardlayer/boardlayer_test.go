package boardlayer

import "testing"

func TestCopperNamesRunTopToBottom(t *testing.T) {
	got := []string{CopperName(0, 4), CopperName(1, 4), CopperName(2, 4), CopperName(3, 4), CopperName(0, 1)}
	want := []string{"F.Cu", "In1.Cu", "In2.Cu", "B.Cu", "F.Cu"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("CopperName case %d: %q, want %q", i, got[i], want[i])
		}
	}
}

// A documentation layer's name keeps its source name, takes its side's prefix, and ends with its
// kind's suffix, which DocKind reads back (agni issue 2079).
func TestADocumentationLayerNameCarriesItsKind(t *testing.T) {
	cases := []struct {
		kind, side, source, name string
	}{
		{KindAssembly, "front", "ASSY_TOP", "F.ASSY_TOP.Assy"},
		{KindAssembly, "back", "Assembly Text Bottom", "B.Assembly Text Bottom.Assy"},
		{KindDrillDrawing, "", "NCLEGEND-1-6", "NCLEGEND-1-6.DrillDwg"},
		{KindDocument, "", "DIMENSION", "DIMENSION.Doc"},
		{"unknown", "", "NOTES", "NOTES.Doc"},
	}
	for _, c := range cases {
		got := DocName(c.kind, c.side, c.source)
		if got != c.name {
			t.Errorf("DocName(%q, %q, %q) = %q, want %q", c.kind, c.side, c.source, got, c.name)
		}
		want := c.kind
		if !IsDocKind(want) {
			want = KindDocument
		}
		if k := DocKind(got); k != want {
			t.Errorf("DocKind(%q) = %q, want %q", got, k, want)
		}
	}
	for _, layer := range []string{"F.Cu", "F.SilkS", "F.Fab", "F.CrtYd", "Dwgs.User", "Cmts.User", "Edge.Cuts", "User.1", "Margin"} {
		if k := DocKind(layer); k != "" {
			t.Errorf("DocKind(%q) = %q, want none", layer, k)
		}
	}
}

// A source's documentation layer name gives its kind and side when it says them.
func TestASourceNameGivesADocumentationKindAndSide(t *testing.T) {
	cases := []struct{ source, kind, side string }{
		{"ASSY_TOP", KindAssembly, "front"},
		{"Assembly Text Bottom", KindAssembly, "back"},
		{"ASSEMBLY_NOTES", KindAssembly, ""},
		{"DRILL-1-6", KindDrillDrawing, ""},
		{"NCLEGEND-1-12", KindDrillDrawing, ""},
		{"Drill Drawing", KindDrillDrawing, ""},
		{"DIMENSION", KindDocument, ""},
		{"SMASK_BOT", KindDocument, "back"},
		{"DESKTOP", KindDocument, ""},
		{"Mechanical 13", KindDocument, ""},
	}
	for _, c := range cases {
		if k := DocKindOf(c.source); k != c.kind {
			t.Errorf("DocKindOf(%q) = %q, want %q", c.source, k, c.kind)
		}
		if s := DocSide(c.source); s != c.side {
			t.Errorf("DocSide(%q) = %q, want %q", c.source, s, c.side)
		}
	}
}
