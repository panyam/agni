package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/param"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// stbModel places U1, a CAN transceiver whose pin table says STB is the CAN standby control, under a
// design that sets STB's interface to the given value.
func stbModel(t *testing.T, iface string) check.Model {
	t.Helper()
	v, err := classify.BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{{
		Name: "stb-override", AppliesTo: "pin", Pin: &configpb.PinSelect{Part: "SYN-CAN-DUAL", Pin: "STB"}, Sets: map[string]string{"interface": iface},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	prov := &parampb.ParamProvenance{DocRef: "ds", Page: 3, TableOrFigure: "Pin Functions", Method: "hand", Confidence: 1}
	spec := &parampb.PartSpec{Mpn: "SYN-CAN-DUAL", Docs: []*parampb.SourceDoc{{Id: "ds", Title: "SYN-CAN-DUAL Rev A"}}, Pins: []*parampb.Pin{
		{Id: "stb", Name: "STB", Function: parampb.PinFunction_PIN_FUNCTION_INPUT, Interface: "CAN", Signal: "STB", Prov: prov},
	}}
	d := &ir.Design{
		Libraries:  []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "CAN2", Pins: []*ir.Pin{{Name: "STB", Designator: "8"}}}}}},
		Components: []*ir.Component{{RefDes: "U1", Mpn: "SYN-CAN-DUAL", Sections: []*ir.ComponentSection{{PartRef: "CAN2", LibraryRef: "lib"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets:       []*ir.Net{{Name: "CAN_STB", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "8"}}, Prov: &ir.Provenance{SourceFile: "t"}}},
	}
	return check.NewModel(d, check.WithLexicon(&classify.Lexicon{Role: v}), check.WithParamProvider(param.ParamSet{"SYN-CAN-DUAL": spec}))
}

// A design that drives STB from a GPIO overrides the datasheet's CAN, and the rule reports it at info
// severity naming both claims (agni 2417). An override the datasheet agrees with passes.
func TestPinClaimsAgreeReportsAnOverride(t *testing.T) {
	vs := pinClaimsAgreeVerdicts(context.Background(), stbModel(t, "GPIO"))
	if len(vs) != 1 || vs[0].Finding == nil {
		t.Fatalf("verdicts = %+v, want one finding on U1 pin 8", vs)
	}
	want := "U1 pin 8 (STB): the design declares interface GPIO (assign:stb-override), and the datasheet says CAN (datasheet:SYN-CAN-DUAL"
	if !strings.HasPrefix(vs[0].Finding.Message, want) {
		t.Errorf("finding %q, want it to start %q", vs[0].Finding.Message, want)
	}
	if pinClaimsAgree.Severity != "info" {
		t.Errorf("severity %q, want info", pinClaimsAgree.Severity)
	}
	if vs := pinClaimsAgreeVerdicts(context.Background(), stbModel(t, "can")); len(vs) != 1 || vs[0].Outcome != check.Pass {
		t.Errorf("an override saying CAN = %+v, want a pass", vs)
	}
}
