package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// overlapModel stamps exercise step 4's nets under the default pack and a project's rail-prefix,
// which yields to the named assignments.
func overlapModel(t *testing.T, yields ...string) check.Model {
	t.Helper()
	v, err := classify.BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{
		{Name: "rail-prefix", Match: []string{`^[0-9]+V[0-9]*_`}, Sets: map[string]string{"role": "rail"}, YieldsTo: yields},
	}})
	if err != nil {
		t.Fatal(err)
	}
	l := &classify.Lexicon{Role: v}
	d := &ir.Design{Nets: []*ir.Net{{Name: "12V_FB"}, {Name: "3V3_FB"}, {Name: "12V_SW"}, {Name: "3V3_CORE"}, {Name: "SDA"}}}
	l.StampNetRoles(d)
	l.StampProperties(d)
	return check.NewModel(d, check.WithLexicon(l))
}

// rail-prefix overlaps feedback on 12V_FB and 3V3_FB, and switching on 12V_SW. Each pair files one
// finding naming every net it covers, and every net in it fails. 3V3_CORE, where rail-prefix and the
// pack's rail agree, passes, and SDA is not considered at all (agni 2415).
func TestAssignmentOverlapIsOneFindingPerPair(t *testing.T) {
	vs := assignmentOverlapVerdicts(context.Background(), overlapModel(t))
	outcome := map[string]check.Outcome{}
	var findings []string
	for _, v := range vs {
		outcome[v.Subjects[0].Ref] = v.Outcome
		if v.Finding != nil {
			findings = append(findings, v.Finding.Message)
		}
		if v.Outcome == check.Fail && !strings.Contains(v.Witness.Statement, "ambiguous") {
			t.Errorf("%s fails with witness %q, want it to say the key is ambiguous", v.Subjects[0].Ref, v.Witness.Statement)
		}
	}
	for net, want := range map[string]check.Outcome{"12V_FB": check.Fail, "3V3_FB": check.Fail, "12V_SW": check.Fail, "3V3_CORE": check.Pass} {
		if outcome[net] != want {
			t.Errorf("%s = %q, want %q", net, outcome[net], want)
		}
	}
	if _, ok := outcome["SDA"]; ok {
		t.Error("SDA has a verdict, but no two assignments claim anything on it")
	}
	if len(findings) != 2 {
		t.Fatalf("findings = %q, want one per pair, two in all", findings)
	}
	joined := strings.Join(findings, "\n")
	for _, want := range []string{
		`role on 12V_FB, 3V3_FB: "feedback" (assign:feedback) and "rail" (assign:rail-prefix) both set it`,
		`role on 12V_SW: "rail" (assign:rail-prefix) and "switching" (assign:switching) both set it`,
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("no finding says %q:\n%s", want, joined)
		}
	}
}

// yields_to resolves both pairs. Every net passes, and the witness names the assignment that won.
func TestAssignmentOverlapPassesOnceResolved(t *testing.T) {
	for _, v := range assignmentOverlapVerdicts(context.Background(), overlapModel(t, "feedback", "switching")) {
		if v.Outcome != check.Pass {
			t.Errorf("%s = %q (%s), want pass once rail-prefix yields", v.Subjects[0].Ref, v.Outcome, v.Witness.Statement)
		}
		if v.Subjects[0].Ref == "3V3_FB" && !strings.Contains(v.Witness.Statement, "assign:feedback beats assign:rail-prefix") {
			t.Errorf("3V3_FB witness %q, want it to say feedback beat rail-prefix", v.Witness.Statement)
		}
	}
}
