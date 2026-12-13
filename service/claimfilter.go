package service

import (
	"fmt"
	"strconv"
	"strings"

	fe "github.com/jaqx0r/filterexpression"
)

// claimRow is one claim as ListClaims filters and lists it.
type claimRow struct {
	text  map[string]string
	num   *float64
	flags map[string]bool
}

// claimTextFields compare as text, without regard to case. claimFlagFields are true or false.
var (
	claimTextFields = map[string]bool{"subject_kind": true, "subject": true, "pin": true, "key": true, "value": true,
		"source": true, "producer": true, "layer": true}
	claimFlagFields = map[string]bool{"counts": true, "overridden": true, "conflicting": true, "disagrees": true}
)

// claimPredicate decides whether a row passes a filter.
type claimPredicate func(claimRow) bool

// compileClaimFilter parses an AIP-160 filter over claim rows (agni issue 2420). The parser is
// jaqx0r/filterexpression. Juxtaposed terms and AND both conjoin, OR disjoins, and NOT or a leading
// "-" negates. A bare name tests a true-or-false field. Text fields take =, != and the has operator
// ":", which tests for a substring. A quoted value may start or end with "*" for a suffix or prefix
// match. num takes the ordering operators as well. A field the rows lack, a function call, or an
// operator a field does not take is an error, so a typo never reads as an empty answer.
func compileClaimFilter(filter string) (claimPredicate, error) {
	if strings.TrimSpace(filter) == "" {
		return func(claimRow) bool { return true }, nil
	}
	ast, err := fe.Parse(filter)
	if err != nil {
		return nil, fmt.Errorf("%w: filter %q: %v", ErrInvalidArgument, filter, err)
	}
	var parts []claimPredicate
	for i := range ast.Expression {
		p, err := compileExpression(&ast.Expression[i])
		if err != nil {
			return nil, fmt.Errorf("%w: filter %q: %v", ErrInvalidArgument, filter, err)
		}
		parts = append(parts, p)
	}
	return allOf(parts), nil
}

func allOf(ps []claimPredicate) claimPredicate {
	return func(r claimRow) bool {
		for _, p := range ps {
			if !p(r) {
				return false
			}
		}
		return true
	}
}

func compileExpression(e *fe.Expression) (claimPredicate, error) {
	var parts []claimPredicate
	for i := range e.Sequence {
		for j := range e.Sequence[i].Factor {
			p, err := compileFactor(&e.Sequence[i].Factor[j])
			if err != nil {
				return nil, err
			}
			parts = append(parts, p)
		}
	}
	return allOf(parts), nil
}

func compileFactor(f *fe.Factor) (claimPredicate, error) {
	var terms []claimPredicate
	for i := range f.Term {
		p, err := compileTerm(&f.Term[i])
		if err != nil {
			return nil, err
		}
		terms = append(terms, p)
	}
	return func(r claimRow) bool {
		for _, t := range terms {
			if t(r) {
				return true
			}
		}
		return false
	}, nil
}

func compileTerm(t *fe.Term) (claimPredicate, error) {
	var p claimPredicate
	var err error
	switch {
	case t.Simple.Composite != nil:
		p, err = compileExpression(t.Simple.Composite)
	case t.Simple.Restriction != nil:
		p, err = compileRestriction(t.Simple.Restriction)
	default:
		err = fmt.Errorf("an empty term")
	}
	if err != nil || !t.Negate {
		return p, err
	}
	return func(r claimRow) bool { return !p(r) }, nil
}

func compileRestriction(res *fe.Restriction) (claimPredicate, error) {
	if res.Comparable.Function != nil {
		return nil, fmt.Errorf("%s(...): the claim filter has no functions", strings.Join(res.Comparable.Function.Name, "."))
	}
	field := strings.Join(res.Comparable.Member.Name, ".")
	hasArg := res.Arg.Comparable != nil || res.Arg.Composite != nil
	if !hasArg {
		// filterexpression v0.0.3 lexes AND as a word, so a sequence takes it as a term of its own.
		// Terms side by side conjoin here, so the word changes nothing and passes every row.
		if field == "AND" {
			return func(claimRow) bool { return true }, nil
		}
		if !claimFlagFields[field] {
			return nil, fmt.Errorf("%q alone: a bare name tests a true-or-false field, one of counts, overridden, conflicting or disagrees", field)
		}
		return func(r claimRow) bool { return r.flags[field] }, nil
	}
	if res.Arg.Comparable == nil || res.Arg.Comparable.Member == nil {
		return nil, fmt.Errorf("%s: the value must be a word, a number or a quoted string", field)
	}
	arg := strings.Join(res.Arg.Comparable.Member.Name, ".")
	op := res.Comparator
	switch {
	case claimTextFields[field]:
		return textRestriction(field, op, arg)
	case claimFlagFields[field]:
		want, err := strconv.ParseBool(arg)
		if err != nil || (op != fe.CompEquals && op != fe.CompNotEquals) {
			return nil, fmt.Errorf("%s takes = or != with true or false", field)
		}
		return func(r claimRow) bool { return r.flags[field] == want == (op == fe.CompEquals) }, nil
	case field == "num":
		want, err := strconv.ParseFloat(arg, 64)
		if err != nil || op == fe.CompHas {
			return nil, fmt.Errorf("num takes a number and =, !=, <, <=, > or >=")
		}
		return func(r claimRow) bool { return r.num != nil && compareNum(*r.num, op, want) }, nil
	}
	return nil, fmt.Errorf("%q is not a claim field; the fields are subject_kind, subject, pin, key, value, num, source, producer, layer, counts, overridden, conflicting and disagrees", field)
}

func textRestriction(field string, op fe.Comparator, arg string) (claimPredicate, error) {
	want := strings.ToLower(arg)
	switch op {
	case fe.CompHas:
		return func(r claimRow) bool { return strings.Contains(strings.ToLower(r.text[field]), want) }, nil
	case fe.CompEquals, fe.CompNotEquals:
		match := wildcard(want)
		eq := op == fe.CompEquals
		return func(r claimRow) bool { return match(strings.ToLower(r.text[field])) == eq }, nil
	}
	return nil, fmt.Errorf("%s compares as text, so it takes =, != or the has operator", field)
}

// wildcard matches a value against a pattern that may start or end with "*".
func wildcard(pat string) func(string) bool {
	pre, suf := strings.HasSuffix(pat, "*"), strings.HasPrefix(pat, "*")
	core := strings.TrimSuffix(strings.TrimPrefix(pat, "*"), "*")
	switch {
	case pre && suf:
		return func(s string) bool { return strings.Contains(s, core) }
	case pre:
		return func(s string) bool { return strings.HasPrefix(s, core) }
	case suf:
		return func(s string) bool { return strings.HasSuffix(s, core) }
	}
	return func(s string) bool { return s == pat }
}

func compareNum(v float64, op fe.Comparator, want float64) bool {
	switch op {
	case fe.CompLessEquals:
		return v <= want
	case fe.CompLessThan:
		return v < want
	case fe.CompGreaterEquals:
		return v >= want
	case fe.CompGreaterThan:
		return v > want
	case fe.CompNotEquals:
		return v != want
	}
	return v == want
}
