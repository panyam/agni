package intent

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/panyam/agni/core/classify"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/internal/yamlpb"
	"gopkg.in/yaml.v3"
)

// A design's intent is a section of its descriptor (agni issue 824):
//
//	name: gateway
//	entry: gateway.edn
//	intent:
//	  modules:      [...]   # what the board must contain: a block by class or MPN, with an optional
//	                        # count, or a named block that must instantiate nets
//	  nets:         {...}   # facts about named nets: nominal voltage, peak current, protection,
//	                        # reset polarity, strap level, AC coupling, pull-up reach
//	  sequences:    [...]   # power-up order
//	  strap_groups: [...]   # several strap nets read as one number
//	  io_map:       [...]   # which net lands on which pin
//	  margin_factor: 1.25   # headroom over a declared peak, optional
//	  components:   {...}   # facts about named components: a connector's exposure
//
// Parse reads that shape whether it comes from a whole design.yaml or from a file holding only
// `name` and `intent:` (the --intent-path flag). The configpb.DesignIntent message defines the
// section's schema (CONSTRAINTS C26), and the YAML only spells it. So FromProto is the one place a
// declaration is validated, whether it arrived as a file or as a message. The six forms compile to
// the same rules as the nine earlier forms, under the same names, so a review checklist binding
// intent/voltage-domain-mismatch or intent/subsystem-<slug> is unaffected.

// designDoc is the part of a design descriptor Parse reads. The descriptor's other keys (entry,
// companions, symbols) are the project store's, so they are not decoded here.
type designDoc struct {
	Name   string    `yaml:"name"`
	Intent yaml.Node `yaml:"intent"`
}

// Parse reads a design's intent from its descriptor (or a file of the same shape) into a Declaration
// and validates it. The declaration takes the design's name. A malformed declaration fails at load,
// where the error can teach, rather than at run. Parse is WASM-clean (yaml only, no os); LoadFile adds
// the file read.
//
// Every form is checked for something it can evaluate. A module needs a class, an MPN or nets. A
// net needs at least one fact, and each fact needs a value its kind accepts. A sequence needs an
// order the netlist can be checked against. A strap group needs distinct nets that can encode its
// value. An io_map row needs a net, a device and a pin.
func Parse(b []byte) (Declaration, error) {
	name, in, err := parseSection(b)
	if err != nil {
		return Declaration{}, err
	}
	return FromProto(name, in)
}

// ParseProto reads the same shape Parse does and returns the section as its proto, validated. It
// serves a caller that sends intent as a VALUE rather than compiling it, such as the CLI's
// --intent-path. That declaration travels with the request, so the model sees the declaration as
// well as the catalog (agni issue 831).
func ParseProto(b []byte) (*configpb.DesignIntent, error) {
	name, in, err := parseSection(b)
	if err != nil {
		return nil, err
	}
	if _, err := FromProto(name, in); err != nil {
		return nil, err
	}
	return in, nil
}

// parseSection binds a descriptor-shaped document's intent section, with the document's name.
func parseSection(b []byte) (string, *configpb.DesignIntent, error) {
	var doc designDoc
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return "", nil, fmt.Errorf("intent: invalid YAML: %w", err)
	}
	if strings.TrimSpace(doc.Name) == "" {
		return "", nil, fmt.Errorf("intent: missing required field \"name\"")
	}
	if doc.Intent.Kind == 0 {
		return "", nil, fmt.Errorf("intent %q: has no \"intent:\" section", doc.Name)
	}
	in, err := DecodeSection(&doc.Intent)
	if err != nil {
		return "", nil, fmt.Errorf("intent %q: %w", doc.Name, err)
	}
	return doc.Name, in, nil
}

// DecodeSection binds a descriptor's intent section to its proto. It checks SHAPE only (keys and
// types). FromProto validates the declarations, so a store can read a descriptor without compiling
// rules from it.
func DecodeSection(n *yaml.Node) (*configpb.DesignIntent, error) {
	in := &configpb.DesignIntent{}
	// A misspelled key is an error naming its line, not a fact that silently declares nothing.
	if err := yamlpb.Decode(n, in); err != nil {
		return nil, err
	}
	return in, nil
}

// FromProto validates a design's declared intent and compiles it into the Declaration the rules
// read, under the design's name. It is the whole of validation, so a DesignIntent that arrived on the
// wire is held to exactly what a file is. A declaration stating nothing is an error, because a design
// that declares intent and checks nothing would read as covered.
func FromProto(name string, in *configpb.DesignIntent) (Declaration, error) {
	if len(in.GetModules()) == 0 && len(in.GetNets()) == 0 && len(in.GetSequences()) == 0 && len(in.GetStrapGroups()) == 0 && len(in.GetIoMap()) == 0 && len(in.GetComponents()) == 0 {
		return Declaration{}, fmt.Errorf("intent %q: declares no modules, nets, sequences, strap_groups, io_map or components", name)
	}
	d := Declaration{Name: name}
	if err := buildModules(name, in.GetModules(), &d); err != nil {
		return Declaration{}, err
	}
	if err := buildNets(name, in.GetNets(), &d); err != nil {
		return Declaration{}, err
	}
	if err := buildStrapGroups(name, in.GetStrapGroups(), &d); err != nil {
		return Declaration{}, err
	}
	seqSlugs := map[string]string{} // slug -> first name, to reject a rule-name collision
	for i, s := range in.GetSequences() {
		seq, err := parseSequence(name, i, s, seqSlugs)
		if err != nil {
			return Declaration{}, err
		}
		d.Sequences = append(d.Sequences, seq)
	}
	// margin_factor is optional and has no default (see Declaration.MarginFactor). Omitted, the margin
	// rule is never compiled. Declared, it must ask for headroom. A factor of 1 restates the capacity
	// rule, and anything below 1 asks for a supply SMALLER than the budget. Both are author errors.
	// They are caught here, so no second rule duplicates or inverts the first.
	mf := in.GetMarginFactor()
	if mf != 0 && mf <= 1 {
		return Declaration{}, fmt.Errorf("intent %q: \"margin_factor\" must be greater than 1 (got %g); omit it to leave the margin rule uncompiled", name, mf)
	}
	if mf != 0 && len(d.RailBudgets) == 0 {
		return Declaration{}, fmt.Errorf("intent %q: \"margin_factor\" is declared with no net declaring a \"peak\", so nothing applies it", name)
	}
	d.MarginFactor = mf
	for i, a := range in.GetIoMap() {
		asg, err := parseIOAssignment(name, i, a)
		if err != nil {
			return Declaration{}, err
		}
		d.IOMap = append(d.IOMap, asg)
	}
	exps, err := buildExposures(name, in.GetComponents())
	if err != nil {
		return Declaration{}, err
	}
	d.Exposures = exps
	return d, nil
}

// buildExposures reads the components section into Exposures sorted by ref-des, since a map has no
// order and findings must be stable. A component entry has to declare an exposure, because an empty
// entry would read as a declaration that took effect.
func buildExposures(name string, cs map[string]*configpb.ComponentIntent) ([]Exposure, error) {
	refs := make([]string, 0, len(cs))
	for ref := range cs {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	out := make([]Exposure, 0, len(refs))
	for _, ref := range refs {
		if strings.TrimSpace(ref) == "" {
			return nil, fmt.Errorf("intent %q: a component is declared with an empty ref-des", name)
		}
		e := cs[ref].GetExposure()
		switch e {
		case ExposureInternal, ExposureExternal:
		case "":
			return nil, fmt.Errorf("intent %q: component %q declares nothing; give it an exposure (internal or external)", name, ref)
		default:
			return nil, fmt.Errorf("intent %q: component %q: exposure must be internal or external, not %q", name, ref, e)
		}
		out = append(out, Exposure{Ref: ref, Exposure: e})
	}
	return out, nil
}

// buildModules splits the modules list into its two shapes. One is a module checked by class or
// MPN, with an optional count. The other is a named block whose nets must exist (a subsystem). A
// subsystem may also give a class or MPN, and then a component matching it must be present too.
func buildModules(name string, ms []*configpb.IntentModule, d *Declaration) error {
	slugs := map[string]string{} // slug -> first name, to reject a rule-name collision
	for i, m := range ms {
		if strings.TrimSpace(m.GetName()) == "" {
			return fmt.Errorf("intent %q: module #%d is missing its \"name\"", name, i+1)
		}
		hasPart := strings.TrimSpace(m.GetClass()) != "" || strings.TrimSpace(m.GetMpn()) != ""
		if len(m.GetNets()) == 0 {
			if !hasPart {
				return fmt.Errorf("intent %q: module %q needs a \"class\", an \"mpn\" or \"nets\"", name, m.GetName())
			}
			if m.GetCount() < 0 {
				return fmt.Errorf("intent %q: module %q has a negative \"count\" %d", name, m.GetName(), m.GetCount())
			}
			d.Modules = append(d.Modules, Module{Name: m.GetName(), Class: m.GetClass(), MPN: m.GetMpn(), Count: int(m.GetCount())})
			continue
		}
		// A block with nets is checked as a whole (one rule, intent/subsystem-<slug>), so a count on it
		// would compile to nothing.
		if m.GetCount() != 0 {
			return fmt.Errorf("intent %q: module %q declares nets and a \"count\"; a block with nets is checked as one block, so declare the count on a module of its own", name, m.GetName())
		}
		sl := slug(m.GetName())
		if sl == "" {
			return fmt.Errorf("intent %q: module name %q has no alphanumeric characters to form a rule name", name, m.GetName())
		}
		if first, dup := slugs[sl]; dup {
			return fmt.Errorf("intent %q: modules %q and %q slugify to the same rule name %q", name, first, m.GetName(), "intent/subsystem-"+sl)
		}
		slugs[sl] = m.GetName()
		sub := Subsystem{Name: m.GetName(), Nets: m.GetNets()}
		if hasPart {
			sub.Source = &Module{Name: m.GetName() + " source", Class: m.GetClass(), MPN: m.GetMpn()}
		}
		d.Subsystems = append(d.Subsystems, sub)
	}
	return nil
}

// buildNets converts the per-net facts into the declaration's per-kind lists. Nets are taken in name
// order, so a declaration compiles the same way however the YAML map is written. Rails sharing a
// nominal voltage and a domain label form one voltage domain; without a label the domain is named by
// its voltage ("3.3V").
func buildNets(name string, nets map[string]*configpb.NetIntent, d *Declaration) error {
	names := make([]string, 0, len(nets))
	for n := range nets {
		names = append(names, n)
	}
	sort.Strings(names)
	domains := map[string]int{} // domain name -> index in d.VoltageDomains
	for _, net := range names {
		nd := nets[net]
		if strings.TrimSpace(net) == "" {
			return fmt.Errorf("intent %q: a net under \"nets\" has an empty name", name)
		}
		declared := false
		if sel := nd.GetSelect(); sel != nil {
			if err := checkSelectorRow(name, net, nd); err != nil {
				return err
			}
			if d.Selectors == nil {
				d.Selectors = map[string]string{}
			}
			d.Selectors[net] = sel.GetPin()
		}
		if err := checkVoltageRange(name, net, nd); err != nil {
			return err
		}
		if nd.Min != nil || nd.Max != nil {
			declared = true
		}
		if r, ok := voltageRange(nd); ok {
			if d.VoltageRanges == nil {
				d.VoltageRanges = map[string]VoltageRange{}
			}
			d.VoltageRanges[net] = r
		}
		if nd.Nominal != nil {
			declared = true
			if *nd.Nominal <= 0 {
				return fmt.Errorf("intent %q: net %q needs a positive \"nominal\" voltage (got %g)", name, net, *nd.Nominal)
			}
			dom := strings.TrimSpace(nd.GetDomain())
			if dom == "" {
				dom = fmt.Sprintf("%gV", *nd.Nominal)
			}
			if i, ok := domains[dom]; ok {
				if d.VoltageDomains[i].Nominal != *nd.Nominal {
					return fmt.Errorf("intent %q: domain %q is declared at %gV and at %gV (net %q)", name, dom, d.VoltageDomains[i].Nominal, *nd.Nominal, net)
				}
				d.VoltageDomains[i].Rails = append(d.VoltageDomains[i].Rails, net)
			} else {
				domains[dom] = len(d.VoltageDomains)
				d.VoltageDomains = append(d.VoltageDomains, VoltageDomain{Name: dom, Nominal: *nd.Nominal, Rails: []string{net}})
			}
		} else if strings.TrimSpace(nd.GetDomain()) != "" {
			return fmt.Errorf("intent %q: net %q names a \"domain\" with no \"nominal\" voltage", name, net)
		}
		if nd.Peak != nil {
			declared = true
			// A zero or negative peak is satisfied by every supply, so it would be a declaration that
			// can only ever pass. Rejecting it at load is the same discipline the value checks use.
			if *nd.Peak <= 0 {
				return fmt.Errorf("intent %q: net %q needs a positive \"peak\" current in amps (got %g)", name, net, *nd.Peak)
			}
			d.RailBudgets = append(d.RailBudgets, RailBudget{Rail: net, Peak: *nd.Peak})
		}
		seenKind := map[string]bool{}
		for _, k := range nd.GetProtect() {
			declared = true
			if k != ProtectionOVP && k != ProtectionDischarge {
				return fmt.Errorf("intent %q: net %q has protection %q (want %q or %q)", name, net, k, ProtectionOVP, ProtectionDischarge)
			}
			if seenKind[k] {
				return fmt.Errorf("intent %q: net %q lists protection %q twice", name, net, k)
			}
			seenKind[k] = true
			d.Protections = append(d.Protections, Protection{Rail: net, Kind: k})
		}
		// reset and strap are assertions about a level, so an omitted or misspelled level is a load
		// error rather than a rule that silently never fires.
		if nd.GetReset_() != "" {
			declared = true
			if nd.GetReset_() != "low" && nd.GetReset_() != "high" {
				return fmt.Errorf("intent %q: net %q has reset %q (want \"low\" or \"high\")", name, net, nd.GetReset_())
			}
			d.NetProperties = append(d.NetProperties, NetProperty{Net: net, Property: PropResetPolarity, Value: nd.GetReset_()})
		}
		if nd.GetStrap() != "" {
			declared = true
			if nd.GetStrap() != "low" && nd.GetStrap() != "high" {
				return fmt.Errorf("intent %q: net %q has strap %q (want \"low\" or \"high\")", name, net, nd.GetStrap())
			}
			if nd.GetMinOhms() < 0 || nd.GetMaxOhms() < 0 {
				return fmt.Errorf("intent %q: net %q has a negative resistance bound (min_ohms %g, max_ohms %g)", name, net, nd.GetMinOhms(), nd.GetMaxOhms())
			}
			if nd.GetMinOhms() > 0 && nd.GetMaxOhms() > 0 && nd.GetMinOhms() > nd.GetMaxOhms() {
				return fmt.Errorf("intent %q: net %q has min_ohms %g above max_ohms %g, a band nothing can satisfy", name, net, nd.GetMinOhms(), nd.GetMaxOhms())
			}
			d.NetProperties = append(d.NetProperties, NetProperty{Net: net, Property: PropStrap, Value: nd.GetStrap(), MinOhms: nd.GetMinOhms(), MaxOhms: nd.GetMaxOhms()})
		} else if nd.GetMinOhms() != 0 || nd.GetMaxOhms() != 0 {
			// A band with no strap has no resistance to bound, and would compile to a check that can
			// never run, a declaration meaning nothing. Reject it rather than let it pass at review.
			return fmt.Errorf("intent %q: net %q declares min_ohms/max_ohms with no \"strap\"", name, net)
		}
		if nd.GetAcCoupled() {
			declared = true
			d.NetProperties = append(d.NetProperties, NetProperty{Net: net, Property: PropACCoupled})
		}
		// A reach of zero is the default, so only a nonzero one is a declaration. A negative reach
		// would let the walk cross nothing and fail a bus with a pull-up wired straight to its rail.
		if h := nd.GetPullUpReachHops(); h != 0 {
			declared = true
			if h < 0 {
				return fmt.Errorf("intent %q: net %q needs a positive \"pull_up_reach_hops\" (got %d); omit it to keep the default of 3", name, net, h)
			}
			d.PullUpReach = append(d.PullUpReach, PullUpReach{Net: net, Hops: int(h)})
		}
		if !declared {
			return fmt.Errorf("intent %q: net %q declares nothing (nominal, peak, protect, reset, strap, ac_coupled or pull_up_reach_hops)", name, net)
		}
	}
	return nil
}

// checkSelectorRow holds a row keyed by a selector to what reads it today: a pin selector of the
// form REF.PIN, and a nominal or a domain (agni 2416). The rules for budgets, protections, levels and
// pull-up reach still find their net by the row's key, which a selector row spends on a label.
func checkSelectorRow(name, key string, nd *configpb.NetIntent) error {
	ref, pin, ok := strings.Cut(nd.GetSelect().GetPin(), ".")
	if !ok || ref == "" || pin == "" {
		return fmt.Errorf("intent %q: net %q selects pin %q; write it as REF.PIN, such as U4.VDDIO", name, key, nd.GetSelect().GetPin())
	}
	if nd.Peak != nil || len(nd.GetProtect()) > 0 || nd.GetReset_() != "" || nd.GetStrap() != "" || nd.GetAcCoupled() || nd.GetPullUpReachHops() != 0 {
		return fmt.Errorf("intent %q: net %q has a selector, and a selector row declares only nominal and domain today (agni 2416)", name, key)
	}
	return nil
}

// buildStrapGroups validates and converts the strap groups.
func buildStrapGroups(name string, gs []*configpb.StrapGroup, d *Declaration) error {
	groupSlugs := map[string]string{}
	for i, g := range gs {
		if strings.TrimSpace(g.GetName()) == "" {
			return fmt.Errorf("intent %q: strap_group #%d is missing its \"name\"", name, i+1)
		}
		if len(g.GetNets()) == 0 {
			return fmt.Errorf("intent %q: strap_group %q lists no \"nets\"; a group with no bits encodes nothing to check", name, g.GetName())
		}
		// The declared value has to be representable in the bits declared, or the group can never
		// encode it and the rule would fail on every design including a correct one. That is an
		// authoring error, so it is rejected here rather than reported as a design finding.
		if max := 1<<len(g.GetNets()) - 1; g.GetValue() < 0 || int(g.GetValue()) > max {
			return fmt.Errorf("intent %q: strap_group %q declares value %d, which %d net(s) cannot encode (range 0..%d)", name, g.GetName(), g.GetValue(), len(g.GetNets()), max)
		}
		if g.GetDefault() != "" && g.GetDefault() != "low" && g.GetDefault() != "high" {
			return fmt.Errorf("intent %q: strap_group %q has default %q (want \"low\", \"high\", or omitted)", name, g.GetName(), g.GetDefault())
		}
		seenNet := map[string]bool{}
		for _, n := range g.GetNets() {
			if seenNet[n] {
				return fmt.Errorf("intent %q: strap_group %q lists net %q twice; one net cannot be two bits of the same number", name, g.GetName(), n)
			}
			seenNet[n] = true
		}
		sl := slug(g.GetName())
		if sl == "" {
			return fmt.Errorf("intent %q: strap_group name %q has no alphanumeric characters to form a rule name", name, g.GetName())
		}
		if first, dup := groupSlugs[sl]; dup {
			return fmt.Errorf("intent %q: strap_groups %q and %q slugify to the same rule name %q", name, first, g.GetName(), "intent/strap-group-"+sl)
		}
		groupSlugs[sl] = g.GetName()
		d.StrapGroups = append(d.StrapGroups, StrapGroup{
			Name: g.GetName(), Device: g.GetDevice(), Nets: g.GetNets(), Value: int(g.GetValue()), Bus: g.GetBus(), Default: g.GetDefault(),
		})
	}
	return nil
}

// parseIOAssignment validates one declared pin-map row.
//
// The three required fields are required because a row missing any of them states nothing checkable.
// Without a net there is no assignment, without a device there is nothing to look the pin up on, and
// without a pin the row is a net-presence claim that io-map-net-absent already makes for every row.
//
// A far end must be COMPLETE or absent. Without this check, a `to` naming a device and no pin would
// reach the rule as a half-question, and the rule would have to invent a reading of it. Rejecting
// it at load is the same discipline the rail-budget and strap-group checks above use.
func parseIOAssignment(declName string, i int, a *configpb.PinAssignment) (IOAssignment, error) {
	row := fmt.Sprintf("io_map #%d", i+1)
	if strings.TrimSpace(a.GetNet()) == "" {
		return IOAssignment{}, fmt.Errorf("intent %q: %s is missing its \"net\"", declName, row)
	}
	row = fmt.Sprintf("io_map row for net %q", a.GetNet())
	if strings.TrimSpace(a.GetDevice()) == "" {
		return IOAssignment{}, fmt.Errorf("intent %q: %s is missing its \"device\"", declName, row)
	}
	if strings.TrimSpace(a.GetPin()) == "" {
		return IOAssignment{}, fmt.Errorf("intent %q: %s is missing its \"pin\"", declName, row)
	}
	asg := IOAssignment{
		Net: strings.TrimSpace(a.GetNet()), Device: strings.TrimSpace(a.GetDevice()),
		Pin: strings.TrimSpace(a.GetPin()), Function: strings.TrimSpace(a.GetFunction()),
	}
	if to := a.GetTo(); to != nil {
		if strings.TrimSpace(to.GetDevice()) == "" || strings.TrimSpace(to.GetPin()) == "" {
			return IOAssignment{}, fmt.Errorf("intent %q: %s declares a \"to\" with %s; a far end needs both a device and a pin",
				declName, row, missingHalf(to))
		}
		asg.To = &IOEndpoint{Device: strings.TrimSpace(to.GetDevice()), Pin: strings.TrimSpace(to.GetPin())}
	}
	return asg, nil
}

func missingHalf(e *configpb.PinEndpoint) string {
	switch {
	case strings.TrimSpace(e.GetDevice()) == "" && strings.TrimSpace(e.GetPin()) == "":
		return "neither a device nor a pin"
	case strings.TrimSpace(e.GetDevice()) == "":
		return "no device"
	default:
		return "no pin"
	}
}

// parseSequence validates one declared sequence and converts it. It is split out of Parse because
// it holds this file's one check of EVALUABILITY rather than shape. A sequence with no adjacent
// good/enable pair compiles to a rule with nothing to judge, and a rule that can only ever pass is
// author error. It is caught at load (WS3-099), where the message can teach, rather than at run as
// a verdict nobody can trace back to the declaration.
//
// The error has to teach here more than elsewhere. The case it rejects is a real and correct board,
// whose rail order is set in a PMIC's configuration or in firmware. An error that says so stops an
// author from inventing net names to satisfy the schema.
func parseSequence(declName string, i int, s *configpb.PowerSequence, slugs map[string]string) (Sequence, error) {
	if strings.TrimSpace(s.GetName()) == "" {
		return Sequence{}, fmt.Errorf("intent %q: sequence #%d is missing its \"name\"", declName, i+1)
	}
	if s.GetRelation() != SequenceEnableGated {
		return Sequence{}, fmt.Errorf("intent %q: sequence %q has relation %q (want %q, the only ordering a netlist evidences)", declName, s.GetName(), s.GetRelation(), SequenceEnableGated)
	}
	sl := slug(s.GetName())
	if sl == "" {
		return Sequence{}, fmt.Errorf("intent %q: sequence name %q has no alphanumeric characters to form a rule name", declName, s.GetName())
	}
	if first, dup := slugs[sl]; dup {
		return Sequence{}, fmt.Errorf("intent %q: sequences %q and %q slugify to the same rule name %q", declName, first, s.GetName(), "intent/sequence-"+sl)
	}
	slugs[sl] = s.GetName()
	if len(s.GetOrder()) < 2 {
		return Sequence{}, fmt.Errorf("intent %q: sequence %q needs at least two stages in \"order\" (an order of one has nothing to come before)", declName, s.GetName())
	}
	seq := Sequence{Name: s.GetName(), Relation: s.GetRelation()}
	rails := map[string]bool{}
	for j, st := range s.GetOrder() {
		if strings.TrimSpace(st.GetRail()) == "" {
			return Sequence{}, fmt.Errorf("intent %q: sequence %q stage #%d is missing its \"rail\"", declName, s.GetName(), j+1)
		}
		if rails[st.GetRail()] {
			return Sequence{}, fmt.Errorf("intent %q: sequence %q lists rail %q twice, so its position in the order is ambiguous", declName, s.GetName(), st.GetRail())
		}
		rails[st.GetRail()] = true
		seq.Order = append(seq.Order, SequenceStage{Rail: st.GetRail(), Good: st.GetGood(), Enable: st.GetEnable()})
	}
	if !hasGatingPair(seq) {
		return Sequence{}, fmt.Errorf("intent %q: sequence %q declares no adjacent \"good\" -> \"enable\" pair, so nothing in the netlist can be checked against it. "+
			"A rail order enforced inside a PMIC or by firmware leaves no trace in a netlist; record it as a review note rather than as a sequence", declName, s.GetName())
	}
	return seq, nil
}

// hasGatingPair reports whether any adjacent pair of stages supplies both handles of the
// enable-gated relation. It is the compiles-to-something test, and Compile uses the same predicate,
// so a sequence that loads always yields a rule with at least one link to judge.
func hasGatingPair(s Sequence) bool {
	for i := 0; i+1 < len(s.Order); i++ {
		if s.Order[i].Good != "" && s.Order[i+1].Enable != "" {
			return true
		}
	}
	return false
}

// Load reads a YAML intent declaration from r and parses+validates it (Parse). It is the io.Reader
// entry point; LoadFile wraps it with the os file read for the --intent-path flag.
func Load(r io.Reader) (Declaration, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return Declaration{}, err
	}
	return Parse(b)
}

// checkVoltageRange checks a row's min, max and tolerance (agni 2413). A tolerance widens a nominal,
// so it needs one and takes no bounds beside it. Bounds are positive volts, and min is at most max.
func checkVoltageRange(name, net string, nd *configpb.NetIntent) error {
	if nd.Tolerance != nil {
		switch t := nd.GetTolerance(); {
		case nd.Nominal == nil:
			return fmt.Errorf("intent %q: net %q gives a tolerance with no nominal to widen", name, net)
		case nd.Min != nil || nd.Max != nil:
			return fmt.Errorf("intent %q: net %q gives a tolerance and min or max; give one or the other", name, net)
		case t < 0 || t >= 1:
			return fmt.Errorf("intent %q: net %q's tolerance %g is not a fraction from 0 up to 1", name, net, t)
		}
	}
	for _, b := range []struct {
		field string
		v     *float64
	}{{"min", nd.Min}, {"max", nd.Max}} {
		if b.v != nil && *b.v <= 0 {
			return fmt.Errorf("intent %q: net %q needs a positive %q voltage (got %g)", name, net, b.field, *b.v)
		}
	}
	if nd.Min != nil && nd.Max != nil && nd.GetMin() > nd.GetMax() {
		return fmt.Errorf("intent %q: net %q's min %g is above its max %g", name, net, nd.GetMin(), nd.GetMax())
	}
	return nil
}

// voltageRange is a row's declared range: its bounds, or its nominal widened by its tolerance.
func voltageRange(nd *configpb.NetIntent) (VoltageRange, bool) {
	if nd.Tolerance != nil && nd.Nominal != nil {
		lo, hi := classify.WidenBy(nd.GetNominal(), nd.GetTolerance())
		return VoltageRange{Min: &lo, Max: &hi}, true
	}
	if nd.Min != nil || nd.Max != nil {
		return VoltageRange{Min: nd.Min, Max: nd.Max}, true
	}
	return VoltageRange{}, false
}
