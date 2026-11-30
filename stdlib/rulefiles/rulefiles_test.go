package rulefiles_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/facts"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	_ "github.com/panyam/agni/stdlib/lib"
	"github.com/panyam/agni/stdlib/rulefiles"
)

const tpRule = `
name: rail-test-point
kind: net
match: |
  net.rail(?n), not net.has_test_point(?n) => ?n
subject: n
message: "{n} has no test point"
domain: |
  net.rail(?n) => ?n
witness: "{n} has a test point"
`

func TestParseRefusesAFileThatWouldQuietlyMisbehave(t *testing.T) {
	for name, text := range map[string]string{
		"a misspelt key":           "sumary: x\n" + tpRule,
		"no match":                 "name: x\nkind: net\nsubject: n\n",
		"no subject":               "name: x\nkind: net\nmatch: 'net.rail(?n) => ?n'\n",
		"an unknown kind":          strings.Replace(tpRule, "kind: net", "kind: rail", 1),
		"a domain with no witness": strings.Replace(tpRule, `witness: "{n} has a test point"`, "", 1),
		"a witness with no domain": "name: x\nkind: net\nmatch: 'net.rail(?n) => ?n'\nsubject: n\nwitness: w\n",
		"an unknown severity":      "severity: fatal\n" + tpRule,
	} {
		if _, err := rulefiles.Parse([]byte(text), "x.yaml"); err == nil {
			t.Errorf("%s parsed", name)
		}
	}
	if _, err := rulefiles.Parse([]byte(tpRule), "x.yaml"); err != nil {
		t.Errorf("the well-formed rule: %v", err)
	}
}

func TestReadRefusesTwoFilesNamingOneRule(t *testing.T) {
	fsys := fstest.MapFS{"a.yaml": {Data: []byte(tpRule)}, "b.yml": {Data: []byte(tpRule)}, "notes.md": {Data: []byte("not a rule")}}
	if _, err := rulefiles.Read(fsys); err == nil || !strings.Contains(err.Error(), "both define rule rail-test-point") {
		t.Errorf("Read = %v, want a duplicate-rule error", err)
	}
	defs, err := rulefiles.Read(fstest.MapFS{"a.yaml": {Data: []byte(tpRule)}, "notes.md": {Data: []byte("x")}})
	if err != nil || len(defs) != 1 || defs[0].File != "a.yaml" {
		t.Errorf("Read = %+v, %v, want the one rule from a.yaml", defs, err)
	}
}

// A compiled rule states its considered set: the rails in the domain, passing unless the match names
// them. It calls a shipped library member, so a project rule reads the library as a query does.
func TestACompiledRuleStatesItsConsideredSet(t *testing.T) {
	d, err := rulefiles.Parse([]byte(tpRule), "rules/rail-test-point.yaml")
	if err != nil {
		t.Fatal(err)
	}
	r, err := rulefiles.Compile(d, facts.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}
	if !r.StatesConsideredSet || r.Severity != "warning" {
		t.Errorf("StatesConsideredSet = %v, Severity = %q, want true and the default warning", r.StatesConsideredSet, r.Severity)
	}
	m := check.NewModel(&ir.Design{
		Components: []*ir.Component{{RefDes: "TP1"}, {RefDes: "U1"}},
		Nets: []*ir.Net{
			{Name: "VCC", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}, {ComponentRef: "TP1", PinRef: "1"}}},
			{Name: "VDD", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}}},
		},
	})
	got := map[string]check.Outcome{}
	for _, v := range check.RunVerdictsBackground(m, []*check.Rule{r}) {
		got[v.Subjects[0].Ref] = v.Outcome
	}
	if got["VCC"] != check.Pass || got["VDD"] != check.Fail || len(got) != 2 {
		t.Errorf("verdicts = %v, want VCC pass and VDD fail", got)
	}
}

func TestCompileNamesTheFileOfARuleThatReadsNoSuchRelation(t *testing.T) {
	d, err := rulefiles.Parse([]byte(strings.Replace(tpRule, "net.has_test_point", "net.has_probe", 1)), "rules/rail-test-point.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rulefiles.Compile(d, facts.DefaultRegistry()); err == nil || !strings.Contains(err.Error(), "rules/rail-test-point.yaml") || !strings.Contains(err.Error(), "net.has_probe") {
		t.Errorf("Compile = %v, want an error naming the file and the relation", err)
	}
}
