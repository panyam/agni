package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"connectrpc.com/connect"
	"github.com/panyam/goapplib/storage/blobs"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// A design stored by a server that made no parts, as before v0.17, has no manifest. A server with
// parts started over the same store prepares it with no write, and records a manifest the parts sweep
// keeps its parts by. A restart over that store queues nothing (agni issue 2274).
func TestAServerPreparesAStoredDesignWithNoManifestWhenItStarts(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	base := viewerOpts{store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26}

	old := serveAnswers(t, base)
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, old.url)
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, old.url)
	var arts []*webapi.UpdateArtifactRequest
	for _, f := range []struct{ artifact, name string }{{"schematic", "gateway.kicad_sch"}, {"board", "gateway.kicad_pcb"}} {
		b, err := os.ReadFile(filepath.Join("../../examples/tutorial-project/boards/gateway", f.name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: [][]byte{b}})); err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(b)
		file := &webapi.SnapshotFile{Path: f.name, Sha256: "sha256:" + hex.EncodeToString(sum[:]), Size: int64(len(b))}
		arts = append(arts, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: "designs/gateway/artifacts/" + f.artifact, Files: []*webapi.SnapshotFile{file}}, AllowMissing: true})
	}
	if _, err := designs.CreateDesign(ctx, connect.NewRequest(&webapi.CreateDesignRequest{DesignId: "gateway", Design: &webapi.Design{Title: "Gateway"}})); err != nil {
		t.Fatal(err)
	}
	if _, err := designs.BatchUpdateArtifacts(ctx, connect.NewRequest(&webapi.BatchUpdateArtifactsRequest{Parent: "designs/gateway", Requests: arts})); err != nil {
		t.Fatal(err)
	}
	old.stop()

	start := func() (*answersServer, []string) {
		t.Helper()
		heard := make(chan []string, 1)
		o := base
		o.answers, o.answersVersion = openAnswers(t, answersDir), "test-1"
		o.parts, o.partsURL = true, "file:///"+filepath.ToSlash(answersDir)
		o.backfilled = func(queued []string) { heard <- queued }
		srv := serveAnswers(t, o)
		select {
		case queued := <-heard:
			return srv, queued
		case <-time.After(60 * time.Second):
			t.Fatal("the start's backfill did not finish within 60s")
			return nil, nil
		}
	}

	srv, queued := start()
	if !slices.Equal(queued, []string{"designs/gateway"}) {
		t.Fatalf("the start queued %v, want the stored design with no manifest", queued)
	}
	designs = webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: "designs/gateway/partsManifest"}))
	if err != nil {
		t.Fatal(err)
	}
	catalogs := map[string]string{}
	for _, e := range m.Msg.GetEntries() {
		if e.GetState() != webapi.PartsState_PARTS_STATE_DONE || e.GetCatalog() == nil {
			t.Errorf("after the start's backfill, the %s entry is %v, want a done catalog", e.GetProducer(), e)
		}
		catalogs[e.GetProducer()] = e.GetCatalog().GetHash()
	}
	if catalogs["board"] == "" || catalogs["sheets"] == "" {
		t.Fatalf("after the start's backfill, the manifest names catalogs %v, want the board's and the sheets'", catalogs)
	}

	parts, closeParts, err := storeurl.OpenParts(ctx, "file:///"+filepath.ToSlash(answersDir))
	if err != nil {
		t.Fatal(err)
	}
	defer closeParts()
	kept := map[blobs.Hash]bool{}
	referrer := service.PartsReferrer(service.ManifestsIn(openAnswers(t, answersDir)), func(context.Context) ([]string, error) { return []string{"designs/gateway"}, nil }, parts)
	if err := referrer(ctx, func(h blobs.Hash) { kept[h] = true }); err != nil {
		t.Fatal(err)
	}
	for p, h := range catalogs {
		if !kept[blobs.Hash(h)] {
			t.Errorf("the parts sweep would remove the %s catalog %s, which the backfill made", p, h)
		}
	}
	if len(kept) <= len(catalogs) {
		t.Errorf("the parts sweep keeps %d parts, want the catalogs' parts beside the %d catalogs", len(kept), len(catalogs))
	}
	srv.stop()

	again, queued := start()
	if queued == nil {
		t.Fatal("the restart did not hold the backfill lease, which the first server freed")
	}
	if len(queued) != 0 {
		t.Errorf("a restart over current manifests queued %v, want nothing", queued)
	}
	if n := again.prep.Settled(); n != 0 {
		t.Errorf("a restart over current manifests prepared %d designs, want none", n)
	}
}
