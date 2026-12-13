package intent

import (
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func TestVoltageDomainPassesWhenRailsMatch(t *testing.T) {
	decl := declOf(t, "name: I\nintent:\n  nets:\n    3V3: {nominal: 3.3, domain: io_3v3}\n")
	d := &ir.Design{Nets: []*ir.Net{{Name: "3V3"}, {Name: "GND"}}}
	if fs := check.RunBackground(check.NewModel(d), Compile(decl)); len(fs) != 0 {
		t.Errorf("a rail whose name matches its declared nominal must not fire, got %+v", fs)
	}
}

func TestVoltageDomainFiresOnAbsentRail(t *testing.T) {
	decl := declOf(t, "name: I\nintent:\n  nets:\n    3V3: {nominal: 3.3, domain: io_3v3}\n    VDD_IO: {nominal: 3.3, domain: io_3v3}\n")
	// Only 3V3 exists; the declared VDD_IO rail is absent -> one finding.
	d := &ir.Design{Nets: []*ir.Net{{Name: "3V3"}}}
	fs := check.RunBackground(check.NewModel(d), Compile(decl))
	if len(fs) != 1 || fs[0].Rule != RuleVoltageDomain || check.EntityRef(fs[0].Subject) != "VDD_IO" {
		t.Fatalf("want one absent-rail finding for VDD_IO, got %+v", fs)
	}
}

// A rail named 5V0 declared in the 3.3V domain is on the design, so this rule passes it. The voltage
// its name states against the one declared is volts-agreement's finding now (agni 2416,
// TestVoltsAgreementComparesTheDeclaredVoltage in stdlib/rules/builtin).
func TestVoltageDomainLeavesTheVoltageToVoltsAgreement(t *testing.T) {
	decl := declOf(t, "name: I\nintent:\n  nets:\n    5V0: {nominal: 3.3, domain: io_3v3}\n")
	d := &ir.Design{Nets: []*ir.Net{{Name: "5V0"}}}
	vs := verdictsFor(t, decl, check.NewModel(d), RuleVoltageDomain)
	if len(vs) != 1 || vs[0].Outcome != check.Pass || vs[0].Finding != nil {
		t.Fatalf("voltage-domain-mismatch on a present 5V0 = %+v, want one pass", vs)
	}
}

func TestVoltageDomainSkipsUnparseableRailName(t *testing.T) {
	// VDD_CORE's name encodes no voltage token, so the nominal is unverifiable; presence is confirmed
	// and the rule refuses to guess (no finding).
	decl := declOf(t, "name: I\nintent:\n  nets:\n    VDD_CORE: {nominal: 0.8, domain: core}\n")
	d := &ir.Design{Nets: []*ir.Net{{Name: "VDD_CORE"}}}
	if fs := check.RunBackground(check.NewModel(d), Compile(decl)); len(fs) != 0 {
		t.Errorf("an unparseable rail name should verify presence only, got %+v", fs)
	}
}
