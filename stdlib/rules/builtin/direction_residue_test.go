package builtin

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

const sigIn = ir.PinDirection_PIN_DIRECTION_INPUT

// A connector signal reaches an IC input, and a Schottky beside it has a pin its library typed
// power_in. The diode draws no supply, so the net stays an ESD subject, and with no clamp it fails
// (agni issue 1953). Before the fix the diode's pin read as power and handed the net to
// input-protection.
func TestADiodeTypedPowerInLeavesAConnectorNetToESD(t *testing.T) {
	d := pinDesign(map[string][]supplyPin{
		"J1": {{"1", "1", pass}, {"2", "2", pass}},
		"D1": {{"A", "1", pwrIn}, {"K", "2", pass}},
		"U1": {{"IN", "1", sigIn}, {"GND", "2", pwrIn}},
	}, map[string][]string{
		"SIG": {"J1.1", "D1.1", "U1.1"},
		"GND": {"J1.2", "D1.2", "U1.2"},
	})
	if got := verdictOn(t, esdProtection, d, "SIG"); got != string(check.Fail) {
		t.Errorf("esd-protection on SIG = %q, want fail", got)
	}
	var twin bool
	for _, f := range esdProtectionSpec.Eval(context.Background(), check.NewModel(d)) {
		if check.EntityRef(f.Subject) == "SIG" {
			twin = true
		}
	}
	if !twin {
		t.Error("esd-protection's Spec twin is silent on SIG, want a finding")
	}
}

// A test point named VBUS on a regulator's output is not a cable's sink, so the output still reads
// as board-driven (agni issue 1953).
func TestATestPointNamedVBUSIsNotACableSink(t *testing.T) {
	d := pinDesign(map[string][]supplyPin{
		"U1":  {{"VOUT", "1", pwrOut}, {"VIN", "2", pwrIn}},
		"TP1": {{"VBUS", "1", pwrIn}},
	}, map[string][]string{
		"VOUT": {"U1.1", "TP1.1"},
		"VIN":  {"U1.2"},
	})
	m := check.NewModel(d)
	var vout *ir.Net
	for _, n := range m.Nets() {
		if n.Name == "VOUT" {
			vout = n
		}
	}
	if got := check.BoardSource(m, vout); got == "" {
		t.Error("BoardSource on VOUT = \"\", want U1's power output; the test point's VBUS pin must not count as a cable sink")
	}
}

// A passive's power_in pin is not a supply input, and an IC's VBUS sense pin typed power_in is a
// supply input that the part's supply rating does not bind (agni issue 1953).
func TestSupplyPinsGateOnClassAndCableName(t *testing.T) {
	d := pinDesign(map[string][]supplyPin{
		"U1": {{"VDD", "1", pwrIn}, {"VBUS", "2", pwrIn}},
		"R1": {{"1", "1", pwrIn}, {"2", "2", pass}},
	}, map[string][]string{
		"+3V3": {"U1.1", "R1.2"},
		"+5V":  {"U1.2", "R1.1"},
	})
	m := check.NewModel(d)
	for _, tc := range []struct {
		ref, pin     string
		input, rated bool
	}{
		{"U1", "1", true, true},
		{"U1", "2", true, false},
		{"R1", "1", false, false},
	} {
		if got := check.SupplyInputPin(m, tc.ref, tc.pin); got != tc.input {
			t.Errorf("SupplyInputPin(%s.%s) = %v, want %v", tc.ref, tc.pin, got, tc.input)
		}
		if got := check.SupplyRatedPin(m, tc.ref, tc.pin); got != tc.rated {
			t.Errorf("SupplyRatedPin(%s.%s) = %v, want %v", tc.ref, tc.pin, got, tc.rated)
		}
	}
}

// power-input-not-driven's Spec twin agrees with the Go rule on two nets the Go rule leaves out. One
// carries only an unfitted part's supply pin, and the other a lone exposed pad (agni issue 1953).
func TestPowerInputNotDrivenTwinSkipsUnfittedAndNotASupply(t *testing.T) {
	d := markDNP(pinDesign(map[string][]supplyPin{
		"U1": {{"EP", "EP", pwrIn}, {"VDD", "1", pwrIn}},
		"U2": {{"VDD", "1", pwrIn}},
	}, map[string][]string{
		"unconnected-(U1-PadEP)": {"U1.EP"},
		"VDD_DNP":                {"U2.1"},
		"VDD_U1":                 {"U1.1"},
	}), "U2")
	m := check.NewModel(d)
	twin := map[string]bool{}
	for _, f := range powerInputNotDrivenSpec.Eval(context.Background(), m) {
		twin[check.EntityRef(f.Subject)] = true
	}
	for _, net := range []string{"unconnected-(U1-PadEP)", "VDD_DNP"} {
		if twin[net] {
			t.Errorf("the Spec twin fires on %s, which the Go rule leaves not-considered", net)
		}
		if got := verdictOn(t, powerInputNotDriven, d, net); got != string(check.NotConsidered) {
			t.Errorf("power-input-not-driven on %s = %q, want not-considered", net, got)
		}
	}
	if !twin["VDD_U1"] {
		t.Error("the Spec twin is silent on VDD_U1, a fitted and unfed supply pin, want a finding")
	}
}

// An LED from GND to VEE is forward-biased, since VEE sits below ground, so led-polarity is silent
// (agni issue 1953). The same LED to +5V is reversed and fires.
func TestLedPolarityLeavesANegativeRailCathode(t *testing.T) {
	d := ledFixture()
	d.Components = append(d.Components, &ir.Component{RefDes: "LED4", Prov: &ir.Provenance{SourceFile: "t"},
		Sections: []*ir.ComponentSection{{PartRef: "LED", LibraryRef: "lib"}}})
	d.Nets[0].Connections = append(d.Nets[0].Connections, &ir.Connection{ComponentRef: "LED4", PinRef: "1"})
	d.Nets = append(d.Nets, tnet("VEE", "LED4.2"))
	fired := map[string]bool{}
	for _, f := range ledPolarity.Findings(context.Background(), check.NewModel(d)) {
		fired[check.EntityRef(f.Subject)] = true
	}
	if fired["LED4"] {
		t.Error("led-polarity fires on LED4, anode on GND and cathode on VEE, want silent")
	}
	if !fired["LED1"] {
		t.Error("led-polarity is silent on LED1, anode on GND and cathode on +3V3, want a finding")
	}
}
