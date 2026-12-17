package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/panyam/agni/datasheet/folder"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/derive"
	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/internal/paramclient"
	"github.com/panyam/agni/mountset"
)

// The served path of agni issue 1207. A datasheet PDF sits in a mount, its doc-IR in the corpus
// store under the PDF's hash, and the corpus's index.yaml lists it for LM1117. The engine's client asks
// ResolvePartSpecs for VIN, and agnids derives the row from the doc-IR. TI's printed note keeps the
// row from being compared unattended, so it comes back as a candidate waiting for a person, with the
// datasheet named.
func TestAgnidsResolvesAPartFromItsDocIR(t *testing.T) {
	mount, dir := t.TempDir(), t.TempDir()
	writePDF(t, filepath.Join(mount, "ti", "LM1117.pdf"), "pdf-lm1117")
	docIR, err := os.ReadFile("../../dsservice/testdata/lm1117-docir.textproto")
	if err != nil {
		t.Fatal(err)
	}
	writePDF(t, filepath.Join(dir, derivedDir, sha256Hex("pdf-lm1117"), docFile), string(docIR))
	const doc = "mount://datasheets/ti/LM1117.pdf"
	writePDF(t, filepath.Join(dir, folder.IndexFile), "documents:\n  - pdf: ti/LM1117.pdf\n    kind: datasheet\n    variants: [LM1117]\n")

	published, err := openCorpus(dir, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	table := tableOf([]mounts.Mount{mountset.Folder("datasheets", mount)})
	listing, err := corpusListing(context.Background(), newOSDraftStore(dir).c, "datasheets")
	if err != nil {
		t.Fatal(err)
	}
	store, err := derivingStore(published, derived{mounts: table, corpus: newOSDraftStore(dir).c}, listing, "../../dsservice/testdata/recipes", "")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(newWorkbenchMux(table, workbenchAccess{}, "", nil, "", dir, store))
	defer srv.Close()

	remote := param.NewRemote(paramclient.New(srv.URL, ""), 0)
	if err := remote.PrefetchSymbols(context.Background(), []string{"LM1117"}, []string{"VIN"}); err != nil {
		t.Fatal(err)
	}
	x := remote.Resolution("LM1117", "VIN", "")
	if x.GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON || x.GetDocument() != doc {
		t.Errorf("Resolution(LM1117, VIN) = %v, want NEEDS_PERSON naming %s", x, doc)
	}
	if !param.StatedSymbols(remote.Lookup("LM1117"))["VIN"] {
		t.Errorf("Lookup(LM1117) = %v, want the derived VIN candidate", remote.Lookup("LM1117"))
	}
	rows, err := paramconnect.NewDatasheetListingServiceClient(http.DefaultClient, srv.URL).ListDatasheets(context.Background(), &parampb.ListDatasheetsRequest{Variant: "LM1117"})
	if err != nil || len(rows.GetDatasheets()) != 1 || rows.GetDatasheets()[0].GetPdf() != "ti/LM1117.pdf" {
		t.Errorf("agnids's ListDatasheets(LM1117) = %v, %v; want the one row", rows, err)
	}

	// The person the blocked check sends to the workbench asks for VIN in that datasheet, and gets
	// the derived rows, each citing its cell (agni issue 261).
	ds := dsapiconnect.NewDatasheetServiceClient(http.DefaultClient, srv.URL)
	resp, err := ds.ProposeCandidates(context.Background(), &dsapi.ProposeCandidatesRequest{Uri: doc, Mpn: "LM1117", Symbol: "VIN"})
	if err != nil {
		t.Fatal(err)
	}
	var cited int
	for _, c := range resp.GetCandidates() {
		if c.GetCandidate().GetSource() == derive.Version && c.GetParameter().GetValue() != nil {
			cited++
		}
	}
	if cited != 2 || resp.GetRefused() != 0 {
		t.Errorf("%d derived candidates and %d refused, want 2 and 0", cited, resp.GetRefused())
	}

	// The workbench asks the same corpus for the run's manifest, to show its gaps (agni issue 1212).
	run, err := ds.GetDerivation(context.Background(), &dsapi.GetDerivationRequest{Uri: doc, Mpn: "LM1117"})
	if err != nil {
		t.Fatal(err)
	}
	if !run.GetExtracted() || !run.GetDerives() || run.GetManifest().GetParametersEmitted() == 0 {
		t.Errorf("GetDerivation(LM1117) = %v; want a derived run with parameters", run)
	}
}

// A recipe folder that does not load fails the start, by file.
func TestABadRecipeFailsTheStart(t *testing.T) {
	recipes := t.TempDir()
	writePDF(t, filepath.Join(recipes, "bad.textproto"), `name: "r" doc_title_pattern: "("`)
	if _, err := derivingStore(nil, derived{}, nil, recipes, ""); err == nil {
		t.Error("a recipe whose pattern does not compile loaded")
	}
}
