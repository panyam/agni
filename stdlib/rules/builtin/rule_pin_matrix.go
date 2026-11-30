package builtin

import (
	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// The ERC connection matrix (WS3-014) says which pin-type pairings on one net are illegal.
// Every capture tool ships this as a grid (KiCad's pin-conflict matrix, Altium's
// connection matrix). Here each illegal pairing is a matrixRow, metadata plus the Spec
// that detects it, and the rules are GENERATED from the table via Spec.Rule. These rows
// are spec-only. No Go Eval exists and the interpreter is the runtime
// (docsite/content/architecture/rules-and-checks.md, "A rule is a value"; the twin
// discipline is in docsite/content/build/check-rule.md). One file holds every row, a
// deliberate exception to one-file-per-rule, so adding a pairing is adding a row.
//
// Two kinds of row are deliberately absent.
//   - input-only-with-no-driver ships separately as floating-input. Its guards
//     (external skip, >= 2 pins, all-input) are more specific than a pairing.
//   - Power-pairing rows beyond the hard-driver conflict are subsumed by
//     output-output-conflict, since power-symbol pins became driver connections
//     (WS1-014). power_out ↔ power_out and power_out ↔ output are the same
//     distinct-driver count.

// matrixRow is one illegal pairing, the rule identity/prose plus the Spec detecting it.
type matrixRow struct {
	meta check.Rule
	spec *check.Spec
}

// rule binds the row into the registered *Rule (Eval, Reads, and Primitives all come
// from the Spec).
func (r matrixRow) rule() *check.Rule { return r.spec.Rule(r.meta) }

// rowOutputOutput is the matrix's driver conflict, two hard drivers on one net.
var rowOutputOutput = matrixRow{
	meta: check.Rule{
		Name:     "output-output-conflict",
		Severity: "error",
		Summary:  "Two or more driving pins (outputs / power sources) share a net and fight each other.",
		Impact:   "Two outputs on one net drive it to opposite levels at once. The result is a low-impedance path between rails through the two drivers: contention current, brownouts, and cooked output stages. It is the classic short-through-logic bug.",
		Remedy:   "Remove all but one driver from the net, or make the drivers arbitrate: series resistors, open-drain outputs sharing one pull-up, or a buffer whose enables are never asserted together.",
		Tags: map[string]string{
			check.KeyCategory:     check.CategoryConnectivity,
			check.KeyTier:         "R",
			check.KeyDistribution: check.DistOpen,
		},
		Detail: ruleDoc("output-output-conflict"),
	},
	spec: &check.Spec{
		Over: "nets",
		Let: map[string]check.Term{
			"drivers": check.Call{Fn: "driving_components"},
		},
		// NO Scope. Contention is possible on any net, so every net is a subject and a pass says
		// "at most one thing drives this". Both clauses below are the violation condition rather
		// than scope, including the has_pull exemption, because a multi-driver net WITH a pull is an
		// open-drain wired-OR bus working as intended and so a real pass.
		//
		// Without the has_pull guard, EDIF that types open-drain pins "output" reads a shared
		// interrupt line as N drivers fighting (see isWiredOrBus).
		Where: check.And{Xs: []check.Expr{
			check.Cmp{L: check.Var{Name: "drivers"}, Op: ">=", R: check.Lit{V: 2}},
			check.Not{X: check.IsTrue{T: check.Call{Fn: "has_pull"}}},
		}},
		Message: "net has {drivers} driving components; at most one may drive",
	},
}

// isWiredOrBus reports whether a multi-driver net looks like an intentional open-drain WIRED-OR bus (a
// shared interrupt/inhibit/reset line) rather than output contention. The evidence is a resistor member
// AND NO power-source (POWER_OUT) driver. The resistor is the pull an open-drain bus needs, and it
// sets the idle level. The resistor is keyed on PRESENCE and not on where it pulls to, because a real
// pull runs through several elements to an auto-named rail or to ground. Both defeat a name-based
// "pull to a rail" test. A POWER_OUT driver blocks the exemption, since two power sources fighting on
// a rail is a real conflict even with a bleeder/load resistor present.
func isWiredOrBus(m check.Model, n *ir.Net) bool {
	resistor := false
	for _, c := range n.Connections {
		if check.ConnDir(m, c) == ir.PinDirection_PIN_DIRECTION_POWER_OUT {
			return false
		}
		if m.HasClass(c.ComponentRef, check.ClassResistor) {
			resistor = true
		}
	}
	return resistor
}

func registerHasPull() {
	check.RegisterSpecFunc("has_pull", &check.SpecFunc{
		Reads:      []string{"component.class", "on_net", "pin.electrical_type"},
		Primitives: []string{"exists", "pin-role"},
		Fn: func(m check.Model, ents map[string]any, _ []any) any {
			return isWiredOrBus(m, ents["net"].(*ir.Net))
		},
	})
}

// rowNCConnected is the matrix's no-connect column. It catches a pin wired into a real
// net although its symbol marks it "do not connect".
var rowNCConnected = matrixRow{
	meta: check.Rule{
		Name:          "nc-pin-connected",
		LostSelection: lostMultiPinNet,
		Severity:      "error",
		Summary:       "A pin marked no-connect is wired into a net with other members.",
		Impact:        "The symbol says the pin must not be used and the schematic uses it anyway. Either the wire is a capture slip landing on the wrong pad, or the part is being asked to do something its maker forbids (an internal test pin, a reserved pad). Both read as working designs until the part misbehaves.",
		Remedy:        "Disconnect the pin and mark it no-connect. Where the connection is deliberate (a factory test pad, a vendor-documented exception), cite the datasheet section that allows it in a schematic note.",
		Tags: map[string]string{
			check.KeyCategory:     check.CategoryConnectivity,
			check.KeyTier:         "R",
			check.KeyDistribution: check.DistOpen,
		},
		Detail: ruleDoc("nc-pin-connected"),
	},
	spec: &check.Spec{
		Over: "nets",
		// SCOPE: a cross-sheet net the read did not fully cover cannot be judged, and a one-pin net
		// cannot wire anything TO anything, so the defect is structurally impossible there rather than
		// absent. Narrowing here keeps the considered set to nets where the question has an answer.
		Scope: check.And{Xs: []check.Expr{
			check.Not{X: check.IsTrue{T: check.Fact{Name: "net.attr.external"}}},
			check.Cmp{L: check.Fact{Name: "net.pin_count"}, Op: ">=", R: check.Lit{V: 2}},
		}},
		Where:   check.ExistsIn{Over: "net.connections", Where: check.Cmp{L: check.Fact{Name: "pin.electrical_type"}, Op: "==", R: check.Lit{V: "no_connect"}}},
		Message: "net wires in a pin marked no-connect",
	},
}

// rowUnspecifiedWithDriver is the matrix's unspecified column against the driver rows. It
// catches a pin whose symbol declares NO electrical type, on a net with an active driver.
var rowUnspecifiedWithDriver = matrixRow{
	meta: check.Rule{
		Name:     "unspecified-pin-with-driver",
		Severity: "warning",
		Summary:  "A pin with no declared electrical type sits on a driven net.",
		Impact:   "The symbol author never said what the pin is, so no matrix row can clear it: it may be an input (fine), an output (contention with the driver), or a supply pin (a rail short). The ERC is flying blind on exactly the net where a wrong guess costs a driver stage.",
		Remedy:   "Set the pin's electrical type in the symbol to what the datasheet says it is. Fixing the symbol is the remedy, because suppressing the finding leaves the ERC blind on every board that uses it.",
		Tags: map[string]string{
			check.KeyCategory:     check.CategoryConnectivity,
			check.KeyTier:         "R",
			check.KeyDistribution: check.DistOpen,
		},
		Detail: ruleDoc("unspecified-pin-with-driver"),
	},
	spec: &check.Spec{
		Over: "nets",
		Let: map[string]check.Term{
			"drivers": check.Call{Fn: "driving_components"},
		},
		// SCOPE: driven nets only, as the rule's name says. An undriven net cannot exhibit this
		// defect, so a pass on one would claim a check that never happened.
		Scope: check.And{Xs: []check.Expr{
			check.Not{X: check.IsTrue{T: check.Fact{Name: "net.attr.external"}}},
			check.Cmp{L: check.Var{Name: "drivers"}, Op: ">=", R: check.Lit{V: 1}},
		}},
		Where: check.ExistsIn{Over: "net.connections", Where: check.And{Xs: []check.Expr{
			check.Cmp{L: check.Fact{Name: "pin.electrical_type"}, Op: "==", R: check.Lit{V: "unspecified"}},
			check.IsTrue{T: check.Fact{Name: "pin.declared"}},
			check.Not{X: check.IsTrue{T: check.Fact{Name: "conn.virtual"}}},
		}}},
		Message: "a pin with no declared electrical type shares this driven net",
	},
}

// The generated matrix rules, added to the catalog in register.go's rules slice under
// their row names. The FFIs are registered inside the var initializer; see
// rule_led_polarity.go for why.
var (
	outputOutputConflict = func() *check.Rule {
		registerDrivingComponents()
		registerHasPull()
		return rowOutputOutput.rule()
	}()
	ncPinConnected = rowNCConnected.rule()
	// Declared after outputOutputConflict on purpose, because same-file var order guarantees the
	// driving_components FFI is registered before this row's bind-time Call validation.
	unspecifiedPinWithDriver = rowUnspecifiedWithDriver.rule()
)

func registerDrivingComponents() {
	check.RegisterSpecFunc("driving_components", &check.SpecFunc{
		// Distinct components with at least one hard-driver pin (output / power_out) on
		// the in-scope net. Paralleled driving pins of one part count as one driver.
		Reads:      []string{"component.class", "on_net", "pin.electrical_type"},
		Primitives: []string{"count", "pin-role", "traverse"},
		Fn: func(m check.Model, ents map[string]any, _ []any) any {
			n := ents["net"].(*ir.Net)
			comps := map[string]bool{}
			for _, c := range n.Connections {
				// A passive or a diode sources no contention current, whatever its pin is typed (agni
				// issue 163). A connector pin typed output stays a driver, since the module across it
				// drives that pin.
				if check.DrawsNoSupply(m, c.ComponentRef) {
					continue
				}
				switch check.ConnDir(m, c) { // attribute-aware, so virtual power pins drive too (WS1-014)
				case ir.PinDirection_PIN_DIRECTION_OUTPUT, ir.PinDirection_PIN_DIRECTION_POWER_OUT:
					comps[c.ComponentRef] = true
				}
			}
			return len(comps)
		},
	})
}
