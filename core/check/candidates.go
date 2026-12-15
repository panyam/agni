package check

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"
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

// partCandidate is one datasheet entry a part is judged against, with the maker part number it is
// the entry for. spec is nil for an approved source the corpus has no entry for, so the run that
// takes it judges the part with nothing to compare, and names that source as the value it lacked.
type partCandidate struct {
	mpn  string
	spec *parampb.PartSpec
}

// partCandidates is each part's datasheet entries. A part an approved parts list covers takes each
// approved source's entries, narrowed to that source's maker (agni issue 2503). Any other part takes
// its own part number's entries, narrowed to its maker's when it names one.
func (m *irModel) partCandidates() map[string][]partCandidate {
	return m.Memo(candidatesKey{}, func() any {
		out := map[string][]partCandidate{}
		if m.specs == nil {
			return out
		}
		lex := m.lexicon()
		approved := approvedFor(m.d.GetApprovedParts(), m.d.GetBom(), m.mpn)
		for ref, mpn := range m.mpn {
			if ap := approved[ref]; ap != nil {
				for _, src := range ap.GetSources() {
					c := param.ForMaker(param.CandidatesOf(m.specs, src.GetMpn()), src.GetManufacturer(), lex.Maker)
					if len(c) == 0 {
						out[ref] = append(out[ref], partCandidate{mpn: src.GetMpn()})
					}
					for _, spec := range c {
						out[ref] = append(out[ref], partCandidate{mpn: src.GetMpn(), spec: spec})
					}
				}
				continue
			}
			for _, spec := range param.ForMaker(param.CandidatesOf(m.specs, mpn), m.maker[ref], lex.Maker) {
				out[ref] = append(out[ref], partCandidate{mpn: mpn, spec: spec})
			}
		}
		return out
	}).(map[string][]partCandidate)
}

// approvedFor maps each part an approved parts list covers to its entry (agni issue 2503). A part
// takes the entry whose part number is its BOM line's part_number, the team's own number, else the
// entry whose part number is its own part number.
func approvedFor(parts []*ir.ApprovedPart, bom []*ir.BomLine, mpn map[string]string) map[string]*ir.ApprovedPart {
	if len(parts) == 0 {
		return nil
	}
	byKey := map[string]*ir.ApprovedPart{}
	for _, ap := range parts {
		if len(ap.GetSources()) > 0 {
			byKey[param.MPNKey(ap.GetPartNumber())] = ap
		}
	}
	out := map[string]*ir.ApprovedPart{}
	for _, line := range bom {
		if ap := byKey[param.MPNKey(line.GetPartNumber())]; ap != nil && line.GetPartNumber() != "" {
			for _, ref := range line.GetRefDes() {
				out[ref] = ap
			}
		}
	}
	for ref, n := range mpn {
		if _, ok := out[ref]; ok {
			continue
		}
		if ap := byKey[param.MPNKey(n)]; ap != nil {
			out[ref] = ap
		}
	}
	return out
}

// LookupNumbers is every part number a model built over d may ask its datasheet provider for: each
// placement's own, and every source of the approved parts its placements take (agni issue 2503). A
// server prefetches them, so an alternate is fetched as well as the part the design names. It reads
// the raw design because the prefetch runs before the Model is built, as PartNumbers does for the
// same prefetch (C19's loading category).
func LookupNumbers(d *ir.Design) []string {
	parts := PartNumbers(d)
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		if n != "" && !seen[param.MPNKey(n)] {
			seen[param.MPNKey(n)] = true
			out = append(out, n)
		}
	}
	for _, c := range d.GetComponents() {
		add(parts[c.GetRefDes()])
	}
	approved := approvedFor(d.GetApprovedParts(), d.GetBom(), parts)
	refs := slices.Sorted(maps.Keys(approved))
	for _, ref := range refs {
		for _, src := range approved[ref].GetSources() {
			add(src.GetMpn())
		}
	}
	return out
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
	var out []*parampb.PartSpec
	for _, c := range m.partCandidates()[refDes] {
		if c.spec != nil {
			out = append(out, c.spec)
		}
	}
	return out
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

// A MakerMiss is a part whose part number the datasheets have, though from no maker the part's own
// matches (agni issue 2551). ForMaker then leaves the part no entry, and a rule judges it against
// nothing. A design and a corpus often spell one maker two ways that MakerKey doesn't fold, such as
// Acme Electronics and Acme, and the lexicon's manufacturer map joins them.
type MakerMiss struct {
	RefDes string
	MPN    string
	// Maker is the part's maker as the design states it.
	Maker string
	// Datasheets are the makers the part number's entries name, as they state them, sorted. Empty
	// when no entry names a maker.
	Datasheets []string
}

type makerMissesKey struct{}

// MakerMisses lists the parts in m that name a maker no datasheet entry for their part number
// matches, in designator order. A part that names no maker, or whose part number the datasheets lack,
// is never one. A Model with no datasheets has none.
func MakerMisses(m Model) []MakerMiss {
	if mm, ok := m.(interface{ MakerMisses() []MakerMiss }); ok {
		return mm.MakerMisses()
	}
	return nil
}

// MakerMisses is the irModel's maker misses, worked out once per model.
func (m *irModel) MakerMisses() []MakerMiss {
	return slices.Clone(m.makerMisses())
}

func (m *irModel) makerMisses() []MakerMiss {
	return m.Memo(makerMissesKey{}, func() any {
		var out []MakerMiss
		if m.specs == nil {
			return out
		}
		have := m.partCandidates()
		for ref, mpn := range m.mpn {
			maker := strings.TrimSpace(m.maker[ref])
			if maker == "" || len(have[ref]) > 0 {
				continue
			}
			all := param.CandidatesOf(m.specs, mpn)
			if len(all) == 0 {
				continue
			}
			var names []string
			for _, s := range all {
				if n := strings.TrimSpace(s.GetManufacturer()); n != "" && !slices.Contains(names, n) {
					names = append(names, n)
				}
			}
			slices.Sort(names)
			out = append(out, MakerMiss{RefDes: ref, MPN: mpn, Maker: maker, Datasheets: names})
		}
		sort.SliceStable(out, func(i, j int) bool { return refDesLess(out[i].RefDes, out[j].RefDes) })
		return out
	}).([]MakerMiss)
}

// makerMissOf is refDes's maker miss, or nil when it has none.
func makerMissOf(m Model, refDes string) *MakerMiss {
	for _, x := range MakerMisses(m) {
		if x.RefDes == refDes {
			return &x
		}
	}
	return nil
}

// SpecAbsentNote says why a part has no datasheet entry to judge it by: "no spec" when the
// datasheets lack its part number, or, when they have it only from other makers, which maker the
// part names and which ones the datasheets name (agni issue 2551).
func SpecAbsentNote(partMaker string, datasheetMakers []string) string {
	if partMaker == "" {
		return "no spec"
	}
	have := "name no maker"
	if len(datasheetMakers) > 0 {
		have = "have " + strings.Join(datasheetMakers, ", ")
	}
	return fmt.Sprintf("no entry from this part's maker, %s; the datasheets %s", partMaker, have)
}
