package check

import (
	"context"
	"slices"
	"sync"

	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A part number several makers sell can have an entry per maker in the corpus (agni issue 2503). A
// part that names its maker is judged against that maker's entry alone. A part that names none is
// judged against each, so the run evaluates a rule once per candidate: run i gives each part its
// i-th entry, or its last when it has fewer. Most parts have one, and a design with none past one
// runs each rule once, as before.

// PartMakers maps each ref_des to the maker named for the part PartNumbers joins on: the BOM line's
// manufacturer where the BOM gives the part number, else the component's own. A ref_des with neither
// is absent. The names are as stated, and the model compares them through its lexicon.
func PartMakers(d *ir.Design) map[string]string {
	out := map[string]string{}
	fromBOM := map[string]bool{}
	for _, line := range d.GetBom() {
		if line.GetMpn() == "" {
			continue
		}
		for _, ref := range line.GetRefDes() {
			fromBOM[ref] = true
			if m := line.GetManufacturer(); m != "" {
				out[ref] = m
			}
		}
	}
	for _, c := range d.GetComponents() {
		if fromBOM[c.GetRefDes()] {
			continue
		}
		if m := c.GetManufacturer(); m != "" {
			out[c.GetRefDes()] = m
		}
	}
	return out
}

type candidatesKey struct{}

// partCandidates is each part's datasheet entries, narrowed to its maker's when it names one.
func (m *irModel) partCandidates() map[string][]*parampb.PartSpec {
	return m.Memo(candidatesKey{}, func() any {
		out := map[string][]*parampb.PartSpec{}
		if m.specs == nil {
			return out
		}
		lex := m.lexicon()
		for ref, mpn := range m.mpn {
			if c := param.ForMaker(param.CandidatesOf(m.specs, mpn), m.maker[ref], lex.Maker); len(c) > 0 {
				out[ref] = c
			}
		}
		return out
	}).(map[string][]*parampb.PartSpec)
}

// PartSpecs answers every datasheet entry a part is judged against: its maker's, or every maker's
// when it names none (agni issue 2503). A query's facts about a part read these, so a fact holds for
// a part only as a check would find it. A Model that holds one entry per part answers PartSpec's.
func PartSpecs(m Model, refDes string) []*parampb.PartSpec {
	if p, ok := m.(interface {
		PartSpecs(string) []*parampb.PartSpec
	}); ok {
		return p.PartSpecs(refDes)
	}
	if s := m.PartSpec(refDes); s != nil {
		return []*parampb.PartSpec{s}
	}
	return nil
}

// PartSpecs is the irModel's every candidate entry for a part, whatever its candidate index.
func (m *irModel) PartSpecs(refDes string) []*parampb.PartSpec {
	if m.specs == nil {
		return nil
	}
	return slices.Clone(m.partCandidates()[refDes])
}

// candidateRuns is how many times a rule runs: the most entries any one part has, at least 1.
func (m *irModel) candidateRuns() int {
	n := 1
	for _, c := range m.partCandidates() {
		n = max(n, len(c))
	}
	return n
}

// withCandidate is the model that gives each part its i-th entry. It shares the design and every
// index, and starts its own memo, since a value derived from one entry must not answer for another.
func (m *irModel) withCandidate(i int) *irModel {
	c := *m
	c.memo = &sync.Map{}
	c.candidate = i
	return &c
}

// evalCandidates runs r once per further candidate and folds those verdicts into first's. A verdict
// about the same subjects keeps the worse outcome, so a part passes only if every maker's entry
// passes it, and a failure keeps the citation of the maker whose figures failed. Two verdicts with
// one outcome keep both makers' citations. A verdict only a later run reached is added.
func evalCandidates(ctx context.Context, r *Rule, m Model, first []Verdict) []Verdict {
	im, ok := m.(*irModel)
	if !ok {
		return first
	}
	runs := im.candidateRuns()
	if runs < 2 {
		return first
	}
	out := append([]Verdict(nil), first...)
	at := map[string]int{}
	for i, v := range out {
		at[VerdictID(v)] = i
	}
	for i := 1; i < runs; i++ {
		for _, v := range r.Eval(ctx, im.withCandidate(i)) {
			j, seen := at[VerdictID(v)]
			if !seen {
				at[VerdictID(v)] = len(out)
				out = append(out, v)
				continue
			}
			out[j] = worseVerdict(out[j], v)
		}
	}
	return out
}

// outcomeRank orders outcomes from the one a part can most rely on to the least.
var outcomeRank = map[Outcome]int{Pass: 0, NoLimit: 1, NotConsidered: 2, Inconclusive: 3, Fail: 4}

func worseVerdict(a, b Verdict) Verdict {
	switch ra, rb := outcomeRank[a.Outcome], outcomeRank[b.Outcome]; {
	case rb > ra:
		return b
	case ra > rb:
		return a
	}
	if a.Witness == nil || b.Witness == nil {
		return a
	}
	w := *a.Witness
	w.Datasheet = append([]*DatasheetCitation(nil), a.Witness.Datasheet...)
	for _, c := range b.Witness.Datasheet {
		if !hasCitation(w.Datasheet, c) {
			w.Datasheet = append(w.Datasheet, c)
		}
	}
	a.Witness = &w
	return a
}

func hasCitation(cs []*DatasheetCitation, c *DatasheetCitation) bool {
	for _, x := range cs {
		if x == c || (x != nil && c != nil && x.spec == c.spec && x.DocRef == c.DocRef && x.Page == c.Page && x.Section == c.Section) {
			return true
		}
	}
	return false
}
