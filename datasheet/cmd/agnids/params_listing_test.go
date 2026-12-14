package main

import (
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A script turns the corpus tooling's index.yaml into the rows PutListing takes, and a file
// PutListing would refuse fails here first (agni issue 2516).
func TestParamsListingPrintsTheRowsPutListingTakes(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "index.yaml")
	if err := os.WriteFile(good, []byte("documents:\n  - pdf: ti/LM1117.pdf\n    pages: 20\n    download_method: direct\n    variants: [LM1117]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := runAgnids(t, "params", "listing", good)
	if err != nil {
		t.Fatal(err)
	}
	var rows parampb.ListDatasheetsResponse
	if err := protojson.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("the output is not the rows' JSON: %v\n%s", err, out)
	}
	if len(rows.GetDatasheets()) != 1 || rows.GetDatasheets()[0].GetPages() != 20 || rows.GetDatasheets()[0].GetVariants()[0] != "LM1117" {
		t.Errorf("rows = %v; want LM1117's one row with its pages", rows.GetDatasheets())
	}
	twice := filepath.Join(dir, "twice.yaml")
	if err := os.WriteFile(twice, []byte("documents:\n  - pdf: a.pdf\n  - pdf: a.pdf\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runAgnids(t, "params", "listing", twice); err == nil {
		t.Error("a listing with one pdf twice printed; want it refused")
	}
}
