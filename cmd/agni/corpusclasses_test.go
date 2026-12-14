package main

import (
	"path/filepath"
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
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
		parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: roleBoth, paramsURL: paramsURL,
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
