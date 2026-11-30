package results

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/panyam/agni/core/check"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
)

// Comparing two results documents turns a foreign checker into a harness (WS3-104). The comparison
// is keyed on the ENTITY each tool flagged, not on rule names, since there is no verified mapping
// between two tools' rule vocabularies. Rule co-occurrence is REPORTED as an observation. A finding
// that named no joinable entity is counted as not comparable rather than dropped. See
// docsite/content/architecture/checks-contract.md#the-oracle-becomes-a-harness.

// Comparison is the three-way split between two runs plus what could not participate.
type Comparison struct {
	Ours, Theirs DocSummary
	// Both, OursOnly, TheirsOnly are entity keys, sorted. An entity is "flagged" by a run when any of
	// that run's findings names it.
	Both, OursOnly, TheirsOnly []string
	// CoOccurring is every (our rule, their rule) pair seen on a shared entity, most frequent first.
	// It is an observation about these two documents, not a claim that the rules mean the same thing.
	CoOccurring []RulePair
	// NotComparable counts findings on each side that named no entity, so a reader can tell a genuine
	// disagreement from evidence the comparison could not use.
	OursNotComparable, TheirsNotComparable int
	// Verdicts compares the two considered sets by verdict id. It is nil when the documents cannot be
	// joined, and VerdictsSkipped then says why.
	Verdicts        *VerdictComparison
	VerdictsSkipped string
}

// VerdictComparison joins two check runs' verdicts by id (agni issue 1974). An id names the rule and
// its subjects and never the outcome, so the same question on two runs shares an id.
//
// When "theirs" is the earlier release, TheirsOnly lists the subjects a rule stopped judging. A
// findings comparison cannot show them, since a dropped subject and a fixed one both leave no
// finding.
type VerdictComparison struct {
	Ours, Theirs int
	// Changed lists each id both runs judged with a different outcome, sorted by id.
	Changed []VerdictChange
	// OursOnly and TheirsOnly list each id one run judged and the other did not, sorted, with the
	// outcome the one run gave it.
	OursOnly, TheirsOnly []VerdictChange
	// Renamed lists each of theirs' ids that a net rename carried onto one of ours, sorted by our id.
	// A renamed id whose outcome also changed is in Changed too.
	Renamed []VerdictChange
}

// VerdictChange is one id and the outcome each side gave it. A side that did not judge the id has
// an empty outcome. TheirsID is set on a renamed id, and is the id theirs spelled it with.
type VerdictChange struct {
	ID           string
	TheirsID     string
	Ours, Theirs string
}

// DocSummary is the identity of one side of a comparison, enough to know what produced it and whether
// its silence can be read as coverage.
type DocSummary struct {
	Producer     string
	Version      string
	Source       string
	Findings     int
	CoverageAxis bool
}

// RulePair is one observed co-occurrence, meaning our rule and their rule fired on the same
// entities, on this pair of documents, this many times.
type RulePair struct {
	Ours, Theirs string
	Entities     int
}

// Compare computes the split. Either document may be a native run or an import. The argument order
// only decides what the report calls each side.
func Compare(ours, theirs *checkspb.CheckResults) Comparison {
	return CompareAcross(ours, theirs, nil)
}

// CompareAcross is Compare with the nets theirs renamed, as old name to new name. The verdict join
// spells each of theirs' ids with the new names first, so a renamed net pairs with itself rather than
// reading as one subject dropped and another judged for the first time. The renames come from a diff
// of the two designs, such as `agni diff --format json`, and are never guessed here (agni issue 1977).
func CompareAcross(ours, theirs *checkspb.CheckResults, renames map[string]string) Comparison {
	c := Comparison{Ours: summarize(ours), Theirs: summarize(theirs)}
	oursBy, oursSkipped := entityRules(ours)
	theirsBy, theirsSkipped := entityRules(theirs)
	c.OursNotComparable, c.TheirsNotComparable = oursSkipped, theirsSkipped

	pairs := map[RulePair]map[string]bool{}
	for e, orules := range oursBy {
		trules, shared := theirsBy[e]
		if !shared {
			c.OursOnly = append(c.OursOnly, e)
			continue
		}
		c.Both = append(c.Both, e)
		for _, a := range orules {
			for _, b := range trules {
				k := RulePair{Ours: a, Theirs: b}
				if pairs[k] == nil {
					pairs[k] = map[string]bool{}
				}
				pairs[k][e] = true
			}
		}
	}
	for e := range theirsBy {
		if _, shared := oursBy[e]; !shared {
			c.TheirsOnly = append(c.TheirsOnly, e)
		}
	}
	sort.Strings(c.Both)
	sort.Strings(c.OursOnly)
	sort.Strings(c.TheirsOnly)
	for k, es := range pairs {
		k.Entities = len(es)
		c.CoOccurring = append(c.CoOccurring, k)
	}
	sort.Slice(c.CoOccurring, func(i, j int) bool {
		if c.CoOccurring[i].Entities != c.CoOccurring[j].Entities {
			return c.CoOccurring[i].Entities > c.CoOccurring[j].Entities
		}
		if c.CoOccurring[i].Ours != c.CoOccurring[j].Ours {
			return c.CoOccurring[i].Ours < c.CoOccurring[j].Ours
		}
		return c.CoOccurring[i].Theirs < c.CoOccurring[j].Theirs
	})
	o, oursWhy := outcomesOf(ours)
	t, theirsWhy := outcomesOf(theirs)
	switch {
	case oursWhy != "" || theirsWhy != "":
		c.VerdictsSkipped = "one document carries none (" + firstNonEmpty(oursWhy, theirsWhy) + ")"
	case ours.GetManifest() != "" && theirs.GetManifest() == "", ours.GetManifest() == "" && theirs.GetManifest() != "":
		c.VerdictsSkipped = "one is a review and the other a check, and a review's items run their rules scoped to themselves"
	default:
		c.Verdicts = compareVerdicts(o, t, renames)
	}
	return c
}

// outcomesOf lists a document's verdict outcomes for the join, or says why it has none. A review's
// ids are prefixed with their item's id, since two items may bind one rule and each ran it scoped to
// itself.
func outcomesOf(doc *checkspb.CheckResults) ([]*checkspb.VerdictOutcome, string) {
	if doc.GetManifest() == "" {
		if len(doc.GetVerdictOutcomes()) == 0 {
			return nil, "an import, or a document written before check results carried verdict outcomes"
		}
		return doc.GetVerdictOutcomes(), ""
	}
	var out []*checkspb.VerdictOutcome
	for _, a := range doc.GetAreas() {
		for _, it := range a.GetItems() {
			for _, v := range it.GetVerdictOutcomes() {
				out = append(out, &checkspb.VerdictOutcome{Id: it.GetId() + " " + v.GetId(), Outcome: v.GetOutcome(), Reason: v.GetReason()})
			}
		}
	}
	if len(out) == 0 {
		return nil, "a review written before its items carried verdict outcomes"
	}
	return out, ""
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// compareVerdicts joins two verdict lists by id, after spelling theirs' ids with the renamed nets.
func compareVerdicts(ours, theirs []*checkspb.VerdictOutcome, renames map[string]string) *VerdictComparison {
	o := make(map[string]string, len(ours))
	for _, v := range ours {
		o[v.GetId()] = outcomeName(v.GetOutcome())
	}
	t := make(map[string]string, len(theirs))
	spelled := map[string]string{} // our spelling of a renamed id -> theirs' spelling
	for _, v := range theirs {
		id := v.GetId()
		for old, nu := range renames {
			id = check.RenameNetInID(id, old, nu)
		}
		if id != v.GetId() {
			spelled[id] = v.GetId()
		}
		t[id] = outcomeName(v.GetOutcome())
	}
	// A symmetric relation sorts its subjects by name, so a rename can reorder them. A renamed id
	// with no exact match takes ours' id with the same elements in another order.
	unordered := map[string]string{}
	for id := range o {
		unordered[check.UnorderedIDKey(id)] = id
	}
	for id, was := range spelled {
		if _, exact := o[id]; exact {
			continue
		}
		if mine, ok := unordered[check.UnorderedIDKey(id)]; ok {
			if _, taken := t[mine]; !taken {
				t[mine] = t[id]
				delete(t, id)
				delete(spelled, id)
				spelled[mine] = was
			}
		}
	}
	vc := &VerdictComparison{Ours: len(o), Theirs: len(t)}
	for id, was := range spelled {
		if oo, shared := o[id]; shared {
			vc.Renamed = append(vc.Renamed, VerdictChange{ID: id, TheirsID: was, Ours: oo, Theirs: t[id]})
		}
	}
	for id, oo := range o {
		to, shared := t[id]
		switch {
		case !shared:
			vc.OursOnly = append(vc.OursOnly, VerdictChange{ID: id, Ours: oo})
		case oo != to:
			vc.Changed = append(vc.Changed, VerdictChange{ID: id, Ours: oo, Theirs: to})
		}
	}
	for id, to := range t {
		if _, shared := o[id]; !shared {
			vc.TheirsOnly = append(vc.TheirsOnly, VerdictChange{ID: id, TheirsID: spelled[id], Theirs: to})
		}
	}
	for _, l := range [][]VerdictChange{vc.Changed, vc.OursOnly, vc.TheirsOnly, vc.Renamed} {
		sort.Slice(l, func(i, j int) bool { return l[i].ID < l[j].ID })
	}
	return vc
}

// VerdictOutcomes reduces a run's verdicts to the id and outcome a results document keeps.
func VerdictOutcomes(vs []*checkspb.Verdict) []*checkspb.VerdictOutcome {
	out := make([]*checkspb.VerdictOutcome, 0, len(vs))
	for _, v := range vs {
		out = append(out, &checkspb.VerdictOutcome{Id: v.GetId(), Outcome: v.GetOutcome(), Reason: v.GetReason()})
	}
	return out
}

// outcomeName spells an outcome as the CLI prints it, "not-considered" for OUTCOME_NOT_CONSIDERED.
func outcomeName(o checkspb.Outcome) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(o.String(), "OUTCOME_")), "_", "-")
}

// entityRules indexes a document by the entity each finding names, returning the distinct rules that
// flagged each, plus how many findings named no entity at all.
func entityRules(doc *checkspb.CheckResults) (map[string][]string, int) {
	out := map[string]map[string]bool{}
	skipped := 0
	for _, f := range doc.GetFindings() {
		// The subject AND every context entity. A clearance violation is filed under one of its two
		// nets, and another tool may file the same violation under the other, so joining on the
		// subject alone would read agreement as disagreement.
		keys := map[string]bool{}
		if k := entityKey(f.GetSubject()); k != "" {
			keys[k] = true
		}
		for _, c := range f.GetContext() {
			if k := entityKey(c.GetSubject()); k != "" {
				keys[k] = true
			}
		}
		if len(keys) == 0 {
			skipped++
			continue
		}
		for k := range keys {
			if out[k] == nil {
				out[k] = map[string]bool{}
			}
			out[k][f.GetRule()] = true
		}
	}
	flat := make(map[string][]string, len(out))
	for k, rs := range out {
		names := make([]string, 0, len(rs))
		for r := range rs {
			names = append(names, r)
		}
		sort.Strings(names)
		flat[k] = names
	}
	return flat, skipped
}

// entityKey is the join key between two runs. A PIN subject keys to its COMPONENT, since "R1 pin 2"
// against "R1" is a difference in reporting granularity, not a disagreement.
//
// It returns "" for a subject naming nothing, which excludes an unjoined import finding from the
// comparison.
func entityKey(s *checkspb.Subject) string {
	switch s.GetKind() {
	case "component", "pin":
		if s.GetRef() == "" {
			return ""
		}
		return "component:" + s.GetRef()
	case "net":
		if s.GetRef() == "" {
			return ""
		}
		return "net:" + s.GetRef()
	}
	return ""
}

func summarize(doc *checkspb.CheckResults) DocSummary {
	return DocSummary{
		Producer:     doc.GetMeta().GetProducer(),
		Version:      doc.GetMeta().GetProducerVersion(),
		Source:       doc.GetDesign().GetSource(),
		Findings:     len(doc.GetFindings()),
		CoverageAxis: doc.GetMeta().GetCoverageAxis(),
	}
}

// WriteComparison renders a comparison as text. The co-occurrence table says it is an observation,
// and a side with no coverage axis is labelled, since silence from a flat violation list is not a
// pass.
func WriteComparison(w io.Writer, c Comparison) error {
	side := func(label string, d DocSummary) {
		axis := ""
		if !d.CoverageAxis {
			axis = "   [no coverage axis: its silence is not a pass]"
		}
		fmt.Fprintf(w, "  %-7s %s %s, %d finding(s) over %s%s\n", label+":", d.Producer, d.Version, d.Findings, d.Source, axis)
	}
	fmt.Fprintln(w, "comparing:")
	side("ours", c.Ours)
	side("theirs", c.Theirs)

	fmt.Fprintf(w, "\nentities flagged:\n  both         %d\n  ours only    %d\n  theirs only  %d\n",
		len(c.Both), len(c.OursOnly), len(c.TheirsOnly))
	list := func(label string, es []string) {
		if len(es) == 0 {
			return
		}
		fmt.Fprintf(w, "\n%s:\n", label)
		for _, e := range es {
			fmt.Fprintf(w, "  %s\n", strings.Replace(e, ":", " ", 1))
		}
	}
	list("ours only", c.OursOnly)
	list("theirs only", c.TheirsOnly)

	if len(c.CoOccurring) > 0 {
		fmt.Fprintln(w, "\nrules seen on the same entity (an observation about these two documents,")
		fmt.Fprintln(w, "not a claim that the rules ask the same question):")
		fmt.Fprintf(w, "  %-28s %-34s %s\n", "ours", "theirs", "entities")
		for _, p := range c.CoOccurring {
			fmt.Fprintf(w, "  %-28s %-34s %d\n", p.Ours, p.Theirs, p.Entities)
		}
	}
	if c.OursNotComparable > 0 || c.TheirsNotComparable > 0 {
		fmt.Fprintf(w, "\nnot comparable (a finding naming no component or net): ours %d, theirs %d\n",
			c.OursNotComparable, c.TheirsNotComparable)
	}
	writeVerdicts(w, c)
	return nil
}

// writeVerdicts renders the verdict join, or says why there is none.
func writeVerdicts(w io.Writer, c Comparison) {
	vc := c.Verdicts
	if vc == nil {
		fmt.Fprintf(w, "\nverdicts: not compared, since %s\n", c.VerdictsSkipped)
		return
	}
	fmt.Fprintf(w, "\nverdicts, joined by rule and subject:\n  ours %d, theirs %d\n  changed outcome  %d\n  ours only        %d\n  theirs only      %d\n",
		vc.Ours, vc.Theirs, len(vc.Changed), len(vc.OursOnly), len(vc.TheirsOnly))
	if len(vc.Renamed) > 0 {
		fmt.Fprintf(w, "  across a rename  %d\n", len(vc.Renamed))
	}
	list := func(label string, l []VerdictChange, line func(VerdictChange) string) {
		if len(l) == 0 {
			return
		}
		fmt.Fprintf(w, "\n%s:\n", label)
		for _, v := range l {
			fmt.Fprintf(w, "  %s  %s\n", v.ID, line(v))
		}
	}
	list("changed outcome (theirs -> ours)", vc.Changed, func(v VerdictChange) string { return v.Theirs + " -> " + v.Ours })
	list("judged by theirs only (a subject ours no longer judges)", vc.TheirsOnly, func(v VerdictChange) string { return v.Theirs })
	list("judged by ours only", vc.OursOnly, func(v VerdictChange) string { return v.Ours })
	list("joined across a net rename (theirs' id)", vc.Renamed, func(v VerdictChange) string { return "was " + v.TheirsID })
}
