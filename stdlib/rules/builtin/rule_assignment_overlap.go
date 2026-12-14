package builtin

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// assignmentOverlap reports two name assignments that set one key on one net to different values,
// where neither overrides the other (agni 2415). Ingestion marks both claims with conflicts_with,
// and neither counts, so the net reads no value for that key. A rail rule skips 3V3_FB, which a
// project's rail-prefix and the pack's feedback both claim, rather than judging it as a rail.
//
// It is CategoryIntegrity, because a firing means fix the CONFIG, not the design. docs/
// assignment-overlap.md has the full rationale.
var assignmentOverlap = &check.Rule{
	Name:       "assignment-overlap",
	Severity:   "error",
	Summary:    "Two name assignments set one key on a net to different values, and neither overrides the other.",
	Impact:     "The net reads no value for the key, so every rule that reads it skips the net. A feedback tap that a project's rail pattern also matches is neither a rail nor a feedback tap until the overlap is resolved.",
	Remedy:     "Resolve the pair once in the conventions. Add overrides: to the assignment that should win, or yields_to: to the one that should lose, or narrow a pattern with exclude:.",
	Primitives: []string{"select", "exists"},
	Reads:      []string{"net.property", "net.conflicting_property", "net.overridden_property"},
	Tags: map[string]string{
		check.KeyCategory:     check.CategoryIntegrity,
		check.KeyTier:         "P",
		check.KeyDistribution: check.DistOpen,
	},
	Detail:              ruleDoc("assignment-overlap"),
	SubjectShape:        []string{check.KindNet},
	Eval:                assignmentOverlapVerdicts,
	Scoping:             check.ScopeSubjects,
	StatesConsideredSet: true,
}

// nameClaim is one name assignment's claim on a net, read off its stamped property.
type nameClaim struct {
	key, value, producer, conflictsWith, overriddenBy string
}

// netNameClaims lists a net's claims from name assignments, the only kind an overlap is between.
func netNameClaims(n *ir.Net) []nameClaim {
	var out []nameClaim
	for _, p := range n.GetProperties() {
		src := p.GetSource()
		if src.GetKind() != ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME && src.GetKind() != ir.PropertySourceKind_PROPERTY_SOURCE_KIND_UNSPECIFIED {
			continue
		}
		if !strings.HasPrefix(src.GetProducer(), classify.ProducerAssign) {
			continue
		}
		out = append(out, nameClaim{p.GetKey(), p.GetValue(), src.GetProducer(), p.GetConflictsWith(), p.GetOverriddenBy()})
	}
	return out
}

// overlapPair is one pair of assignments in an unresolved overlap, with the nets it covers and the
// value each side sets per key, from the first net.
type overlapPair struct {
	a, b   string
	keys   []string
	values map[string][2]string
	nets   []*ir.Net
}

// assignmentOverlapVerdicts gives one verdict per net on which two or more name assignments set one
// key. That is the considered set. A net whose claims agree, or where an override settled the
// disagreement, passes and says which. A net in an unresolved overlap fails.
//
// THE FINDING IS PER PAIR, NOT PER NET. One convention can overlap on a hundred nets, so each pair of
// assignments files one finding, on the first of its nets by name, and its message names every net.
// The other nets fail on the same evidence and carry no finding, as aliasSupplyVerdicts does for a
// part's extra supply terminals.
func assignmentOverlapVerdicts(ctx context.Context, m check.Model) []check.Verdict {
	// A copy, since ScopedNets may answer the model's own slice, which other rules read meanwhile.
	nets := slices.Clone(check.ScopedNets(ctx, m))
	slices.SortFunc(nets, func(x, y *ir.Net) int { return strings.Compare(x.GetName(), y.GetName()) })
	var out []check.Verdict
	pairs := map[[2]string]*overlapPair{}
	var order [][2]string
	failAt := map[string]int{} // net name -> index of its verdict in out
	for _, n := range nets {
		claims := netNameClaims(n)
		byKey := map[string][]nameClaim{}
		var keys []string
		for _, c := range claims {
			if _, ok := byKey[c.key]; !ok {
				keys = append(keys, c.key)
			}
			byKey[c.key] = append(byKey[c.key], c)
		}
		var ambiguous, settled []string
		for _, k := range keys {
			cs := byKey[k]
			if len(producersOf(cs)) < 2 {
				continue
			}
			conflicted := slices.ContainsFunc(cs, func(c nameClaim) bool { return c.conflictsWith != "" })
			if !conflicted {
				settled = append(settled, settledStatement(k, cs))
				continue
			}
			ambiguous = append(ambiguous, ambiguousStatement(k, cs))
			for _, p := range conflictPairs(cs) {
				op := pairs[p.key]
				if op == nil {
					op = &overlapPair{a: p.key[0], b: p.key[1], values: map[string][2]string{}}
					pairs[p.key] = op
					order = append(order, p.key)
				}
				if _, ok := op.values[k]; !ok {
					op.keys = append(op.keys, k)
					op.values[k] = p.values
				}
				if len(op.nets) == 0 || op.nets[len(op.nets)-1] != n {
					op.nets = append(op.nets, n)
				}
			}
		}
		if len(ambiguous) == 0 && len(settled) == 0 {
			continue
		}
		v := check.Verdict{Subjects: []check.Entity{check.NetEntity(n)}, Outcome: check.Pass}
		if len(ambiguous) > 0 {
			v.Outcome = check.Fail
			v.Witness = &check.Witness{Statement: strings.Join(ambiguous, "; ")}
			failAt[n.GetName()] = len(out)
		} else {
			v.Witness = &check.Witness{Statement: strings.Join(settled, "; ")}
		}
		out = append(out, v)
	}
	for _, key := range order {
		op := pairs[key]
		f := overlapFinding(op)
		// The first of the pair's nets that holds no finding yet carries this one. A net in two
		// pairs carries the first, and the second goes to its next net, or joins the first's message
		// when the pair has no other net.
		placed := false
		for _, n := range op.nets {
			i := failAt[n.GetName()]
			if out[i].Finding == nil {
				out[i].Finding = f
				placed = true
				break
			}
		}
		if !placed {
			i := failAt[op.nets[0].GetName()]
			out[i].Finding.Message += "; " + f.Message
		}
	}
	return out
}

// producersOf lists the distinct producers among claims.
func producersOf(cs []nameClaim) []string {
	var out []string
	for _, c := range cs {
		if !slices.Contains(out, c.producer) {
			out = append(out, c.producer)
		}
	}
	return out
}

// conflictPair is one pair of producers that disagree on a key, in sorted order, with the value
// each sets.
type conflictPair struct {
	key    [2]string
	values [2]string
}

// conflictPairs lists every pair of conflicting claims on one key that set different values.
func conflictPairs(cs []nameClaim) []conflictPair {
	var live []nameClaim
	for _, c := range cs {
		if c.conflictsWith != "" {
			live = append(live, c)
		}
	}
	var out []conflictPair
	for i, x := range live {
		for _, y := range live[i+1:] {
			if x.value == y.value || x.producer == y.producer {
				continue
			}
			if x.producer > y.producer {
				x, y = y, x
			}
			p := conflictPair{key: [2]string{x.producer, y.producer}, values: [2]string{x.value, y.value}}
			if !slices.ContainsFunc(out, func(o conflictPair) bool { return o.key == p.key }) {
				out = append(out, p)
			}
		}
	}
	return out
}

// ambiguousStatement says which assignments dispute a key on one net.
func ambiguousStatement(key string, cs []nameClaim) string {
	var parts []string
	for _, c := range cs {
		if c.conflictsWith != "" {
			parts = append(parts, fmt.Sprintf("%s says %q", c.producer, c.value))
		}
	}
	return fmt.Sprintf("%s is ambiguous: %s, and neither overrides the other", key, strings.Join(parts, " and "))
}

// settledStatement says why several assignments' claims on a key leave one value.
func settledStatement(key string, cs []nameClaim) string {
	var beaten, agree []string
	for _, c := range cs {
		if c.overriddenBy != "" {
			beaten = append(beaten, fmt.Sprintf("%s beats %s", c.overriddenBy, c.producer))
		} else {
			agree = append(agree, c.producer)
		}
	}
	var parts []string
	if len(agree) > 1 {
		parts = append(parts, fmt.Sprintf("%s agree on %q", strings.Join(agree, " and "), cs[slices.IndexFunc(cs, func(c nameClaim) bool { return c.overriddenBy == "" })].value))
	}
	parts = append(parts, beaten...)
	if len(parts) == 0 {
		return key + " has one counting claim"
	}
	return key + ": " + strings.Join(parts, ", ")
}

// overlapFinding is the one finding for a pair: every key it disputes and every net it covers.
func overlapFinding(op *overlapPair) *check.Finding {
	names := make([]string, len(op.nets))
	ctx := make([]check.ContextSubject, 0, len(op.nets))
	for i, n := range op.nets {
		names[i] = n.GetName()
		if i > 0 {
			ctx = append(ctx, check.Ctx(check.NetEntity(n), "net"))
		}
	}
	var keys []string
	for _, k := range op.keys {
		v := op.values[k]
		keys = append(keys, fmt.Sprintf("%s on %s: %q (%s) and %q (%s) both set it", k, strings.Join(names, ", "), v[0], op.a, v[1], op.b))
	}
	return &check.Finding{
		Subject: check.NetEntity(op.nets[0]),
		Message: strings.Join(keys, "; ") + ", and neither assignment overrides the other",
		Prov:    op.nets[0].GetProv(),
		Context: ctx,
	}
}
