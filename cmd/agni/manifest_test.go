package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// A design written to --store with wait_prepared is made into parts before the write answers, and
// its manifest names a done catalog for the board and for the sheets (agni issue 2240). Writing the
// same files again makes nothing. Changing the board alone makes the board's parts again and leaves
// the sheets' as they were.
func TestAWrittenDesignIsMadeIntoPartsOnce(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	srv := serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		parts: true,
	})
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, srv.url)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	fileOf := func(name string, b []byte) *webapi.SnapshotFile {
		if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: [][]byte{b}})); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		return &webapi.SnapshotFile{Path: name, Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}
	}
	read := func(name string) []byte {
		b, err := os.ReadFile(filepath.Join("../../examples/tutorial-project/boards/gateway", name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	schematic, board := read("gateway.kicad_sch"), read("gateway.kicad_pcb")
	if _, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})); err != nil {
		t.Fatal(err)
	}
	write := func(board []byte) {
		t.Helper()
		if _, err := designs.BatchUpdateArtifacts(ctx, connect.NewRequest(&webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", WaitPrepared: true, Requests: []*webapi.UpdateArtifactRequest{
			{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/schematic", Files: []*webapi.SnapshotFile{fileOf("gateway.kicad_sch", schematic)}}, AllowMissing: true},
			{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/board", Files: []*webapi.SnapshotFile{fileOf("gateway.kicad_pcb", board)}}, AllowMissing: true},
		}})); err != nil {
			t.Fatal(err)
		}
	}
	manifest := func() map[string]*webapi.PartsEntry {
		t.Helper()
		m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"}))
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]*webapi.PartsEntry{}
		for _, e := range m.Msg.GetEntries() {
			out[e.GetProducer()] = e
		}
		return out
	}

	write(board)
	first := manifest()
	for _, p := range []string{"board", "sheets"} {
		e := first[p]
		if e.GetState() != webapi.PartsState_PARTS_STATE_DONE || e.GetCatalog() == nil || e.GetParts() == 0 || e.GetBuilding() != nil {
			t.Fatalf("when the write answered, the %s entry is %v, want a done catalog of parts", p, e)
		}
	}

	write(board)
	again := manifest()
	for _, p := range []string{"board", "sheets"} {
		if !again[p].GetBuilt().AsTime().Equal(first[p].GetBuilt().AsTime()) {
			t.Errorf("writing the same files built the %s parts again", p)
		}
	}

	write(append(append([]byte{}, board...), '\n'))
	moved := manifest()
	if moved["board"].GetInputs() == first["board"].GetInputs() || moved["board"].GetBuilt().AsTime().Equal(first["board"].GetBuilt().AsTime()) {
		t.Error("a new board file left the board's entry as it was, want it made again")
	}
	if moved["sheets"].GetInputs() != first["sheets"].GetInputs() || !moved["sheets"].GetBuilt().AsTime().Equal(first["sheets"].GetBuilt().AsTime()) {
		t.Error("a new board file made the sheets' parts again, want them left as they were")
	}
}
