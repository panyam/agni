package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

const libV1 = `name: lab
title: Lab
bom_mapping: {ref_des_column: Ref, mpn_column: MPN}
conventions:
  lexicon:
    keys:
      bus: {type: string}
      zone: {type: string}
    assign:
      - {name: a, name_is: SDA, sets: {bus: i2c}}
      - {name: b, name_is: SCL, sets: {zone: io}}
approved_parts:
  - {part_number: CAP-100N, sources: [{mpn: GRM155R61H104KE14D, manufacturer: Murata}]}
  - {part_number: OLD-1, sources: [{mpn: OLD-1}]}
`

// libV2 changes a, drops b and key zone, adds c, and sets a quantity column. It gives CAP-100N a
// Samsung source, drops OLD-1, and approves a part whose number has a /.
const libV2 = `name: lab
title: Lab
bom_mapping: {ref_des_column: Ref, mpn_column: MPN, quantity_column: Qty}
conventions:
  lexicon:
    keys:
      bus: {type: string}
    assign:
      - {name: c, name_is: MOSI, sets: {bus: spi}}
      - {name: a, name_is: SDA, sets: {bus: i2c-fast}}
approved_parts:
  - {part_number: CAP-100N, sources: [{mpn: GRM155R61H104KE14D, manufacturer: Murata}, {mpn: CL05B104KB5NNNC, manufacturer: Samsung}]}
  - {part_number: SST26VF064B-104I/SM, sources: [{mpn: SST26VF064B-104I/SM}]}
`

func writeProject(t *testing.T, text string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "project.yaml"), []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

// import stages a project.yaml as a draft that updates, adds and removes the library's entries, and
// the library changes only when the draft commits. A fresh library imported from an export reads
// the same as the one exported (agni issue 2638).
func TestLibrariesImportStagesTheYamlAsADraft(t *testing.T) {
	ctx := context.Background()
	srv := designServer(t, t.TempDir(), t.TempDir())
	libs := webapiconnect.NewLibraryServiceClient(http.DefaultClient, srv.URL)
	if out, err := runLibraries(t, srv.URL, "import", "lab", writeProject(t, libV1), "--commit"); err != nil {
		t.Fatalf("import into a missing library: %v\n%s", err, out)
	}
	if out, err := runLibraries(t, srv.URL, "import", "lab", writeProject(t, libV2), "--draft", "v2"); err != nil || strings.TrimSpace(out) != "libraries/lab/drafts/v2" {
		t.Fatalf("import v2 = %q, %v; want the draft's name", out, err)
	}
	staged, err := libs.GetLibrary(ctx, &webapi.GetLibraryRequest{Name: "libraries/lab"})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(staged.GetConfig().GetLexicon().GetAssign()); n != 2 || staged.GetConfig().GetBom().GetQuantityColumn() != "" {
		t.Errorf("before the commit lab has %d assignments and quantity column %q, want v1's a and b and none", n, staged.GetConfig().GetBom().GetQuantityColumn())
	}
	drafts := webapiconnect.NewPackDraftServiceClient(http.DefaultClient, srv.URL)
	if _, err := drafts.CommitPackDraft(ctx, &webapi.CommitPackDraftRequest{Name: "libraries/lab/drafts/v2"}); err != nil {
		t.Fatal(err)
	}
	lib, err := libs.GetLibrary(ctx, &webapi.GetLibraryRequest{Name: "libraries/lab"})
	if err != nil {
		t.Fatal(err)
	}
	cfg := lib.GetConfig()
	var names []string
	for _, a := range cfg.GetLexicon().GetAssign() {
		names = append(names, a.GetName()+"="+a.GetSets()["bus"])
	}
	// a keeps its place and takes v2's value, b goes, and c is added at the end.
	if !slices.Equal(names, []string{"a=i2c-fast", "c=spi"}) {
		t.Errorf("after v2 the assignments are %v, want a=i2c-fast then c=spi", names)
	}
	if _, ok := cfg.GetLexicon().GetKeys()["zone"]; ok || len(cfg.GetLexicon().GetKeys()) != 1 {
		t.Errorf("after v2 the keys are %v, want bus alone", cfg.GetLexicon().GetKeys())
	}
	if cfg.GetBom().GetQuantityColumn() != "Qty" {
		t.Errorf("after v2 the quantity column is %q, want Qty", cfg.GetBom().GetQuantityColumn())
	}
	var parts []string
	for _, ap := range cfg.GetApprovedParts() {
		parts = append(parts, ap.GetId()+"="+strconv.Itoa(len(ap.GetSources())))
	}
	// CAP-100N keeps its place with both sources, OLD-1 goes, and the flash is added, its / escaped.
	if !slices.Equal(parts, []string{"CAP-100N=2", "SST26VF064B-104I%2FSM=1"}) {
		t.Errorf("after v2 the approved parts are %v, want CAP-100N with 2 sources then SST26VF064B-104I%%2FSM", parts)
	}

	exported := t.TempDir()
	if out, err := runLibraries(t, srv.URL, "export", "lab", exported); err != nil {
		t.Fatalf("export: %v\n%s", err, out)
	}
	if out, err := runLibraries(t, srv.URL, "import", "lab-copy", exported, "--commit"); err != nil {
		t.Fatalf("import the export: %v\n%s", err, out)
	}
	cp, err := libs.GetLibrary(ctx, &webapi.GetLibraryRequest{Name: "libraries/lab-copy"})
	if err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(cp.GetConfig(), cfg) {
		t.Errorf("lab-copy's config is %v, want lab's %v", cp.GetConfig(), cfg)
	}
}

// A yaml whose symbol folders differ from the library's is refused, since no section service edits
// them yet, and names the ticket that will.
func TestLibrariesImportRefusesSectionsWithNoService(t *testing.T) {
	srv := designServer(t, t.TempDir(), t.TempDir())
	_, err := runLibraries(t, srv.URL, "import", "lab", writeProject(t, "name: lab\nsymbols: [mount://lib/symbols]\n"))
	if err == nil || !strings.Contains(err.Error(), "symbols") || !strings.Contains(err.Error(), "2644") {
		t.Errorf("importing symbols = %v, want a refusal naming symbols and agni issue 2644", err)
	}
}
