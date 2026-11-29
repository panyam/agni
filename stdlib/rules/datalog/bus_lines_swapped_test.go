package datalog

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// busPart is a part type whose pins carry the given names, numbered from 1.
func busPart(name string, pins ...string) *ir.PartType {
	pt := &ir.PartType{Name: name}
	for i, p := range pins {
		pt.Pins = append(pt.Pins, &ir.Pin{Name: p, Designator: string(rune('1' + i)), Direction: ir.PinDirection_PIN_DIRECTION_INOUT})
	}
	return pt
}

// busDesign wires each net to the "ref.pin" ends listed for it.
func busDesign(parts []*ir.PartType, comps map[string]string, nets map[string][]string) *ir.Design {
	d := &ir.Design{Libraries: []*ir.PartLibrary{{Name: "lib", Parts: parts}}}
	refs := make([]string, 0, len(comps))
	for ref := range comps {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	for _, ref := range refs {
		d.Components = append(d.Components, comp(ref, comps[ref]))
	}
	names := make([]string, 0, len(nets))
	for n := range nets {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		net := &ir.Net{Name: n, Prov: &ir.Provenance{SourceFile: "t"}}
		for _, end := range nets[n] {
			ref, pin, _ := strings.Cut(end, ".")
			net.Connections = append(net.Connections, &ir.Connection{ComponentRef: ref, PinRef: pin})
		}
		d.Nets = append(d.Nets, net)
	}
	return d
}

// swappedEEPROM is the Jetson U54 case in small. U1 and U2 put SCL on SCL and SDA on SDA. U3's SDA
// pin, pin 1, is on SCL and its SCL pin, pin 2, is on SDA. U4 is an SPI flash whose MISO pin sits on
// the MISO net beside U1's MISO pin, and it is here so the I2C counts are not the only bus.
func swappedEEPROM() *ir.Design {
	return busDesign(
		[]*ir.PartType{
			busPart("MCU", "I2C1_SCL", "I2C1_SDA", "SPI_MOSI", "SPI_MISO"),
			busPart("SENSOR", "SCL", "SDA"),
			busPart("EEPROM", "SDA", "SCL"),
			busPart("FLASH", "MOSI", "MISO"),
		},
		map[string]string{"U1": "MCU", "U2": "SENSOR", "U3": "EEPROM", "U4": "FLASH"},
		map[string][]string{
			"SCL":  {"U1.1", "U2.1", "U3.1"},
			"SDA":  {"U1.2", "U2.2", "U3.2"},
			"MOSI": {"U1.3", "U4.1"},
			"MISO": {"U1.4", "U4.2"},
		},
	)
}

func outcomes(t *testing.T, d *ir.Design) map[string]check.Outcome {
	t.Helper()
	got := map[string]check.Outcome{}
	for _, v := range busLinesSwapped.Eval(context.Background(), check.NewModel(d)) {
		got[check.EntityRef(v.Subjects[0])] = v.Outcome
	}
	return got
}

func TestBusLinesSwapped_FailsTheSwappedPart(t *testing.T) {
	got := outcomes(t, swappedEEPROM())
	want := map[string]check.Outcome{
		"U1.1": check.Pass, "U1.2": check.Pass, "U2.1": check.Pass, "U2.2": check.Pass,
		"U3.1": check.Fail, "U3.2": check.Fail,
		"U1.3": check.Pass, "U1.4": check.Pass, "U4.1": check.Pass, "U4.2": check.Pass,
	}
	if len(got) != len(want) {
		t.Fatalf("got %d verdicts %v, want %d", len(got), got, len(want))
	}
	for ref, o := range want {
		if got[ref] != o {
			t.Errorf("%s = %s, want %s", ref, got[ref], o)
		}
	}
	fs := busLinesSwapped.Findings(context.Background(), check.NewModel(swappedEEPROM()))
	if len(fs) != 2 || !strings.Contains(fs[0].Message, "carries the SCL pin of 2 part(s) against the SDA pin of 1") {
		t.Fatalf("want two findings naming the counts, got %+v", fs)
	}
}

// With one part on each side the netlist cannot say which part is wrong, so both pins fail.
func TestBusLinesSwapped_OneEachFailsBoth(t *testing.T) {
	d := busDesign(
		[]*ir.PartType{busPart("MCU", "SPI_MOSI", "SPI_MISO"), busPart("FLASH", "MOSI", "MISO")},
		map[string]string{"U1": "MCU", "U2": "FLASH"},
		map[string][]string{"D0": {"U1.1", "U2.2"}, "D1": {"U1.2", "U2.1"}},
	)
	got := outcomes(t, d)
	for _, ref := range []string{"U1.1", "U1.2", "U2.1", "U2.2"} {
		if got[ref] != check.Fail {
			t.Errorf("%s = %s, want fail", ref, got[ref])
		}
	}
}

// SCLK is an SPI clock, not an I2C SCL, and a pin named for both lines says nothing about which is
// wired. Neither counts, so a net carrying them beside one SDA pin has nothing to compare.
func TestBusLinesSwapped_IgnoresOtherTokens(t *testing.T) {
	d := busDesign(
		[]*ir.PartType{busPart("A", "SCLK"), busPart("B", "SCL/SDA"), busPart("C", "SDA")},
		map[string]string{"U1": "A", "U2": "B", "U3": "C"},
		map[string][]string{"N": {"U1.1", "U2.1", "U3.1"}},
	)
	if got := outcomes(t, d); len(got) != 0 {
		t.Fatalf("want no verdicts, got %v", got)
	}
}

// A bus pin alone on its net has nothing to be compared with, so it is left out of the considered
// set rather than passed.
func TestBusLinesSwapped_LonePinIsNotConsidered(t *testing.T) {
	d := busDesign(
		[]*ir.PartType{busPart("SENSOR", "SCL", "SDA")},
		map[string]string{"U1": "SENSOR"},
		map[string][]string{"SCL": {"U1.1"}, "SDA": {"U1.2"}},
	)
	if got := outcomes(t, d); len(got) != 0 {
		t.Fatalf("want no verdicts, got %v", got)
	}
}

func TestBusLinesSwapped_Registered(t *testing.T) {
	for _, r := range check.DefaultCatalog().Rules() {
		if r.Name == "dl/bus-lines-swapped" {
			return
		}
	}
	t.Fatal(`rule "dl/bus-lines-swapped" not in DefaultCatalog`)
}
