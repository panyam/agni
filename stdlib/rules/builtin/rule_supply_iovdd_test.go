package builtin

import (
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// mcuSpec is an RP2040-shaped spec: an IO supply IOVDD and a core supply DVDD, each with its own
// absolute maximum, as the RP2040 datasheet's Table 643 states them.
func mcuSpec(iovddMax, dvddMax float64) *parampb.PartSpec {
	row := func(sym string, max float64) *parampb.Parameter {
		return &parampb.Parameter{
			Name: sym + " supply voltage", Symbol: sym,
			LimitKind:         parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX,
			Value:             &parampb.RangeValue{Max: &max},
			Unit:              "V",
			ConditionCoverage: parampb.ConditionCoverage_CONDITION_COVERAGE_UNCONDITIONAL,
			Prov:              &parampb.ParamProvenance{DocRef: "ds", Page: 590, TableOrFigure: "Table 643", Method: "hand", Confidence: 1},
		}
	}
	return &parampb.PartSpec{
		Mpn: "RP2040", Manufacturer: "Raspberry Pi",
		Docs:       []*parampb.SourceDoc{{Id: "ds", Title: "RP-008371-DS-2", Vendor: "Raspberry Pi"}},
		Parameters: []*parampb.Parameter{row("IOVDD", iovddMax), row("DVDD", dvddMax)},
	}
}

// mcuDesign puts U1's IOVDD pin on ioRail and its DVDD pin on +1V1.
func mcuDesign(ioRail string) *ir.Design {
	return &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{
			Name: "MCU",
			Pins: []*ir.Pin{
				{Name: "IOVDD", Designator: "1", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN},
				{Name: "DVDD", Designator: "2", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN},
			},
		}}}},
		Components: []*ir.Component{{
			RefDes: "U1", Mpn: "RP2040", Attributes: map[string]string{},
			Sections: []*ir.ComponentSection{{PartRef: "MCU", LibraryRef: "lib"}},
			Prov:     &ir.Provenance{SourceFile: "t"},
		}},
		Nets: []*ir.Net{
			{Name: ioRail, Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}}, Prov: &ir.Provenance{SourceFile: "t"}},
			{Name: "+1V1", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}}, Prov: &ir.Provenance{SourceFile: "t"}},
		},
	}
}

// An MCU states its IO supply as IOVDD, so the abs-max rule judges it (agni issue 1715). Its core
// supply DVDD is no alias, so the IO supply's 3.63 V maximum governs both pins: 3.3 V and 1.1 V pass,
// and 5 V on the IO rail fails. With DVDD an alias, its 1.32 V maximum would fail the 3.3 V pin.
func TestSupplyAbsMaxJudgesAnMCUsIOSupply(t *testing.T) {
	set := param.ParamSet{"RP2040": mcuSpec(3.63, 1.32)}
	outcomes := func(rail string) map[string]check.Outcome {
		_, vs, err := check.RunAll(t.Context(), check.NewModel(mcuDesign(rail), check.WithParamProvider(set)), []*check.Rule{supplyExceedsAbsMax})
		if err != nil {
			t.Fatal(err)
		}
		got := map[string]check.Outcome{}
		for _, v := range vs {
			got[v.Subjects[0].Pin] = v.Outcome
		}
		return got
	}
	if got := outcomes("+3V3"); got["1"] != check.Pass || got["2"] != check.Pass {
		t.Errorf("IOVDD on 3.3 V, DVDD on 1.1 V: got %v, want both pass", got)
	}
	if got := outcomes("+5V"); got["1"] != check.Fail {
		t.Errorf("IOVDD on 5 V: got %v, want the IO pin to fail against 3.63 V", got)
	}
}
