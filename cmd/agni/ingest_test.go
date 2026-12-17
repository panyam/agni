package main

import (
	"context"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
)

// dropBoard copies the tutorial's gateway schematic and board into folder under drop, as a customer
// drops a board into a container the server mounts.
func dropBoard(t *testing.T, drop, folder string) {
	t.Helper()
	dir := filepath.Join(drop, folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"gateway.kicad_sch", "gateway.kicad_pcb"} {
		b, err := os.ReadFile(filepath.Join("../../examples/tutorial-project/boards/gateway", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// A board dropped into an --ingest-mount becomes a stored design, made into parts before anyone opens
// it: one there at start by the start's pass, and one dropped later by a poll. A design id the mount
// did not make is left alone (agni issue 2268).
func TestABoardDroppedIntoAnIngestMountIsPreparedBeforeItsFirstOpen(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	drop := filepath.Join(root, "drop")
	base := viewerOpts{store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26}

	pushed := serveAnswers(t, base)
	if _, err := webapiconnect.NewDesignServiceClient(http.DefaultClient, pushed.url).CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "taken", Design: &webapi.Design{Title: "Someone's own"}}); err != nil {
		t.Fatal(err)
	}
	pushed.stop()

	dropBoard(t, drop, "gateway")
	dropBoard(t, drop, "taken")
	answersDir := filepath.Join(root, "answers")
	o := base
	o.answers, o.answersVersion = openAnswers(t, answersDir), "test-1"
	o.parts, o.partsURL = true, "file:///"+filepath.ToSlash(answersDir)
	o.extraMounts = []mounts.Mount{mountset.Folder("drop", drop)}
	o.ingest, o.poll = []string{"drop"}, 100*time.Millisecond
	srv := serveAnswers(t, o)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)

	prepared := func(name string) {
		t.Helper()
		deadline := time.Now().Add(60 * time.Second)
		for {
			m, err := designs.GetPartsManifest(ctx, &webapi.GetPartsManifestRequest{Name: name + "/partsManifest"})
			done := map[string]bool{}
			if err == nil {
				for _, e := range m.GetEntries() {
					done[e.GetProducer()] = e.GetState() == webapi.PartsState_PARTS_STATE_DONE && e.GetCatalog() != nil
				}
			}
			if done["board"] && done["sheets"] {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%s was not made into board and sheet parts within 60s (manifest %v, %v)", name, done, err)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	prepared("designs/gateway")
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/gateway"})
	if err != nil {
		t.Fatal(err)
	}
	if len(arts.GetArtifacts()) == 0 {
		t.Fatal("the ingested design holds no artifacts")
	}
	for _, a := range arts.GetArtifacts() {
		if a.GetSource().GetMount() != "drop" {
			t.Errorf("artifact %s came from mount %q, want the drop", a.GetName(), a.GetSource().GetMount())
		}
	}

	dropBoard(t, drop, "later")
	prepared("designs/later")

	taken, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/taken"})
	if err != nil {
		t.Fatalf("listing the pushed design's artifacts: %v", err)
	}
	if n := len(taken.GetArtifacts()); n != 0 {
		t.Errorf("the drop wrote %d artifacts into designs/taken, which someone made by hand; want it left alone", n)
	}
}

// A board dropped into a Blob Storage container that the server mounts at runtime, after the mount
// was made, becomes a design made into parts, even when its schematic lands a pass before its board,
// and a later change to its board reaches the design and its parts (agni issue 2268). A runtime bucket mount pins the files it had when it was made, so
// the ingest reads the container as it is now. `make test-stores` runs this against Azurite.
func TestABoardDroppedIntoAContainerAfterItsMountIsPrepared(t *testing.T) {
	endpoint, c := azurite(t)
	ctx := context.Background()
	name := newBlobContainer(t, c, true)
	putBlob(t, c, name, "_about/README.txt", []byte("Drop each board in a folder of its own.\n"))
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	srv := serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		answers: openAnswers(t, answersDir), answersVersion: "test-1", parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir),
		azblobEndpoint: endpoint, ingest: []string{"boards"}, poll: 100 * time.Millisecond,
		bootstrap: &service.BootstrapPlan{Mounts: []service.BootstrapMount{{ID: "boards", Source: "azblob://" + azuriteAccount + "/" + name}}},
	})
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	boardEntry := func() *webapi.PartsEntry {
		m, err := designs.GetPartsManifest(ctx, &webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"})
		if err != nil {
			return nil
		}
		for _, e := range m.GetEntries() {
			if e.GetProducer() == "board" && e.GetState() == webapi.PartsState_PARTS_STATE_DONE && e.GetCatalog() != nil {
				return e
			}
		}
		return nil
	}
	waitFor := func(what string, ok func() bool) {
		t.Helper()
		deadline := time.Now().Add(60 * time.Second)
		for !ok() {
			if time.Now().After(deadline) {
				t.Fatalf("%s within 60s", what)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}

	read := func(n string) []byte {
		b, err := os.ReadFile(filepath.Join("../../examples/tutorial-project/boards/gateway", n))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	board := read("gateway.kicad_pcb")
	// A drop lands one file at a time, so a pass can see the schematic before the board. The design
	// it makes then gains the board on a later pass.
	putBlob(t, c, name, "gateway/gateway.kicad_sch", read("gateway.kicad_sch"))
	waitFor("the schematic dropped after the mount was made did not become a design", func() bool {
		_, err := designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gateway"})
		return err == nil
	})
	putBlob(t, c, name, "gateway/gateway.kicad_pcb", board)
	waitFor("the board dropped after its schematic was not made into parts", func() bool { return boardEntry() != nil })
	first := boardEntry().GetInputs()

	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/gateway"})
	if err != nil {
		t.Fatal(err)
	}
	follows := map[string]string{}
	for _, a := range arts.GetArtifacts() {
		follows[path.Base(a.GetName())] = a.GetSource().GetPath()
		if !a.GetSource().GetFollow() {
			t.Errorf("artifact %s does not follow its source, so a change in the container would never reach it", a.GetName())
		}
	}
	if follows["board"] != "gateway/gateway.kicad_pcb" || follows["schematic"] != "gateway/gateway.kicad_sch" {
		t.Errorf("the ingested artifacts follow %v; want each its own file, so a sync reads the board as a board", follows)
	}

	putBlob(t, c, name, "gateway/gateway.kicad_pcb", append(append([]byte{}, board...), '\n'))
	waitFor("a changed board in the container did not make the design's board parts again", func() bool {
		e := boardEntry()
		return e != nil && e.GetInputs() != first
	})
	arts, err = designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/gateway"})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range arts.GetArtifacts() {
		if v := a.GetSource().GetNewerVersion(); v != "" {
			t.Errorf("after the change, artifact %s is marked newer at the source (%s) rather than synced", a.GetName(), v)
		}
	}
}

// A drop that brings its project and its symbol library in the same container, after the server
// mounted the container while it was empty, becomes a design under that project's pack and with its
// symbols (agni issue 2293). The bootstrap mount over the empty container applies, so the server is
// ready before anything lands. The mount's
// own view is pinned at the version it had when it was made, so the ingest lists and reads those
// folders from the container as it is now. `make test-stores` runs this against Azurite.
func TestADropBringsItsProjectAndSymbolsAfterItsMountIsMade(t *testing.T) {
	endpoint, c := azurite(t)
	ctx := context.Background()
	// The container is empty when the server mounts it, as a customer's new drop container is.
	name := newBlobContainer(t, c, true)
	root := t.TempDir()
	srv := serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		azblobEndpoint: endpoint, ingest: []string{"boards"}, poll: 100 * time.Millisecond,
		bootstrap: &service.BootstrapPlan{Mounts: []service.BootstrapMount{{ID: "boards", Source: "azblob://" + azuriteAccount + "/" + name}}},
	})
	ready := time.Now().Add(30 * time.Second)
	for {
		resp, err := http.Get(srv.url + "/readyz")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(ready) {
			t.Fatalf("the server never turned ready with its bootstrap mount over an empty container: %v", err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	sets := webapiconnect.NewRuleSetServiceClient(http.DefaultClient, srv.url)

	src := "../../examples/tutorial-project"
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, "tools/") || strings.HasPrefix(rel, "boards/gateway-rev-b/") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		putBlob(t, c, name, "tutorial/"+rel, b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	var design *webapi.Design
	deadline := time.Now().Add(60 * time.Second)
	for design == nil || design.GetReadConfig().GetLexicon() == "" {
		if time.Now().After(deadline) {
			t.Fatalf("the dropped design did not become a design under its project's lexicon within 60s; last %v", design)
		}
		time.Sleep(50 * time.Millisecond)
		if got, err := designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/gateway"}); err == nil {
			design = got
		}
	}
	// The project's rule set takes the lexicon's id, as both come from the one project.yaml.
	ruleSet := "rulesets/" + strings.TrimPrefix(design.GetReadConfig().GetLexicon(), "lexicons/")
	pack, err := sets.GetRuleSet(ctx, &webapi.GetRuleSetRequest{Name: ruleSet})
	if err != nil {
		t.Fatalf("the server doesn't hold the rule set %s beside the design's lexicon: %v", ruleSet, err)
	}
	var packFiles []string
	for _, f := range pack.GetFiles() {
		packFiles = append(packFiles, f.GetPath())
	}
	if !slices.ContainsFunc(packFiles, func(p string) bool { return strings.HasPrefix(p, "profiles/") }) {
		t.Errorf("the project's rule set holds %v; want its profiles/ folder, read from the container as it is now", packFiles)
	}
	// A rule set keeps datasheet services by URL, never a folder, so the project's datasheets
	// folder stays out (agni issue 2523).
	if slices.ContainsFunc(packFiles, func(p string) bool { return strings.HasPrefix(p, "params/") }) {
		t.Errorf("the project's rule set holds %v; want no params/ folder", packFiles)
	}
	arts, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/gateway"})
	if err != nil {
		t.Fatal(err)
	}
	symbols := 0
	for _, a := range arts.GetArtifacts() {
		if path.Base(a.GetName()) == "symbols" {
			symbols = len(a.GetFiles())
		}
	}
	if symbols == 0 {
		t.Error("the design has no symbols artifact with files; want the symbols folder its design.yaml names")
	}
}
