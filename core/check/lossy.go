package check

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// LostSelection declares what brings a net into a net rule's selection (agni issue 1981). Say a
// resistor's symbol does not resolve. A net held an IC input and the resistor's pin, and now holds
// the input alone. A rule that judges nets with an input and two pins stops stating it, and its
// verdict vanishes from the lossy read without a word. The read cannot say what the lost pins were,
// but the lost part keeps its class, and a resistor's pins are passive. So the gate restates a net a
// lost pin joined only when the rule's selection could have held there.
//
// A net qualifies through Roles or Classes, and it must then pass MinPins and Net. A rule with
// neither Roles nor Classes selects on the pin count and Net alone.
type LostSelection struct {
	// Roles are the pin directions the rule needs on a net, one of which a kept pin must carry, or a
	// lost part whose class could carry it. A passive or diode carries passive pins only, and any
	// other part may carry any direction.
	Roles []ir.PinDirection
	// Classes are the part classes whose pins bring a net in, such as a pull-up resistor or a
	// connector. A lost part of one of them qualifies the net.
	Classes []ComponentClass
	// MinPins is the fewest connections the rule needs on a net. The lost pins add at least one.
	MinPins int
	// Net is any further condition on the net as the lossy read has it, such as an I2C name. Nil
	// accepts every net.
	Net func(Model, *ir.Net) bool
	// KeptRoles says one of Roles must sit on a pin the read kept. A lost part whose class could carry
	// the role does not qualify the net then. A rule sets it when a lost pin of unknown direction
	// would bring in too many nets, as an IC's I/O pins would for an input rule.
	KeptRoles bool
	// Reach marks a rule that judges a net by what it reaches, such as a connector's path to a load.
	// A lost pin up to PinLossReachHops away can then bring the net in, so the candidates are the
	// nets the gate reaches rather than the nets a lost pin joined.
	Reach bool
	// MayHold says whether a lost pin could make Net accept a net it rejects, as a lost supply pin
	// could make a net with a bypass capacitor to ground read as a rail. A net it accepts is undecided
	// rather than out (agni issue 1984). Nil leaves every net Net rejects out, which is right for a
	// test on the net's own name, since a lost pin cannot change it.
	MayHold func(Model, *ir.Net) bool
}

// UndecidedRole is the context role on the gate's finding for a net the rule's selection may have
// held and the lossy read cannot confirm (agni issue 1984).
const UndecidedRole = "undecided"

// maxUndecided caps the nets the gate's finding lists as context, and maxUndecidedShown the names
// its message prints. The message still counts them all.
const (
	maxUndecided      = 50
	maxUndecidedShown = 5
)

// lostNets returns an inconclusive verdict for each net a lost pin joined that r's selection could
// have held and r's verdicts leave out (agni issue 1981). It applies to a rule whose subject is one
// net and that declares a LostSelection.
func (p *pinLoss) lostNets(m Model, r *Rule, vs []Verdict) []Verdict {
	sel := r.LostSelection
	if sel == nil || len(p.direct) == 0 || !netSubjects(r, vs) {
		return nil
	}
	candidates := p.direct
	if sel.Reach {
		candidates = p.nets
	}
	named := map[string]bool{}
	for _, v := range vs {
		named[v.Subjects[0].Ref] = true
	}
	var out []Verdict
	for _, n := range m.Nets() {
		name := n.GetName()
		// A net marked no-connect is open on purpose, so no lost pin was wired to it.
		if !candidates[name] || named[name] || DeliberatelyOpen(m, n) {
			continue
		}
		if len(n.GetConnections())+1 < sel.MinPins {
			continue
		}
		if !p.selects(m, sel, n) {
			continue
		}
		if sel.Net != nil && !sel.Net(m, n) {
			continue
		}
		out = append(out, p.inconclusive(Verdict{Subjects: []Entity{{Kind: KindNet, Ref: name, NetID: n.GetId()}}}))
	}
	return out
}

// undecided returns the nets a lost pin joined that r's selection may have held, and that the lossy
// read can neither restate nor rule out (agni issue 1984). A lost IC's pin could be an input or an
// output, and the read cannot tell which net it landed on, since the pin positions were in the lost
// symbol. Restating each such net as inconclusive would add verdicts on nets the rule never judges.
// So the gate names them on its finding instead, and their verdicts are not stated.
//
// A net is undecided when the selection holds once a lost part may carry any role, but not as
// declared, or when the net test rejects it and MayHold says a lost pin could change that. A net lostNets restates, or
// r's verdicts already name, is never undecided.
func (p *pinLoss) undecided(m Model, r *Rule, vs []Verdict) []string {
	sel := r.LostSelection
	if sel == nil || len(p.direct) == 0 || !netSubjects(r, vs) {
		return nil
	}
	candidates := p.direct
	if sel.Reach {
		candidates = p.nets
	}
	named := map[string]bool{}
	for _, v := range vs {
		named[v.Subjects[0].Ref] = true
	}
	anyRole := *sel
	anyRole.KeptRoles = false
	var out []string
	for _, n := range m.Nets() {
		name := n.GetName()
		if !candidates[name] || named[name] || DeliberatelyOpen(m, n) {
			continue
		}
		if len(n.GetConnections())+1 < sel.MinPins {
			continue
		}
		if !p.selects(m, &anyRole, n) {
			continue
		}
		passesNet := sel.Net == nil || sel.Net(m, n)
		if !passesNet && (sel.MayHold == nil || !sel.MayHold(m, n)) {
			continue
		}
		if passesNet && p.selects(m, sel, n) {
			continue // lostNets restates it
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// undecidedFinding is the gate's finding for r, naming nets as undecided context.
func (p *pinLoss) undecidedFinding(f Finding, nets []string) Finding {
	if len(nets) == 0 {
		return f
	}
	word, verb := "nets", "are"
	if len(nets) == 1 {
		word, verb = "net", "is"
	}
	shown := nets
	if len(shown) > maxUndecidedShown {
		shown = shown[:maxUndecidedShown]
	}
	names := strings.Join(shown, ", ")
	if more := len(nets) - len(shown); more > 0 {
		names += fmt.Sprintf(" and %d more", more)
	}
	f.Message += fmt.Sprintf("; %d %s a lost pin may have brought into this rule's selection %s not stated (%s), since the read cannot tell which pin landed where", len(nets), word, verb, names)
	for i, name := range nets {
		if i == maxUndecided {
			break
		}
		f.Context = append(f.Context, Ctx(Entity{Kind: KindNet, Ref: name}, UndecidedRole))
	}
	return f
}

// selects reports whether a net qualifies through sel's Roles or Classes, from a kept pin or a lost
// part. A part that draws no supply carries no role but passive, so its kept pin counts only there.
func (p *pinLoss) selects(m Model, sel *LostSelection, n *ir.Net) bool {
	if len(sel.Roles) == 0 && len(sel.Classes) == 0 {
		return true
	}
	for _, c := range n.GetConnections() {
		if DrawsNoSupply(m, c.GetComponentRef()) {
			continue
		}
		if slices.Contains(sel.Roles, ConnDir(m, c)) {
			return true
		}
	}
	for ref := range p.lost {
		if slices.Contains(sel.Classes, m.ComponentClass(ref)) {
			return true
		}
		if DrawsNoSupply(m, ref) {
			if slices.Contains(sel.Roles, ir.PinDirection_PIN_DIRECTION_PASSIVE) {
				return true
			}
			continue
		}
		if len(sel.Roles) > 0 && !sel.KeptRoles {
			return true
		}
	}
	return false
}

// netSubjects reports whether every verdict r states is about one net. A rule that declares a
// LostSelection selects nets, so one that stated no verdict this run still counts, since a lost part
// may be why it stated none.
func netSubjects(r *Rule, vs []Verdict) bool {
	switch {
	case len(r.SubjectShape) > 1:
		return false
	case len(r.SubjectShape) == 1 && r.SubjectShape[0] != KindNet:
		return false
	}
	for _, v := range vs {
		if len(v.Subjects) != 1 || v.Subjects[0].Kind != KindNet {
			return false
		}
	}
	return true
}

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
