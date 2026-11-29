package profiles

import (
	"fmt"
	"github.com/panyam/agni/core/check"
	"regexp"
	"strings"
	"sync"

	"github.com/panyam/agni/core/query"
)

// This file is the ONE place a net name is matched against a profile signal. It serves two callers'
// worlds, the generated datalog (netMatch, compiled into every requirement's rules) and plain Go
// (netMatchesSignal, behind InUse / Nets / Coverage). They must agree. Otherwise a review scores a
// clean pass on a rule that will not fire (the WS3-090 false-pass shape), or a panel binds a net no
// finding ever names. Both live here, side by side, and the glob/regex forms share one compiler
// with the query predicates (query.CompileGlob / query.CompilePattern) rather than twinning the
// translation.
//
// A signal declares exactly one matcher FORM (WS3-057):
//
//	affix  prefix and/or suffix, conjunctive. The readable default, where the role is the tail of the
//	       net name, optionally discriminated by a bus prefix (PCIE_ + _TXP).
//	glob   whole-name shell-style glob (ETH_SW*_A_H). For naming where the identity is the prefix and
//	       the suffix is shared with a foreign bus, which affix matching cannot tell apart.
//	regex  an unanchored RE2 escape hatch, for multi-instance naming a glob cannot express
//	       (^ETH_SW\d+_P\d+_.*_H$).
//
// validateSignalMatcher is the load-time gate; Parse runs it for YAML profiles and Compile runs it
// for Go-literal ones, so an unsound matcher can never reach rule generation.

// netMatch is the datalog literal(s) binding net-var v to signal s's naming convention. Every
// generated rule that selects a signal's net goes through here (presence, the completeness anchor,
// host-present, pull-up, and dangling), so a discriminating matcher is applied uniformly and no rule
// can match a foreign net that merely shares a suffix.
//
// A tool names some nets itself, like "N$1" or KiCad's "unconnected-(J1I-SGMII0_MDIO-PadE7)". Such a
// net matches no signal. The KiCad name includes a pin's own name, and a pin called MDIO is not a net
// someone wired as MDIO.
func netMatch(v query.Term, s Signal) []query.Literal {
	designer := query.Neg(query.Rel("str.match", v, query.Str(check.ToolNetNamePattern)))
	switch {
	case s.Glob != "":
		return []query.Literal{query.Pos(query.Rel("str.glob", v, query.Str(s.Glob))), designer}
	case s.Regex != "":
		return []query.Literal{query.Pos(query.Rel("str.match", v, query.Str(s.Regex))), designer}
	}
	lits := []query.Literal{designer}
	if s.Suffix != "" {
		lits = append(lits, query.Pos(query.Rel("str.suffix", v, query.Str(s.Suffix))))
	}
	if s.Prefix != "" {
		lits = append(lits, query.Pos(query.Rel("str.match", v, query.Str(prefixPattern(s.Prefix)))))
	}
	return lits
}

// prefixPattern is the regex a signal's prefix compiles to. A KiCad net name carries its sheet path,
// so a CAN_H label reads /CAN_H on the root sheet and /BUS/CAN_H on a sheet called BUS. The prefix
// matches the whole name or the part after its last slash, and a sheet's own name never counts
// (agni issue 1951).
func prefixPattern(prefix string) string {
	q := regexp.QuoteMeta(prefix)
	return "^" + q + "|/" + q + "[^/]*$"
}

// prefixRE caches each prefix's compiled pattern for netMatchesSignal, which runs once per net per
// signal.
var prefixRE sync.Map // prefix -> *regexp.Regexp

func matchesPrefix(name, prefix string) bool {
	re, ok := prefixRE.Load(prefix)
	if !ok {
		re, _ = prefixRE.LoadOrStore(prefix, regexp.MustCompile(prefixPattern(prefix)))
	}
	return re.(*regexp.Regexp).MatchString(name)
}

// netMatchesSignal is the Go twin of netMatch, reporting whether a net satisfies a signal under the
// signal's declared form. A signal with NO matcher matches nothing. That is the safe direction for the
// presence gates, which take a Profile directly and so are not covered by Compile's validation.
func netMatchesSignal(name string, s Signal) bool {
	if check.IsToolNetName(name) {
		return false
	}
	switch {
	case s.Glob != "":
		re, err := query.CompileGlob(s.Glob)
		return err == nil && re.MatchString(name)
	case s.Regex != "":
		re, err := query.CompilePattern(s.Regex)
		return err == nil && re.MatchString(name)
	}
	if s.Suffix == "" && s.Prefix == "" {
		return false
	}
	if s.Suffix != "" && !strings.HasSuffix(name, s.Suffix) {
		return false
	}
	if s.Prefix != "" && !matchesPrefix(name, s.Prefix) {
		return false
	}
	return true
}

// matchesAnySignal reports whether name satisfies ANY of p's signals. It is the profile-level
// convention match behind the review scope fallback.
func matchesAnySignal(p Profile, name string) bool {
	for _, s := range p.Signals {
		if netMatchesSignal(name, s) {
			return true
		}
	}
	return false
}

// validateSignalMatcher rejects a signal whose matcher cannot discriminate: no form declared, more
// than one form declared, a pattern that does not compile, or a pattern that matches the EMPTY net
// name. The last is the over-broad guard, since `*`, `.*`, and an alternation with an empty branch
// all match every net on the design, so a completeness check built on one anchors anywhere and reports
// noise. The rule is static because "matches an implausible COUNT of nets" needs the design, which
// neither Parse nor Compile has.
func validateSignalMatcher(s Signal) error {
	forms := 0
	if s.Prefix != "" || s.Suffix != "" {
		forms++
	}
	if s.Glob != "" {
		forms++
	}
	if s.Regex != "" {
		forms++
	}
	switch {
	case forms == 0:
		return fmt.Errorf("signal %q declares no matcher: set one of suffix (optionally with prefix), glob, or regex", s.Name)
	case forms > 1:
		return fmt.Errorf("signal %q declares %d matcher forms: set exactly one of suffix/prefix, glob, or regex", s.Name, forms)
	}
	switch {
	case s.Glob != "":
		re, err := query.CompileGlob(s.Glob)
		if err != nil {
			return fmt.Errorf("signal %q: %w", s.Name, err)
		}
		if re.MatchString("") {
			return overBroad(s.Name, "glob", s.Glob)
		}
	case s.Regex != "":
		re, err := query.CompilePattern(s.Regex)
		if err != nil {
			return fmt.Errorf("signal %q: %w", s.Name, err)
		}
		if re.MatchString("") {
			return overBroad(s.Name, "regex", s.Regex)
		}
	}
	return nil
}

func overBroad(signal, form, pattern string) error {
	return fmt.Errorf("signal %q: %s %q matches every net name (it matches the empty string); narrow it so it can discriminate this interface's nets",
		signal, form, pattern)
}
