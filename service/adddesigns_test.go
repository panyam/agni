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

// A dropped folder whose design.yaml names a params folder keeps it as an artifact of type
// ARTIFACT_TYPE_PARAMS, and the design's analysis config names it, so a stored design checks with the
// datasheet facts its folder does (agni issue 1922). Glasgow's TPD3S014 spec was lost this way.
func TestImportDesignFilesKeepsANamedParamsFolder(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gl"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{
		"design.yaml":               "entry: gl.kicad_sch\nparams: [params]\n",
		"gl.kicad_sch":              "(kicad_sch)",
		"params/tpd3s014.textproto": `mpn: "TPD3S014"`,
	}
	resp, err := svc.ImportDesignFiles(ctx, &webapi.ImportDesignFilesRequest{Parent: "designs/gl", Files: b.files(folder)})
	if err != nil {
		t.Fatal(err)
	}
	var specs *webapi.Artifact
	for _, a := range resp.GetArtifacts() {
		if a.GetName() == "designs/gl/artifacts/params" {
			specs = a
		}
	}
	if specs == nil || specs.GetType() != webapi.ArtifactType_ARTIFACT_TYPE_PARAMS || len(specs.GetFiles()) != 1 {
		t.Fatalf("artifacts = %v; want a params artifact holding the one textproto", resp.GetArtifacts())
	}
	d, err := svc.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gl"})
	if err != nil || len(d.GetConfig().GetParamUris()) != 1 || !strings.HasSuffix(d.GetConfig().GetParamUris()[0], "/params") {
		t.Errorf("designs/gl's params folders = %v, %v; want the params artifact's folder", d.GetConfig().GetParamUris(), err)
	}
}

func TestADesignsLibrariesAreKeptAndChecked(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := designService(t)
	d, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb", Design: &webapi.Design{Libraries: []string{"libraries/house"}}})
	if err != nil || !slices.Equal(d.GetLibraries(), []string{"libraries/house"}) {
		t.Fatalf("CreateDesign with libraries = %v, %v", d.GetLibraries(), err)
	}
	up := &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/bb", Libraries: []string{"libraries/house", "libraries/extra"}}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"libraries"}}}
	if d, err = svc.UpdateDesign(ctx, up); err != nil || !slices.Equal(d.GetLibraries(), []string{"libraries/house", "libraries/extra"}) {
		t.Errorf("UpdateDesign libraries = %v, %v", d.GetLibraries(), err)
	}
	up.Design.Libraries = []string{"house"}
	if _, err := svc.UpdateDesign(ctx, up); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("UpdateDesign with a bare library id = %v, want ErrInvalidArgument", err)
	}
	up.Design.Libraries = []string{"rulesets/house"}
	if _, err := svc.UpdateDesign(ctx, up); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("UpdateDesign naming a rule set as a library = %v, want ErrInvalidArgument, since a design names no rule set", err)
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
