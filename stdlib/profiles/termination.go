package profiles

import (
	"fmt"
	"strings"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
)

// validateTermination rejects a termination requirement that does not name both bridged signals.
// Without them the generated datalog matches on the empty suffix, which every net satisfies, so the
// rule would report the whole board as an unterminated bus rather than doing nothing visible.
func validateTermination(params map[string]string) error {
	var missing []string
	for _, k := range []string{"high", "low"} {
		if strings.TrimSpace(params[k]) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		noun := "param"
		if len(missing) > 1 {
			noun = "params"
		}
		return fmt.Errorf("needs the %s %s, naming the two bridged signals (e.g. high: CANH, low: CANL) or net-name suffixes (e.g. high: _CANH, low: _CANL); got %v",
			strings.Join(missing, " and "), noun, params)
	}
	return nil
}

// terminationRule (WS3-045) fires when an interface is in use but its two designated signal nets are
// not bridged by a termination element, the missing bus-termination case (CAN's 120Ω resistor across
// CANH/CANL, the RS-485 pattern). The `net.reaches` walk crosses 2-net series pass elements
// (R/L/ferrite/fuse) but NOT a multi-pin transceiver, so "the high net reaches the low net through a
// passive" finds the terminating resistor and ignores the transceiver that sits on both lines.
// `net.reaches` is transitive, so it also accepts a split termination (60Ω + 60Ω with a midpoint).
//
// Params "high" and "low" name the two bridged signals, resolved by termSignal. Each high net answers
// for itself, so a terminator on one bus never clears another (agni issue 162).
func terminationRule(p Profile, req Requirement) *check.Rule {
	if req.Params["high"] == "" || req.Params["low"] == "" {
		// Unreachable for a validated profile (Load rejects this, Compile panics on it). The check is
		// kept for a hand-built Requirement that bypasses both. Such a Requirement gets no rule,
		// instead of one that matches the empty suffix, i.e. every net on the board.
		return nil
	}
	high, low := termSignal(p, req.Params["high"]), termSignal(p, req.Params["low"])
	if p.Instance != "" {
		return busTerminationRule(p, high, low)
	}
	h, l := query.V("h"), query.V("l")
	highNet := append([]query.Literal{query.Pos(query.Rel("component.net", query.V("r"), h))}, netMatch(h, high)...)
	terminated := append(append(append([]query.Literal{}, highNet...),
		query.Pos(query.Rel("net.reaches", h, l)), query.Cmp(h, "!=", l)), netMatch(l, low)...)
	inUse := append(append([]query.Literal{}, highNet...), query.Pos(query.Rel("in_use", query.V("iu"))))
	rules := append(p.presenceRules(),
		query.Def(query.Rel("terminated", h), terminated...),
		query.Def(query.Rel("unterminated", h), append(append([]query.Literal{}, inUse...), query.Neg(query.Rel("terminated", h)))...),
		// term_scope is the considered set, the high nets of a bus in use. A net in term_scope and
		// absent from the findings reached its low twin through a passive, so the pair is terminated.
		query.Def(query.Rel("term_scope", h), inUse...))
	tq := query.Build(rules, []query.Literal{query.Pos(query.Rel("unterminated", h))}, h)
	dq := query.Build(rules, []query.Literal{query.Pos(query.Rel("term_scope", h))}, h)
	return terminationFrom(p, high, low, tq, dq)
}

// termSignal resolves a termination param. A param naming one of the profile's signals stands for
// that signal, so the bridged nets match exactly as the signal's own nets do, with its prefix, glob or
// regex, and with any naming map applied to it. Any other param is a bare net-name suffix, the form
// profiles used before signal names were accepted.
func termSignal(p Profile, param string) Signal {
	for _, s := range p.Signals {
		if s.Name == param {
			return s
		}
	}
	return Signal{Name: param, Suffix: param}
}

// termLabel is how the rule's text names a bridged signal. An affix-only signal reads as its suffix,
// as CAN's "_CANH", and any other reads as its name.
func termLabel(s Signal) string {
	if s.Suffix != "" && s.Prefix == "" && s.Glob == "" && s.Regex == "" {
		return s.Suffix
	}
	return s.Name
}

// validateTerminationSignals rejects a termination requirement on an instance-keyed profile whose
// named signal has no suffix. That path builds each bus's two nets from the bus's stem plus the
// signals' suffixes, so a glob or regex signal there would match no net and the check would pass
// every bus.
func validateTerminationSignals(p Profile, req Requirement) error {
	if p.Instance == "" {
		return nil
	}
	for _, k := range []string{"high", "low"} {
		if s := termSignal(p, req.Params[k]); s.Suffix == "" {
			return fmt.Errorf("%s names signal %s, which declares no suffix; instance %s builds each bus's nets from its stem plus a suffix", k, s.Name, p.Instance)
		}
	}
	return nil
}

// busTerminationRule is the termination check for an instance-keyed profile, judged one bus at a time.
// It fires on a bus in use when the stem's high net does not reach the same stem's low net through a
// passive.
func busTerminationRule(p Profile, high, low Signal) *check.Rule {
	tq := query.MustParse(fmt.Sprintf(
		`terminated(?s) :- anchor_bus(?a, ?s), str.concat(?s, %q, ?h), str.concat(?s, %q, ?l), net.reaches(?h, ?l);
		 bus_high(?h) :- anchor_bus(?a, ?s), in_use(?s), str.concat(?s, %q, ?h), component.net(?r, ?h);
		 unterminated(?h) :- anchor_bus(?a, ?s), in_use(?s), str.concat(?s, %q, ?h), component.net(?r, ?h), not terminated(?s);
		 unterminated(?h) => ?h`, high.Suffix, low.Suffix, high.Suffix, high.Suffix))
	tq.Rules = append(p.busRules(), tq.Rules...)
	dq := query.MustParse(`term_scope(?h) :- bus_high(?h);
		 term_scope(?h) => ?h`)
	dq.Rules = append(append([]query.Rule{}, tq.Rules...), dq.Rules...)
	return terminationFrom(p, high, low, tq, dq)
}

// terminationFrom wraps a program deriving unterminated(h) and its considered set term_scope(h) as the
// termination rule, whichever presence relations derived them.
func terminationFrom(p Profile, hs, ls Signal, tq, dq query.Query) *check.Rule {
	high, low := termLabel(hs), termLabel(ls)
	return compileQuery(query.FindingQuery{
		Rule: check.Rule{
			Name:     p.lname() + "-termination-missing",
			Severity: "warning",
			Summary:  fmt.Sprintf("A %s bus has no termination across %s/%s.", p.Name, high, low),
			Impact:   "A differential bus with no termination resistor across its pair reflects signals off the unterminated end, corrupting data at speed; the link may pass at low rate and fail intermittently under load.",
			Remedy:   requirementRemedy("termination"),
			Tags:     p.tags(),
			Detail:   ruleDoc("termination"),
		},
		Query:      mustBeInjective(tq),
		Kind:       check.KindNet,
		SubjectVar: "h",
		Message:    fmt.Sprintf("%s bus (net {h}) has no termination resistor bridging %s and %s", p.Name, high, low),
		Domain: &query.Domain{
			Query:   mustBeInjective(dq),
			Witness: fmt.Sprintf("%s bus (net {h}) is bridged to its %s twin by a series passive", p.Name, low),
		},
	})
}
