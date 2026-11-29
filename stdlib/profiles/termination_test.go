package profiles

import (
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// unterminatedNets runs p's termination rule on d and returns the high nets it reports, sorted.
func unterminatedNets(t *testing.T, p Profile, d *ir.Design) []string {
	t.Helper()
	var got []string
	for _, f := range check.RunBackground(check.NewModel(d), Compile(p)) {
		if strings.HasSuffix(f.Rule, "-termination-missing") {
			got = append(got, check.EntityRef(f.Subject))
		}
	}
	slices.Sort(got)
	return got
}

// prefixedBus scopes both bridged signals with a prefix, and its termination params name the signals.
func prefixedBus() Profile {
	return Profile{
		Name: "PBUS",
		Signals: []Signal{
			{Name: "H", Prefix: "CAN_", Suffix: "_H", Anchor: true},
			{Name: "L", Prefix: "CAN_", Suffix: "_L"},
		},
		Requirements: []Requirement{{Type: "termination", Params: map[string]string{"high": "H", "low": "L"}}},
	}
}

// RESET_H ends in the bus's high suffix but lacks its prefix, so it is no bus line. The termination
// rule matches the high net through the signal, prefix included, and reports only the real pair.
func TestTerminationHonoursTheSignalPrefix(t *testing.T) {
	d := &ir.Design{
		Components: comps("U1", "U2", "U3"),
		Nets: []*ir.Net{
			net("CAN_A_H", "U1.1", "U2.1"),
			net("CAN_A_L", "U1.2", "U2.2"),
			net("RESET_H", "U1.3", "U3.1"),
		},
	}
	if got := unterminatedNets(t, prefixedBus(), d); !slices.Equal(got, []string{"CAN_A_H"}) {
		t.Errorf("want only CAN_A_H reported, got %v", got)
	}
}

// A naming map gives CAN's signals a board's own suffixes. Termination names the signals, so it
// follows the remap, where a raw _CANH param would match nothing and pass the bus unseen.
func TestTerminationFollowsANamingMap(t *testing.T) {
	p := applyNamingMap(CAN, map[string]string{"CANH": "_CH", "CANL": "_CL"})
	d := &ir.Design{
		Components: comps("U1", "U2"),
		Nets: []*ir.Net{
			net("BUS_CH", "U1.1", "U2.1"),
			net("BUS_CL", "U1.2", "U2.2"),
			net("BUS_TXD", "U1.3", "U2.3"),
			net("BUS_RXD", "U1.4", "U2.4"),
		},
	}
	if got := unterminatedNets(t, p, d); !slices.Equal(got, []string{"BUS_CH"}) {
		t.Errorf("want BUS_CH reported unterminated, got %v", got)
	}
}

// A param naming no signal is still a bare suffix, so an overlay written before signal names keeps
// working.
func TestTerminationRawSuffixParams(t *testing.T) {
	p := Profile{
		Name:         "RAW",
		Signals:      []Signal{{Name: "HI", Suffix: "_H", Anchor: true}, {Name: "LO", Suffix: "_L"}},
		Requirements: []Requirement{{Type: "termination", Params: map[string]string{"high": "_H", "low": "_L"}}},
	}
	open := &ir.Design{
		Components: comps("U1", "U2"),
		Nets:       []*ir.Net{net("X_H", "U1.1", "U2.1"), net("X_L", "U1.2", "U2.2")},
	}
	if got := unterminatedNets(t, p, open); !slices.Equal(got, []string{"X_H"}) {
		t.Errorf("unterminated: want X_H, got %v", got)
	}
	bridged := &ir.Design{
		Components: comps("U1", "U2", "R1"),
		Nets:       []*ir.Net{net("X_H", "U1.1", "U2.1", "R1.1"), net("X_L", "U1.2", "U2.2", "R1.2")},
	}
	if got := unterminatedNets(t, p, bridged); len(got) != 0 {
		t.Errorf("terminated by R1: want nothing reported, got %v", got)
	}
}

// An instance-keyed profile builds each bus's nets from its stem plus a suffix. A named signal with
// only a glob has no suffix to build from, so the profile is refused at load.
func TestTerminationInstanceSignalNeedsASuffix(t *testing.T) {
	p := Profile{
		Name:     "IBUS",
		Instance: InstanceAnchorStem,
		Signals: []Signal{
			{Name: "H", Suffix: "_H", Anchor: true},
			{Name: "L", Glob: "*_LOW"},
		},
		Requirements: []Requirement{{Type: "termination", Params: map[string]string{"high": "H", "low": "L"}}},
	}
	err := ValidateRequirements(p)
	if err == nil || !strings.Contains(err.Error(), "signal L") || !strings.Contains(err.Error(), "no suffix") {
		t.Fatalf("want a refusal naming signal L and its missing suffix, got %v", err)
	}
	p.Signals[1] = Signal{Name: "L", Suffix: "_L"}
	if err := ValidateRequirements(p); err != nil {
		t.Errorf("both signals declare a suffix: want no error, got %v", err)
	}
}

// The prefix holds under a KiCad sheet path. /CAN_A_H is on the root sheet and /BUS/CAN_B_H on a sheet
// called BUS, and both are the bus's high nets. RESET_H sits on a sheet called CAN_X, and the sheet's
// name does not make it a bus line (agni issue 1951).
func TestTerminationPrefixUnderASheetPath(t *testing.T) {
	d := &ir.Design{
		Components: comps("U1", "U2", "U3"),
		Nets: []*ir.Net{
			net("/CAN_A_H", "U1.1", "U2.1"),
			net("/CAN_A_L", "U1.2", "U2.2"),
			net("/BUS/CAN_B_H", "U1.3", "U3.1"),
			net("/BUS/CAN_B_L", "U1.4", "U3.2"),
			net("/CAN_X/RESET_H", "U1.5", "U3.3"),
		},
	}
	if got := unterminatedNets(t, prefixedBus(), d); !slices.Equal(got, []string{"/BUS/CAN_B_H", "/CAN_A_H"}) {
		t.Errorf("want /BUS/CAN_B_H and /CAN_A_H reported, got %v", got)
	}
}
