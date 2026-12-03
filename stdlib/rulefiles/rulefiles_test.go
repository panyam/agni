package rulefiles_test

import (
	"context"
	"sort"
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
		"a misspelt key":             "sumary: x\n" + tpRule,
		"no match":                   "name: x\nkind: net\nsubject: n\n",
		"no subject":                 "name: x\nkind: net\nmatch: 'net.rail(?n) => ?n'\n",
		"an unknown kind":            strings.Replace(tpRule, "kind: net", "kind: rail", 1),
		"a domain with no witness":   strings.Replace(tpRule, `witness: "{n} has a test point"`, "", 1),
		"a witness with no domain":   "name: x\nkind: net\nmatch: 'net.rail(?n) => ?n'\nsubject: n\nwitness: w\n",
		"an unknown severity":        "severity: fatal\n" + tpRule,
		"a step_down with no domain": "name: x\nkind: net\nmatch: 'net.rail(?n) => ?n'\nsubject: n\nstep_down:\n  - {when: 'net.rail(?n) => ?n', reason: r}\n",
		"a step_down with no reason": tpRule + "step_down:\n  - {when: 'net.rail(?n) => ?n'}\n",
		"a step_down with no when":   tpRule + "step_down:\n  - {reason: r}\n",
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

// A project's rule defines a circuit shape in its own clauses and steps down on it (agni issue
// 1956). VDD reaches one pin and no test point. The match says it fails, and the shape says a probe
// on that pin reaches it, so it answers not-considered with the shape's reason. VCC keeps its pass.
func TestAProjectRuleStepsDownOnItsOwnShape(t *testing.T) {
	text := `
name: rail-test-point
kind: net
match: |
  single_load(?n) :- net.rail(?n), net.pin_count(?n, 1);
  net.rail(?n), not net.has_test_point(?n) => ?n
subject: n
message: "{n} has no test point"
domain: |
  net.rail(?n) => ?n
witness: "{n} has a test point"
step_down:
  - when: "single_load(?n) => ?n"
    reason: "{n} reaches one pin, so a probe on that pin reaches the rail"
`
	d, err := rulefiles.Parse([]byte(text), "rules/rail-test-point.yaml")
	if err != nil {
		t.Fatal(err)
	}
	r, err := rulefiles.Compile(d, facts.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}
	m := check.NewModel(&ir.Design{
		Components: []*ir.Component{{RefDes: "TP1"}, {RefDes: "U1"}},
		Nets: []*ir.Net{
			{Name: "VCC", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}, {ComponentRef: "TP1", PinRef: "1"}}},
			{Name: "VDD", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}}},
		},
	})
	got := map[string]check.Verdict{}
	for _, v := range check.RunVerdictsBackground(m, []*check.Rule{r}) {
		got[v.Subjects[0].Ref] = v
	}
	if v := got["VDD"]; v.Outcome != check.NotConsidered || v.Reason != "VDD reaches one pin, so a probe on that pin reaches the rail" {
		t.Errorf("VDD = %s %q, want not-considered with the shape's reason", v.Outcome, v.Reason)
	}
	if got["VCC"].Outcome != check.Pass || len(got) != 2 {
		t.Errorf("verdicts = %v, want VCC pass beside VDD", got)
	}
}

// TestParseTakesTheDesignAndPartKinds holds the two population kinds to their shape (agni issue 370).
// A design rule names no subject variable, a part rule names one, and neither has a pin.
func TestParseTakesTheDesignAndPartKinds(t *testing.T) {
	for name, text := range map[string]string{
		"a design rule":                "name: x\nkind: design\nmatch: 'net.rail(?n) => ?n'\nmessage: m\n",
		"a part rule":                  "name: x\nkind: part\nmatch: 'component.mpn(?r, ?m) => ?m'\nsubject: m\nmessage: m\n",
		"a design rule with a domain":  "name: x\nkind: design\nmatch: 'net.rail(?n) => ?n'\nmessage: m\ndomain: 'net.rail(?n) => ?n'\nwitness: w\n",
		"a part rule with a step_down": "name: x\nkind: part\nmatch: 'component.mpn(?r, ?m) => ?m'\nsubject: m\nmessage: m\ndomain: 'component.mpn(?r, ?m) => ?m'\nwitness: w\nstep_down:\n  - {when: 'component.mpn(?r, ?m) => ?m', reason: r}\n",
	} {
		if _, err := rulefiles.Parse([]byte(text), "x.yaml"); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, text := range map[string]string{
		"a design rule naming a subject": "name: x\nkind: design\nmatch: 'net.rail(?n) => ?n'\nsubject: n\nmessage: m\n",
		"a part rule naming no subject":  "name: x\nkind: part\nmatch: 'component.mpn(?r, ?m) => ?m'\nmessage: m\n",
		"a part rule naming a pin":       "name: x\nkind: part\nmatch: 'component.mpn(?r, ?m) => ?m, ?r'\nsubject: m\npin: r\nmessage: m\n",
		"a misspelt population kind":     "name: x\nkind: parts\nmatch: 'component.mpn(?r, ?m) => ?m'\nsubject: m\nmessage: m\n",
	} {
		if _, err := rulefiles.Parse([]byte(text), "x.yaml"); err == nil {
			t.Errorf("%s parsed", name)
		}
	}
}

// populationDesign has 7 nets and one test point, TP1, on VCC and none on GND. C1 and C2 share
// CAP-A, and C1 sits on VCC, so CAP-A has a probed instance. R1, R2 and R3 share RES-B, and none
// touches a probed net. C3 alone carries CAP-C, on VDD.
func populationDesign() check.Model {
	conn := func(ref, pin string) *ir.Connection { return &ir.Connection{ComponentRef: ref, PinRef: pin} }
	return check.NewModel(&ir.Design{
		Name: "board",
		Prov: &ir.Provenance{SourceFile: "board.edn"},
		Components: []*ir.Component{
			{RefDes: "TP1"}, {RefDes: "U1"},
			{RefDes: "C1", Mpn: "CAP-A"}, {RefDes: "C2", Mpn: "CAP-A"}, {RefDes: "C3", Mpn: "CAP-C"},
			{RefDes: "R1", Mpn: "RES-B", Prov: &ir.Provenance{SourceFile: "board.edn", NativeId: "R1"}},
			{RefDes: "R2", Mpn: "RES-B"}, {RefDes: "R3", Mpn: "RES-B"},
		},
		Nets: []*ir.Net{
			{Name: "VCC", Connections: []*ir.Connection{conn("U1", "1"), conn("TP1", "1"), conn("C1", "1")}},
			{Name: "VDD", Connections: []*ir.Connection{conn("U1", "2"), conn("C2", "1"), conn("C3", "1")}},
			{Name: "GND", Connections: []*ir.Connection{conn("U1", "3"), conn("C1", "2"), conn("C2", "2"), conn("C3", "2")}},
			{Name: "N1", Connections: []*ir.Connection{conn("U1", "4"), conn("R1", "1"), conn("R2", "1")}},
			{Name: "N2", Connections: []*ir.Connection{conn("R1", "2")}},
			{Name: "N3", Connections: []*ir.Connection{conn("R2", "2"), conn("R3", "1")}},
			{Name: "N4", Connections: []*ir.Connection{conn("R3", "2")}},
		},
	})
}

func compileText(t *testing.T, text string) *check.Rule {
	t.Helper()
	d, err := rulefiles.Parse([]byte(text), "rules/x.yaml")
	if err != nil {
		t.Fatal(err)
	}
	r, err := rulefiles.Compile(d, facts.DefaultRegistry())
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// The design-wide ratio, written the way the issue fears: its match joins every net, so it yields one
// row per net. A design rule still states one finding, about the design (agni issue 370).
const groundProbeRule = `
name: ground-probe-ratio
severity: info
kind: design
match: |
  nets(?k) :- ?k = count(distinct ?n) : { component.net(_, ?n) };
  gtp(?g) :- ?g = count(distinct ?tp) : { component.class(?tp, "test_point"), component.net(?tp, ?x), net.ground(?x) };
  component.net(_, ?n), nets(?k), gtp(?g), ?g * PER < ?k => ?n, ?k, ?g
message: "the design has {g} ground test points for {k} nets"
domain: |
  nets(?k), gtp(?g) => ?k, ?g
witness: "the design has {g} ground test points for {k} nets"
`

func TestADesignRuleStatesOneFindingAboutTheDesign(t *testing.T) {
	m := populationDesign()
	// One ground test point would cover 7 nets at 30 per probe; this design has none.
	fail := compileText(t, strings.Replace(groundProbeRule, "PER", "30", 1))
	fs := check.RunBackground(m, []*check.Rule{fail})
	if len(fs) != 1 {
		t.Fatalf("a failing design rule gave %d findings, want exactly 1: %+v", len(fs), fs)
	}
	f := fs[0]
	if f.Subject != (check.Entity{Kind: check.KindDesign, Ref: "board"}) || f.Message != "the design has 0 ground test points for 7 nets" {
		t.Errorf("finding = %+v %q, want the design named board and the numbers it used", f.Subject, f.Message)
	}
	if f.Prov.GetSourceFile() != "board.edn" {
		t.Errorf("finding prov = %v, want the design's entry file", f.Prov)
	}
	vs := check.RunVerdictsBackground(m, []*check.Rule{fail})
	if len(vs) != 1 || vs[0].Outcome != check.Fail {
		t.Errorf("verdicts = %+v, want one fail", vs)
	}

	// Counting every test point, and not only the ones on ground, gives the design 1 probe for 7 nets,
	// within one per 30, so the same rule passes.
	pass := compileText(t, strings.Replace(strings.Replace(groundProbeRule, "PER", "30", 1), ", net.ground(?x)", "", 2))
	if fs := check.RunBackground(m, []*check.Rule{pass}); len(fs) != 0 {
		t.Errorf("a passing design rule gave %d findings, want 0: %+v", len(fs), fs)
	}
	vs = check.RunVerdictsBackground(m, []*check.Rule{pass})
	if len(vs) != 1 || vs[0].Outcome != check.Pass || vs[0].Witness.Statement != "the design has 1 ground test points for 7 nets" {
		t.Errorf("verdicts = %+v, want one pass stating the numbers", vs)
	}
}

// A per-part-type question, with a match that names an instance in each row: one row per unprobed
// instance. A part rule states one finding per part number, naming every instance (agni issue 370).
const partProbeRule = `
name: part-probed
kind: part
match: |
  probed(?m) :- component.two_terminal(?r, ?a, _), component.mpn(?r, ?m), net.has_test_point(?a);
  probed(?m) :- component.two_terminal(?r, _, ?b), component.mpn(?r, ?m), net.has_test_point(?b);
  component.two_terminal(?r, _, _), component.mpn(?r, ?m), not probed(?m) => ?m, ?r
subject: m
message: "no instance of {m} has a test point on a terminal, {r} among them"
domain: |
  component.two_terminal(?r, _, _), component.mpn(?r, ?m) => ?m
witness: "an instance of {m} has a test point on a terminal"
`

func TestAPartRuleStatesOneFindingPerPartNumber(t *testing.T) {
	m := populationDesign()
	r := compileText(t, partProbeRule)
	fs := check.RunBackground(m, []*check.Rule{r})
	got := map[string][]string{}
	for _, f := range fs {
		if f.Subject.Kind != check.KindPart {
			t.Errorf("finding subject = %+v, want a part", f.Subject)
		}
		for _, c := range f.Context {
			if c.Role == check.RoleInstance {
				got[f.Subject.Ref] = append(got[f.Subject.Ref], c.Ref)
			}
		}
	}
	if len(fs) != 2 {
		t.Fatalf("the part rule gave %d findings, want one per failing part number (RES-B and CAP-C): %+v", len(fs), fs)
	}
	if strings.Join(got["RES-B"], ",") != "R1,R2,R3" || strings.Join(got["CAP-C"], ",") != "C3" {
		t.Errorf("instances = %v, want RES-B's R1,R2,R3 and CAP-C's C3", got)
	}
	for _, f := range fs {
		if f.Subject.Ref == "RES-B" && f.Prov.GetNativeId() != "R1" {
			t.Errorf("RES-B's finding has provenance %v, want its first instance's, R1", f.Prov)
		}
	}
	verdicts := map[string]check.Verdict{}
	for _, v := range check.RunVerdictsBackground(m, []*check.Rule{r}) {
		verdicts[v.Subjects[0].Ref] = v
	}
	if len(verdicts) != 3 || verdicts["CAP-A"].Outcome != check.Pass || verdicts["RES-B"].Outcome != check.Fail || verdicts["CAP-C"].Outcome != check.Fail {
		t.Errorf("verdicts = %v, want CAP-A pass, RES-B and CAP-C fail", verdicts)
	}
	if n := len(verdicts["CAP-A"].Context); n != 2 {
		t.Errorf("CAP-A's pass names %d instances, want C1 and C2", n)
	}
}

// A run scoped to some parts keeps a part rule's verdict when the scope covers one of its instances,
// and a design rule's verdict always, since it holds for every subject.
func TestAScopedRunKeepsAPopulationVerdictThroughItsInstances(t *testing.T) {
	m := populationDesign()
	part := compileText(t, partProbeRule)
	design := compileText(t, strings.Replace(groundProbeRule, "PER", "30", 1))
	ctx := check.WithSubjectScope(context.Background(), check.NewScope(check.ComponentEntity("R2")))
	vs, err := check.RunVerdicts(ctx, m, []*check.Rule{part, design})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range vs {
		got = append(got, v.Subjects[0].Kind+":"+v.Subjects[0].Ref)
	}
	sort.Strings(got)
	if strings.Join(got, " ") != "design:board part:RES-B" {
		t.Errorf("scoped to R2, verdicts = %v, want RES-B's and the design's", got)
	}
}

// A verdict link names a part number or the design as its subject (agni issue 2093), and a run
// scoped to it answers for that subject. A part-number scope keeps that part number's verdict and no
// other part's. A design scope names no net or part, so it keeps the design's verdict alone. The
// design's verdict holds for every subject, so each scope keeps it.
func TestAScopedRunAnswersForAPartNumberOrTheDesign(t *testing.T) {
	m := populationDesign()
	part := compileText(t, partProbeRule)
	design := compileText(t, strings.Replace(groundProbeRule, "PER", "30", 1))
	for _, c := range []struct {
		param, want string
	}{
		{"part:RES-B", "design:board part:RES-B"},
		{"design:board", "design:board"},
	} {
		e, err := check.ParseSubjectParam(c.param)
		if err != nil {
			t.Fatal(err)
		}
		ctx := check.WithSubjectScope(context.Background(), check.NewScope(e))
		vs, err := check.RunVerdicts(ctx, m, []*check.Rule{part, design})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, v := range vs {
			got = append(got, v.Subjects[0].Kind+":"+v.Subjects[0].Ref)
		}
		sort.Strings(got)
		if strings.Join(got, " ") != c.want {
			t.Errorf("scoped to %s, verdicts = %v, want %s", c.param, got, c.want)
		}
	}
}
