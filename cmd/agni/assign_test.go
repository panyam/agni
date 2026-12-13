package main

import (
	"strings"
	"testing"
)

// The example project's rail-volts assignment reads PMIC_IO_1V8's three parts through agni query,
// each a claim with the assignment as its producer (agni 2412). The default pack's voltage assignment
// reads the same 1.8 V, and the two claims stay apart.
func TestAProjectAssignmentSetsKeysFromNamedGroups(t *testing.T) {
	out, err := runAgni(t, "query", "../../examples/properties-project/boards/rev-1/rev-1.tel",
		`net.property("PMIC_IO_1V8", ?k, ?v, ?s, ?p) => ?k, ?v, ?p`, "--format", "csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"domain,PMIC,assign:rail-volts", "type,IO,assign:rail-volts", "volts,1.8,assign:rail-volts", "volts,1.8,assign:voltage"} {
		if !strings.Contains(out, want) {
			t.Errorf("PMIC_IO_1V8 has no %q row:\n%s", want, out)
		}
	}
}

// The example project's elephant assignment selects MY_HAPPY_ELEPHANT by name_is and states its
// properties by hand, since its name carries none of them.
func TestANameIsAssignmentStatesPropertiesByHand(t *testing.T) {
	out, err := runAgni(t, "query", "../../examples/properties-project/boards/rev-1/rev-1.tel",
		`net.property("MY_HAPPY_ELEPHANT", ?k, ?v, ?s, ?p) => ?k, ?v, ?p`, "--format", "csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"role,rail,assign:elephant", "domain,power,assign:elephant", "type,IO,assign:elephant", "volts,8.2,assign:elephant"} {
		if !strings.Contains(out, want) {
			t.Errorf("MY_HAPPY_ELEPHANT has no %q row:\n%s", want, out)
		}
	}
}
