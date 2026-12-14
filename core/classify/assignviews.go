package classify

import (
	"google.golang.org/protobuf/proto"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
)

// AssignmentView is one assignment as a lexicon reads it, for a reader that shows where each part of
// it came from (agni 2421).
type AssignmentView struct {
	// Assignment is the assignment with its effective patterns. A default-pack vocabulary lists the
	// pack's patterns and then the convention's, or the convention's alone when it replaced them.
	Assignment *configpb.Assignment
	// Builtin is true for an assignment the default pack defines, whatever added its patterns.
	Builtin bool
	// FromConvention says, per pattern of Assignment.Match, whether the convention added it.
	FromConvention []bool
}

// AssignmentViews lists every assignment in effect under a convention's lexicon, the default pack's
// first, in the order the read applies them. A nil lexicon gives the default pack alone.
func AssignmentViews(over *configpb.NamingLexicon) []AssignmentView {
	merged := mergeLexicon(defaultLexicon(), over)
	var out []AssignmentView
	for _, pa := range defaultPack().GetAssign() {
		a := proto.Clone(pa).(*configpb.Assignment)
		v := AssignmentView{Assignment: a, Builtin: true}
		block := vocabBlock(merged.GetNet(), pa.GetName())
		if block == nil {
			v.FromConvention = make([]bool, len(a.GetMatch()))
			out = append(out, v)
			continue
		}
		a.Match, a.Exclude = append([]string{}, block.GetPatterns()...), append([]string{}, block.GetExclude()...)
		fromProject := len(vocabBlock(over.GetNet(), pa.GetName()).GetPatterns())
		builtin := len(a.Match) - fromProject
		for i := range a.Match {
			v.FromConvention = append(v.FromConvention, i >= builtin)
		}
		out = append(out, v)
	}
	for _, ua := range over.GetAssign() {
		a := proto.Clone(ua).(*configpb.Assignment)
		v := AssignmentView{Assignment: a, FromConvention: make([]bool, len(a.GetMatch()))}
		for i := range v.FromConvention {
			v.FromConvention[i] = true
		}
		out = append(out, v)
	}
	return out
}
