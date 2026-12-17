package marks_test

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/marks"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func part(ref, value string) *ir.Component {
	return &ir.Component{RefDes: ref, Attributes: map[string]string{"Value": value, "Footprint": "C_0402"}}
}

func net(name string, pins ...string) *ir.Net {
	n := &ir.Net{Name: name}
	for _, p := range pins {
		ref, pin, _ := strings.Cut(p, ".")
		n.Connections = append(n.Connections, &ir.Connection{ComponentRef: ref, PinRef: pin})
	}
	return n
}

// rev1 and rev2 differ as the cut and its revision do: C2 is removed, C1's value changes, and the
// TX net is renamed.
var (
	rev1 = &ir.Design{
		Components: []*ir.Component{part("C1", "100n"), part("C2", "1u"), part("R1", "0")},
		Nets:       []*ir.Net{net("VBUS", "C1.1"), net("GND", "C1.2", "C2.2"), net("SENSE", "C2.1"), net("TX", "R1.1")},
	}
	rev2 = &ir.Design{
		Components: []*ir.Component{part("C1", "220n"), part("R1", "0")},
		Nets:       []*ir.Net{net("VBUS", "C1.1"), net("GND", "C1.2"), net("TXD", "R1.1")},
	}
)

func TestAMarkReadsWhatBecameOfItsAnchor(t *testing.T) {
	m1, m2 := check.NewModel(rev1), check.NewModel(rev2)
	type anchor struct {
		name   string
		record func(m check.Model) (map[string]string, bool)
		want   marks.Reading
		reason string
	}
	for _, a := range []anchor{
		{"a removed part", func(m check.Model) (map[string]string, bool) { return marks.Component(m, "C2") }, marks.Missing, "nothing in this revision"},
		{"a part whose value changed", func(m check.Model) (map[string]string, bool) { return marks.Component(m, "C1") }, marks.Changed, "value 100n to 220n"},
		{"an untouched part", func(m check.Model) (map[string]string, bool) { return marks.Component(m, "R1") }, marks.Changed, "pin 1 TX to TXD"},
		{"a pin whose net was renamed", func(m check.Model) (map[string]string, bool) { return marks.Pin(m, "R1", "1") }, marks.Changed, "net TX to TXD"},
		{"a renamed net", func(m check.Model) (map[string]string, bool) { return marks.Net(m, "TX") }, marks.Missing, "nothing in this revision"},
		{"a net a removed part left", func(m check.Model) (map[string]string, bool) { return marks.Net(m, "GND") }, marks.Changed, "C2 is gone; member C2.2 is gone"},
		{"a net whose part changed value", func(m check.Model) (map[string]string, bool) { return marks.Subject(m, "net", "VBUS", "") }, marks.Changed, "C1 value 100n to 220n"},
	} {
		recorded, ok := a.record(m1)
		if !ok {
			t.Fatalf("%s: rev 1 does not hold the anchor", a.name)
		}
		now, found := a.record(m2)
		got, reason := marks.Read(recorded, now, found)
		if got != a.want || !strings.Contains(reason, a.reason) {
			t.Errorf("%s reads %v, %q; want %v naming %q", a.name, got, reason, a.want, a.reason)
		}
	}
}

func TestAMarkReadsUnchangedOnTheRevisionItWasMadeOn(t *testing.T) {
	m := check.NewModel(rev1)
	for _, rec := range []func() (map[string]string, bool){
		func() (map[string]string, bool) { return marks.Component(m, "C1") },
		func() (map[string]string, bool) { return marks.Pin(m, "C1", "2") },
		func() (map[string]string, bool) { return marks.Net(m, "GND") },
		func() (map[string]string, bool) { return marks.Subject(m, "design", "", "") },
	} {
		a, ok := rec()
		b, found := rec()
		if got, reason := marks.Read(a, b, ok && found); got != marks.Unchanged {
			t.Errorf("read against itself as %v: %s", got, reason)
		}
	}
}

func TestAnAnchorTheDesignDoesNotHoldIsNotFound(t *testing.T) {
	m := check.NewModel(rev1)
	if _, ok := marks.Component(m, "U9"); ok {
		t.Error("U9 found")
	}
	if _, ok := marks.Pin(m, "C1", "7"); ok {
		t.Error("C1.7 found")
	}
	if _, ok := marks.Net(m, "NOPE"); ok {
		t.Error("NOPE found")
	}
}

// A pin its part type declares is a pin, on a net or not, so a bring-up list can name an unconnected
// pin to probe (agni issue 2720). A designator no part type declares stays not found.
func TestAnUnconnectedPinThePartTypeDeclaresIsFound(t *testing.T) {
	u := &ir.Component{RefDes: "U1", Attributes: map[string]string{"Value": "LDO"}, Sections: []*ir.ComponentSection{{PartRef: "LDO", LibraryRef: "lib"}}}
	d := &ir.Design{
		Components: []*ir.Component{u},
		Libraries:  []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "LDO", Pins: []*ir.Pin{{Designator: "1"}, {Designator: "2"}, {Designator: "3", Name: "NC"}}}}}},
		Nets:       []*ir.Net{net("VIN", "U1.1"), net("GND", "U1.2")},
	}
	m := check.NewModel(d)
	f, ok := marks.Pin(m, "U1", "3")
	if !ok {
		t.Fatal("U1.3, declared and unconnected, not found")
	}
	if f["net"] != "" || f["part value"] != "LDO" {
		t.Errorf("U1.3 recorded %v, want no net and part value LDO", f)
	}
	if _, ok := marks.Pin(m, "U1", "4"); ok {
		t.Error("U1.4, which no part type declares, found")
	}
}
