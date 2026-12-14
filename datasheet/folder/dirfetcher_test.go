package folder

import (
	"context"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/agni/core/param"
)

// testdataFS is the package's testdata as a MapFS, so a test can add an index or publish a file.
func testdataFS(t *testing.T, files ...string) fstest.MapFS {
	t.Helper()
	fsys := fstest.MapFS{}
	for _, f := range files {
		data, err := os.ReadFile("../../core/param/testdata/" + f)
		if err != nil {
			t.Fatal(err)
		}
		fsys[f] = &fstest.MapFile{Data: data}
	}
	return fsys
}

// A rule asks for the design's parts: one batch answers them, the cache answers the second ask with
// no fetch, and an unseeded part is a miss rather than an error (agni issue 2474).
func TestDirFetcherAnswersRemotesDemandPath(t *testing.T) {
	d, err := NewDirFetcher(testdataFS(t, "lm1117.textproto", "txb0104.textproto"))
	if err != nil {
		t.Fatal(err)
	}
	r := param.NewRemote(d, time.Minute)
	design := []string{"LM1117", "txb0104", "NOT-SEEDED"}
	for range 2 {
		if err := r.Prefetch(context.Background(), design); err != nil {
			t.Fatal(err)
		}
	}
	if batch, _ := d.Calls(); batch != 1 {
		t.Errorf("BatchGet calls = %d, want 1 for two asks at one generation", batch)
	}
	if r.Lookup("LM1117") == nil || r.Lookup("TXB0104") == nil {
		t.Error("a seeded part missed")
	}
	if r.Lookup("NOT-SEEDED") != nil {
		t.Error("an unseeded part answered")
	}
}

// A folder with a corpus index answers at the index's generation. A publish adds a spec and moves the
// generation, and the next fetch after the generation check sees it without a restart.
func TestDirFetcherFollowsTheIndexGeneration(t *testing.T) {
	fsys := testdataFS(t, "lm1117.textproto")
	fsys[CorpusIndexFile] = &fstest.MapFile{Data: []byte(`{"generation": 7, "entries": []}`)}
	d, err := NewDirFetcher(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if g, _ := d.Generation(context.Background()); g != 7 {
		t.Errorf("generation = %d, want the index's 7", g)
	}
	r := param.NewRemote(d, time.Minute)
	if err := r.Prefetch(context.Background(), []string{"TXB0104"}); err != nil {
		t.Fatal(err)
	}
	if r.Lookup("TXB0104") != nil {
		t.Fatal("TXB0104 answered before it was published")
	}
	published := testdataFS(t, "txb0104.textproto")
	fsys["txb0104.textproto"] = published["txb0104.textproto"]
	fsys[CorpusIndexFile] = &fstest.MapFile{Data: []byte(`{"generation": 8, "entries": []}`)}
	// Refresh asks the generation as a fetch after maxAge does.
	if _, err := r.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := r.Prefetch(context.Background(), []string{"TXB0104"}); err != nil {
		t.Fatal(err)
	}
	if r.Lookup("TXB0104") == nil {
		t.Error("TXB0104 was published at generation 8, and the next fetch missed it")
	}
}

// A folder without an index answers at generation 1, and one that does not load fails at
// construction, by file.
func TestDirFetcherWithoutAnIndex(t *testing.T) {
	d, err := NewDirFetcher(testdataFS(t, "lm1117.textproto"))
	if err != nil {
		t.Fatal(err)
	}
	if g, _ := d.Generation(context.Background()); g != 1 {
		t.Errorf("generation = %d, want 1", g)
	}
	if _, err := NewDirFetcher(fstest.MapFS{"bad.textproto": {Data: []byte("mpn: ")}}); err == nil {
		t.Error("a folder with a spec that does not parse loaded")
	}
}
