package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
	"google.golang.org/protobuf/encoding/protojson"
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
// 2106). The bom_mapping comes from the project, which push keeps as a pack, so the check names it
// with --pack as push's note says.
func TestAPushedDesignKeepsItsBom(t *testing.T) {
	dir, err := filepath.Abs(filepath.Join("..", "..", "examples", "bom-reconcile", "boards", "gateway"))
	if err != nil {
		t.Fatal(err)
	}
	srv := designServerCapped(t, t.TempDir(), t.TempDir(), 1<<28)
	out, err := runDesigns(t, srv.URL, "push", dir, "--id", "gateway")
	if err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	if !strings.Contains(out, "designs/gateway/artifacts/bom\tbom\t") || strings.Contains(out, "bom.csv") {
		t.Errorf("push kept no bom artifact:\n%s", out)
	}
	out, err = runAgni(t, "check", "designs/gateway", "--remote", srv.URL, "--pack", "bom-reconcile", "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice")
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
	added, err := designs.AddDesigns(ctx, connect.NewRequest(&webapi.AddDesignsRequest{Uri: "mount://ex/boards/gateway", Designs: []*webapi.DesignToAdd{{Folder: "boards/gateway", DesignId: "gateway"}}}))
	if err != nil {
		t.Fatal(err)
	}
	if u := added.Msg.GetDesigns()[0].GetBomUri(); !strings.HasSuffix(u, "/bom/bom.csv") {
		t.Errorf("gateway's bom_uri = %q; want the view's bom artifact", u)
	}
	arts, err := designs.ListArtifacts(ctx, connect.NewRequest(&webapi.ListArtifactsRequest{Parent: "designs/gateway"}))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(arts.Msg.GetArtifacts(), func(a *webapi.Artifact) bool {
		return a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_BOM && a.GetName() == "designs/gateway/artifacts/bom" && len(a.GetFiles()) == 1 && a.GetFiles()[0].GetPath() == "bom.csv"
	}) {
		t.Errorf("gateway's artifacts = %v; want a bom artifact holding bom.csv", arts.Msg.GetArtifacts())
	}
	out, err := runAgni(t, "check", "designs/gateway", "--remote", srv.URL, "--format", "json", "--rule", "bom-part-not-ordered", "--rule", "bom-line-not-on-board", "--rule", "bom-quantity-mismatch", "--rule", "bom-designator-twice")
	if err != nil {
		t.Fatalf("check by name: %v\n%s", err, out)
	}
	if n := findingCount(t, out); n != 4 {
		t.Errorf("the added design's check found %d, want the folder's 4:\n%.600s", n, out)
	}
}
