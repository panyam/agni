package formats

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/classify"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"google.golang.org/protobuf/proto"
)

// TestSymbolOpenerRecursive points a --symbol-path at a library ROOT. gEDA/Lepton libs sort symbols
// into analog/, power/, and so on. The test checks that a symbol in a subdirectory resolves, and that
// a top-level file in an earlier dir still wins over a subtree match.
func TestSymbolOpenerRecursive(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "analog"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "analog", "resistor-1.sym"), []byte("SUBDIR"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A same-named top-level file in an earlier dir must take precedence over the subtree match.
	top := t.TempDir()
	if err := os.WriteFile(filepath.Join(top, "resistor-1.sym"), []byte("TOP"), 0o644); err != nil {
		t.Fatal(err)
	}

	open := (&Loader{SymbolPaths: []string{root}}).symbolOpener(filepath.Join(t.TempDir(), "x.sch"))
	data, err := open("resistor-1.sym")
	if err != nil || string(data) != "SUBDIR" {
		t.Fatalf("bare ref against a lib root = (%q, %v), want the subdir symbol", data, err)
	}
	if _, err := open("missing.sym"); err == nil {
		t.Error("missing symbol resolved; want an error")
	}

	openPrec := (&Loader{SymbolPaths: []string{top, root}}).symbolOpener(filepath.Join(t.TempDir(), "x.sch"))
	if data, err := openPrec("resistor-1.sym"); err != nil || string(data) != "TOP" {
		t.Errorf("precedence = (%q, %v), want the top-level file in the earlier dir (TOP)", data, err)
	}
}

// TestEDIFExtensionsRegistered pins that all three conventional EDIF-netlist suffixes resolve
// to the EDIF reader. Our fixtures use .edn, and real exports and the corpus use .edf/.edif.
// Matching is case-insensitive, so .EDF resolves too. Once only .edn was wired, and the corpus was
// invisible in the tree and the CLI. This test guards against that regression.
func TestEDIFExtensionsRegistered(t *testing.T) {
	for _, name := range []string{"x.edn", "x.edf", "x.edif", "x.EDF"} {
		f := ByExt(name)
		if f == nil || f.Name != "edif" || f.Design == nil {
			t.Errorf("%s: want the EDIF netlist reader, got %+v", name, f)
		}
	}
}

// TestRegistryConsistency guards the one-entry-per-format invariant. Every entry has a label and at
// least one reader. The derived capability sets agree with the dispatch, so an extension is readable
// iff the registry says so.
func TestRegistryConsistency(t *testing.T) {
	if len(byExt) == 0 {
		t.Fatal("empty format registry")
	}
	for ext, f := range byExt {
		if f.Ext != ext {
			t.Errorf("%s: registered under %q but Ext=%q", ext, ext, f.Ext)
		}
		if f.Name == "" {
			t.Errorf("%s: no UI label", ext)
		}
		if f.Design == nil && f.Geometry == nil {
			t.Errorf("%s: neither a netlist nor a geometry reader", ext)
		}
		if HasNetlist("x"+ext) != (f.Design != nil) || HasFaithful("x"+ext) != (f.Geometry != nil) {
			t.Errorf("%s: capability accessors disagree with the entry", ext)
		}
	}
}

// TestKicadProjectNetClass covers WS1-037. Net-class membership lives only in the .kicad_pro
// net_settings and not in the sch/pcb, so a project read stamps ir.Net.net_classes. It also covers
// the WS1-050 cardinality end to end. An explicit assignment names SIG, AND two patterns match it.
// All three memberships must survive the loader, not just whichever resolved first.
// wirenet.kicad_sch yields a net named "/SIG", KiCad's name for a root-sheet label.
func TestKicadProjectNetClass(t *testing.T) {
	sch, err := os.ReadFile("../kicad/testdata/wirenet.kicad_sch")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "board.kicad_sch"), sch, 0o644); err != nil {
		t.Fatal(err)
	}
	pro := `{"net_settings":{
	  "netclass_assignments": {"/SIG": ["Critical"]},
	  "netclass_patterns": [
	    {"netclass":"HighSpeed","pattern":"/SIG"},
	    {"netclass":"Diagnostic","pattern":"/S*"}
	  ]}}`
	if err := os.WriteFile(filepath.Join(dir, "board.kicad_pro"), []byte(pro), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := (&Loader{}).ReadDesign(filepath.Join(dir, "board.kicad_pro"))
	if err != nil {
		t.Fatal(err)
	}
	var sig *ir.Net
	for _, n := range d.Nets {
		if n.Name == "/SIG" {
			sig = n
		}
	}
	if sig == nil {
		t.Fatalf("SIG net not found in %v", d.Nets)
	}
	want := []string{"Critical", "Diagnostic", "HighSpeed"}
	if !slices.Equal(sig.NetClasses, want) {
		t.Errorf("SIG net_classes = %v, want %v (populated from .kicad_pro)", sig.NetClasses, want)
	}
}

// TestUnknownExtensionErrorListsAll pins the unknown-extension error to the generated
// extension list, so it can no longer drift from the registry (it used to omit .sch).
func TestUnknownExtensionErrorListsAll(t *testing.T) {
	_, err := (&Loader{}).ReadDesign("board.bogus")
	if err == nil {
		t.Fatal("want an error for an unknown extension")
	}
	// The exact generated list, because a substring check would pass ".sch" via ".kicad_sch". The
	// old hand-written message had exactly that drift.
	want := "(have: " + strings.Join(NetlistExts(), ", ") + ")"
	if !strings.Contains(err.Error(), want) || !strings.Contains(want, ", .sch,") {
		t.Errorf("unknown-extension error = %v, want it to carry %q including a bare .sch entry", err, want)
	}
}

// TestReadDesignStampsDeviceClasses proves the ingestion classify pass runs inside ReadDesign
// (WS3-071). A design read through the Loader carries the normalized device_classes set with no
// separate call, so every format is classified at the same edge. basic.edn's R1/R2 read as resistors
// and U1 as an IC.
func TestReadDesignStampsDeviceClasses(t *testing.T) {
	d, err := (&Loader{}).ReadDesign("../edif/testdata/basic.edn")
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	want := map[string]string{"R1": "resistor", "R2": "resistor", "U1": "ic"}
	got := map[string][]string{}
	for _, c := range d.Components {
		got[c.RefDes] = classify.ClassNames(c)
	}
	for ref, cls := range want {
		if len(got[ref]) != 1 || got[ref][0] != cls {
			t.Errorf("%s device_classes = %v, want [%s]", ref, got[ref], cls)
		}
	}
}

func TestFaithfulUnavailableSuggestsGrid(t *testing.T) {
	// Every non-geometry extension must fail faithful with a pointer to an auto-layout.
	for _, ext := range []string{".edn", ".xml", ".cvg", ".kicad_pcb", ".foo"} {
		err := faithfulUnavailable(ext)
		if err == nil || !strings.Contains(err.Error(), "--layout=grid") {
			t.Errorf("%s: want an error suggesting --layout=grid, got %v", ext, err)
		}
	}
	// The error lists every extension that does carry geometry (agni issue 766).
	if err := faithfulUnavailable(".foo"); !strings.Contains(err.Error(), ".kicad_sch") || !strings.Contains(err.Error(), ".eds") {
		t.Errorf("want the geometry extensions listed, got %v", err)
	}
}

func TestResolveGeometryRouting(t *testing.T) {
	// Auto-layout on a netlist works; faithful on the same netlist fails with guidance;
	// faithful on a geometry-bearing .eds works. Uses sibling-package fixtures.
	l := &Loader{}
	if g, err := l.ResolveGeometry("../edif/testdata/basic.edn", "grid", nil, SymbolsGlyph); err != nil || len(g.Sheets) != 1 {
		t.Errorf("grid on .edn: want 1 sheet no error, got sheets=%d err=%v", sheetCount(g), err)
	}
	if _, err := l.ResolveGeometry("../edif/testdata/basic.edn", "faithful", nil, SymbolsGlyph); err == nil || !strings.Contains(err.Error(), "--layout=grid") {
		t.Errorf("faithful on .edn: want guidance to --layout=grid, got %v", err)
	}
	if g, err := l.ResolveGeometry("../edif/testdata/sample.eds", "faithful", nil, SymbolsGlyph); err != nil || len(g.Sheets) == 0 {
		t.Errorf("faithful on .eds: want sheets no error, got sheets=%d err=%v", sheetCount(g), err)
	}
}

// An EDIF schematic (.eds) is dual-capability. Its schematic view states explicit netlist
// connectivity. So ReadDesign yields a netlist you can query, check and diff, AND the same file
// renders faithfully. The registry wires this "query any format that has a netlist" property,
// rather than gating it by extension.
func TestEdsIsDualCapability(t *testing.T) {
	l := &Loader{}
	d, err := l.ReadDesign("../edif/testdata/sample.eds")
	if err != nil {
		t.Fatalf("ReadDesign(.eds): want a netlist, got err %v", err)
	}
	if len(d.GetComponents()) == 0 || len(d.GetNets()) == 0 {
		t.Errorf(".eds netlist empty: components=%d nets=%d, want both non-zero", len(d.GetComponents()), len(d.GetNets()))
	}
	if g, err := l.ResolveGeometry("../edif/testdata/sample.eds", "faithful", nil, SymbolsGlyph); err != nil || len(g.Sheets) == 0 {
		t.Errorf("same .eds must still render faithfully: sheets=%d err=%v", sheetCount(g), err)
	}
}

// TestResolveGeometryFaithfulSymbols covers partial-faithful mode (WS7-031), an auto-layout that
// draws the design's own symbols when they exist and falls back to glyphs when the format has none.
func TestResolveGeometryFaithfulSymbols(t *testing.T) {
	l := &Loader{}
	g, err := l.ResolveGeometry("../kicad/testdata/geom.kicad_sch", "grid", nil, SymbolsFaithful)
	if err != nil {
		t.Fatalf("faithful symbols on .kicad_sch: %v", err)
	}
	real := false
	for _, s := range g.GetSymbols() {
		if !strings.HasPrefix(s.GetCellRef(), "__node") { // synthetic glyphs/box are __node*
			real = true
		}
	}
	if !real {
		t.Error("faithful symbols: expected the design's own library symbol in the layout, got only synthetic")
	}

	// A netlist-only format has no symbols to be faithful to. Faithful then GRACEFULLY FALLS BACK
	// to glyphs rather than erroring. Say a viewer still has faithful selected from a previous file.
	// It draws the netlist graph instead of failing the request.
	g2, err := l.ResolveGeometry("../edif/testdata/basic.edn", "grid", nil, SymbolsFaithful)
	if err != nil {
		t.Fatalf("faithful on .edn should fall back to glyphs, not error: %v", err)
	}
	for _, s := range g2.GetSymbols() {
		if !strings.HasPrefix(s.GetCellRef(), "__node") {
			t.Errorf(".edn faithful fallback drew a non-synthetic symbol %q; want only glyphs", s.GetCellRef())
		}
	}
}

func sheetCount(g *geom.SchematicGeometry) int {
	if g == nil {
		return -1
	}
	return len(g.Sheets)
}

// TestIPCDeclaredNetRoleEndToEnd covers WS1-051 through the whole ingestion path. The ipc2581
// reader translates LogicalNet/@netClass into the role vocabulary. The loader's shared
// StampNetRoles pass unions that with the naming lexicon. The result reaches ir.Net.roles, and every
// ground/rail-scoped rule reads that field. No naming convention can recover a role from the name
// N$17, so N$17 gets its role only because the source declared it.
func TestIPCDeclaredNetRoleEndToEnd(t *testing.T) {
	d, err := (&Loader{}).ReadDesign("../ipc2581/testdata/board.xml")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"N$17":        {"ground"}, // declared only; the name says nothing
		"GND":         {"ground"}, // declared and name-derived agree, recorded once
		"VCC":         {"rail"},
		"SIGNAL_ONLY": nil, // netClass SIGNAL names no role, and neither does the name
	}
	for _, n := range d.Nets {
		w, tracked := want[n.Name]
		if !tracked {
			continue
		}
		if !slices.Equal(classify.RoleTokens(n), w) {
			t.Errorf("roles(%q) = %v, want %v", n.Name, classify.RoleTokens(n), w)
		}
		delete(want, n.Name)
	}
	if len(want) > 0 {
		t.Errorf("nets never seen in the read: %v", want)
	}
}

// A sheet agni draws reads the design without a datasheet corpus's classes, so the drawing is the
// same whatever the corpus holds (agni issue 2501). U1's datasheet makes it a tvs, which has a glyph
// of its own, so a drawing that read the corpus would draw U1 as a tvs rather than an ic box. The
// design read keeps the corpus's class, since checks and queries judge by it.
func TestADrawingIsTheSameWithOrWithoutTheCorpus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d.tel")
	tel := "$PACKAGES\n'SOT23' ! 'XQ7731' ; U1\n'R0603' ! 'RES' ; R1\n$NETS\n'VIN' ;  U1.1 R1.1\n'GND' ;  U1.2 R1.2\n$END\n"
	if err := os.WriteFile(path, []byte(tel), 0o600); err != nil {
		t.Fatal(err)
	}
	corpus := func(mpn, _ string) string {
		if mpn == "XQ7731" {
			return "tvs"
		}
		return ""
	}
	with, without := &Loader{DeviceClassFor: corpus}, &Loader{}
	d, err := with.ReadDesign(path)
	if err != nil {
		t.Fatal(err)
	}
	if u1 := componentByRef(d, "U1"); u1 == nil || !slices.Contains(classify.ClassNames(u1), "tvs") {
		t.Fatalf("the design read under the corpus gives U1 classes %v; want tvs among them, or the drawing shows nothing", classify.ClassNames(u1))
	}
	for _, layout := range []string{"grid", "layered"} {
		a, err := with.ResolveGeometry(path, layout, nil, SymbolsGlyph)
		if err != nil {
			t.Fatal(err)
		}
		b, err := without.ResolveGeometry(path, layout, nil, SymbolsGlyph)
		if err != nil {
			t.Fatal(err)
		}
		if len(a.GetSheets()) == 0 {
			t.Fatalf("%s drew no sheet", layout)
		}
		if !proto.Equal(a, b) {
			t.Errorf("the %s drawing differs with the corpus and without it; want one drawing", layout)
		}
	}
}

func componentByRef(d *ir.Design, ref string) *ir.Component {
	for _, c := range d.GetComponents() {
		if c.GetRefDes() == ref {
			return c
		}
	}
	return nil
}
