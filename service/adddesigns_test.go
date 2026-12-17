package service_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

func proposal(folder, name string) *webapi.ProposedDesign {
	return &webapi.ProposedDesign{Folder: folder, Design: &webapi.Design{Name: name}}
}

// Boards of the same names in two folders get ids that differ, so adding all of them doesn't
// collide (agni issue 1756).
func TestDefaultDesignIDsDifferForBoardsOfOneNameInTwoFolders(t *testing.T) {
	all := []*webapi.ProposedDesign{
		proposal("rev-a", "gateway"), proposal("rev-a", "spare"),
		proposal("rev-b", "gateway"), proposal("rev-b", "spare"),
		proposal("labs/solo", "solo"),
		proposal("", "root-board"),
	}
	want := []string{"rev-a-gateway", "rev-a-spare", "rev-b-gateway", "rev-b-spare", "solo", "root-board"}
	for i, p := range all {
		if got := service.DefaultDesignID(p, all); got != want[i] {
			t.Errorf("DefaultDesignID(%s, %s) = %q, want %q", p.GetFolder(), p.GetDesign().GetName(), got, want[i])
		}
	}
	releases := []*webapi.ProposedDesign{proposal("jetson-1.1.2", "jetson"), proposal("jetson-1.1.3", "jetson")}
	if a, b := service.DefaultDesignID(releases[0], releases), service.DefaultDesignID(releases[1], releases); a != "jetson-1.1.2" || b != "jetson-1.1.3" {
		t.Errorf("two releases in two folders = %q and %q; want each folder's name", a, b)
	}
}

// A dropped folder whose design.yaml names a symbol folder keeps that folder as an artifact of type
// ARTIFACT_TYPE_SYMBOLS, and the design's view names it under symbols: (agni issue 1756).
func TestImportDesignFilesKeepsANamedSymbolFolder(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{
		"design.yaml":      "entry: bb.kicad_sch\nsymbols: [lib]\n",
		"bb.kicad_sch":     "(kicad_sch)",
		"lib/resistor.sym": "v 20200319 2\n",
		"lib/sub/cap.sym":  "v 20200319 2\n",
		"notes.txt":        "unread",
	}
	resp, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/bb", Files: b.files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	var lib *webapi.Artifact
	for _, a := range resp.GetArtifacts() {
		if a.GetName() == "designs/bb/artifacts/symbols" {
			lib = a
		}
	}
	if lib == nil || lib.GetType() != webapi.ArtifactType_ARTIFACT_TYPE_SYMBOLS || len(lib.GetFiles()) != 2 {
		t.Fatalf("artifacts = %v; want a symbols artifact holding the two .sym files", resp.GetArtifacts())
	}
	if slices.ContainsFunc(resp.GetUnread(), func(u string) bool { return strings.HasPrefix(u, "lib/") }) {
		t.Errorf("unread = %v; want the symbol files kept, not reported unread", resp.GetUnread())
	}
	d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/bb"})
	if err != nil || len(d.GetConfig().GetSymbolPathUris()) != 1 || !strings.HasSuffix(d.GetConfig().GetSymbolPathUris()[0], "/symbols") {
		t.Errorf("designs/bb's symbol folders = %v, %v; want the symbols artifact's folder", d.GetConfig().GetSymbolPathUris(), err)
	}
}

// A dropped folder whose design.yaml names a datasheets folder keeps no params artifact, and the
// stored design names no folder, since a server reads datasheet facts from its own datasheet service
// (agni issue 2523).
func TestImportDesignFilesKeepsNoDatasheetsFolder(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gl"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{
		"design.yaml":               "entry: gl.kicad_sch\ndatasheets: [file://./params]\n",
		"gl.kicad_sch":              "(kicad_sch)",
		"params/tpd3s014.textproto": `mpn: "TPD3S014"`,
	}
	resp, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/gl", Files: b.files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range resp.GetArtifacts() {
		//lint:ignore SA1019 the type no new import makes.
		if a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_PARAMS {
			t.Errorf("artifact %s is a params folder; want none", a.GetName())
		}
	}
	d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gl"})
	if err != nil {
		t.Fatal(err)
	}
	//lint:ignore SA1019 the field no new design names.
	if got := d.GetConfig().GetParamUris(); len(got) != 0 {
		t.Errorf("designs/gl names params folders %v; want none", got)
	}
}

// A design keeps the read config it is created with and a masked update's, and an update refuses a
// bare id or a reference to another kind (agni issues 2678, 2692).
func TestADesignsReadConfigIsKeptAndChecked(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := designService(t)
	d, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb", Design: &webapi.Design{ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/house"}}})
	if err != nil || d.GetReadConfig().GetLexicon() != "lexicons/house" {
		t.Fatalf("CreateDesign with a read config = %v, %v", d.GetReadConfig(), err)
	}
	up := &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/bb", ReadConfig: &webapi.ReadConfig{Lexicon: "lexicons/house", SymbolPacks: []string{"symbolPacks/house", "symbolPacks/extra"}}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}
	if d, err = svc.UpdateDesign(ctx, up); err != nil || !slices.Equal(d.GetReadConfig().GetSymbolPacks(), []string{"symbolPacks/house", "symbolPacks/extra"}) {
		t.Errorf("UpdateDesign read config = %v, %v", d.GetReadConfig(), err)
	}
	up.Design.ReadConfig = &webapi.ReadConfig{Lexicon: "house"}
	if _, err := svc.UpdateDesign(ctx, up); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("UpdateDesign with a bare lexicon id = %v, want ErrInvalidArgument", err)
	}
	up.Design.ReadConfig = &webapi.ReadConfig{Lexicon: "rulesets/house"}
	if _, err := svc.UpdateDesign(ctx, up); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("UpdateDesign naming a rule set as the lexicon = %v, want ErrInvalidArgument", err)
	}
}

// A dropped folder whose design.yaml names a BOM and its own bom_mapping keeps the BOM as an
// artifact of type ARTIFACT_TYPE_BOM, and the stored design's bom_uri and config name it and the
// mapping, so the design reads its BOM with no project (agni issue 2106).
func TestImportDesignFilesKeepsANamedBom(t *testing.T) {
	ctx := context.Background()
	svc, b, records := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gw"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{
		"design.yaml":     "entry: gw.edn\nbom: parts/bom.tsv\nbom_mapping:\n  ref_des_column: Designator\n  mpn_column: MPN\n",
		"gw.edn":          "(edif gw)",
		"parts/bom.tsv":   "Designator\tMPN\nR1\tRES-10K\n",
		"parts/notes.txt": "unread",
	}
	resp, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/gw", Files: b.files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	var bom *webapi.Artifact
	for _, a := range resp.GetArtifacts() {
		if a.GetName() == "designs/gw/artifacts/bom" {
			bom = a
		}
	}
	if bom == nil || bom.GetType() != webapi.ArtifactType_ARTIFACT_TYPE_BOM || len(bom.GetFiles()) != 1 || bom.GetFiles()[0].GetPath() != "bom.tsv" {
		t.Fatalf("artifacts = %v; want a bom artifact holding bom.tsv", resp.GetArtifacts())
	}
	if slices.Contains(resp.GetUnread(), "parts/bom.tsv") {
		t.Errorf("unread = %v; want the BOM kept, not reported unread", resp.GetUnread())
	}
	d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gw"})
	if err != nil {
		t.Fatal(err)
	}
	if !storedEntry("gw", "bom/bom.tsv").MatchString(d.GetBomUri()) {
		t.Errorf("designs/gw's bom_uri = %q; want the view's bom artifact", d.GetBomUri())
	}
	if m := d.GetConfig().GetBom(); m.GetRefDesColumn() != "Designator" || m.GetMpnColumn() != "MPN" {
		t.Errorf("designs/gw's bom mapping = %v; want the design.yaml's", m)
	}
	rec, err := os.ReadFile(filepath.Join(records, "gw.yaml"))
	if err != nil || !strings.Contains(string(rec), "bom_mapping:") || !strings.Contains(string(rec), "Designator") {
		t.Errorf("gw's record keeps no bom_mapping (%v):\n%s", err, rec)
	}
}

// A design.yaml naming a BOM the files do not hold is refused, since the stored design would read
// as if it had none.
func TestImportDesignFilesRefusesAMissingBom(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gw"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{"design.yaml": "entry: gw.edn\nbom: bom.csv\n", "gw.edn": "(edif gw)"}
	_, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/gw", Files: b.files(folder)})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "bom.csv") {
		t.Errorf("ImportDesignFiles with a missing bom = %v, want ErrInvalidArgument naming bom.csv", err)
	}
}
