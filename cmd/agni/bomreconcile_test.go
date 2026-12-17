package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
)

// examples/bom-reconcile reads its gateway's bom.csv through the project's bom_mapping, and agni
// check reports the one disagreement of each kind the BOM was written with (agni issue 373). The
// README's table lists the same four.
func TestTheBomExampleReportsEachDisagreement(t *testing.T) {
	got := bomFindings(t, filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway"))
	want := []string{
		"bom-designator-twice: U3 is ordered by 2 BOM lines (bom.csv:13, bom.csv:16)",
		"bom-line-not-on-board: bom.csv:9 orders R4, which is not on the board",
		"bom-part-not-ordered: U5 is on the board and no BOM line orders it",
		"bom-quantity-mismatch: bom.csv:5 orders 3 for 2 designators (C5, C6)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// The same project with `bom: bom.xlsx` reads the example's spreadsheet twin, and reports the same
// four disagreements at the same rows of the sheet (agni issue 2106).
func TestTheBomExampleReadsItsXlsxTwin(t *testing.T) {
	src := filepath.Join("..", "..", "examples", "bom-reconcile")
	dst := t.TempDir()
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	dy := filepath.Join(dst, "boards", "gateway", "design.yaml")
	y, err := os.ReadFile(dy)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(y), "bom: bom.csv") {
		t.Fatalf("design.yaml names no bom.csv:\n%s", y)
	}
	if err := os.WriteFile(dy, []byte(strings.Replace(string(y), "bom: bom.csv", "bom: bom.xlsx", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	got := bomFindings(t, filepath.Join(dst, "boards", "gateway"))
	want := []string{
		"bom-designator-twice: U3 is ordered by 2 BOM lines (bom.xlsx:13, bom.xlsx:16)",
		"bom-line-not-on-board: bom.xlsx:9 orders R4, which is not on the board",
		"bom-part-not-ordered: U5 is on the board and no BOM line orders it",
		"bom-quantity-mismatch: bom.xlsx:5 orders 3 for 2 designators (C5, C6)",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// bomFindings runs the four bom-* rules on a design folder and returns each finding as
// "rule: message", sorted.
func bomFindings(t *testing.T, dir string) []string {
	t.Helper()
	var resp webapi.CheckDesignResponse
	out := runCheck(t, "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice", dir)
	if err := protojson.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range resp.GetFindings() {
		got = append(got, f.GetRule()+": "+f.GetMessage())
	}
	slices.Sort(got)
	return got
}

// A design pushed to a server keeps the BOM its design.yaml names as an artifact of its own, and a
// check of the stored design by name reports the same four disagreements the folder does (agni issue
// 2106). The bom_mapping comes from the project, which push keeps as a library the design reads
// under. This check names the project's rule set with --rule-set, and
// TestAPushedDesignReadsItsBomUnderItsProject checks without it.
func TestAPushedDesignKeepsItsBom(t *testing.T) {
	dir, err := filepath.Abs(filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway"))
	if err != nil {
		t.Fatal(err)
	}
	srv := designServerCapped(t, t.TempDir(), t.TempDir(), 1<<28)
	out, err := runDesigns(t, srv.URL, "push", dir, "--id", "gateway", "--series", newSeries(t, srv.URL, "gateway"))
	if err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	if !strings.Contains(out, "designs/gateway/artifacts/bom\tbom\t") || strings.Contains(out, "bom.csv") {
		t.Errorf("push kept no bom artifact:\n%s", out)
	}
	out, err = runAgni(t, "check", "designs/gateway", "--remote", srv.URL, "--rule-set", "bom-reconcile", "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice")
	if err != nil {
		t.Fatalf("check by name: %v\n%s", err, out)
	}
	var resp webapi.CheckDesignResponse
	if err := protojson.Unmarshal([]byte(out), &resp); err != nil {
		t.Fatalf("not a CheckDesignResponse: %v\n%.400s", err, out)
	}
	var got []string
	for _, f := range resp.GetFindings() {
		got = append(got, f.GetRule()+": "+f.GetMessage())
	}
	slices.Sort(got)
	want := bomFindings(t, dir)
	if len(want) != 4 || strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("the stored design's findings:\n%s\nwant the folder's:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Adding the gateway from a mount keeps its BOM as an ARTIFACT_TYPE_BOM artifact, and the design's
// bom_uri names it in the view (agni issue 2106). Add keeps the project as the design's pack, so a
// check by name reports the folder's four disagreements with no --pack.
func TestAnAddedDesignKeepsItsBom(t *testing.T) {
	ctx := context.Background()
	ex, err := filepath.Abs(filepath.Join("..", "..", "examples", "bom-reconcile"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	srv := designServerCapped(t, filepath.Join(dir, "store"), filepath.Join(dir, "uploads"), 1<<28, mountset.Folder("ex", ex))
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	added, err := designs.AddDesigns(ctx, &webapi.AddDesignsRequest{Uri: "mount://ex/boards/gateway", Designs: []*webapi.DesignToAdd{{Folder: "boards/gateway", DesignId: "gateway"}}})
	if err != nil {
		t.Fatal(err)
	}
	if u := added.GetDesigns()[0].GetBomUri(); !strings.HasSuffix(u, "/bom/bom.csv") {
		t.Errorf("gateway's bom_uri = %q; want the view's bom artifact", u)
	}
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/gateway"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(arts.GetArtifacts(), func(a *webapi.Artifact) bool {
		return a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_BOM && a.GetName() == "designs/gateway/artifacts/bom" && len(a.GetFiles()) == 1 && a.GetFiles()[0].GetPath() == "bom.csv"
	}) {
		t.Errorf("gateway's artifacts = %v; want a bom artifact holding bom.csv", arts.GetArtifacts())
	}
	out, err := runAgni(t, "check", "designs/gateway", "--remote", srv.URL, "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice")
	if err != nil {
		t.Fatalf("check by name: %v\n%s", err, out)
	}
	if n := findingCount(t, out); n != 4 {
		t.Errorf("the added design's check found %d, want the folder's 4:\n%.600s", n, out)
	}
}

// A pushed design reads under the BOM mapping push keeps from its project, as an added design does,
// so a check by name reads the BOM through the project's bom_mapping with no --pack (agni issues 2114,
// 2692). A second push leaves the read config as the first set it.
func TestAPushedDesignReadsItsBomUnderItsProject(t *testing.T) {
	ctx := context.Background()
	dir, err := filepath.Abs(filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway"))
	if err != nil {
		t.Fatal(err)
	}
	srv := designServerCapped(t, t.TempDir(), t.TempDir(), 1<<28)
	series := newSeries(t, srv.URL, "gateway")
	for range 2 {
		if out, err := runDesigns(t, srv.URL, "push", dir, "--id", "gateway", "--series", series); err != nil {
			t.Fatalf("push: %v\n%s", err, out)
		}
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	d, err := designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gateway"})
	if err != nil {
		t.Fatal(err)
	}
	if got := d.GetReadConfig(); got.GetBomMapping() != "bomMappings/bom-reconcile" || len(readConfigRefs(got)) != 1 {
		t.Errorf("the pushed design's read config = %v; want bom_mapping bomMappings/bom-reconcile alone", got)
	}
	out, err := runAgni(t, "check", "designs/gateway", "--remote", srv.URL, "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice")
	if err != nil {
		t.Fatalf("check by name: %v\n%s", err, out)
	}
	if n := findingCount(t, out); n != 4 {
		t.Errorf("the pushed design's check found %d with no --pack, want the folder's 4:\n%.600s", n, out)
	}
}

// A design.yaml that drops its bom: line and is pushed again leaves the design with no BOM artifact,
// so the design reads no BOM, as its folder reads none (agni issue 2114).
func TestPushingADesignWithNoBomRemovesTheKeptOne(t *testing.T) {
	ctx := context.Background()
	src := filepath.Join("..", "..", "examples", "bom-reconcile")
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "boards", "gateway")
	srv := designServerCapped(t, t.TempDir(), t.TempDir(), 1<<28)
	if out, err := runDesigns(t, srv.URL, "push", dir, "--id", "gateway", "--yes"); err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	desc := filepath.Join(dir, "design.yaml")
	b, err := os.ReadFile(desc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(desc, []byte(strings.Replace(string(b), "bom: bom.csv\n", "", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	// The second push saves the next revision, which starts with the first one's artifacts.
	if out, err := runDesigns(t, srv.URL, "push", dir, "--id", "gateway-2"); err != nil {
		t.Fatalf("second push: %v\n%s", err, out)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/gateway-2"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range arts.GetArtifacts() {
		if a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_BOM {
			t.Errorf("the design keeps %s after its design.yaml dropped bom:", a.GetName())
		}
	}
	d, err := designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gateway-2"})
	if err != nil {
		t.Fatal(err)
	}
	if u := d.GetBomUri(); u != "" {
		t.Errorf("the design's bom_uri = %q after its design.yaml dropped bom:; want none", u)
	}
}

// Adding a design again with --update after its design.yaml dropped bom: removes the BOM artifact the
// first add kept, as a second push does (agni issue 2114).
func TestUpdatingAnAddedDesignWithNoBomRemovesTheKeptOne(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("..", "..", "examples", "bom-reconcile"))); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	srv := designServerCapped(t, filepath.Join(dir, "store"), filepath.Join(dir, "uploads"), 1<<28, mountset.Folder("ex", root))
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	add := func(on webapi.OnExists) *webapi.AddDesignsResponse {
		t.Helper()
		resp, err := designs.AddDesigns(ctx, &webapi.AddDesignsRequest{Uri: "mount://ex/boards/gateway", OnExists: on, Designs: []*webapi.DesignToAdd{{Folder: "boards/gateway", DesignId: "gateway"}}})
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	add(webapi.OnExists_ON_EXISTS_FAIL)
	desc := filepath.Join(root, "boards", "gateway", "design.yaml")
	b, err := os.ReadFile(desc)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(desc, []byte(strings.Replace(string(b), "bom: bom.csv\n", "", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := add(webapi.OnExists_ON_EXISTS_UPDATE).GetResults()[0].GetOutcome(); got != webapi.AddOutcome_ADD_OUTCOME_UPDATED {
		t.Errorf("the update's outcome = %v; want UPDATED, since the design.yaml dropped its BOM", got)
	}
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/gateway"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range arts.GetArtifacts() {
		if a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_BOM {
			t.Errorf("the design keeps %s after its design.yaml dropped bom:", a.GetName())
		}
	}
}

// Linking the entry a design.yaml declares links the BOM it names too, from the same repo and ref, and
// the design keeps its bom_mapping, so a check by name reports the folder's four disagreements (agni
// issue 2114). A sync after the BOM changes keeps the artifact a BOM.
func TestLinkingADeclaredEntryLinksItsBom(t *testing.T) {
	src := filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway")
	files := map[string]string{"hw/design.yaml": "name: gateway\nentry: gateway.edn\nbom: bom.csv\nbom_mapping:\n  ref_des_column: Ref Des\n  mpn_column: Manufacturer PN\n  manufacturer_column: Manufacturer\n  quantity_column: Qty\n"}
	for _, f := range []string{"gateway.edn", "bom.csv"} {
		b, err := os.ReadFile(filepath.Join(src, f))
		if err != nil {
			t.Fatal(err)
		}
		files["hw/"+f] = string(b)
	}
	gh, _ := privateGitHubRepo(t)
	repo := gh.AddRepo("acme", "open", false, files)
	dir := t.TempDir()
	url := serveViewer(t, viewerOpts{store: testStore(t, filepath.Join(dir, "store")), uploadsDir: filepath.Join(dir, "uploads"), githubAPI: gh.URL, githubRaw: gh.RawURL()})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	must(runMounts(t, "add", "open", "github://acme/open", "--remote", url))
	must(runDesigns(t, url, "create", "gw"))
	must(runDesigns(t, url, "link", "gw", "netlist", "open/hw/gateway.edn@main"))
	if got := artifactTypes(t, url, "designs/gw"); !slices.Equal(got, []string{"bom", "netlist"}) {
		t.Fatalf("linking the declared entry gives %v; want the netlist and its BOM", got)
	}
	check := func() int {
		t.Helper()
		return findingCount(t, must(runAgni(t, "check", "designs/gw", "--remote", url, "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice")))
	}
	if n := check(); n != 4 {
		t.Errorf("the linked design's check found %d, want the folder's 4", n)
	}

	// A line ordering U5 clears bom-part-not-ordered.
	if _, err := repo.Push("main", map[string]string{"hw/bom.csv": files["hw/bom.csv"] + "U5,1,ACME-CAN-XCVR,Acme,\n"}, nil); err != nil {
		t.Fatal(err)
	}
	must(runDesigns(t, url, "sync", "gw"))
	if got := artifactTypes(t, url, "designs/gw"); !slices.Equal(got, []string{"bom", "netlist"}) {
		t.Errorf("after a sync the design holds %v; want the netlist and its BOM", got)
	}
	if n := check(); n != 3 {
		t.Errorf("after the BOM orders U5 and a sync, the check found %d, want 3", n)
	}
}

// A design whose read config names another BOM mapping than its project's reads the BOM under the
// design's. When that mapping names a column the BOM lacks, the check's error names the mapping, so
// the person sees which one replaced the one they expected (agni issues 2646, 2692).
func TestABomReadUnderAMappingNamesIt(t *testing.T) {
	ctx := context.Background()
	dir, err := filepath.Abs(filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway"))
	if err != nil {
		t.Fatal(err)
	}
	srv := designServerCapped(t, t.TempDir(), t.TempDir(), 1<<28)
	if out, err := runDesigns(t, srv.URL, "push", dir, "--id", "gateway", "--series", newSeries(t, srv.URL, "gateway")); err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	mappings := webapiconnect.NewBomMappingServiceClient(http.DefaultClient, srv.URL)
	if _, err := mappings.CreateBomMapping(ctx, &webapi.CreateBomMappingRequest{BomMappingId: "erp-bom", BomMapping: &webapi.BomMapping{
		Mapping: &configpb.BomMapping{RefDesColumn: "Ref Des", MpnColumn: "Mfr PN"},
	}}); err != nil {
		t.Fatal(err)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	if _, err := designs.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: "designs/gateway", ReadConfig: &webapi.ReadConfig{BomMapping: "bomMappings/erp-bom"}},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"read_config"}}}); err != nil {
		t.Fatal(err)
	}
	out, err := runAgni(t, "check", "designs/gateway", "--remote", srv.URL, "--format", "json", "--rule", "bom-part-not-ordered")
	if err == nil || !strings.Contains(err.Error(), "read under bomMappings/erp-bom's bom mapping") || !strings.Contains(err.Error(), `"Mfr PN"`) {
		t.Errorf("check under erp-bom's mapping = %v\n%.400s\nwant an error naming bomMappings/erp-bom and its Mfr PN column", err, out)
	}
}
