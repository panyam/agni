package profiles

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// The profile authoring mistakes that used to load silently (agni issue 143).

const twoPairBase = `name: DUALBUS
signals:
  - {name: AH, suffix: _AH, anchor: true}
  - {name: AL, suffix: _AL}
  - {name: BH, suffix: _BH}
  - {name: BL, suffix: _BL}
`

// A typo'd param key beside the right one used to load, and the line did nothing.
func TestAnUnknownParamKeyFailsAtLoad(t *testing.T) {
	_, err := Load(strings.NewReader(twoPairBase + "requirements:\n  - {type: termination, params: {high: AH, low: AL, lo: AL}}\n"))
	if err == nil {
		t.Fatal("want a load error for the unknown param lo")
	}
	for _, want := range []string{"lo", "termination", "takes: high, low"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should mention %q, got: %v", want, err)
		}
	}
}

func TestAParamOnATypeTakingNoneFailsAtLoad(t *testing.T) {
	_, err := Load(strings.NewReader(twoPairBase + "requirements:\n  - {type: signal-dangling, params: {strict: \"true\"}}\n"))
	if err == nil || !strings.Contains(err.Error(), "strict") || !strings.Contains(err.Error(), "takes no params") {
		t.Errorf("want an error naming strict and saying signal-dangling takes no params, got: %v", err)
	}
}

// Two requirements of one type compiled to one rule name, so the second was unreachable.
func TestTwoRequirementsOfOneTypeNeedAnID(t *testing.T) {
	_, err := Load(strings.NewReader(twoPairBase + `requirements:
  - {type: termination, params: {high: AH, low: AL}}
  - {type: termination, params: {high: BH, low: BL}}
`))
	if err == nil || !strings.Contains(err.Error(), `"termination"`) || !strings.Contains(err.Error(), `"id"`) {
		t.Errorf("want an error asking for an id on the second termination, got: %v", err)
	}
	_, err = Load(strings.NewReader(twoPairBase + `requirements:
  - {id: pair, type: termination, params: {high: AH, low: AL}}
  - {id: pair, type: termination, params: {high: BH, low: BL}}
`))
	if err == nil || !strings.Contains(err.Error(), `id "pair"`) {
		t.Errorf("want an error naming the shared id, got: %v", err)
	}
}

func TestARequirementIDMustFitARuleName(t *testing.T) {
	_, err := Load(strings.NewReader(twoPairBase + "requirements:\n  - {id: Pair A, type: termination, params: {high: AH, low: AL}}\n"))
	if err == nil || !strings.Contains(err.Error(), `"Pair A"`) {
		t.Errorf("want an error naming the malformed id, got: %v", err)
	}
}

// dualBus has two pairs. R1 terminates pair A, and nothing terminates pair B.
func dualBus() *ir.Design {
	return &ir.Design{
		Components: comps("U1", "U2", "R1"),
		Nets: []*ir.Net{
			net("BUS_AH", "U1.1", "U2.1", "R1.1"),
			net("BUS_AL", "U1.2", "U2.2", "R1.2"),
			net("BUS_BH", "U1.3", "U2.3"),
			net("BUS_BL", "U1.4", "U2.4"),
		},
	}
}

// Two termination pairs on one bus compile to two rules, each named and tagged by its id, and each
// answers for its own pair.
func TestTwoTerminationPairsAreSeparatelyAddressable(t *testing.T) {
	p, err := Load(strings.NewReader(twoPairBase + `requirements:
  - {id: pair-a, type: termination, params: {high: AH, low: AL}}
  - {id: pair-b, type: termination, params: {high: BH, low: BL}}
`))
	if err != nil {
		t.Fatal(err)
	}
	rules := Compile(p)
	byName := map[string]*check.Rule{}
	for _, r := range rules {
		byName[r.Name] = r
	}
	for _, id := range []string{"pair-a", "pair-b"} {
		name := "dualbus-termination-missing-" + id
		r := byName[name]
		if r == nil {
			t.Fatalf("no rule %q among %d compiled", name, len(rules))
		}
		if got := r.Tags[TagRequirement]; got != id {
			t.Errorf("%s: requirement tag = %q, want %q", name, got, id)
		}
		if r.DocPage != docPage("termination") {
			t.Errorf("%s: doc page = %q, want the termination page", name, r.DocPage)
		}
	}
	fired := map[string][]string{}
	for _, f := range check.RunBackground(check.NewModel(dualBus()), rules) {
		fired[f.Rule] = append(fired[f.Rule], check.EntityRef(f.Subject))
	}
	if got := fired["dualbus-termination-missing-pair-a"]; len(got) != 0 {
		t.Errorf("pair A is terminated by R1, but its rule fired on %v", got)
	}
	if got := fired["dualbus-termination-missing-pair-b"]; len(got) != 1 || got[0] != "BUS_BH" {
		t.Errorf("pair B is unterminated, want one finding on BUS_BH, got %v", got)
	}
}

// A requirement with no id keeps the name and tag it always had.
func TestARequirementWithoutAnIDKeepsItsName(t *testing.T) {
	for _, r := range Compile(CAN) {
		if r.Tags[TagRequirement] == "termination" && r.Name != "can-termination-missing" {
			t.Errorf("an id-less termination rule is named %q, want can-termination-missing", r.Name)
		}
	}
}

// The over-broad thresholds come from the profile's over_broad block.
func TestOverBroadThresholdsComeFromTheProfile(t *testing.T) {
	p, err := Parse([]byte(`name: MANYLIN
signals:
  - {name: TX, suffix: _TX, anchor: true}
  - {name: RX, suffix: _RX}
over_broad: {share: 0.6, floor: 4}
`))
	if err != nil {
		t.Fatal(err)
	}
	if p.OverBroad != (OverBroad{Share: 0.6, Floor: 4}) {
		t.Fatalf("over_broad parsed as %+v", p.OverBroad)
	}
	// 10 of 20 nets match _TX. Half the board is past the default quarter, and short of 0.6.
	names := append(manyNets(10, "_TX"), manyNets(10, "_GPIO")...)
	if msgs := Diagnose(names, p); len(msgs) != 0 {
		t.Errorf("a share of 0.5 is under the declared 0.6, want no diagnostic, got %v", msgs)
	}
	p.OverBroad = OverBroad{}
	if msgs := Diagnose(names, p); len(msgs) != 1 {
		t.Errorf("with the defaults a share of 0.5 is over 0.25, want one diagnostic, got %v", msgs)
	}
	// The floor moves too. Four matches of eight nets clear the declared floor of 4 and not the
	// default of 8.
	small := append(manyNets(4, "_TX"), manyNets(4, "_GPIO")...)
	p.OverBroad = OverBroad{Floor: 4}
	if msgs := Diagnose(small, p); len(msgs) != 1 {
		t.Errorf("4 matches clear a declared floor of 4, want one diagnostic, got %v", msgs)
	}
}

func TestOverBroadShareMustBeAFraction(t *testing.T) {
	_, err := Parse([]byte(`name: X
signals:
  - {name: TX, suffix: _TX, anchor: true}
over_broad: {share: 1.5}
`))
	if err == nil || !strings.Contains(err.Error(), "over_broad.share") {
		t.Errorf("want an error naming over_broad.share, got %v", err)
	}
}
