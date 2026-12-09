package main

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"connectrpc.com/connect"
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
	if _, err := webapiconnect.NewDesignServiceClient(http.DefaultClient, pushed.url).CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "taken", Design: &webapi.Design{Title: "Someone's own"}})); err != nil {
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
			m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: name + "/partsManifest"}))
			done := map[string]bool{}
			if err == nil {
				for _, e := range m.Msg.GetEntries() {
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
	arts, err := designs.ListArtifacts(ctx, connect.NewRequest(&webapi.ListArtifactsRequest{Parent: "designs/gateway"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(arts.Msg.GetArtifacts()) == 0 {
		t.Fatal("the ingested design holds no artifacts")
	}
	for _, a := range arts.Msg.GetArtifacts() {
		if a.GetSource().GetMount() != "drop" {
			t.Errorf("artifact %s came from mount %q, want the drop", a.GetName(), a.GetSource().GetMount())
		}
	}

	dropBoard(t, drop, "later")
	prepared("designs/later")

	taken, err := designs.ListArtifacts(ctx, connect.NewRequest(&webapi.ListArtifactsRequest{Parent: "designs/taken"}))
	if err != nil {
		t.Fatalf("listing the pushed design's artifacts: %v", err)
	}
	if n := len(taken.Msg.GetArtifacts()); n != 0 {
		t.Errorf("the drop wrote %d artifacts into designs/taken, which someone made by hand; want it left alone", n)
	}
}

// A board dropped into a Blob Storage container that the server mounts at runtime, after the mount
// was made, becomes a design made into parts, and a later change to its board reaches the design
// and its parts (agni issue 2268). A runtime bucket mount pins the files it had when it was made, so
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
		m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"}))
		if err != nil {
			return nil
		}
		for _, e := range m.Msg.GetEntries() {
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
	putBlob(t, c, name, "gateway/gateway.kicad_sch", read("gateway.kicad_sch"))
	putBlob(t, c, name, "gateway/gateway.kicad_pcb", board)
	waitFor("the board dropped after the mount was made was not made into parts", func() bool { return boardEntry() != nil })
	first := boardEntry().GetInputs()

	putBlob(t, c, name, "gateway/gateway.kicad_pcb", append(append([]byte{}, board...), '\n'))
	waitFor("a changed board in the container did not make the design's board parts again", func() bool {
		e := boardEntry()
		return e != nil && e.GetInputs() != first
	})
}
