package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
)

// TestSpecsRouteListsAFoldersDatasheetService checks that the route answers the tutorial's params
// folder with what its datasheet service lists, and answers 404 for anything that is not a folder of
// specs inside a mount (agni issue 2542).
func TestSpecsRouteListsAFoldersDatasheetService(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(specsHandler(tableOf([]mounts.Mount{mountset.Folder("tut", root)}), nil, datasheetPool().Snapshot))
	defer srv.Close()
	get := func(p string) (int, []byte) {
		t.Helper()
		res, err := http.Get(srv.URL + p)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, b
	}

	code, body := get("/specs/tut/params.json")
	if code != http.StatusOK {
		t.Fatalf("/specs/tut/params.json: %d %s", code, body)
	}
	var snap parampb.ListPartSpecsResponse
	if err := protojson.Unmarshal(body, &snap); err != nil {
		t.Fatalf("the answer is not a ListPartSpecsResponse: %v", err)
	}
	var mpns []string
	for _, s := range snap.GetSpecs() {
		mpns = append(mpns, s.GetMpn())
	}
	sort.Strings(mpns)
	if len(mpns) != 2 || mpns[0] != "ACME-BUCK-3V3" || mpns[1] != "ACME-LDO-1V8" {
		t.Errorf("listed %v, want the tutorial's two parts [ACME-BUCK-3V3 ACME-LDO-1V8]", mpns)
	}
	if snap.GetGeneration() == 0 {
		t.Error("the snapshot carries no generation, so a reader cannot tell it from an unlisted corpus")
	}

	for _, p := range []string{"/specs/tut/params", "/specs/tut/boards.json", "/specs/nope/params.json", "/specs/tut/../tutorial-project/params.json", "/specs/tut/.json"} {
		if code, _ := get(p); code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", p, code)
		}
	}
}
