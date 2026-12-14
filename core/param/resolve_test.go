package param

import (
	"context"
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A folder answers what its specs state, and names every other part and symbol as unresolved, so a
// run can report what it asked for and did not get (agni issue 1207).
func TestResolveStoredNamesEveryAskedPair(t *testing.T) {
	d, err := NewDirFetcher(testdataFS(t, "lm1117.textproto"))
	if err != nil {
		t.Fatal(err)
	}
	specs, gen, res, err := ResolveStored(context.Background(), d, []string{"lm1117", "LM1117 ", "AMS1117"}, []string{"V_IN", "IQ"})
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 1 || gen != 1 {
		t.Fatalf("specs = %d at generation %d, want 1 at 1", len(specs), gen)
	}
	want := []string{
		"lm1117/V_IN/CACHE",
		"lm1117/IQ/UNRESOLVED",
		"AMS1117/V_IN/UNRESOLVED",
		"AMS1117/IQ/UNRESOLVED",
	}
	if got := resolutionKeys(res); !equalStrings(got, want) {
		t.Errorf("resolutions = %v, want %v", got, want)
	}
}

// With no symbols each part is asked as a whole, and answered when it has a spec at all.
func TestStoredResolutionsWholePart(t *testing.T) {
	specs := []*parampb.PartSpec{{Mpn: "LM1117"}}
	got := resolutionKeys(StoredResolutions(specs, []string{"LM1117", "AMS1117"}, nil))
	want := []string{"LM1117//CACHE", "AMS1117//UNRESOLVED"}
	if !equalStrings(got, want) {
		t.Errorf("resolutions = %v, want %v", got, want)
	}
}

func resolutionKeys(res []*parampb.Resolution) []string {
	out := make([]string, 0, len(res))
	for _, r := range res {
		src := r.GetSource().String()[len("RESOLUTION_SOURCE_"):]
		out = append(out, r.GetMpn()+"/"+r.GetSymbol()+"/"+src)
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
