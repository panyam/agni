package formats

import (
	"path/filepath"
	"slices"
	"sort"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/boardlayer"
)

// docRows counts the graphics and texts a board draws on each documentation layer (agni issue 2079),
// keyed by layer name.
func docRows(g *geom.BoardGeometry) (drawn, texts map[string]int) {
	drawn, texts = map[string]int{}, map[string]int{}
	for _, gr := range g.GetGraphics() {
		if boardlayer.DocKind(gr.GetLayer()) != "" {
			drawn[gr.GetLayer()]++
		}
	}
	for _, tx := range g.GetTexts() {
		if boardlayer.DocKind(tx.GetLayer()) != "" {
			texts[tx.GetLayer()]++
		}
	}
	return drawn, texts
}

// docLayerNames lists the layers drawn or texts name, sorted.
func docLayerNames(drawn, texts map[string]int) []string {
	set := map[string]bool{}
	for k := range drawn {
		set[k] = true
	}
	for k := range texts {
		set[k] = true
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// TestAllegroDocumentLayersMatchTheExtract holds the BeagleBone AI's documentation rows to the
// extract Allegro wrote from it, which names each drawing's class and subclass (agni issue 2079).
// Each subclass the reader keeps draws as many segments and texts as the extract lists for it.
func TestAllegroDocumentLayersMatchTheExtract(t *testing.T) {
	_, g, x := readAllegroSample(t)
	drawn, texts := docRows(g)
	want := []struct {
		layer, sub string
	}{
		{"BOARD GEOMETRY/DIMENSION.Doc", "BOARD GEOMETRY/DIMENSION"},
		{"BOARD GEOMETRY/ASSEMBLY_NOTES.Assy", "BOARD GEOMETRY/ASSEMBLY_NOTES"},
		{"F.BOARD GEOMETRY/ASSEMBLY_TOP.Assy", "BOARD GEOMETRY/ASSEMBLY_TOP"},
		{"B.BOARD GEOMETRY/ASSEMBLY_BOTTOM.Assy", "BOARD GEOMETRY/ASSEMBLY_BOTTOM"},
		{"MANUFACTURING/NCLEGEND-1-12.DrillDwg", "MANUFACTURING/NCLEGEND-1-12"},
		{"DRAWING FORMAT/OUTLINE.Doc", "DRAWING FORMAT/OUTLINE"},
		// TSILK and BSILK are subclasses the designer added, each with one text. Their names say no
		// kind, so they are documents.
		{"BOARD GEOMETRY/TSILK.Doc", "BOARD GEOMETRY/TSILK"},
		{"BOARD GEOMETRY/BSILK.Doc", "BOARD GEOMETRY/BSILK"},
	}
	for _, w := range want {
		t.Logf("%s: %d segments, %d texts", w.layer, drawn[w.layer], texts[w.layer])
		if drawn[w.layer] != x.drawn[w.sub] || texts[w.layer] != x.texts[w.sub] {
			t.Errorf("%s draws %d segments and %d texts, the extract lists %d and %d for %s",
				w.layer, drawn[w.layer], texts[w.layer], x.drawn[w.sub], x.texts[w.sub], w.sub)
		}
	}
	if got := docLayerNames(drawn, texts); len(got) != len(want) {
		t.Errorf("documentation rows %v, want the %d above", got, len(want))
	}
}

// TestAllegroODBJobsDrawTheirDocumentLayers reads pc069's two MISC DOCUMENT layers (agni issue
// 2079). DRILL-1-6 is the drill drawing of the board's 1-6 span, and OUTLINE a document.
func TestAllegroODBJobsDrawTheirDocumentLayers(t *testing.T) {
	_, g := readBoth(t, "../../tools/samples/odb/allegro/pc069/pc069c_toplevel_25.odb.tgz")
	drawn, texts := docRows(g)
	got := docLayerNames(drawn, texts)
	if want := []string{"DRILL-1-6.DrillDwg", "OUTLINE.Doc"}; !slices.Equal(got, want) {
		t.Errorf("documentation rows %v, want %v", got, want)
	}
	for _, l := range got {
		t.Logf("%s: %d graphics, %d texts", l, drawn[l], texts[l])
		if drawn[l]+texts[l] == 0 {
			t.Errorf("%s draws nothing", l)
		}
	}
}

// TestParasdrsDocumentLayersFollowEachFilesTyping reads parasdr's documentation layers from its two
// exports (agni issue 2079). The IPC-2581 export types SMASK_TOP and SMASK_BOTTOM ASSEMBLY, and the
// ODX export types the same layers DOCUMENT, with nothing in the name to say assembly. Each read
// follows its own file. ODX types OUTLINE DOCUMENT too, and IPC-2581 types it BOARD_OUTLINE, the
// board's edge. The IPC-2581 export draws each assembly polyline as one graphic, and the ODX export
// draws each of its segments as one.
func TestParasdrsDocumentLayersFollowEachFilesTyping(t *testing.T) {
	cases := []struct {
		file string
		want []string
	}{
		{"parasdr_ipc2581.xml", []string{"B.SMASK_BOTTOM.Assy", "F.SMASK_TOP.Assy"}},
		{"parasdr_odb++.xml", []string{"B.smask_bottom.Doc", "F.smask_top.Doc", "outline.Doc"}},
	}
	for _, c := range cases {
		g, err := (&Loader{}).BoardGeometry(filepath.Join(parasdr, c.file))
		if err != nil {
			t.Fatal(err)
		}
		drawn, texts := docRows(g)
		got := docLayerNames(drawn, texts)
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: documentation rows %v, want %v", c.file, got, c.want)
		}
		for _, l := range got {
			t.Logf("%s %s: %d graphics, %d texts", c.file, l, drawn[l], texts[l])
		}
	}
}

// TestAltiumMechanicalLayersAreDocumentRows reads the OSP carrier's and foxBMS master's mechanical
// layers as documentation rows named as Board6 names them (agni issue 2079). Altium types a
// mechanical layer no closer than its number, so its name gives the kind. Every enabled mechanical
// layer that draws has a row. foxBMS's master draws 5 tracks and 3 arcs on Mechanical 16. Board6
// leaves that layer disabled and Altium does not show it, so it has no row.
func TestAltiumMechanicalLayersAreDocumentRows(t *testing.T) {
	cases := []struct {
		file string
		want []string
	}{
		{"../../tools/samples/altium/osp-carrier-v8/OSP_Carrier_V8.PcbDoc", []string{"Mechanical 13.Doc", "Mechanical 14.Doc",
			"Mechanical 15.Doc", "Mechanical 16.Doc", "Mechanical 2.Doc", "Mechanical 3.Doc", "Mechanical 4.Doc"}},
		{"../../tools/samples/altium/foxbms/hw-master/master.PcbDoc", []string{"Dimension.Doc", "F.Assembly Text Top.Assy",
			"B.Assembly Text Bottom.Assy", "F.Courtyard Top.Doc", "Mechanical 13.Doc", "Mechanical 2.Doc"}},
	}
	for _, c := range cases {
		_, g := readBoth(t, c.file)
		drawn, texts := docRows(g)
		got := docLayerNames(drawn, texts)
		want := append([]string(nil), c.want...)
		sort.Strings(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: documentation rows %v, want %v", filepath.Base(c.file), got, want)
		}
		for _, l := range got {
			t.Logf("%s %s: %d graphics, %d texts", filepath.Base(c.file), l, drawn[l], texts[l])
		}
	}
}
