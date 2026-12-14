package main

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/panyam/agni/internal/paramclient"
)

// The stub serves a project's params folder over PartSpecService, and the client agni serve
// --params-url uses reads it back: a seeded part answers, an unseeded one is absent, and a folder
// without an index is at generation 1 (agni issue 2474).
func TestParamsServeAnswersPartSpecService(t *testing.T) {
	h, _, err := partSpecHandler("file://../../examples/properties-project/params")
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	defer srv.Close()
	c := paramclient.New(srv.URL, "")
	specs, gen, err := c.BatchGet(context.Background(), []string{"syn-buck-3v3", "NOT-SEEDED"})
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 || specs[0].GetMpn() != "SYN-BUCK-3V3" || gen != 1 {
		t.Errorf("BatchGet = %d specs at generation %d, want SYN-BUCK-3V3 alone at 1", len(specs), gen)
	}
	if g, err := c.Generation(context.Background()); err != nil || g != 1 {
		t.Errorf("Generation = %d, %v, want 1", g, err)
	}
}

// A bucket URL is refused by name, since this stub reads folders only.
func TestParamsServeRefusesABucket(t *testing.T) {
	_, _, err := partSpecHandler("s3://corpus/specs")
	if err == nil || !strings.Contains(err.Error(), "2481") {
		t.Errorf("an s3:// source = %v, want a refusal naming agni issue 2481", err)
	}
}
