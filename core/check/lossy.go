package check

import (
	"slices"
	"sort"
	"strings"
)

// missing returns an inconclusive verdict for each lost part that r's verdicts leave out (agni issue
// 1944). A part whose symbol did not resolve has no pins, so a rule that selects parts by their pins,
// such as decoupling-present over ICs with a power pin, never sees it. Its verdict on the full read
// would then vanish from the lossy one without a word, which reads as coverage.
//
// It applies to a rule whose subject is one component. A pin or net subject cannot be named for a
// part whose pins are unknown, and the per-subject gate already reaches the nets a lost pin joined.
//
// Class decides which lost parts the rule could have judged, since a part keeps its class when it
// loses its pins. A lost part comes back when the rule judged another part of its class, or when no
// part of its class kept its pins, so nothing shows whether the rule considers that class. It stays
// out when a part of its class kept its pins and the rule left that part out too.
func (p *pinLoss) missing(m Model, r *Rule, vs []Verdict) []Verdict {
	if !componentSubjects(r, vs) {
		return nil
	}
	named := map[string]bool{}
	judged := map[ComponentClass]bool{}
	for _, v := range vs {
		ref := v.Subjects[0].Ref
		named[ref] = true
		judged[m.ComponentClass(ref)] = true
	}
	kept := map[ComponentClass]bool{}
	for _, c := range m.Components() {
		if !p.lost[c.GetRefDes()] {
			kept[m.ComponentClass(c.GetRefDes())] = true
		}
	}
	refs := make([]string, 0, len(p.lost))
	for ref := range p.lost {
		if named[ref] {
			continue
		}
		if cls := m.ComponentClass(ref); judged[cls] || !kept[cls] {
			refs = append(refs, ref)
		}
	}
	sort.Strings(refs)
	out := make([]Verdict, 0, len(refs))
	for _, ref := range refs {
		out = append(out, p.inconclusive(Verdict{Subjects: []Entity{ComponentEntity(ref)}}))
	}
	return out
}

// componentSubjects reports whether every verdict r states is about one component. A rule that
// declares no SubjectShape and stated no verdict this run gives nothing to go on, so it reports false.
func componentSubjects(r *Rule, vs []Verdict) bool {
	switch {
	case len(r.SubjectShape) > 1:
		return false
	case len(r.SubjectShape) == 1 && r.SubjectShape[0] != KindComponent:
		return false
	case len(r.SubjectShape) == 0 && len(vs) == 0:
		return false
	}
	for _, v := range vs {
		if len(v.Subjects) != 1 || v.Subjects[0].Kind != KindComponent {
			return false
		}
	}
	return true
}

// readsDNP reports whether r reads the do-not-populate flag, which a rule that credits a part
// through Model.IsFitted declares.
func readsDNP(r *Rule) bool { return slices.Contains(r.Reads, "component.dnp") }

// assumedFittedLabel labels the witness term a credit pass carries on a read with no DNP flag.
const assumedFittedLabel = "fitted"

// noteAssumedFitted adds a witness term to a pass that credits a part, on a read whose format
// carries no do-not-populate flag (agni issue 1944). The outcome stays a pass. The term names the
// credited parts, so a reader can see the pass assumes they are placed. A pass whose proof names no
// part, and every other outcome, is returned unchanged.
func noteAssumedFitted(v Verdict) Verdict {
	if v.Outcome != Pass || v.Witness == nil {
		return v
	}
	var refs []string
	for _, c := range v.Context {
		if c.Entity.Kind == KindComponent && !slices.Contains(refs, c.Entity.Ref) {
			refs = append(refs, c.Entity.Ref)
		}
	}
	if len(refs) == 0 {
		return v
	}
	w := *v.Witness
	w.Terms = append(slices.Clone(w.Terms), WitnessTerm{
		Label: assumedFittedLabel,
		Value: "assumed for " + strings.Join(refs, ", ") + ", since the format carries no do-not-populate flag",
	})
	v.Witness = &w
	return v
}
