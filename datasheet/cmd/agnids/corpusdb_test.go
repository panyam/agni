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
	workbench := httptest.NewServer(newWorkbenchMuxFor(nil, workbenchAccess{}, "", nil, "", nil, kept, kept, kept, nil))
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
