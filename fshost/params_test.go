package fshost

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// partSpecText is a minimal PartSpec that validates, with one output row at volts.
func partSpecText(mpn string, volts float64) []byte {
	return []byte(fmt.Sprintf(`mpn: %q
manufacturer: "Agni Example Parts"
docs { id: "ds" title: "%s Rev A" vendor: "Agni Example Parts" locator: "synthetic" }
parameters {
  name: "Output voltage" symbol: "VOUT" limit_kind: LIMIT_KIND_RECOMMENDED_OPERATING
  value { typ: %g } unit: "V"
  conditions { symbol: "TA" eq: 25 unit: "C" raw: "TA = 25C" }
  condition_coverage: CONDITION_COVERAGE_COMPLETE
  prov { doc_ref: "ds" page: 4 table_or_figure: "Electrical Characteristics" method: "hand" confidence: 1 }
}
`, mpn, mpn, volts))
}

// A config stored before agni issue 2523 that names params folders is refused, naming the fix, and
// is not read as a config with no datasheet facts.
func TestConfigResolverRefusesParamsFolders(t *testing.T) {
	c := &ConfigResolver{Mounts: []Mount{{Name: "m", FS: MemFS(map[string][]byte{"own/ldo.textproto": partSpecText("SYN-LDO", 1.8)})}}}
	//lint:ignore SA1019 the deprecated field a stored config may still carry.
	_, err := c.ResolveConfig(context.Background(), &webapi.AnalysisConfig{ParamUris: []string{"mount://m/own"}}, "p")
	if err == nil || !strings.Contains(err.Error(), "name them under datasheets") {
		t.Fatalf("err = %v, want a refusal naming datasheets", err)
	}
}

// The host opens a config's datasheet services, in the order the config names them, and its
// provider is the run's corpus (agni issue 2523).
func TestConfigResolverOpensDatasheetsThroughTheHost(t *testing.T) {
	var asked []string
	want := param.ParamSet{"SYN-LDO": nil}
	c := &ConfigResolver{Datasheets: func(_ context.Context, _ string, uris []string, _ func(string)) (param.ParamProvider, error) {
		asked = uris
		return want, nil
	}}
	uris := []string{"mount://m/own", "https://ds.example.com"}
	got, err := c.ResolveConfig(context.Background(), &webapi.AnalysisConfig{DatasheetUris: uris}, "p")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(asked, uris) {
		t.Errorf("the host was asked for %v, want %v in order", asked, uris)
	}
	if _, ok := got.Specs.(param.ParamSet); !ok {
		t.Errorf("Specs = %T, want the host's provider", got.Specs)
	}
	other, err := c.ResolveConfig(context.Background(), &webapi.AnalysisConfig{DatasheetUris: uris[:1]}, "p")
	if err != nil {
		t.Fatal(err)
	}
	if other.Digest == got.Digest {
		t.Error("two configs naming different datasheet services share a digest")
	}
}

// A host with no way to open a datasheet service, such as the browser engine, leaves each one out
// and says so, and the run reads no datasheet facts (agni issue 2523).
func TestConfigResolverWithNoDatasheetHostLeavesThemOutAndSaysSo(t *testing.T) {
	var notes []string
	c := &ConfigResolver{Note: func(s string) { notes = append(notes, s) }}
	got, err := c.ResolveConfig(context.Background(), &webapi.AnalysisConfig{DatasheetUris: []string{"mount://m/params", "https://ds.example.com"}}, "p")
	if err != nil {
		t.Fatal(err)
	}
	if got.Specs != nil {
		t.Errorf("Specs = %v, want none", got.Specs)
	}
	if len(notes) != 2 || !strings.Contains(notes[0], "mount://m/params") || !strings.Contains(notes[1], "https://ds.example.com") {
		t.Errorf("notes = %q, want one naming each service", notes)
	}
}

// The resolution names each datasheet service the host left out, so the run's provenance can say
// which, beside the note a person reads (agni issue 2536). An opener that serves one service and
// leaves out a folder names only the folder.
func TestConfigResolverNamesEachLeftOutDatasheetService(t *testing.T) {
	uris := []string{"mount://m/params", "https://ds.example.com"}
	none := &ConfigResolver{}
	got, err := none.ResolveConfig(context.Background(), &webapi.AnalysisConfig{DatasheetUris: uris}, "p")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.DatasheetsLeftOut, uris) {
		t.Errorf("with no opener, left out = %q; want every service, %q", got.DatasheetsLeftOut, uris)
	}
	some := &ConfigResolver{Datasheets: func(_ context.Context, _ string, us []string, note func(string)) (param.ParamProvider, error) {
		for _, u := range us {
			if strings.HasPrefix(u, "mount://") {
				note(u)
			}
		}
		return param.ParamSet{}, nil
	}}
	got, err = some.ResolveConfig(context.Background(), &webapi.AnalysisConfig{DatasheetUris: uris}, "p")
	if err != nil {
		t.Fatal(err)
	}
	if want := uris[:1]; !slices.Equal(got.DatasheetsLeftOut, want) {
		t.Errorf("left out = %q; want only the folder, %q", got.DatasheetsLeftOut, want)
	}
	all := &ConfigResolver{Datasheets: func(context.Context, string, []string, func(string)) (param.ParamProvider, error) {
		return param.ParamSet{}, nil
	}}
	got, err = all.ResolveConfig(context.Background(), &webapi.AnalysisConfig{DatasheetUris: uris}, "p")
	if err != nil || len(got.DatasheetsLeftOut) != 0 {
		t.Errorf("an opener that serves both left out %q, %v; want none (the control)", got.DatasheetsLeftOut, err)
	}
}
