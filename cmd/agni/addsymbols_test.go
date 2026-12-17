package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
)

// Adding the tutorial's rev B copies the symbol folder its design.yaml names, ../gateway/symbols,
// as an artifact of its own, keeps the project it extends as the lexicon and modules it reads and is
// checked under, and as a rule set its project checks under (agni issues 1756, 2451, 2692).
func TestAnAddedDesignCopiesItsSymbolsAndReadsUnderItsProjectsSections(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	srv := designServer(t, filepath.Join(dir, "store"), filepath.Join(dir, "uploads"), mountset.Folder("tut", "../../examples/tutorial-project"))
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	added, err := designs.AddDesigns(ctx, &webapi.AddDesignsRequest{Uri: "mount://tut/boards", Designs: []*webapi.DesignToAdd{{Folder: "boards/gateway-rev-b", DesignId: "rev-b"}}})
	if err != nil {
		t.Fatal(err)
	}
	d := added.GetDesigns()[0]
	if got := d.GetReadConfig().GetLexicon(); got != "lexicons/gateway" {
		t.Errorf("rev-b's read config = %v; want the lexicon of the project it extends, lexicons/gateway", d.GetReadConfig())
	}
	if !slices.Contains(d.GetCheckConfig().GetModules(), "modules/house") {
		t.Errorf("rev-b's check config = %v; want the module the project's lib holds, modules/house", d.GetCheckConfig())
	}
	if syms := d.GetConfig().GetSymbolPathUris(); len(syms) != 1 || !strings.HasSuffix(syms[0], "/symbols") {
		t.Errorf("rev-b's symbol folders = %v; want the view's symbols artifact", syms)
	}
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/rev-b"})
	if err != nil {
		t.Fatal(err)
	}
	var symbols *webapi.Artifact
	for _, a := range arts.GetArtifacts() {
		if a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_SYMBOLS {
			symbols = a
		}
	}
	if symbols == nil || symbols.GetName() != "designs/rev-b/artifacts/symbols" || symbols.GetSource().GetPath() != "boards/gateway/symbols" || len(symbols.GetFiles()) == 0 {
		t.Fatalf("rev-b's artifacts = %v; want a symbols artifact copied from boards/gateway/symbols", arts.GetArtifacts())
	}

	// The view's design.yaml, which a read opens, names the symbols artifact's folder.
	views, err := filepath.Glob(filepath.Join(dir, "uploads", "designs", "rev-b", "*", "design.yaml"))
	if err != nil || len(views) != 1 {
		t.Fatalf("rev-b's views = %v, %v; want one", views, err)
	}
	if b, err := os.ReadFile(views[0]); err != nil || !strings.Contains(string(b), "symbols:\n    - symbols\n") && !strings.Contains(string(b), "symbols:\n- symbols\n") {
		t.Errorf("rev-b's view design.yaml = %q, %v; want symbols: naming the symbols artifact", b, err)
	}

	// A check by name with no --rule-set reads under the design's read config and its project's rule set:
	// it answers as --rule-set gateway does.
	implicit, err := runAgni(t, "check", "designs/rev-b", "--remote", srv.URL, "--format", "json")
	if err != nil {
		t.Fatal(err)
	}
	explicit, err := runAgni(t, "check", "designs/rev-b", "--remote", srv.URL, "--format", "json", "--rule-set", "gateway")
	if err != nil {
		t.Fatal(err)
	}
	if findingCount(t, implicit) != findingCount(t, explicit) {
		t.Errorf("a check of designs/rev-b with no --rule-set found %d, and with --rule-set gateway %d; want the same, checked under its project's rule set", findingCount(t, implicit), findingCount(t, explicit))
	}
}

func TestNoSymbolCopyLeavesTheFoldersOutAndSaysSo(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	srv := designServer(t, filepath.Join(dir, "store"), filepath.Join(dir, "uploads"), mountset.Folder("tut", "../../examples/tutorial-project"))
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	added, err := designs.AddDesigns(ctx, &webapi.AddDesignsRequest{Uri: "mount://tut/boards", NoSymbolCopy: true, Designs: []*webapi.DesignToAdd{{Folder: "boards/gateway-rev-b", DesignId: "rev-b"}}})
	if err != nil {
		t.Fatal(err)
	}
	if got := added.GetUncopiedSymbols(); !slices.Equal(got, []string{"designs/rev-b: mount://tut/boards/gateway/symbols"}) {
		t.Errorf("uncopied_symbols = %v; want rev-b's one symbol folder", got)
	}
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/rev-b"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range arts.GetArtifacts() {
		if a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_SYMBOLS {
			t.Errorf("no_symbol_copy still copied %s", a.GetName())
		}
	}
}

func findingCount(t *testing.T, out string) int {
	t.Helper()
	i := strings.Index(out, "{")
	var resp struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if i < 0 || json.Unmarshal([]byte(out[i:]), &resp) != nil {
		t.Fatalf("not a check's JSON: %.200s", out)
	}
	return len(resp.Findings)
}

// Adding Glasgow from a mount copies no params folder, though its design.yaml names one under
// datasheets: a server reads datasheet facts from its own datasheet service (agni issue 2523).
func TestAnAddedDesignCopiesNoDatasheetsFolder(t *testing.T) {
	ctx := context.Background()
	boards, err := filepath.Abs(filepath.Join("..", "..", "tools", "samples", "boards"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(boards, "glasgow-revC3", "params")); err != nil {
		t.Fatalf("the Glasgow sample is missing (run `make samples-oracle`): %v", err)
	}
	dir := t.TempDir()
	srv := designServerCapped(t, filepath.Join(dir, "store"), filepath.Join(dir, "uploads"), 1<<28, mountset.Folder("boards", boards))
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	added, err := designs.AddDesigns(ctx, &webapi.AddDesignsRequest{Uri: "mount://boards/glasgow-revC3", Designs: []*webapi.DesignToAdd{{Folder: "glasgow-revC3", DesignId: "glasgow"}}})
	if err != nil {
		t.Fatal(err)
	}
	//lint:ignore SA1019 the field no new design names.
	if uris := added.GetDesigns()[0].GetConfig().GetParamUris(); len(uris) != 0 {
		t.Errorf("glasgow's params folders = %v; want none", uris)
	}
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/glasgow"})
	if err != nil {
		t.Fatal(err)
	}
	if len(arts.GetArtifacts()) == 0 {
		t.Fatal("the control: glasgow has no artifacts at all")
	}
	if slices.ContainsFunc(arts.GetArtifacts(), func(a *webapi.Artifact) bool {
		//lint:ignore SA1019 the type no new import makes.
		return a.GetType() == webapi.ArtifactType_ARTIFACT_TYPE_PARAMS || strings.HasSuffix(a.GetName(), "/params")
	}) {
		t.Errorf("glasgow's artifacts = %v; want no params folder", arts.GetArtifacts())
	}
}
