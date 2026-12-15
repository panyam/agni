package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/corpusdb"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/paramclient"
	"github.com/panyam/agni/internal/storeurl"
)

// A team's workbench publishes into --store, and a read server over the same store, as the chart's
// read pods are, serves the spec at the next generation (agni issue 2537). No folder or bucket is
// involved.
func TestAPublishIntoTheStoreReachesAReadServer(t *testing.T) {
	ctx := context.Background()
	storeURL := "sqlite://" + filepath.Join(t.TempDir(), "agni.db")
	st, _, err := storeurl.Open(storeURL, "")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	kept, err := corpusdb.Open(ctx, st.Sub(corpusdb.Kind))
	if err != nil {
		t.Fatal(err)
	}
	workbench := httptest.NewServer(newWorkbenchMuxFor(nil, workbenchAccess{}, "", nil, "", nil, kept, kept, kept, nil, docCaches{}))
	defer workbench.Close()
	h, closeRead, err := storePartSpecHandler(ctx, storeURL)
	if err != nil {
		t.Fatal(err)
	}
	defer closeRead()
	read := httptest.NewServer(h)
	defer read.Close()

	remote := param.NewRemote(paramclient.New(read.URL, ""), 0)
	if err := remote.Prefetch(ctx, []string{"LM1117"}); err != nil {
		t.Fatal(err)
	}
	if remote.Lookup("LM1117") != nil {
		t.Fatal("an empty store served LM1117")
	}
	ws := dsapiconnect.NewDatasheetServiceClient(http.DefaultClient, workbench.URL)
	spec := fixtureSpec(t, "lm1117.textproto")
	if _, err := ws.SaveDraft(ctx, &dsapi.SaveDraftRequest{Draft: &dsapi.Draft{Mpn: spec.GetMpn(), Spec: spec}}); err != nil {
		t.Fatal(err)
	}
	pub, err := ws.PublishDraft(ctx, &dsapi.PublishDraftRequest{Mpn: spec.GetMpn()})
	if err != nil {
		t.Fatal(err)
	}
	if r := pub.GetReason(); r != "" {
		t.Fatalf("the publish was refused: %s", r)
	}
	if err := remote.Prefetch(ctx, []string{"LM1117"}); err != nil {
		t.Fatal(err)
	}
	if remote.Lookup("LM1117") == nil {
		t.Error("the read server did not serve a spec the workbench published into the store")
	}
}

// fixtureSpec is one of core/param's seeded fixtures.
func fixtureSpec(t *testing.T, name string) *parampb.PartSpec {
	t.Helper()
	b, err := os.ReadFile("../../../core/param/testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	s, err := param.Load(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// A workbench started with --import-corpus loads the folder into an empty store once. A folder with
// nothing in it loads nothing, and a store that already holds a corpus keeps it, so a restart never
// imports over what the workbench published since.
func TestImportCorpusLoadsTheFolderOnce(t *testing.T) {
	ctx := context.Background()
	storeURL := "sqlite://" + filepath.Join(t.TempDir(), "agni.db")
	st, _, err := storeurl.Open(storeURL, "")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	kept, err := corpusdb.Open(ctx, st.Sub(corpusdb.Kind))
	if err != nil {
		t.Fatal(err)
	}
	var notes bytes.Buffer
	if err := importOnce(ctx, kept, t.TempDir(), &notes); err != nil {
		t.Fatal(err)
	}
	if empty, _ := kept.Empty(ctx); !empty {
		t.Fatal("an empty folder left the store holding a corpus")
	}
	src := filepath.Join(t.TempDir(), "params")
	if err := os.CopyFS(src, os.DirFS("../../../examples/tutorial-project/params")); err != nil {
		t.Fatal(err)
	}
	if err := importOnce(ctx, kept, src, &notes); err != nil {
		t.Fatal(err)
	}
	specs, _, err := kept.List(ctx)
	if err != nil || len(specs) != 2 {
		t.Fatalf("after the import the store holds %d specs, %v; want the folder's 2", len(specs), err)
	}
	if err := os.Remove(filepath.Join(src, "acme-buck-3v3.textproto")); err != nil {
		t.Fatal(err)
	}
	if err := importOnce(ctx, kept, src, &notes); err != nil {
		t.Fatal(err)
	}
	if specs, _, _ := kept.List(ctx); len(specs) != 2 {
		t.Errorf("a second start imported again: the store holds %d specs, want 2", len(specs))
	}
	if !bytes.Contains(notes.Bytes(), []byte("imported the corpus")) {
		t.Errorf("the import printed %q", notes.String())
	}

	if _, err := runAgnids(t, "corpus", "delete", "--store", storeURL); err != nil {
		t.Fatal(err)
	}
	if empty, _ := kept.Empty(ctx); !empty {
		t.Error("agnids corpus delete left the corpus in the store")
	}
}
