package service_test

import (
	"archive/zip"
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/panyam/agni/fshost"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// propose runs the rules over an in-memory tree.
func propose(t *testing.T, files map[string]string) *webapi.ProposeDesignsResponse {
	t.Helper()
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	return service.ProposeFromFiles("m", paths, func(p string) ([]byte, error) {
		b, ok := files[p]
		if !ok {
			return nil, os.ErrNotExist
		}
		return []byte(b), nil
	})
}

func onlyDesign(t *testing.T, r *webapi.ProposeDesignsResponse) *webapi.ProposedDesign {
	t.Helper()
	if len(r.GetDesigns()) != 1 {
		t.Fatalf("want one design, got %d: %v", len(r.GetDesigns()), r)
	}
	return r.GetDesigns()[0]
}

func unread(r *webapi.ProposeDesignsResponse) map[string]string {
	out := map[string]string{}
	for _, u := range r.GetUnread() {
		out[u.GetPath()] = u.GetReason()
	}
	return out
}

const childRef = `(kicad_sch (sheet (property "Sheetname" "Power") (property "Sheetfile" "sub/power.kicad_sch")))`

func TestProposeKicadProjectClaimsItsSheetsBoardAndLibraries(t *testing.T) {
	r := propose(t, map[string]string{
		"b/board.kicad_pro":     "{}",
		"b/board.kicad_sch":     childRef,
		"b/sub/power.kicad_sch": "(kicad_sch)",
		"b/board.kicad_pcb":     "(kicad_pcb)",
		"b/sym-lib-table":       "",
		"b/lib/parts.kicad_sym": "",
	})
	d := onlyDesign(t, r)
	if d.GetDesign().GetEntryUri() != "mount://m/b/board.kicad_sch" || strings.Join(d.GetDesign().GetCompanionUris(), ",") != "mount://m/b/board.kicad_pcb" {
		t.Errorf("entry %s companions %v", d.GetDesign().GetEntryUri(), d.GetDesign().GetCompanionUris())
	}
	if got := strings.Join(d.GetFiles(), ","); got != "b/board.kicad_pcb,b/board.kicad_pro,b/board.kicad_sch,b/lib/parts.kicad_sym,b/sub/power.kicad_sch,b/sym-lib-table" {
		t.Errorf("files %s", got)
	}
	if len(r.GetUnread()) != 0 {
		t.Errorf("unread %v", r.GetUnread())
	}
}

func TestProposeKicadRootSheetWithoutAProject(t *testing.T) {
	r := propose(t, map[string]string{"root.kicad_sch": childRef, "sub/power.kicad_sch": "(kicad_sch)"})
	d := onlyDesign(t, r)
	if d.GetDesign().GetEntryUri() != "mount://m/root.kicad_sch" {
		t.Errorf("the child sheet was taken for a root: %v", d)
	}
}

func TestProposeEdifPairsANetlistWithItsSchematic(t *testing.T) {
	d := onlyDesign(t, propose(t, map[string]string{"x.edn": "", "x.eds": ""}))
	if d.GetDesign().GetEntryUri() != "mount://m/x.edn" || strings.Join(d.GetDesign().GetCompanionUris(), ",") != "mount://m/x.eds" {
		t.Errorf("%v", d)
	}
}

// Two netlists in one drop are two versions, and each version is a design in its own folder (agni
// 1692). The proposal reads one and names the other to move out, never merging the two.
func TestProposeTwoNetlistsNameTheOtherToMoveOut(t *testing.T) {
	d := onlyDesign(t, propose(t, map[string]string{"x-rev-a.edn": "", "x-rev-a.eds": "", "x-rev-b.edn": ""}))
	if d.GetDesign().GetEntryUri() != "mount://m/x-rev-a.edn" {
		t.Errorf("entry %s, want the netlist with a schematic beside it", d.GetDesign().GetEntryUri())
	}
	if strings.Contains(d.GetDesignYaml(), "x-rev-b") || strings.Contains(d.GetDesignYaml(), "revisions") {
		t.Errorf("descriptor names the other netlist:\n%s", d.GetDesignYaml())
	}
	if !strings.Contains(d.GetNote(), "x-rev-b.edn") || !strings.Contains(d.GetNote(), "own folder") {
		t.Errorf("note = %q, want it to name x-rev-b.edn and say it goes in its own folder", d.GetNote())
	}
}

func TestProposeLeavesAStrayBoardAndOtherFilesUnreadWithAReason(t *testing.T) {
	r := propose(t, map[string]string{"x.edn": "", "stray.kicad_pcb": "", "README.md": "", "lone.kicad_sym": ""})
	got := unread(r)
	if !strings.Contains(got["stray.kicad_pcb"], "no schematic or netlist named stray") {
		t.Errorf("stray board: %q", got["stray.kicad_pcb"])
	}
	if got["README.md"] != "not a design file" {
		t.Errorf("README: %q", got["README.md"])
	}
	if !strings.Contains(got["lone.kicad_sym"], "KiCad library") {
		t.Errorf("library: %q", got["lone.kicad_sym"])
	}
}

func TestProposeALoneSchematicExportSaysItIsNotANetlist(t *testing.T) {
	d := onlyDesign(t, propose(t, map[string]string{"s.eds": ""}))
	if !strings.Contains(d.GetNote(), "not a netlist") {
		t.Errorf("note %q", d.GetNote())
	}
}

func TestProposeReportsADeclaredFolderRatherThanGuessing(t *testing.T) {
	r := propose(t, map[string]string{"d/design.yaml": "name: d\nentry: q.edn\n", "d/q.edn": "", "d/q-rev.edn": ""})
	d := onlyDesign(t, r)
	if !d.GetDeclared() || d.GetDesignYaml() != "name: d\nentry: q.edn\n" || len(d.GetFiles()) != 3 {
		t.Errorf("%v", d)
	}
}

// A project names some files, and those files are support. An unnamed folder is not support, since
// nothing is read for its folder's name (agni issue 1136). A design proposed under the project
// extends it.
func TestProposeCountsAProjectsConfigAsSupport(t *testing.T) {
	r := propose(t, map[string]string{
		"project.yaml":      "name: p\nprofiles: [profiles/can.yaml]\ndatasheets: [file://./params]\n",
		"profiles/can.yaml": "", "profiles/lin.yaml": "", "params/a.textproto": "", "designs/g/g.edn": "",
	})
	sort.Strings(r.Support)
	if strings.Join(r.GetSupport(), ",") != "params/a.textproto,profiles/can.yaml,project.yaml" {
		t.Errorf("support %v, want the project and the files it names", r.GetSupport())
	}
	if len(r.GetUnread()) != 1 || r.GetUnread()[0].GetPath() != "profiles/lin.yaml" {
		t.Errorf("unread %v, want the profile the project does not name", r.GetUnread())
	}
	if len(r.GetDesigns()) != 1 || !strings.Contains(r.GetDesigns()[0].GetDesignYaml(), "extends: ../../project.yaml\n") {
		t.Errorf("designs %v, want g's descriptor to extend the project above it", r.GetDesigns())
	}
}

func TestProposeNotesASecondDesignInOneFolder(t *testing.T) {
	r := propose(t, map[string]string{"a.edn": "", "b.kicad_sch": "(kicad_sch)"})
	if len(r.GetDesigns()) != 2 || r.GetDesigns()[0].GetNote() != "" || !strings.Contains(r.GetDesigns()[1].GetNote(), "shares this folder") {
		t.Errorf("%v", r.GetDesigns())
	}
}

// A zip reads as the folder it was made from, so its proposal is the folder's under the zip's name.
func TestProposeAZipAsItsFolder(t *testing.T) {
	folder := map[string]string{"board.kicad_pro": "{}", "board.kicad_sch": childRef, "sub/power.kicad_sch": "(kicad_sch)", "board.kicad_pcb": ""}
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, body := range folder {
		f, _ := w.Create(name)
		f.Write([]byte(body))
	}
	w.Close()
	host := fshost.New(fshost.Mount{Name: "local", FS: fshost.ExpandArchives(fshost.MemFS(map[string][]byte{"drop/board.zip": buf.Bytes()}))})
	svc := service.NewWorkspaceService(host.Workspace()).WithDesignFiles(nil, host.Workspace())
	r, err := svc.ProposeDesigns(context.Background(), &webapi.ProposeDesignsRequest{Uri: "mount://local/drop"})
	if err != nil {
		t.Fatal(err)
	}
	d := onlyDesign(t, r)
	if d.GetDesign().GetEntryUri() != "mount://local/drop/board.zip/board.kicad_sch" || len(d.GetFiles()) != 4 || len(r.GetUnread()) != 0 {
		t.Errorf("%v unread %v", d, r.GetUnread())
	}
}

// withoutDescriptors hides every design.yaml, so a folder that declares itself reads as one dropped
// without a descriptor.
type withoutDescriptors struct{ fs.FS }

func (w withoutDescriptors) Open(name string) (fs.File, error) {
	if filepath.Base(name) == "design.yaml" {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return w.FS.Open(name)
}

func (w withoutDescriptors) ReadDir(name string) ([]fs.DirEntry, error) {
	all, err := fs.ReadDir(w.FS, name)
	out := all[:0]
	for _, e := range all {
		if e.Name() != "design.yaml" {
			out = append(out, e)
		}
	}
	return out, err
}

// TestProposeARealKicadBoard runs the rules over a fetched sample board with a hierarchy of sheets in
// a subfolder, so the sheet walk meets a real file rather than a fixture written for it. The corpus
// declares the board since agni-samples v0.1.2. This test hides its descriptors, because a visitor's
// dropped copy of the folder meets the proposal rules.
func TestProposeARealKicadBoard(t *testing.T) {
	dir := filepath.Join("..", "tools", "samples", "boards", "royalblue54L-feather")
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("the samples corpus is missing (make samples): %v", err)
	}
	host := fshost.New(fshost.Mount{Name: "s", FS: withoutDescriptors{os.DirFS(dir)}})
	svc := service.NewWorkspaceService(host.Workspace()).WithDesignFiles(nil, host.Workspace())
	r, err := svc.ProposeDesigns(context.Background(), &webapi.ProposeDesignsRequest{Uri: "mount://s"})
	if err != nil {
		t.Fatal(err)
	}
	var main *webapi.ProposedDesign
	for _, d := range r.GetDesigns() {
		if d.GetDesign().GetEntryUri() == "mount://s/RoyalBlue54L-Feather.kicad_sch" {
			main = d
		}
	}
	if main == nil {
		t.Fatalf("no design entered at the root sheet: %v", r.GetDesigns())
	}
	sheets := 0
	for _, f := range main.GetFiles() {
		if strings.HasPrefix(f, "sch/") && strings.HasSuffix(f, ".kicad_sch") {
			sheets++
		}
	}
	if sheets == 0 || strings.Join(main.GetDesign().GetCompanionUris(), ",") != "mount://s/RoyalBlue54L-Feather.kicad_pcb" {
		t.Errorf("child sheets %d, companions %v", sheets, main.GetDesign().GetCompanionUris())
	}
	for _, u := range r.GetUnread() {
		if strings.HasSuffix(u.GetPath(), ".kicad_sch") {
			t.Errorf("a sheet was left unread: %v", u)
		}
	}
}

// A design reads only the sources its descriptor names (agni issue 1136), so a proposal names the
// folder holding a KiCad design's own symbol libraries, or its schematic draws without them.
func TestProposeNamesADesignsSymbolLibraries(t *testing.T) {
	r := propose(t, map[string]string{
		"g/board.kicad_pro":             "{}",
		"g/board.kicad_sch":             "(kicad_sch)",
		"g/symbols/board.kicad_sym":     "",
		"g/symbols/extra.kicad_sym":     "",
		"g/fp/board.pretty/r.kicad_mod": "",
	})
	if len(r.GetDesigns()) != 1 {
		t.Fatalf("designs %v", r.GetDesigns())
	}
	if y := r.GetDesigns()[0].GetDesignYaml(); !strings.Contains(y, "symbols:\n  - symbols\n") || strings.Contains(y, "fp") {
		t.Errorf("design.yaml:\n%s\nwant the symbols folder named once, and no footprint folder", y)
	}
}

// A Capture design keeps each block in a .DSN of its own, named by a path relative to the file
// that places it (agni issue 1406). A dropped Clay R6 folder is one design entered at CLAYR6.DSN
// holding all eleven files, rather than eleven designs.
func TestProposeAClayFolderAsOneCaptureDesign(t *testing.T) {
	dir := filepath.Join("..", "tools", "samples", "cadence", "clay-r6")
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("the samples corpus is missing (make samples-oracle): %v", err)
	}
	host := fshost.New(fshost.Mount{Name: "s", FS: withoutDescriptors{os.DirFS(dir)}})
	svc := service.NewWorkspaceService(host.Workspace()).WithDesignFiles(nil, host.Workspace())
	r, err := svc.ProposeDesigns(context.Background(), &webapi.ProposeDesignsRequest{Uri: "mount://s"})
	if err != nil {
		t.Fatal(err)
	}
	var entries []string
	var top *webapi.ProposedDesign
	for _, d := range r.GetDesigns() {
		if e := d.GetDesign().GetEntryUri(); strings.HasSuffix(strings.ToLower(e), ".dsn") {
			entries = append(entries, e)
			top = d
		}
	}
	if len(entries) != 1 || entries[0] != "mount://s/CLAYR6.DSN" {
		t.Fatalf("designs entered at a .DSN: %v, want CLAYR6.DSN alone", entries)
	}
	var dsns []string
	for _, f := range top.GetFiles() {
		if strings.HasSuffix(strings.ToLower(f), ".dsn") {
			dsns = append(dsns, f)
		}
	}
	if len(dsns) != 11 {
		t.Errorf("the design holds %d .DSN files, want the top and its ten blocks: %v", len(dsns), dsns)
	}
}

// A board dropped on its own is a design, and the plan makes it one board artifact (agni issue 2205).
func TestProposeABoardAloneInItsFolderIsADesign(t *testing.T) {
	d := onlyDesign(t, propose(t, map[string]string{"g/glasgow.kicad_pcb": "(kicad_pcb)"}))
	if d.GetDesign().GetEntryUri() != "mount://m/g/glasgow.kicad_pcb" || strings.Join(d.GetFiles(), ",") != "g/glasgow.kicad_pcb" {
		t.Errorf("design = %v, want entry g/glasgow.kicad_pcb holding only it", d)
	}
	plan, err := service.PlanArtifacts([]string{"glasgow.kicad_pcb"}, func(string) ([]byte, error) { return []byte("(kicad_pcb)"), nil })
	if err != nil || strings.Join(plan.IDs, ",") != "board" || len(plan.Files["board"]) != 1 {
		t.Errorf("plan = %+v, %v; want one board artifact of one file", plan, err)
	}
}

// A board with its .kicad_pro and no schematic reads from the board, and lists each file once (agni
// issue 2206).
func TestProposeABoardWithItsProjectReadsTheBoardAndListsEachFileOnce(t *testing.T) {
	files := map[string]string{"glasgow.kicad_pcb": "(kicad_pcb)", "glasgow.kicad_pro": "{}"}
	d := onlyDesign(t, propose(t, files))
	if d.GetDesign().GetEntryUri() != "mount://m/glasgow.kicad_pcb" || len(d.GetDesign().GetCompanionUris()) != 0 {
		t.Errorf("design = %v, want entry glasgow.kicad_pcb with no companions", d.GetDesign())
	}
	if got := strings.Join(d.GetFiles(), ","); got != "glasgow.kicad_pcb,glasgow.kicad_pro" {
		t.Errorf("files = %s, want the board and its project once each", got)
	}
	plan, err := service.PlanArtifacts([]string{"glasgow.kicad_pcb", "glasgow.kicad_pro"}, func(p string) ([]byte, error) { return []byte(files[p]), nil })
	if err != nil || strings.Join(plan.IDs, ",") != "board" || len(plan.Files["board"]) != 2 || len(plan.Unread) != 0 {
		t.Errorf("plan = %+v, %v; want one board artifact of two files and nothing unread", plan, err)
	}
}

// A .kicad_pro with neither a schematic nor a board of its stem reads as nothing, so it is unread
// with a reason rather than a design no reader opens.
func TestProposeAKicadProjectWithNoSheetOrBoardIsUnread(t *testing.T) {
	r := propose(t, map[string]string{"glasgow.kicad_pro": "{}"})
	if len(r.GetDesigns()) != 0 {
		t.Errorf("designs = %v, want none", r.GetDesigns())
	}
	if got := unread(r)["glasgow.kicad_pro"]; !strings.Contains(got, "no schematic or board named glasgow") {
		t.Errorf("reason = %q", got)
	}
}

// A stray board stays unread when another design shares its folder, so a folder of main.kicad_sch
// and an old other.kicad_pcb still uploads as one design.
func TestProposeAStrayBoardBesideAnotherDesignStaysUnread(t *testing.T) {
	r := propose(t, map[string]string{"main.kicad_sch": "(kicad_sch)", "other.kicad_pcb": "(kicad_pcb)", "b/lone.kicad_pcb": "(kicad_pcb)"})
	if len(r.GetDesigns()) != 2 {
		t.Fatalf("designs = %v, want main's and b/lone's", r.GetDesigns())
	}
	if got := unread(r)["other.kicad_pcb"]; !strings.Contains(got, "no schematic or netlist named other") {
		t.Errorf("other.kicad_pcb reason = %q, want it unread", got)
	}
}

// A netlist with an .eds and a .kicad_sch of its stem takes the .eds as its one drawing, and leaves
// the other unread with a reason, since a design reads one schematic.
func TestProposeANetlistTakesOneDrawing(t *testing.T) {
	r := propose(t, map[string]string{"x.edn": "", "x.eds": "", "x.kicad_sch": "(kicad_sch)", "x.kicad_pcb": "(kicad_pcb)"})
	d := onlyDesign(t, r)
	if got := strings.Join(d.GetDesign().GetCompanionUris(), ","); got != "mount://m/x.eds,mount://m/x.kicad_pcb" {
		t.Errorf("companions = %s, want the .eds and the board", got)
	}
	if got := unread(r)["x.kicad_sch"]; !strings.Contains(got, "second schematic") {
		t.Errorf("x.kicad_sch reason = %q, want it unread as a second schematic", got)
	}
}
