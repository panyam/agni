package ruledef

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// stubNetRule declares every part a query rule's wire form carries: a domain with evidence, a tuple
// variable and two step-downs.
func stubNetRule() query.FindingQuery {
	ev := query.MustParse(`component.net(?c, ?n), net.pin_count(?n, ?k), ?k > 1 => ?c, ?n`)
	return query.FindingQuery{
		Rule:        check.Rule{Name: "net-on-stub", Severity: "warning"},
		Query:       query.MustParse(`component.net(?c, ?n), net.pin_count(?n, 1) => ?c, ?n`),
		Kind:        check.KindComponent,
		SubjectVar:  "c",
		Message:     "{c} sits alone on {n}",
		TupleVars:   []query.TupleVar{{Var: "n", Kind: check.KindNet}},
		ContextVars: []query.ContextVar{{Var: "n", Kind: check.KindNet, Role: "net"}},
		Domain: &query.Domain{
			Query:    query.MustParse(`component.net(?c, ?n) => ?c, ?n`),
			Witness:  "{c} shares {n}",
			Evidence: &ev,
		},
		StepDowns: []query.StepDown{
			{Query: query.MustParse(`component.net(?c, ?n), ?n = "SPARE" => ?c, ?n`), Reason: "{n} is a spare"},
			{Query: query.MustParse(`component.net(?c, ?n), ?c = "TP1" => ?c, ?n`), Reason: "{c} is a test point"},
		},
	}
}

func stubNetDesign() check.Model {
	return check.NewModel(&ir.Design{
		Components: []*ir.Component{{RefDes: "U1"}, {RefDes: "R1"}, {RefDes: "TP1"}},
		Nets: []*ir.Net{
			{Name: "SHARED", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "1"}, {ComponentRef: "R1", PinRef: "1"}}},
			{Name: "STUB", Connections: []*ir.Connection{{ComponentRef: "U1", PinRef: "2"}}},
			{Name: "SPARE", Connections: []*ir.Connection{{ComponentRef: "R1", PinRef: "2"}}},
			{Name: "PROBE", Connections: []*ir.Connection{{ComponentRef: "TP1", PinRef: "1"}}},
		},
	})
}

func verdictSet(t *testing.T, r *check.Rule) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, v := range r.Eval(context.Background(), stubNetDesign()) {
		out[check.VerdictID(v)] = string(v.Outcome) + " " + v.Reason
	}
	return out
}

// A query rule sent as data keeps its domain, tuple variables and step-downs, so it states the same
// considered set and steps down on the same subjects as the rule built in Go (agni issue 445). The
// trip runs through JSON, as a rule a client sends does.
func TestAQueryRuleSurvivesTheWireWithItsDomainAndStepDowns(t *testing.T) {
	fq := stubNetRule()
	direct := query.MustRuleFromQuery(fq)
	b, err := protojson.Marshal(QueryDef(fq))
	if err != nil {
		t.Fatal(err)
	}
	var def checkspb.RuleDef
	if err := protojson.Unmarshal(b, &def); err != nil {
		t.Fatal(err)
	}
	rules, err := Compile(&def)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 1 || !rules[0].StatesConsideredSet {
		t.Fatalf("compiled %d rules, StatesConsideredSet = %v, want one rule stating its considered set", len(rules), len(rules) == 1 && rules[0].StatesConsideredSet)
	}
	want, got := verdictSet(t, direct), verdictSet(t, rules[0])
	if len(want) != 5 || !reflect.DeepEqual(got, want) {
		t.Errorf("verdicts over the wire = %v, want the Go rule's %v (5 of them)", got, want)
	}
	notConsidered := 0
	for _, v := range got {
		if strings.HasPrefix(v, string(check.NotConsidered)) {
			notConsidered++
		}
	}
	if notConsidered != 2 {
		t.Errorf("%d not-considered verdicts, want the two step-downs: %v", notConsidered, got)
	}
}

// A rule sent with a domain and no witness is refused, since its passes would say nothing. In Go it
// is an authoring slip, and over the wire it is untrusted input (agni issue 445).
func TestAQueryRuleWithADomainAndNoWitnessIsRefused(t *testing.T) {
	fq := stubNetRule()
	fq.Domain.Witness = ""
	if _, err := Compile(QueryDef(fq)); err == nil || !strings.Contains(err.Error(), "no witness") {
		t.Errorf("Compile = %v, want a refusal naming the missing witness", err)
	}
}

// QueryRule is the hand-written twin of query.FindingQuery (C26). Every FindingQuery field a rule
// author sets has a QueryRule field of the same name, so the two cannot drift apart again the way
// Domain and TupleVars did (agni issue 445). Rule travels as meta, and Vocabulary is the run's.
func TestQueryRuleCarriesEveryFindingQueryField(t *testing.T) {
	fields := (&checkspb.QueryRule{}).ProtoReflect().Descriptor().Fields()
	skip := map[string]bool{"Rule": true, "Vocabulary": true}
	ft := reflect.TypeOf(query.FindingQuery{})
	for i := 0; i < ft.NumField(); i++ {
		name := ft.Field(i).Name
		if skip[name] {
			continue
		}
		if fields.ByName(protoreflect.Name(snake(name))) == nil {
			t.Errorf("FindingQuery.%s has no QueryRule.%s, so a rule sent as data loses it", name, snake(name))
		}
	}
}

func snake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}
