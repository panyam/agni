package main

import (
	"context"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// startWithCorpus serves a store of its own, prepared into parts, reading the corpus at paramsURL,
// or none when it is "".
func startWithCorpus(t *testing.T, paramsURL string) *answersServer {
	t.Helper()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	return serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		answers: openAnswers(t, answersDir), answersVersion: "test-1",
		parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: roleBoth, datasheets: []string{paramsURL},
	})
}

// A board's drawing reads the board file alone, and its class layer, each stack body's class, reads
// the design and its datasheet corpus (agni issue 2501). So the gateway board prepared under a corpus
// that makes U1 a tvs has the same geometry as with no corpus, and one more tvs body. The class has to
// be one classify ranks above ic, or the body keeps ic. A corpus fetched over a network answers only
// what a request prefetched, so on main the class layer read none of it.
func TestABoardsClassLayerReadsARemoteCorpusAndItsGeometryDoesNot(t *testing.T) {
	corpus := newCorpusStub(t, &parampb.PartSpec{Mpn: "ACME-BUCK-3V3", Manufacturer: "Agni Tutorial Works", DeviceClass: "tvs"})
	with, without := startWithCorpus(t, corpus.URL), startWithCorpus(t, "")
	pushGateway(t, with.url, "gw")
	pushGateway(t, without.url, "gw")
	a, b := boardLayerOf(t, with.url, "gw"), boardLayerOf(t, without.url, "gw")
	if len(b.classes) == 0 {
		t.Fatal("the gateway board's stack has no bodies, so the test shows nothing")
	}
	if a.geometry != b.geometry {
		t.Errorf("the geometry key is %s under the corpus and %s without it; want one", a.geometry, b.geometry)
	}
	if got, want := count(a.classes, "tvs"), count(b.classes, "tvs")+1; got != want {
		t.Errorf("the class layer under the corpus holds %d tvs bodies, %d without it; want %d under it", got, count(b.classes, "tvs"), want)
	}
	if a.keys == b.keys {
		t.Errorf("the keys key is %s under the corpus and without it; want the class layer to move it", a.keys)
	}
}

// Imagine a person publishes a datasheet fact in the workbench while a team's install runs (agni
// issue 2501). Ingest asks the corpus its generation every paramsMaxAge, sees it move, and makes the
// board's class layer again, and only that: the board's geometry stays as prepared. A serve role,
// which builds nothing, then answers the new class layer.
func TestAPublishedFactReachesTheServeRolesClassLayerWithoutAWrite(t *testing.T) {
	ctx := context.Background()
	corpus := newCorpusStub(t)
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	start := func(role string) *answersServer {
		return serveAnswers(t, viewerOpts{
			store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
			answers: openAnswers(t, answersDir), answersVersion: "test-1",
			parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: role, datasheets: []string{corpus.URL},
		})
	}
	ingest, serve := start(roleIngest), start(roleServe)
	pushGateway(t, ingest.url, "gw")
	before := boardLayerOf(t, serve.url, "gw")
	if len(before.classes) == 0 {
		t.Fatal("the gateway board's stack has no bodies, so the test shows nothing")
	}
	manifest := func() map[string]string {
		m, err := webapiconnect.NewDesignServiceClient(http.DefaultClient, serve.url).GetPartsManifest(ctx, &webapi.GetPartsManifestRequest{Name: "designs/gw/partsManifest"})
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]string{}
		for _, e := range m.GetEntries() {
			out[e.GetProducer()] = e.GetCatalog().GetHash()
		}
		return out
	}
	m0 := manifest()
	if m0["board"] == "" || m0["boardclasses"] == "" {
		t.Fatalf("the manifest's catalogs = %v; want the board's and its class layer's", m0)
	}

	corpus.publish(&parampb.PartSpec{Mpn: "ACME-BUCK-3V3", Manufacturer: "Agni Tutorial Works", DeviceClass: "tvs"})
	var after boardLayer
	deadline := time.Now().Add(6 * paramsMaxAge)
	for {
		after = boardLayerOf(t, serve.url, "gw")
		if count(after.classes, "tvs") == count(before.classes, "tvs")+1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("after the publish the serve role's class layer holds %d tvs bodies, %d before; want one more within %v", count(after.classes, "tvs"), count(before.classes, "tvs"), 6*paramsMaxAge)
		}
		time.Sleep(200 * time.Millisecond)
	}
	if after.geometry != before.geometry {
		t.Errorf("the geometry key moved from %s to %s; want the board as prepared", before.geometry, after.geometry)
	}
	m1 := manifest()
	if m1["board"] != m0["board"] {
		t.Errorf("the board's catalog moved from %s to %s; want only the class layer made again", m0["board"], m1["board"])
	}
	if m1["boardclasses"] == m0["boardclasses"] {
		t.Errorf("the class layer's catalog stayed %s; want a new one", m0["boardclasses"])
	}
}
