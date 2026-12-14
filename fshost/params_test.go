package fshost

import (
	"context"
	"fmt"
	"testing"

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

// A project that lists two params folders reads both, and the first folder's copy wins when both
// seed one part (agni issue 2474).
func TestConfigResolverMergesEveryParamsFolder(t *testing.T) {
	c := &ConfigResolver{Mounts: []Mount{{Name: "m", FS: MemFS(map[string][]byte{
		"own/ldo.textproto":     partSpecText("SYN-LDO", 1.8),
		"own/buck.textproto":    partSpecText("SYN-BUCK", 3.3),
		"shared/buck.textproto": partSpecText("SYN-BUCK", 5),
		"shared/can.textproto":  partSpecText("SYN-CAN", 3.3),
	})}}}
	got, err := c.ResolveConfig(context.Background(), &webapi.AnalysisConfig{ParamUris: []string{"mount://m/own", "mount://m/shared"}}, "p")
	if err != nil {
		t.Fatal(err)
	}
	for _, mpn := range []string{"SYN-LDO", "SYN-BUCK", "SYN-CAN"} {
		if got.Specs.Lookup(mpn) == nil {
			t.Errorf("%s is seeded in one of the two folders, and Lookup misses it", mpn)
		}
	}
	if v := got.Specs.Lookup("SYN-BUCK").GetParameters()[0].GetValue().GetTyp(); v != 3.3 {
		t.Errorf("SYN-BUCK reads %g V, want 3.3 V from the first folder", v)
	}
}
