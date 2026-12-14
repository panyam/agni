package service

import (
	"context"
	"os"
	"testing"

	"github.com/panyam/agni/internal/paramtest"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// `agnids params serve` derives nothing, so it answers ResolvePartSpecs from its folder: the spec it
// holds, and every asked pair it cannot answer named as unresolved (agni issue 1207).
func TestPartSpecServiceResolvesFromAFolder(t *testing.T) {
	d, err := paramtest.NewFolder(os.DirFS("../core/param/testdata"))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := NewPartSpecService(d).ResolvePartSpecs(context.Background(), &parampb.ResolvePartSpecsRequest{
		Mpns: []string{"LM1117", "AMS1117"}, Symbols: []string{"VIN"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetSpecs()) != 1 || resp.GetSpecs()[0].GetMpn() != "LM1117" {
		t.Fatalf("specs = %v, want LM1117 alone", resp.GetSpecs())
	}
	want := map[string]parampb.ResolutionSource{
		"LM1117":  parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE,
		"AMS1117": parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED,
	}
	if len(resp.GetResolutions()) != len(want) {
		t.Fatalf("resolutions = %v, want %d", resp.GetResolutions(), len(want))
	}
	for _, r := range resp.GetResolutions() {
		if r.GetSource() != want[r.GetMpn()] || r.GetSymbol() != "VIN" {
			t.Errorf("%s/%s = %v, want %v for VIN", r.GetMpn(), r.GetSymbol(), r.GetSource(), want[r.GetMpn()])
		}
	}
}
