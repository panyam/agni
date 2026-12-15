package projects

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseDesign(t *testing.T) {
	id, d, _, err := ParseDesign(strings.NewReader(`
name: gateway
title: Sample Board
entry: gateway.edn
companions:
  - gateway.kicad_sch
  - ./gateway.kicad_pcb
`))
	if err != nil {
		t.Fatal(err)
	}
	if id != "gateway" {
		t.Fatalf("id = %q", id)
	}
	if d.GetTitle() != "Sample Board" {
		t.Errorf("title = %q", d.GetTitle())
	}
	// Parsing leaves the refs DESIGN-FOLDER-RELATIVE, and the store rewrites them once it knows
	// where the folder sits. The `./` spelling is normalized here, so a companion is recognisable
	// by comparison.
	if d.GetEntryUri() != "gateway.edn" {
		t.Errorf("entry ref = %q, want it design-relative", d.GetEntryUri())
	}
	want := []string{"gateway.kicad_sch", "gateway.kicad_pcb"}
	got := d.GetCompanionUris()
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("companion refs = %v, want %v normalized and in declared order", got, want)
	}
	// The name is NOT set, because a bare id is not a resource name, and only the store knows the
	// parent.
	if d.GetName() != "" {
		t.Errorf("name = %q, want it left to the store", d.GetName())
	}
}

// TestParseDesignUntitledFallsBackToID pins that every consumer degrades the same way, so an
// untitled design never renders blank.
func TestParseDesignUntitledFallsBackToID(t *testing.T) {
	_, d, _, err := ParseDesign(strings.NewReader("name: gateway\nentry: gateway.edn\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.GetTitle() != "gateway" {
		t.Errorf("title = %q, want the id", d.GetTitle())
	}
}

func TestParseDesignReadsFlattenHierarchy(t *testing.T) {
	for src, want := range map[string]bool{
		"name: b\nentry: b.edn\nflatten_hierarchy: true\n": true,
		"name: b\nentry: b.edn\n":                          false,
	} {
		_, d, _, err := ParseDesign(strings.NewReader(src))
		if err != nil {
			t.Fatal(err)
		}
		if d.GetFlattenHierarchy() != want {
			t.Errorf("%q: flatten_hierarchy = %v, want %v", src, d.GetFlattenHierarchy(), want)
		}
	}
}

func TestParseDesignRejects(t *testing.T) {
	cases := []struct{ name, yaml, want string }{
		{"no name", "entry: a.edn\n", "name is required"},
		{"no entry", "name: gateway\n", "entry is required"},
		{"upper id", "name: Gateway\nentry: a.edn\n", "not a valid id"},
		{"slash in id", "name: a/b\nentry: a.edn\n", "not a valid id"},
		{"absolute entry", "name: g\nentry: /etc/passwd\n", "not absolute"},
		{"escaping entry", "name: g\nentry: ../../secrets.edn\n", "stay inside"},
		{"escaping companion", "name: g\nentry: a.edn\ncompanions: ['../b.kicad_pcb']\n", "stay inside"},
		{"entry also companion", "name: g\nentry: a.edn\ncompanions: ['./a.edn']\n", "listed twice"},
		// This strictness exists to catch a misspelled key that silently does nothing. The operator
		// believes they declared companions, and nothing says otherwise.
		{"unknown field", "name: g\nentry: a.edn\ncompanion: [b.kicad_pcb]\n", "field companion not found"},
		{"empty", "", "is empty"},
		// A design reads one schematic and one board, so a second of either is refused rather than
		// silently left unread.
		{"two schematics", "name: g\nentry: a.edn\ncompanions: [a.eds, a.kicad_sch]\n", "two schematics, a.eds and a.kicad_sch"},
		{"schematic entry and companion", "name: g\nentry: a.kicad_sch\ncompanions: [b.kicad_sch]\n", "two schematics, a.kicad_sch and b.kicad_sch"},
		{"two boards", "name: g\nentry: a.edn\ncompanions: [a.kicad_pcb, b.kicad_pcb]\n", "two boards, a.kicad_pcb and b.kicad_pcb"},
		// A revision is declared file by file, and a file belongs to one revision at most, so a board
		// is never shared between two netlists that differ (agni issue 848).
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, _, _, err := ParseDesign(strings.NewReader(c.yaml))
			if err == nil {
				t.Fatalf("want an error mentioning %q, got none", c.want)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Errorf("error = %q, want it to mention %q", err, c.want)
			}
		})
	}
}

// A later version of a board is a design of its own, in its own folder (agni 1692). An old
// descriptor still listing revisions fails where the key sits, and says where each one goes.
func TestParseDesignRefusesRevisions(t *testing.T) {
	_, _, _, err := ParseDesign(strings.NewReader("name: g\nentry: a.edn\nrevisions:\n  - entry: b.edn\n"))
	if err == nil {
		t.Fatal("a design listing revisions read, want an error")
	}
	for _, want := range []string{"line 4", "give each revision its own folder (agni 1692)"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error = %q, want it to mention %q", err, want)
		}
	}
}

func TestParseDesignReadsSeries(t *testing.T) {
	_, d, _, err := ParseDesign(strings.NewReader("name: g-rev-b\nseries: g\nentry: a.edn\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.GetSeries() != "g" {
		t.Errorf("series = %q, want g", d.GetSeries())
	}
}

func TestParseProject(t *testing.T) {
	id, p, _, err := ParseProject(strings.NewReader("name: gateway\ntitle: Gateway program\n"))
	if err != nil {
		t.Fatal(err)
	}
	if id != "gateway" || p.GetTitle() != "Gateway program" {
		t.Fatalf("id = %q, project = %+v", id, p)
	}
	if p.GetName() != "" {
		t.Errorf("name = %q, want it left to the store", p.GetName())
	}
	if _, _, _, err := ParseProject(strings.NewReader("name: Gateway\n")); err == nil {
		t.Error("an id that is not a valid resource-name segment should be rejected")
	}
	if _, _, _, err := ParseProject(strings.NewReader("naem: gateway\n")); err == nil {
		t.Error("an unknown field should be rejected")
	}
}

// One schema serves both descriptors (agni issue 1136), and the file's name says which role it
// plays. So a project refuses a key naming a design's own files, and the error says where the key
// goes.
func TestParseProjectRefusesADesignsKeys(t *testing.T) {
	for _, doc := range []string{
		"name: p\nentry: a.edn\n",
		"name: p\ncompanions: [a.kicad_pcb]\n",
		"name: p\nseries: g\n",
		"name: p\nflatten_hierarchy: true\n",
	} {
		_, _, _, err := ParseProject(strings.NewReader(doc))
		if err == nil || !strings.Contains(err.Error(), "belongs in that design's design.yaml") {
			t.Errorf("%q: error = %v, want it refused as a design's key", doc, err)
		}
	}
}

// A design declares every section a project can, so a board can override its team's naming or add a
// checklist of its own.
func TestParseDesignReadsEverySection(t *testing.T) {
	_, d, src, err := ParseDesign(strings.NewReader(`
name: b
extends: ../../project.yaml
entry: b.edn
conventions: {name: legacy}
checklists:
  extra: {name: Extra, areas: [{name: A, items: [{id: X1, title: t, note: by hand}]}]}
intent: {modules: [{name: regs, class: regulator, count: 1}]}
profiles: [profiles/can.yaml]
datasheets: [file://../shared/params, https://ds.example.com]
symbols: [symbols]
lib: [mount://shared/lib]
queries: [queries]
`))
	if err != nil {
		t.Fatal(err)
	}
	cfg := d.GetConfig()
	if cfg.GetConventions().GetName() != "legacy" || len(cfg.GetChecklists()) != 1 || len(cfg.GetIntent().GetModules()) != 1 {
		t.Errorf("config = %v, want the design's conventions, its checklist and its intent", cfg)
	}
	want := Sources{Extends: "../../project.yaml", Profiles: []string{"profiles/can.yaml"}, Datasheets: []string{"file://../shared/params", "https://ds.example.com"},
		Symbols: []string{"symbols"}, Lib: []string{"mount://shared/lib"}, Queries: []string{"queries"}}
	if !reflect.DeepEqual(src, want) {
		t.Errorf("sources = %+v, want %+v as written, for the store to resolve", src, want)
	}
}

func TestParseRejectsAMalformedSource(t *testing.T) {
	for doc, want := range map[string]string{
		"name: p\nextends: ../house\n":                      "must name a project.yaml",
		"name: p\nextends: ../house/design.yaml\n":          "must name a project.yaml",
		"name: p\nprofiles: [/etc/profiles]\n":              "not absolute",
		"name: p\nprofiles: ['']\n":                         "empty path",
		"name: p\nprofiles: [https://example.com/p.yaml]\n": "a source is a path relative to the descriptor or a mount:// URI",
		"name: p\ndatasheets: [s3://bucket/corpus]\n":       "name a datasheet service as http:// or https://",
		"name: p\ndatasheets: [params]\n":                   "name a datasheet service as http:// or https://",
		"name: p\ndatasheets: [file:///etc/params]\n":       "not absolute",
		"name: p\nparams: [params, ../shared/specs]\n":      "write datasheets: [file://./params, file://../shared/specs]",
		"name: p\nlib: ['mount://shared/../../etc']\n":      "leaves the mount",
		"name: p\nprofiles: profiles\n":                     "cannot unmarshal",
	} {
		_, _, _, err := ParseProject(strings.NewReader(doc))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: error = %v, want it to mention %q", doc, err, want)
		}
	}
}

// A design names its bill of materials with `bom:`, and a descriptor's `bom_mapping:` binds to
// config.BomMapping (agni issue 373). The BOM is its own file, and a project names none.
func TestADescriptorDeclaresItsBom(t *testing.T) {
	_, d, _, err := ParseDesign(strings.NewReader("name: gateway\nentry: gateway.edn\nbom: ./orders/bom.csv\nbom_mapping:\n  ref_des_column: Ref Des\n  quantity_column: Qty\n  expand_ranges: true\n"))
	if err != nil {
		t.Fatal(err)
	}
	if d.GetBomUri() != "orders/bom.csv" {
		t.Errorf("bom = %q, want orders/bom.csv", d.GetBomUri())
	}
	if m := d.GetConfig().GetBom(); m.GetRefDesColumn() != "Ref Des" || m.GetQuantityColumn() != "Qty" || !m.GetExpandRanges() {
		t.Errorf("bom_mapping = %v", m)
	}
	for src, want := range map[string]string{
		"name: g\nentry: g.edn\nbom: ../bom.csv\n":            "bom",
		"name: g\nentry: g.edn\nbom: g.edn\n":                 "also the entry",
		"name: g\nentry: g.edn\nbom_mapping:\n  ref_des: x\n": "bom_mapping",
	} {
		if _, _, _, err := ParseDesign(strings.NewReader(src)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q read with %v, want an error naming %q", src, err, want)
		}
	}
	if _, _, _, err := ParseProject(strings.NewReader("name: team\nbom: bom.csv\n")); err == nil || !strings.Contains(err.Error(), "bom") {
		t.Errorf("a project naming a bom read with %v, want it refused", err)
	}
	_, p, _, err := ParseProject(strings.NewReader("name: team\nbom_mapping:\n  ref_des_column: Designator\n"))
	if err != nil || p.GetConfig().GetBom().GetRefDesColumn() != "Designator" {
		t.Errorf("a project's bom_mapping read %v with %v", p.GetConfig().GetBom(), err)
	}
}

// A design.yaml may name the design it was made from, which agni designs push sends as the new
// revision's predecessor (agni issue 2432). A read on this machine accepts it and changes nothing.
func TestADesignYAMLMayNameAPredecessor(t *testing.T) {
	src := "name: dv1\nentry: mb.tel\nseries: series/s4qd2m7x\npredecessor: series/s4qd2m7x@3\n"
	id, d, _, err := ParseDesign(strings.NewReader(src))
	if err != nil || id != "dv1" || d.GetSeries() != "series/s4qd2m7x" || d.GetEntryUri() != "mb.tel" {
		t.Errorf("ParseDesign = %q, %v, %v; want dv1 reading mb.tel in series/s4qd2m7x", id, d, err)
	}
}

// A project imports its approved parts from `approved_parts:`, each a part number and the maker
// parts it may be built with (agni issue 2503).
func TestAProjectImportsItsApprovedParts(t *testing.T) {
	src := "name: team\napproved_parts:\n" +
		"  - part_number: GRM155R61H104KE14D\n" +
		"    sources:\n" +
		"      - {mpn: GRM155R61H104KE14D, manufacturer: Murata}\n" +
		"      - {mpn: CL05B104KB5NNNC, manufacturer: Samsung}\n"
	_, p, _, err := ParseProject(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	got := p.GetConfig().GetApprovedParts()
	if len(got) != 1 || got[0].GetPartNumber() != "GRM155R61H104KE14D" || len(got[0].GetSources()) != 2 || got[0].GetSources()[1].GetManufacturer() != "Samsung" {
		t.Errorf("approved_parts = %v", got)
	}
	for src, want := range map[string]string{
		"name: t\napproved_parts: {a: b}\n":                         "a list",
		"name: t\napproved_parts:\n  - part_number: X\n":            "at least one source",
		"name: t\napproved_parts:\n  - sources: [{mpn: A}]\n":       "part_number",
		"name: t\napproved_parts:\n  - {part_number: X, nope: 1}\n": "approved_parts[0]",
	} {
		if _, _, _, err := ParseProject(strings.NewReader(src)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q read with %v; want an error naming %q", src, err, want)
		}
	}
}
