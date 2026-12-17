package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/native"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/agni/service"
	"github.com/panyam/goapplib/storage/mounts"
)

// newDesignSvc builds a DesignViewService over the os-backed adapters for the given mounts (no native
// tools enabled, default render style), the same composition serve.go wires.
func newDesignSvc(mounts []mounts.Mount) *service.DesignViewService {
	return newDesignSvcNative(mounts, nil)
}

// newDesignSvcNative is newDesignSvc with a native-tool allowlist, for the native-gate tests.
func newDesignSvcNative(mounts []mounts.Mount, enabled map[string]bool) *service.DesignViewService {
	return service.NewDesignViewService(
		// The loader's newLoader() matches serve.go. Leaving it nil was survivable only because the
		// edif fixtures resolve no external symbol library, so the nil reader was never
		// dereferenced; a kicad schematic with a sym-lib reference panics on it.
		servedHost(tableOf(mounts), nil),
		&osNative{mounts: tableOf(mounts), enabled: enabled, cache: native.NewCache()},
		render.Style{},
		testProjectResolver(mounts),
	)
}

// testProjectResolver composes the project ports exactly as serve.go does, so a fixture with a
// descriptor is read under its own config here too. It builds the resolver from the mounts rather
// than passing nil. So these tests exercise the served composition rather than a simplified one.
func testProjectResolver(ms []mounts.Mount) *service.ProjectResolver {
	return &service.ProjectResolver{
		Store:  projects.NewFSStore(projectTrees(ms)...),
		Config: &osProjectConfig{mounts: tableOf(ms), served: true},
	}
}

// newCheckSvc builds a CheckService over the same os-backed loader, with the built-in catalog.
func newCheckSvc(mounts []mounts.Mount) *service.CheckService {
	return service.NewCheckService(servedHost(tableOf(mounts), nil), check.DefaultCatalog(), nil, "", nil, nil)
}

// designFixtureSvc mounts the shared edif testdata (basic.edn netlist, sample.eds geometry)
// relative to this package.
func designFixtureSvc(t *testing.T) *service.DesignViewService {
	t.Helper()
	return newDesignSvc(edifFixtureMounts(t))
}

func edifFixtureMounts(t *testing.T) []mounts.Mount {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "readers", "edif", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	return []mounts.Mount{mountset.Folder("t", root)}
}

func TestDesignViewServiceGetSummary(t *testing.T) {
	svc := designFixtureSvc(t)
	get := func(path string) (*webapi.GetSummaryResponse, error) {
		return svc.GetSummary(context.Background(), &webapi.GetSummaryRequest{Snapshot: snapOf(t, svc.Snapshots(), uriStr("t", path))})
	}
	// A malformed URI arrives as a STRING from the wire, so it is sent verbatim rather than built.
	// uriStr would reject it before the service ever saw it, which is the guarantee, not the test.
	getRaw := func(uri string) (*webapi.Snapshot, error) {
		return svc.Snapshots().Ingest(context.Background(), &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: uri}})
	}

	t.Run("netlist gets grid layout, sheets, and IR counts", func(t *testing.T) {
		msg, err := get("basic.edn")
		if err != nil {
			t.Fatal(err)
		}
		if msg.GetLayout() != "grid" {
			t.Errorf("layout = %q, want grid", msg.GetLayout())
		}
		if len(msg.GetSheets()) == 0 {
			t.Error("want at least one drawable sheet")
		}
		if msg.GetComponentCount() == 0 || msg.GetNetCount() == 0 {
			t.Errorf("want non-zero IR counts, got components=%d nets=%d", msg.GetComponentCount(), msg.GetNetCount())
		}
	})

	t.Run("eds gets faithful layout and sheets", func(t *testing.T) {
		msg, err := get("sample.eds")
		if err != nil {
			t.Fatal(err)
		}
		if msg.GetLayout() != faithfulLayout {
			t.Errorf("layout = %q, want faithful", msg.GetLayout())
		}
		if len(msg.GetSheets()) == 0 {
			t.Error("want at least one faithful sheet")
		}
	})

	t.Run("unknown mount classifies as not-found", func(t *testing.T) {
		_, err := getRaw("mount://nope/basic.edn")
		if !errors.Is(err, service.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})

	// A traversal is now refused when the URI is PARSED rather than when the path is joined, so it
	// classifies as an invalid argument. With the typed URI the check happens once, at the edge, and
	// no adapter below it can be reached with an escaping value.
	t.Run("traversal is refused at the parse", func(t *testing.T) {
		_, err := getRaw("mount://t/../../secret")
		if !errors.Is(err, service.ErrInvalidArgument) {
			t.Fatalf("want ErrInvalidArgument, got %v", err)
		}
	})

	t.Run("a bare path is not an artifact URI", func(t *testing.T) {
		if _, err := getRaw("basic.edn"); !errors.Is(err, service.ErrInvalidArgument) {
			t.Fatalf("want ErrInvalidArgument, got %v", err)
		}
	})
}

func TestDesignViewServiceCheckDesign(t *testing.T) {
	// A self-contained netlist fixture with known violations. Two I2C nets have no pull-up
	// (i2c-pull-up), and a resistor is on no net (unconnected-component). basic.edn is clean, so it
	// would not exercise the endpoint.
	fixture := `(edif CHK
  (edifVersion 2 0 0)
  (design CHK (cellRef TOP (libraryRef LIB)))
  (library LIB
    (cell TOP
      (view V (viewType NETLIST) (interface)
        (contents
          (instance U1 (viewRef V (cellRef IC)) (designator "U1"))
          (instance U2 (viewRef V (cellRef IC)) (designator "U2"))
          (instance R9 (viewRef V (cellRef RES)) (designator "R9"))
          (net SDA (joined (portRef 5 (instanceRef U1)) (portRef 5 (instanceRef U2))))
          (net SCL (joined (portRef 6 (instanceRef U1)) (portRef 6 (instanceRef U2)))))))))
`
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "chk.edn"), []byte(fixture), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := newCheckSvc([]mounts.Mount{mountset.Folder("t", dir)})

	resp, err := svc.CheckDesign(context.Background(), &webapi.CheckDesignRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/chk.edn")})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{} // "rule|subject" -> severity
	for _, f := range resp.GetFindings() {
		got[f.GetRule()+"|"+f.GetSubject().GetRef()] = f.GetSeverity()
	}
	for _, key := range []string{"i2c-pull-up|SDA", "i2c-pull-up|SCL", "unconnected-component|R9"} {
		if _, ok := got[key]; !ok {
			t.Errorf("missing finding %q; got %v", key, got)
		}
	}
	if got["i2c-pull-up|SDA"] != "error" {
		t.Errorf("i2c-pull-up severity = %q, want error", got["i2c-pull-up|SDA"])
	}

	t.Run("unknown mount classifies as not-found", func(t *testing.T) {
		_, err := svc.CheckDesign(context.Background(), &webapi.CheckDesignRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://nope/chk.edn")})
		if !errors.Is(err, service.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})

	t.Run("an EDIF schematic (.eds) checks via its netlist, not an invalid-argument dead end", func(t *testing.T) {
		edif := newCheckSvc(edifFixtureMounts(t)) // sample.eds, an EDIF schematic view, carries a netlist
		_, err := edif.CheckDesign(context.Background(), &webapi.CheckDesignRequest{Snapshot: snapOf(t, edif.Snapshots(), "mount://t/sample.eds")})
		if err != nil {
			t.Fatalf("a .eds now carries a netlist and should check, got %v", err)
		}
	})
}

// TestDesignViewServiceGetCheckReport pins the report pivot on the wire. Sections come worst
// severity first with correct counts, findings group by rule, and each group carries the
// catalog Summary. The conformance fires.edn yields one finding each of error/warning/info,
// exercising the full ordering through the same loader path CheckDesign uses.
func TestDesignViewServiceGetCheckReport(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("testdata", "conformance"))
	if err != nil {
		t.Fatal(err)
	}
	svc := newCheckSvc([]mounts.Mount{mountset.Folder("t", root)})
	resp, err := svc.GetCheckReport(context.Background(), &webapi.GetCheckReportRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/fires.edn")})
	if err != nil {
		t.Fatal(err)
	}
	rep := resp.GetReport()
	if rep.GetSource() != "mount://t/fires.edn" || rep.GetRulesRun() == 0 {
		t.Errorf("report header = %q / %d rules, want the design URI / >0", rep.GetSource(), rep.GetRulesRun())
	}
	var sevs []string
	for _, s := range rep.GetSections() {
		sevs = append(sevs, s.GetSeverity())
		if s.GetCount() != 1 {
			t.Errorf("section %s count = %d, want 1", s.GetSeverity(), s.GetCount())
		}
	}
	if len(sevs) != 3 || sevs[0] != "error" || sevs[1] != "warning" || sevs[2] != "info" {
		t.Errorf("sections = %v, want [error warning info]", sevs)
	}
	g := rep.GetSections()[0].GetRules()[0]
	if g.GetRule() != "i2c-pull-up" || g.GetSummary() == "" {
		t.Errorf("error group = %q (summary %q), want i2c-pull-up with its catalog summary", g.GetRule(), g.GetSummary())
	}
	if len(g.GetFindings()) != 1 || g.GetFindings()[0].GetSubject().GetRef() != "SDA" {
		t.Errorf("i2c-pull-up findings = %v, want [SDA]", g.GetFindings())
	}
}

func TestDesignViewServiceGetExpectations(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "d.edn"), []byte("(edif D (edifVersion 2 0 0))"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "d.edn.expect.yaml"), []byte(`fires:
  single-pin-net: [STUB]
  decoupling-present:
    subjects: [VCC1]
    why: "VCC1 has no cap"
pending:
  net-naming-convention: [BAD]
`), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := newCheckSvc([]mounts.Mount{mountset.Folder("t", dir)})

	resp, err := svc.GetExpectations(context.Background(), &webapi.GetExpectationsRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/d.edn")})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{} // "rule|subject" -> pending
	for _, e := range resp.GetExpectations() {
		for _, s := range e.GetSubjects() {
			got[e.GetRule()+"|"+s] = e.GetPending()
		}
	}
	if p, ok := got["single-pin-net|STUB"]; !ok || p {
		t.Errorf("single-pin-net|STUB pending=%v ok=%v, want present & not pending", p, ok)
	}
	if p, ok := got["net-naming-convention|BAD"]; !ok || !p {
		t.Errorf("net-naming-convention|BAD pending=%v ok=%v, want present & pending", p, ok)
	}
	whyByRule := map[string]string{}
	for _, e := range resp.GetExpectations() {
		whyByRule[e.GetRule()] = e.GetWhy()
	}
	if whyByRule["decoupling-present"] != "VCC1 has no cap" {
		t.Errorf("decoupling-present why = %q, want the sidecar note on the wire", whyByRule["decoupling-present"])
	}
	if whyByRule["single-pin-net"] != "" {
		t.Errorf("short-form entry why = %q, want empty", whyByRule["single-pin-net"])
	}

	t.Run("no sidecar returns empty, not an error", func(t *testing.T) {
		clean := newCheckSvc(edifFixtureMounts(t)) // basic.edn has no sidecar
		r, err := clean.GetExpectations(context.Background(), &webapi.GetExpectationsRequest{Snapshot: snapOf(t, clean.Snapshots(), "mount://t/basic.edn")})
		if err != nil {
			t.Fatalf("missing sidecar should not error: %v", err)
		}
		if len(r.GetExpectations()) != 0 {
			t.Errorf("no sidecar should yield empty, got %d", len(r.GetExpectations()))
		}
	})
}

func TestDesignViewServiceKicadFaithful(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "readers", "kicad", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	svc := newDesignSvc([]mounts.Mount{mountset.Folder("k", root)})

	t.Run("kicad_sch renders faithfully with a packed sheet", func(t *testing.T) {
		d, err := svc.GetSummary(context.Background(), &webapi.GetSummaryRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://k/geom.kicad_sch")})
		if err != nil {
			t.Fatal(err)
		}
		if d.GetLayout() != faithfulLayout {
			t.Fatalf("layout = %q, want faithful", d.GetLayout())
		}
		if len(d.GetSheets()) == 0 {
			t.Fatal("want at least one faithful sheet")
		}
		s, err := svc.GetSheet(context.Background(), &webapi.GetSheetRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://k/geom.kicad_sch")})
		if err != nil {
			t.Fatal(err)
		}
		if sh := s.GetPacked(); sh == nil || len(sh.GetPrimitives()) == 0 {
			t.Fatalf("want a packed sheet with primitives, got %+v", sh)
		}
	})

	// A board opened on its own lists the board alone, and lays no netlist out (agni issue 1466).
	t.Run("kicad_pcb lists its board alone", func(t *testing.T) {
		d, err := svc.GetSummary(context.Background(), &webapi.GetSummaryRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://k/pcb.kicad_pcb")})
		if err != nil {
			t.Fatal(err)
		}
		if d.GetLayout() != "" {
			t.Errorf("kicad_pcb layout = %q, want none", d.GetLayout())
		}
		if s := d.GetSheets(); len(s) != 1 || s[0].GetId() != "board" {
			t.Errorf("kicad_pcb sheets = %v, want the board alone", s)
		}
	})

	// The GetSheet symbols field is honored (WS7-031b). A grid render with FAITHFUL symbols draws
	// the design's own artwork, so its SVG differs from the GLYPH render. Before un-hardcoding the
	// source, both requests produced the same glyph SVG.
	t.Run("grid honors the symbols choice", func(t *testing.T) {
		render := func(sym webapi.SymbolSource) string {
			r, err := svc.GetSheet(context.Background(), &webapi.GetSheetRequest{
				Snapshot: snapOf(t, svc.Snapshots(), "mount://k/geom.kicad_sch"), Layout: "grid",
				Format: webapi.SheetFormat_SHEET_FORMAT_SVG, Symbols: sym,
			})
			if err != nil {
				t.Fatal(err)
			}
			return r.GetSvg()
		}
		if render(webapi.SymbolSource_SYMBOL_SOURCE_GLYPH) == render(webapi.SymbolSource_SYMBOL_SOURCE_FAITHFUL) {
			t.Error("FAITHFUL symbols produced identical SVG to GLYPH — the symbols field was ignored")
		}
	})
}

// TestDesignViewServiceGetLayoutReport covers the report RPC (WS7-029b). Every component is classified with
// a kind, and because KiCad symbols are inline, a faithful request resolves them all as provided.
func TestDesignViewServiceGetLayoutReport(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "readers", "kicad", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	svc := newDesignSvc([]mounts.Mount{mountset.Folder("k", root)})
	get := func(sym webapi.SymbolSource) *webapi.ConversionReport {
		r, err := svc.GetLayoutReport(context.Background(), &webapi.GetLayoutReportRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://k/geom.kicad_sch"), Symbols: sym})
		if err != nil {
			t.Fatal(err)
		}
		return r.GetReport()
	}

	glyph := get(webapi.SymbolSource_SYMBOL_SOURCE_GLYPH)
	if len(glyph.GetComponents()) == 0 {
		t.Fatal("glyph report has no components")
	}
	for _, c := range glyph.GetComponents() {
		if c.GetRefDes() == "" || c.GetKind() == "" {
			t.Errorf("malformed component report: %+v", c)
		}
	}

	provided := 0
	for _, c := range get(webapi.SymbolSource_SYMBOL_SOURCE_FAITHFUL).GetComponents() {
		if c.GetKind() == "provided" {
			provided++
		}
	}
	if provided == 0 {
		t.Error("faithful report: want provided symbols for inline KiCad, got none")
	}
}

func TestSymbolsFor(t *testing.T) {
	if got := formats.SymbolsFor(true); got != symbolsFaithful {
		t.Errorf("formats.SymbolsFor(true) = %q, want %q", got, symbolsFaithful)
	}
	if got := formats.SymbolsFor(false); got != symbolsGlyph {
		t.Errorf("formats.SymbolsFor(false) = %q, want %q", got, symbolsGlyph)
	}
}

func TestDesignViewServiceGetSheetFormats(t *testing.T) {
	svc := designFixtureSvc(t)
	req := func(format webapi.SheetFormat) *webapi.GetSheetRequest {
		return &webapi.GetSheetRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/sample.eds"), Format: format}
	}

	t.Run("SVG format returns an svg document", func(t *testing.T) {
		resp, err := svc.GetSheet(context.Background(), req(webapi.SheetFormat_SHEET_FORMAT_SVG))
		if err != nil {
			t.Fatal(err)
		}
		if svg := resp.GetSvg(); !strings.Contains(svg, "<svg") {
			t.Fatalf("want an <svg> document, got %.60q", svg)
		}
	})

	t.Run("NATIVE format gates as no-tool", func(t *testing.T) {
		_, err := svc.GetSheet(context.Background(), req(webapi.SheetFormat_SHEET_FORMAT_NATIVE))
		if !errors.Is(err, service.ErrNativeNoTool) {
			t.Fatalf("want ErrNativeNoTool, got %v", err)
		}
	})
}

func TestDesignViewServiceMultiSheet(t *testing.T) {
	svc := designFixtureSvc(t)

	t.Run("GetSummary lists both sheets in order", func(t *testing.T) {
		resp, err := svc.GetSummary(context.Background(), &webapi.GetSummaryRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/multisheet.eds")})
		if err != nil {
			t.Fatal(err)
		}
		sheets := resp.GetSheets()
		if len(sheets) != 2 || sheets[0].GetId() != "P1" || sheets[1].GetId() != "P2" {
			t.Fatalf("want [P1 P2], got %+v", sheets)
		}
		// EDIF pages are flat, so both sheets are top-level (no parent).
		if sheets[0].GetParentId() != "" || sheets[1].GetParentId() != "" {
			t.Errorf("want empty parent_id for flat EDIF pages, got %q/%q", sheets[0].GetParentId(), sheets[1].GetParentId())
		}
	})

	packed := func(sheet string) int {
		resp, err := svc.GetSheet(context.Background(), &webapi.GetSheetRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/multisheet.eds"), Sheet: sheet})
		if err != nil {
			t.Fatalf("GetSheet %q: %v", sheet, err)
		}
		return len(resp.GetPacked().GetPrimitives())
	}

	t.Run("sheets select distinct content by id and index", func(t *testing.T) {
		p1, p2 := packed("P1"), packed("P2")
		if p1 == 0 || p2 == 0 || p1 == p2 {
			t.Fatalf("want distinct non-empty sheets, got P1=%d P2=%d primitives", p1, p2)
		}
		// The 0-based index selects the same sheet as the id.
		if byIndex := packed("1"); byIndex != p2 {
			t.Errorf("sheet index 1 = %d primitives, want P2's %d", byIndex, p2)
		}
	})
}

func TestDesignViewServiceKicadHierarchy(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "readers", "kicad", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	svc := newDesignSvc([]mounts.Mount{mountset.Folder("k", root)})
	resp, err := svc.GetSummary(context.Background(), &webapi.GetSummaryRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://k/hier.kicad_sch")})
	if err != nil {
		t.Fatal(err)
	}
	sheets := resp.GetSheets()
	// The edge resolves the sub-sheet's Sheetfile relative to the root, so GetSummary returns
	// the root plus its child with the parent link set.
	if len(sheets) != 2 {
		t.Fatalf("sheets = %d, want 2 (root + sub)", len(sheets))
	}
	if sheets[0].GetParentId() != "" {
		t.Errorf("root parent_id = %q, want empty", sheets[0].GetParentId())
	}
	if sheets[1].GetName() != "Sub A" || sheets[1].GetParentId() != sheets[0].GetId() {
		t.Errorf("sub = (name=%q parent=%q), want (Sub A, %q)", sheets[1].GetName(), sheets[1].GetParentId(), sheets[0].GetId())
	}
}

// TestLayoutAxis covers the layout axis end to end through GetSummary; the pure availableLayouts /
// layoutForFile helpers live in service/design.go and are unit-tested there.
func TestLayoutAxis(t *testing.T) {
	t.Run("GetSummary reports available_layouts and grid re-derives", func(t *testing.T) {
		root, _ := filepath.Abs(filepath.Join("..", "..", "readers", "kicad", "testdata"))
		svc := newDesignSvc([]mounts.Mount{mountset.Folder("k", root)})
		faithful, err := svc.GetSummary(context.Background(), &webapi.GetSummaryRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://k/geom.kicad_sch")})
		if err != nil {
			t.Fatal(err)
		}
		if !slicesEqual(faithful.GetAvailableLayouts(), []string{"faithful", "force", "grid", "layered", "orthogonal", "stress"}) {
			t.Errorf("available_layouts = %v", faithful.GetAvailableLayouts())
		}
		if faithful.GetLayout() != "faithful" {
			t.Errorf("default layout = %q, want faithful", faithful.GetLayout())
		}
		grid, err := svc.GetSummary(context.Background(), &webapi.GetSummaryRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://k/geom.kicad_sch"), Layout: "grid"})
		if err != nil {
			t.Fatal(err)
		}
		if grid.GetLayout() != "grid" {
			t.Errorf("requested grid, effective = %q", grid.GetLayout())
		}
	})
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestDesignViewServiceGetSheet(t *testing.T) {
	svc := designFixtureSvc(t)

	t.Run("default format packs geometry", func(t *testing.T) {
		resp, err := svc.GetSheet(context.Background(), &webapi.GetSheetRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/sample.eds"), Sheet: "0"})
		if err != nil {
			t.Fatal(err)
		}
		sheet := resp.GetPacked()
		if sheet == nil || len(sheet.GetVertices()) == 0 || len(sheet.GetPrimitives()) == 0 {
			t.Fatalf("want a packed sheet with vertices and primitives, got %+v", sheet)
		}
	})

	t.Run("empty selector picks the first sheet", func(t *testing.T) {
		if _, err := svc.GetSheet(context.Background(), &webapi.GetSheetRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/sample.eds")}); err != nil {
			t.Fatalf("empty selector errored: %v", err)
		}
	})

	t.Run("bad sheet selector classifies as not-found", func(t *testing.T) {
		_, err := svc.GetSheet(context.Background(), &webapi.GetSheetRequest{Snapshot: snapOf(t, svc.Snapshots(), "mount://t/sample.eds"), Sheet: "no-such-sheet"})
		if !errors.Is(err, service.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
}

// tutorialMounts mounts examples/tutorial-project, the shipped fixture that declares a project and
// a design and needs no flags to do it, because design.yaml names the entry and its companions and
// a design's symbol library defaults to `symbols` beside the descriptor.
func tutorialMounts(t *testing.T) []mounts.Mount {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	return []mounts.Mount{mountset.Folder("t", root)}
}

// TestServedSheetResolvesProjectSymbolLibrary is agni issue 347 at the surface a reader actually
// meets, the served document.
//
// The CLI twin (TestRenderResolvesProjectSymbolLibrary) covers `agni render`. This covers `agni
// serve`. It reaches geometry through DesignViewService rather than through the render command, and the
// issue was reported against that deployment. Both had to be fixed separately, because they resolve
// config by different routes. A test on either alone would have read as covering both.
//
// Only the served document has per-pin pick targets, since only the viewer picks. So this test
// asserts pins as well. The CLI render deliberately does not emit them.
func TestServedSheetResolvesProjectSymbolLibrary(t *testing.T) {
	svc := newDesignSvc(tutorialMounts(t))
	resp, err := svc.GetSheet(context.Background(), &webapi.GetSheetRequest{
		Snapshot: snapOf(t, svc.Snapshots(), uriStr("t", "boards/gateway/gateway.kicad_sch")),
		Format:   webapi.SheetFormat_SHEET_FORMAT_SVG,
		Symbols:  webapi.SymbolSource_SYMBOL_SOURCE_FAITHFUL,
	})
	if err != nil {
		t.Fatalf("GetSheet: %v", err)
	}
	svg := resp.GetSvg()
	if n := strings.Count(svg, `data-kind="component"`); n == 0 {
		t.Errorf("a served faithful sheet must carry component pick targets from the project's "+
			"declared symbol library; got none in %d bytes", len(svg))
	}
	if n := strings.Count(svg, `data-kind="pin"`); n == 0 {
		t.Error("a served faithful sheet must carry per-pin pick targets; got none")
	}
	// The control. Ref-des labels come from the annotation pass, and they draw whether or not a symbol
	// resolved. That made the degraded render look complete. If they ever stop drawing, the
	// assertions above are measuring something other than what they claim.
	if !strings.Contains(svg, "C1") {
		t.Error("expected the sheet's reference designators to draw; the fixture or the annotation pass changed")
	}
}
