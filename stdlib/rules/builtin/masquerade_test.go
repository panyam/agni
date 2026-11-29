package builtin

import (
	"context"
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/internal/netgraph"
)

// masqueradeDesign is a correct board built from the shapes that fooled direction-reading rules
// before (agni issue 163). Pin direction is a library annotation, so each net below carries a part
// whose direction claims a role the part does not have. Nothing on it is wrong, so any finding a
// direction-reading rule reports here is a false positive.
func masqueradeDesign() *ir.Design {
	dOD := ir.PinDirection_PIN_DIRECTION_OPEN_COLLECTOR
	dPwrOut := ir.PinDirection_PIN_DIRECTION_POWER_OUT
	flagged := map[string]string{netgraph.AttrPowerDriven: "true"}
	d := dirDesign(map[string][]tconn{
		// The supply side. A flagged 5 V input feeds a regulator, which feeds a decoupled 3.3 V rail.
		"+5V":  {{"U9", "3", dPwrIn}, {"C8", "1", dPas}},
		"+3V3": {{"U9", "2", dPwrOut}, {"U1", "8", dPwrIn}, {"U2", "8", dPwrIn}, {"U3", "8", dPwrIn}, {"C9", "1", dPas}, {"R2", "2", dPas}, {"R5", "2", dPas}},
		"GND":  {{"U9", "1", dPwrIn}, {"U1", "4", dPwrIn}, {"U2", "4", dPwrIn}, {"U3", "4", dPwrIn}, {"C8", "2", dPas}, {"C9", "2", dPas}, {"R4", "2", dPas}, {"D1", "2", dIn}, {"C1", "2", dPas}},

		// 1. Two diode terminals typed input, as some libraries type them.
		"DIODES": {{"D1", "1", dIn}, {"D2", "1", dIn}},
		// 2. A resistor and a capacitor typed input, as the Mentor EDIF corpus types them.
		"PASSIVES": {{"R1", "1", dIn}, {"C1", "1", dIn}},
		// 3. A virtual power symbol is the only power-typed pin on a filter node.
		"VSYM": {{"#PWR01", "1", dPwrOut}, {"C2", "1", dPas}, {"R1", "2", dPas}},
		// 4. An open-drain bus and an output-typed bus, each with a pull-up to the rail.
		"IRQ": {{"U2", "2", dOD}, {"U3", "2", dOD}, {"R5", "1", dPas}},
		"SDA": {{"U2", "1", dOut}, {"U3", "1", dOut}, {"R2", "1", dPas}},
		// 5. An autonamed net from an output to an input.
		"Net-(U1-Pad3)": {{"U1", "3", dOut}, {"U2", "3", dIn}},
		// 6. An enable input pulled to ground through two resistors in series.
		"EN":  {{"U1", "5", dIn}, {"R3", "1", dPas}},
		"MID": {{"R3", "2", dPas}, {"R4", "1", dPas}},
		// The second diode's other terminal, also typed input, on the filter cap's far side.
		"C2N": {{"C2", "2", dIn}, {"D2", "2", dIn}},

		// The cases the issue 163 audit found. A thermistor biases an ADC input.
		"NTC": {{"RT1", "1", dIn}, {"U1", "6", dIn}},
		// A capacitor typed output shares a net with one real driver.
		"CDRV": {{"C3", "1", dOut}, {"U1", "9", dOut}},
		// An indicator LED whose anode is typed power_in, driven by a GPIO and returned through a resistor.
		"LEDA": {{"D3", "1", dPwrIn}, {"U2", "6", dOut}},
		"LEDK": {{"D3", "2", dPas}, {"R6", "1", dPas}},
		// Power enters at J3 through a blocking diode typed power_in and a fuse, to a decoupled load.
		"VIN":  {{"J3", "1", dPas}, {"D4", "1", dPwrIn}, {"C5", "1", dPas}},
		"5V_D": {{"D4", "2", dPas}, {"F1", "1", dPas}, {"D6", "2", dPas}, {"D7", "2", dPas}},
		"5V_F": {{"F1", "2", dPas}, {"U4", "1", dPwrIn}, {"C4", "1", dPas}},
		"GND2": {{"J3", "2", dPas}, {"U4", "2", dPwrIn}, {"C4", "2", dPas}, {"C5", "2", dPas}, {"R6", "2", dPas}},
		// Two zener terminals typed input. The zener's class comes from its part name, set below.
		"ZENERS": {{"D6", "1", dIn}, {"D7", "1", dIn}},
		// A resistor typed power_in on a net whose name states a voltage.
		"PMIC_CORE_3V3": {{"R7", "1", dPwrIn}, {"U3", "6", dOut}},
	}, map[string]map[string]string{
		// power-input-not-driven copies KiCad's ERC, which wants a power flag wherever no pin is typed
		// a power source, so the fixture flags those nets as a KiCad author would.
		"+5V": flagged, "GND": flagged, "GND2": flagged, "VIN": flagged, "5V_F": flagged,
	})
	// The blocking diode's orientation comes from its pin names, and a zener's class from its part name.
	for _, p := range d.Libraries[0].Parts {
		switch p.Name {
		case "D4":
			for _, pin := range p.Pins {
				pin.Name = map[string]string{"1": "A", "2": "K"}[pin.Designator]
			}
		case "D6", "D7":
			p.Name = "ZENER_" + p.Name
		}
	}
	for _, c := range d.Components {
		if c.RefDes == "D6" || c.RefDes == "D7" {
			c.Sections[0].PartRef = "ZENER_" + c.RefDes
		}
	}
	return d
}

// TestDirectionRulesSilentOnMasquerades holds every rule that reads pin direction to silence on a
// correct board whose directions lie. A rule joins the guard by declaring pin.electrical_type or
// pin.type in its Reads, so a new direction-reading rule is covered without editing this test. A
// rule's Spec twin is held to the same silence, since a twin can drift on its own.
func TestDirectionRulesSilentOnMasquerades(t *testing.T) {
	m := check.NewModel(masqueradeDesign())
	readers := 0
	for _, r := range check.DefaultCatalog().Rules() {
		if !slices.Contains(r.Reads, "pin.electrical_type") && !slices.Contains(r.Reads, "pin.type") {
			continue
		}
		readers++
		if ok, _ := check.Available(r, m); !ok {
			continue
		}
		for _, f := range r.Findings(context.Background(), m) {
			t.Errorf("%s fires on a correct board: %s: %s", r.Name, check.EntityRef(f.Subject), f.Message)
		}
		if spec := specs[r.Name]; spec != nil {
			for _, f := range spec.Eval(context.Background(), m) {
				t.Errorf("%s's Spec twin fires on a correct board: %s: %s", r.Name, check.EntityRef(f.Subject), f.Message)
			}
		}
	}
	// Reads lists drift, so an empty set would pass this test while checking nothing.
	if readers < 11 {
		t.Fatalf("only %d catalog rules declare pin.electrical_type; the guard expects the direction readers the issue lists", readers)
	}
}

// A module's connector symbol types a pin input because the module receives on it, so a connector
// pin typed input stands for a real input off the board. floating-input counts it. The Jetson audit
// holds 68 passes that depend on it, such as the M.2 PCIe receive pairs. The issue 163 audit
// proposed skipping connector pins and the exercise caught it.
func TestFloatingInputCountsAConnectorInput(t *testing.T) {
	m := check.NewModel(dirDesign(map[string][]tconn{"CONIN": {{"J1", "1", dIn}, {"U1", "1", dIn}}}, nil))
	for name, got := range map[string][]check.Finding{
		"rule": floatingInput.Findings(context.Background(), m),
		"spec": floatingInputSpec.Eval(context.Background(), m),
	} {
		if len(got) != 1 || check.EntityRef(got[0].Subject) != "CONIN" {
			t.Errorf("%s: a module input and an IC input with nothing driving them must fire, got %v", name, got)
		}
	}
}

// A capacitor on a switch's input typed power_in is not a second load, so it does not take away the
// switch's credit as the entry's overcurrent protection (agni issue 163).
func TestACapacitorTypedPowerInDoesNotVetoASwitchCredit(t *testing.T) {
	d := usbEntry(false)
	d.Libraries[0].Parts = append(d.Libraries[0].Parts, &ir.PartType{Name: "CAP", Pins: []*ir.Pin{
		{Name: "1", Designator: "1", Direction: ir.PinDirection_PIN_DIRECTION_POWER_IN},
		{Name: "2", Designator: "2", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
	}})
	d.Components = append(d.Components, &ir.Component{RefDes: "C1", Prov: &ir.Provenance{SourceFile: "t"},
		Sections: []*ir.ComponentSection{{PartRef: "CAP", LibraryRef: "lib"}}})
	d.Nets[1].Connections = append(d.Nets[1].Connections, &ir.Connection{ComponentRef: "C1", PinRef: "1"})
	m := check.NewModel(d, check.WithParamProvider(param.ParamSet{"DEMO-USBSW": switchSpec("DEMO-USBSW", "USB power switch", true)}))
	if v := entryVerdict(t, inputProtection, m); v.Outcome != check.Pass {
		t.Errorf("input-protection = %s, want pass on U1's current limit", v.Outcome)
	}
}
