// Package builtin is the standard EE rule catalog. Each rule is a check.Rule value in a rule_*.go
// file, with its documentation and an Eval. A file may hold a few related rules. The package also
// holds the declarative-twin Specs, and the parity tests hold them to those Evals. It registers
// through the same public hook an extension uses, so the core engine (package check) owns no rules.
// Blank-importing this package installs the catalog as the anonymous built-in source, and a program
// that omits the import runs with no built-ins.
package builtin

import (
	"github.com/panyam/agni/core/check"
	_ "github.com/panyam/agni/stdlib/lib" // the circuit shapes the ESD and floating-input rules read (agni issue 1956)
)

// init installs the catalog with the engine, the way an extension suite calls check.RegisterSource.
// It runs before an importing package's own var initializers, so a blank-importing binary has the
// built-ins at startup.
func init() {
	for _, r := range rules {
		if r.Detail != "" {
			r.DocPage = r.Name
		}
	}
	check.RegisterBuiltins(rules, specs)
}

// rules is the built-in rule set, in evaluation order, and the single registry. Adding a rule
// means writing it in a rule_*.go file and adding one line here. A rule that judges a part on the
// assembled board (its rating, its orientation) is wrapped in check.OnFittedParts, so it judges no
// part marked do-not-populate. check.Run evaluates these, and the catalog groups them for display.
var rules = []*check.Rule{
	singlePinNet,
	assignmentOverlap,
	voltsAgreement,
	pinClaimsAgree,
	unconnectedComponent,
	unconnectedPin,
	danglingEndpoint,
	wireNoJunction,
	duplicateRefDes,
	outputOutputConflict,
	ncPinConnected,
	unspecifiedPinWithDriver,
	duplicateNetName,
	labelAliasConflict,
	powerTapConflict,
	testPointCoverage,
	floatingInput,
	powerInputNotDriven,
	decouplingPresent,
	bulkCap,
	crystalLoadCaps,
	resonatorRedundantLoadCaps,
	inputProtection,
	esdProtection,
	esdClampNotTVS,
	i2cPullUp,
	i2cRedundantPullUp,
	i2cPullUpSplitRail,
	check.OnFittedParts(supplyExceedsAbsMax),
	check.OnFittedParts(regulatorOutputExceedsAbsMax),
	check.OnFittedParts(fetVdssBelowRail),
	check.OnFittedParts(fetVgsGateRail),
	check.OnFittedParts(loadSwitchTripAboveFetRating),
	reverseBlockingAbsent,
	check.OnFittedParts(railNominalOutOfRecommended),
	check.OnFittedParts(pinExceedsAbsMax),
	check.OnFittedParts(pinOutOfRecommended),
	check.OnFittedParts(pinTrackingViolated),
	check.OnFittedParts(pinTrackingAdvisory),
	railNotClassified,
	check.OnFittedParts(capVoltage),
	diffPairNaming,
	trackWidth,
	netclassTrackWidth,
	netclassViaDrill,
	holeSize,
	annularWidth,
	copperClearance,
	check.OnFittedParts(ledPolarity),
	pinNetConflict,
	busNotModeled,
	busSpellingNotABus,
	symbolUnresolved,
	unannotatedComponents,
	bomPartNotOrdered,
	bomLineNotOnBoard,
	bomQuantityMismatch,
	bomDesignatorTwice,
}

// specs maps each Go-eval'd rule to its declarative twin, the same rule body as a check.Spec value
// (WS3-003; docsite/content/architecture/rules-and-checks.md "A rule is a value"). check.Run
// evaluates the Eval, not the twin. TestSpecParity holds the twin to the Eval (identical findings
// on every fixture). TestSpecMetadata holds it too (the rule's hand-written Reads/Primitives equal
// the spec's derived ones). Flipping a rule to spec-canonical replaces its Eval with its twin's,
// gated by the parity test, and drops it from this map. output-output-conflict was the first flip
// (rule_pin_matrix.go), so it is absent here. Spec-only rules never appear either, because their
// Eval IS the interpreter. Those are the matrix rows, plus new rules on proven vocabulary per the
// twin discipline in docsite/content/build/check-rule.md. spec_bench_test.go holds benchmarks
// comparing the two evaluation paths, and they inform the WS3-004 fact-store decision.
var specs = map[string]*check.Spec{
	"single-pin-net":         singlePinNetSpec,
	"unconnected-component":  unconnectedComponentSpec,
	"unconnected-pin":        unconnectedPinSpec,
	"wire-no-junction":       wireNoJunctionSpec,
	"dangling-endpoint":      danglingEndpointSpec,
	"duplicate-ref-des":      duplicateRefDesSpec,
	"floating-input":         floatingInputSpec,
	"power-input-not-driven": powerInputNotDrivenSpec,
	"decoupling-present":     decouplingPresentSpec,
	"bulk-cap":               bulkCapSpec,
	"input-protection":       inputProtectionSpec,
	"esd-protection":         esdProtectionSpec,
	"esd-clamp-not-tvs":      esdClampNotTVSSpec,
	"i2c-pull-up":            i2cPullUpSpec,
	"diff-pair-naming":       diffPairNamingSpec,
	"led-polarity":           ledPolaritySpec,
}
