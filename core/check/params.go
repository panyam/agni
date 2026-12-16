package check

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// The params tier of the Model (WS10-003) joins design components to seeded datasheet PartSpecs
// (agni.v1.param). Rules read the joined spec through the Model, never the raw set. A model built
// without a provider yields nil for every component, so datasheet-backed rules skip rather than
// false-pass. Catalog-level gating is Available's "param" read-prefix rule.
//
// The join key is part identity, the ir.BomLine MPN (matched by ref_des) when the design carries a
// BOM, else the component's mpn field. MPN matching is case-insensitive and nothing fuzzier
// (param.ParamSet.Lookup).

// WithParamProvider attaches the params tier. specs is any param.ParamProvider, so a directory-loaded
// ParamSet, an in-memory mock or a datasheet service all plug in without touching the model or any
// rule; the model only ever calls Lookup on it. A nil provider is the same as omitting the option.
//
// The PROVIDER is optional, and the join key is not. Every model builds the MPN map, because a part
// number is a fact about the design (agni issue 748). The map used to exist only on the params
// constructor, so a model built the other way answered component.mpn with nothing on a design where
// every component carried one (agni issue 757).
func WithParamProvider(specs param.ParamProvider) ModelOption {
	return func(m *irModel) { m.specs = specs }
}

// buildMPN fills the design-side join key, as PartNumbers reads it, and the maker named beside it.
func (m *irModel) buildMPN() {
	m.mpn = PartNumbers(m.d)
	m.maker = PartMakers(m.d)
	m.cellMPN = m.cellNumbers()
}

// cellNumbers maps each placement to the part number its library cell states for itself, read the
// way StampMPN reads a part type's (classify.Lexicon.PartMPN). A placement whose cell states none is
// absent (agni issue 2584).
func (m *irModel) cellNumbers() map[string]string {
	out := map[string]string{}
	index := classify.PartIndex(m.d)
	lex := m.lexicon()
	for _, c := range m.d.GetComponents() {
		if v := lex.PartMPN(classify.FirstPart(index, c)); v != "" && c.GetRefDes() != "" {
			out[c.GetRefDes()] = v
		}
	}
	return out
}

// Unnumbered lists the designators of the placements PartNumbers has no part number for, in
// designator order, so R2 comes before R10 (agni issue 2503). No datasheet entry joins to them, so no
// rule that needs a rating judges them.
func Unnumbered(d *ir.Design) []string {
	numbered := PartNumbers(d)
	var out []string
	for _, c := range d.GetComponents() {
		if _, ok := numbered[c.GetRefDes()]; !ok && c.GetRefDes() != "" {
			out = append(out, c.GetRefDes())
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return refDesLess(out[i], out[j]) })
	return out
}

// refDesLess orders designators by their letters, then by the number after them, then as text.
func refDesLess(a, b string) bool {
	pa, na := splitRefDes(a)
	pb, nb := splitRefDes(b)
	if pa != pb {
		return pa < pb
	}
	if na != nb {
		return na < nb
	}
	return a < b
}

// splitRefDes splits a designator into its leading letters and the number after them, -1 for none.
func splitRefDes(r string) (string, int) {
	i := strings.IndexFunc(r, func(c rune) bool { return c >= '0' && c <= '9' })
	if i < 0 {
		return r, -1
	}
	j := i
	for j < len(r) && r[j] >= '0' && r[j] <= '9' {
		j++
	}
	n, err := strconv.Atoi(r[i:j])
	if err != nil {
		return r, -1
	}
	return r[:i], n
}

// PartNumbers maps each ref_des to the part number the datasheet tier joins on: the BOM line's MPN
// where a BOM covers the ref_des, or its approved part's first source when the line names only the
// team's own number, else the component's own mpn. A ref_des with neither is absent. A
// model's ComponentMPN answers from it, and a server prefetches its corpus from it, so a part whose
// number comes only from a BOM is fetched as well as joined (agni issue 2524).
func PartNumbers(d *ir.Design) map[string]string {
	out := map[string]string{}
	approved := map[string]string{}
	for _, ap := range d.GetApprovedParts() {
		if len(ap.GetSources()) > 0 {
			approved[param.MPNKey(ap.GetPartNumber())] = ap.GetSources()[0].GetMpn()
		}
	}
	for _, line := range d.GetBom() {
		mpn := line.GetMpn()
		// A line naming only the team's own number takes its approved part's first source, so the part
		// is numbered and judged against each source (agni issue 2503).
		if mpn == "" && line.GetPartNumber() != "" {
			mpn = approved[param.MPNKey(line.GetPartNumber())]
		}
		if mpn == "" {
			continue
		}
		for _, ref := range line.GetRefDes() {
			out[ref] = mpn
		}
	}
	for _, c := range d.GetComponents() {
		if _, ok := out[c.GetRefDes()]; ok {
			continue
		}
		if v := c.GetMpn(); v != "" {
			out[c.GetRefDes()] = v
		}
	}
	return out
}

// attachParams runs the two passes that need a provider, the datasheet class tier and the datasheet
// net roles. Both are additive, so a model with no provider classifies exactly as before.
func (m *irModel) attachParams() {
	if m.specs == nil {
		return
	}
	m.stampClassesFromParams()
	m.enrichRolesFromParams()
	// Both passes above change the evidence the properties project, so stamp them again (agni 2411).
	m.lexicon().StampProperties(m.d)
	m.stampOutputVolts()
	m.stampPinClaims()
}

// pinFunctionTokens is the role a datasheet pin claim states for each pin function.
var pinFunctionTokens = map[parampb.PinFunction]string{
	parampb.PinFunction_PIN_FUNCTION_POWER_INPUT:   "power_in",
	parampb.PinFunction_PIN_FUNCTION_POWER_OUTPUT:  "power_out",
	parampb.PinFunction_PIN_FUNCTION_GROUND:        "ground",
	parampb.PinFunction_PIN_FUNCTION_INPUT:         "input",
	parampb.PinFunction_PIN_FUNCTION_OUTPUT:        "output",
	parampb.PinFunction_PIN_FUNCTION_BIDIRECTIONAL: "bidirectional",
	parampb.PinFunction_PIN_FUNCTION_PASSIVE:       "passive",
	parampb.PinFunction_PIN_FUNCTION_NO_CONNECT:    "no_connect",
}

// stampPinClaims puts a seeded part's pin table on each placed pin as datasheet claims: role from
// the pin's function, and interface, signal and channel where the table states them (agni 2417).
// A pin's facts belong to the part type, so every instance gets the same claims, each citing the
// table's page. A dual CAN transceiver's TXD1 and CANH1 both carry channel 1, so a reader pairs each
// channel's logic pins with its cable pins.
func (m *irModel) stampPinClaims() {
	pins := m.datasheetPins()
	if len(pins) == 0 {
		return
	}
	for _, c := range m.d.GetComponents() {
		spec := m.PartSpec(c.RefDes)
		if spec == nil {
			continue
		}
		producer := classify.ProducerDatasheet + m.ComponentMPN(c.RefDes)
		for _, pin := range m.Pins() {
			if pin.Component.RefDes != c.RefDes {
				continue
			}
			sp := pins[c.RefDes+"\x00"+pin.Designator]
			if sp == nil {
				continue
			}
			src := &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET, Origin: classify.OriginDatasheet,
				Producer: producer, Rule: fmt.Sprintf("%s's pin table lists %s, per %s", m.ComponentMPN(c.RefDes), sp.GetName(), PinCitation(spec, sp))}
			var props []*ir.Property
			add := func(key, value string) {
				if value != "" {
					props = append(props, &ir.Property{Key: key, Value: value, Source: src})
				}
			}
			add(classify.PropRole, pinFunctionTokens[sp.GetFunction()])
			add(classify.PropInterface, sp.GetInterface())
			add(classify.PropSignal, sp.GetSignal())
			if ch := sp.GetChannel(); ch > 0 {
				v := float64(ch)
				props = append(props, &ir.Property{Key: classify.PropChannel, Value: strconv.Itoa(int(ch)), Num: &v, Source: src})
			}
			if len(props) > 0 {
				appendPinProperties(c, pin.Designator, props)
			}
		}
	}
}

// appendPinProperties adds claims to one pin of a component, keeping the pins in designator order.
func appendPinProperties(c *ir.Component, designator string, props []*ir.Property) {
	for _, pp := range c.PinProperties {
		if pp.GetDesignator() == designator {
			pp.Properties = append(pp.Properties, props...)
			return
		}
	}
	c.PinProperties = append(c.PinProperties, &ir.PinProperties{Designator: designator, Properties: props})
	sort.Slice(c.PinProperties, func(i, j int) bool { return c.PinProperties[i].GetDesignator() < c.PinProperties[j].GetDesignator() })
}

// stampOutputVolts adds a datasheet volts claim to each net a seeded part drives from a pin its pin
// table calls a power output, such as an LDO's VOUT (agni 2418). The claim is the part's output row
// as a range, so a name that says 1.8 V on a 3.0 V regulator's output disagrees with it, and the
// volts-agreement rule reports that.
//
// A part with several output rows gives no claim, since nothing says which row belongs to which
// output pin. A switching regulator drives its output through an inductor from a SW pin, and its pin
// table often names no power output, so stampSwitcherOutputVolts finds that net (agni 2462).
func (m *irModel) stampOutputVolts() {
	claimed := map[string]bool{}
	fn := m.datasheetPinFunctions()
	for _, n := range m.d.GetNets() {
		seen := map[string]bool{}
		for _, c := range n.GetConnections() {
			ref, pin := c.GetComponentRef(), c.GetPinRef()
			if fn[ref+"\x00"+pin] != parampb.PinFunction_PIN_FUNCTION_POWER_OUTPUT || seen[ref] {
				continue
			}
			spec := m.PartSpec(ref)
			rows := OutputVoltageLimits(spec)
			if len(rows) != 1 || !statesAnOutput(rows[0]) {
				continue
			}
			seen[ref] = true
			claimed[ref] = true
			n.Properties = append(n.Properties, outputVoltsClaim(ref, pin, m.ComponentMPN(ref), spec, rows[0]))
		}
	}
	m.stampSwitcherOutputVolts(claimed)
}

// stampSwitcherOutputVolts adds a datasheet volts claim to the output of each seeded switching
// regulator that no power-output pin claimed. The part's switch pin, named from the lexicon's
// switching vocabulary, drives one side of a two-pin inductor. The inductor's other side is the
// output when the same part's feedback pin sits on it, or one resistor away from it, as through a
// divider. A boost's inductor reaches its input instead, and its feedback reads the output past a
// diode, so the input gets no claim. The switch node carries a square wave and gets none either.
func (m *irModel) stampSwitcherOutputVolts(claimed map[string]bool) {
	pinsOf := map[string][]string{}
	for _, p := range m.Pins() {
		pinsOf[p.Component.RefDes] = append(pinsOf[p.Component.RefDes], p.Designator)
	}
	nets := map[string]*ir.Net{}
	for _, n := range m.d.GetNets() {
		nets[n.GetName()] = n
	}
	// farSide is the net on a two-pin part's other pin, or "" when the part is not two-pin.
	farSide := func(ref, net string) string {
		pins := pinsOf[ref]
		if len(pins) != 2 {
			return ""
		}
		for _, pin := range pins {
			if on := m.PinNetName(ref, pin); on != net {
				return on
			}
		}
		return ""
	}
	for _, c := range m.d.GetComponents() {
		ref := c.GetRefDes()
		spec := m.PartSpec(ref)
		if spec == nil || claimed[ref] {
			continue
		}
		rows := OutputVoltageLimits(spec)
		if len(rows) != 1 || !statesAnOutput(rows[0]) {
			continue
		}
		var sw []string
		fb := map[string]bool{}
		for _, pin := range pinsOf[ref] {
			name, net := m.PinName(ref, pin), m.PinNetName(ref, pin)
			if net == "" {
				continue
			}
			if m.IsSwitchingPinName(name) {
				sw = append(sw, pin)
			}
			if m.IsFeedbackPinName(name) {
				fb[net] = true
			}
		}
		// fbVia names how the feedback reads out: the net itself, or the resistor and the net past it.
		fbVia := func(out string) string {
			if fb[out] {
				return out
			}
			for _, oc := range nets[out].GetConnections() {
				if r := oc.GetComponentRef(); m.HasClass(r, ClassResistor) {
					if far := farSide(r, out); fb[far] {
						return far
					}
				}
			}
			return ""
		}
		stamped := map[string]bool{}
		for _, pin := range sw {
			swNet := m.PinNetName(ref, pin)
			for _, sc := range nets[swNet].GetConnections() {
				coil := sc.GetComponentRef()
				if !m.HasClass(coil, ClassInductor) {
					continue
				}
				out := farSide(coil, swNet)
				if out == "" || stamped[out] {
					continue
				}
				fbNet := fbVia(out)
				if fbNet == "" {
					continue
				}
				stamped[out] = true
				p := outputVoltsClaim(ref, pin, m.ComponentMPN(ref), spec, rows[0])
				p.Source.Rule = fmt.Sprintf("%s drives %s from its switch pin %s through %s, with its feedback on %s, %s %s, per %s",
					ref, out, pin, coil, fbNet, rows[0].GetSymbol(), classify.RangeText(p.Min, p.Max), Citation(spec, rows[0]))
				nets[out].Properties = append(nets[out].Properties, p)
			}
		}
	}
}

// statesAnOutput reports whether an output row states a value rather than a bound alone: a typical
// value, or both ends of a range. A row stating only a maximum says the output is at most that, which
// is no claim about what it is.
func statesAnOutput(row *parampb.Parameter) bool {
	v := row.GetValue()
	return v.Typ != nil || (v.Min != nil && v.Max != nil)
}

// outputVoltsClaim is one output row as a volts claim with a range. The point is the typical value,
// or the middle of the range when the row states none. A typical value alone is a point.
func outputVoltsClaim(ref, pin, mpn string, spec *parampb.PartSpec, row *parampb.Parameter) *ir.Property {
	v := row.GetValue()
	lo, hi := v.Min, v.Max
	if lo == nil {
		lo = v.Typ
	}
	if hi == nil {
		hi = v.Typ
	}
	num := v.GetTyp()
	if v.Typ == nil {
		num = (*lo + *hi) / 2
	}
	return &ir.Property{
		Key: classify.PropVolts, Value: strconv.FormatFloat(num, 'g', -1, 64), Num: &num, Unit: "V", Min: lo, Max: hi,
		Source: &ir.PropertySource{
			Kind:     ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET,
			Origin:   classify.OriginDatasheet,
			Producer: classify.ProducerDatasheet + mpn,
			Rule:     fmt.Sprintf("%s pin %s is the datasheet's power output, %s %s, per %s", ref, pin, row.GetSymbol(), classify.RangeText(lo, hi), Citation(spec, row)),
		},
	}
}

// enrichRolesFromParams adds net roles that the DATASHEET establishes, the second evidence tier of
// C9's evidence-tier variant (agni issue 280). Like stampClassesFromParams it runs at model build,
// because the mpn map and seeded specs exist only once a params tier is attached. The built-in name
// vocabulary is start-anchored (VCC, VDD, +3V3). A pin that the vendor types as a power input is
// fed by a supply, whatever the net is called. Measured on one real 1700-net board, that was 13
// rails against 91.
//
// ADDITIVE ONLY. A datasheet fact never removes or downgrades a role that the name or the format
// established, so a design read WITHOUT --params classifies as before. It is idempotent, since the
// merge upgrades a role in place rather than appending.
func (m *irModel) enrichRolesFromParams() {
	fn := m.datasheetPinFunctions()
	if len(fn) == 0 {
		return
	}
	for _, n := range m.d.GetNets() {
		for _, c := range n.GetConnections() {
			role := roleForPinFunction(fn[c.GetComponentRef()+"\x00"+c.GetPinRef()])
			if role == ir.Role_ROLE_UNSPECIFIED {
				continue
			}
			classify.AddNetRoleWhy(n, role, ir.RoleSource_ROLE_SOURCE_DATASHEET,
				fmt.Sprintf("the datasheet lists %s pin %s as a power pin", c.GetComponentRef(), c.GetPinRef()),
				classify.ProducerDatasheet+m.ComponentMPN(c.GetComponentRef()))
		}
	}
}

// roleForPinFunction maps a vendor pin function onto the net role it evidences. A power INPUT and a
// power OUTPUT both mean a rail, one fed by a supply and the other driven as one. Any other function
// says nothing about the net and maps to ROLE_UNSPECIFIED rather than a guess.
func roleForPinFunction(f parampb.PinFunction) ir.Role {
	switch f {
	case parampb.PinFunction_PIN_FUNCTION_POWER_INPUT, parampb.PinFunction_PIN_FUNCTION_POWER_OUTPUT:
		return ir.Role_ROLE_RAIL
	case parampb.PinFunction_PIN_FUNCTION_GROUND:
		return ir.Role_ROLE_GROUND
	default:
		return ir.Role_ROLE_UNSPECIFIED
	}
}

// datasheetPinFunctions resolves every seeded component's design pins onto its spec pins once, keyed by
// "refDes\x00designator", so the per-net walk does not rerun param.ResolvePin per connection (thousands
// of times on a large board). Only a pin with a stated function is kept.
func (m *irModel) datasheetPinFunctions() map[string]parampb.PinFunction {
	out := map[string]parampb.PinFunction{}
	for k, p := range m.datasheetPins() {
		if f := p.GetFunction(); f != parampb.PinFunction_PIN_FUNCTION_UNSPECIFIED {
			out[k] = f
		}
	}
	return out
}

// datasheetPins resolves every seeded component's design pins onto its spec pins, keyed by
// "refDes\x00designator".
//
// A pin that does not resolve to exactly one spec pin contributes nothing. param.ResolvePin refuses an
// ambiguous name or a name/number disagreement, and a guessed pin would stamp a role off the wrong
// pin's function.
func (m *irModel) datasheetPins() map[string]*parampb.Pin {
	out := map[string]*parampb.Pin{}
	for _, c := range m.d.GetComponents() {
		spec := m.PartSpec(c.RefDes)
		if spec == nil || len(spec.GetPins()) == 0 {
			continue
		}
		pkg := ""
		if p := param.PackageForMPN(spec, m.ComponentMPN(c.RefDes)); p != nil {
			pkg = p.GetId()
		}
		for _, pin := range m.Pins() {
			if pin.Component.RefDes != c.RefDes {
				continue
			}
			specPin, err := param.ResolvePin(spec, m.PinName(c.RefDes, pin.Designator), pin.Designator, pkg)
			if err != nil {
				continue
			}
			out[c.RefDes+"\x00"+pin.Designator] = specPin
		}
	}
	return out
}

// stampClassesFromParams adds classes that a DATASHEET establishes, the second evidence tier of
// C9's evidence-tier variant. The datasheet is the authoritative class evidence (a smart high-side
// switch is an eFuse because its spec says so). It runs at model build, after the ingestion
// classify pass.
//
// The Loader runs the same pass when a read carries a corpus. This call writes the IR too, so a query
// and a drawing of one design see one class set (agni issue 710). The second call is safe because the
// pass is additive and idempotent. It covers a model given a corpus that the READ did not have (a
// --params flag against a design read outside the project).
//
// ADDITIVE ONLY. A datasheet fact never removes or downgrades a class that the name or the format
// established, so a design read WITHOUT params classifies as before. When both tiers establish a
// class, the class records the datasheet as its source and its membership does not change.
func (m *irModel) stampClassesFromParams() {
	if m.specs == nil {
		return
	}
	// A hand-authored IR reaches the model unstamped, and the datasheet tier must never be the only
	// tier in the set, because an EMPTY set tells a consumer to re-derive. So the convention pass
	// runs first, against this model's own lexicon. A design read through the Loader is already
	// stamped.
	// A read stamps the datasheet tier from the schematic's part number, before the BOM attaches. A
	// BOM that orders a different part would then keep the schematic part's datasheet class beside
	// its own, since tags only accumulate and a tag both tiers raised records the datasheet alone. So
	// when any part's number differs from its own, the convention pass runs again, which replaces
	// the set, and the datasheet tier below reads the BOM's part (agni issue 2640).
	if !classify.HasClassTags(m.d) || m.boughtOtherParts() {
		m.lexicon().Stamp(m.d)
	}
	// The class comes from the part number the checks join on, the BOM's before the schematic's, so a
	// part reads as one class in the read and in a check (agni issue 2503).
	classify.StampClassesFromSpecs(m.d, func(c *ir.Component) (string, string) {
		return m.mpn[c.GetRefDes()], m.maker[c.GetRefDes()]
	}, func(mpn, maker string) string {
		return param.ClassFor(m.specs, mpn, maker, m.lexicon().Maker)
	})
	// classSet was built in newModel, before this tier existed, so rebuild it from the IR rather than
	// append. The model and the design's tags then give the same answer.
	index := classify.PartIndex(m.d)
	for _, c := range m.d.GetComponents() {
		m.classSet[c.RefDes] = m.componentClassesOf(c, classify.FirstPart(index, c))
	}
}

// ComponentMPN returns the design-side part identity for a component, which is the BomLine MPN when a
// BOM covers the ref_des, else the component's mpn field, else "". It never guesses (no Value-field
// parsing). A part an approved parts list covers answers the approved source this model's candidate
// index judges it as (agni issue 2503), so a rule naming the part names that source.
func (m *irModel) ComponentMPN(refDes string) string {
	if c := m.partCandidates()[refDes]; len(c) > 0 {
		return c[min(m.candidate, len(c)-1)].mpn
	}
	return m.mpn[refDes]
}

// CellMPN is the part number refDes's library cell states, or "" (agni issue 2584).
func (m *irModel) CellMPN(refDes string) string { return m.cellMPN[refDes] }

// PartSpec returns the seeded datasheet spec joined to a component, or nil when the component has no
// MPN, the MPN is unseeded, or the model was built without a provider. Rules treat nil as skip, never
// as pass. The nil-provider guard matters because specs is an interface, and a model built without
// WithParamProvider leaves it a nil interface that panics on a method call.
//
// A part number with an entry per maker answers the entry of the maker the part names, and nil when
// that maker has none (agni issue 2503). A part naming no maker answers the entry this model's
// candidate index picks, so a run judges it against each in turn (evalCandidates).
func (m *irModel) PartSpec(refDes string) *parampb.PartSpec {
	if m.specs == nil {
		return nil
	}
	c := m.partCandidates()[refDes]
	if len(c) == 0 {
		return nil
	}
	return c[min(m.candidate, len(c)-1)].spec
}

// ParamResolution asks the provider how it answered the part's symbol, when the provider resolves.
func (m *irModel) ParamResolution(refDes, symbol string) *parampb.Resolution {
	r, ok := m.specs.(param.Resolutions)
	if !ok {
		return nil
	}
	// The maker of the entry this model judges the part against, so a part number with an entry per
	// maker answers how that maker's entry was resolved (agni issue 2503).
	return r.Resolution(m.ComponentMPN(refDes), symbol, m.PartSpec(refDes).GetManufacturer())
}

// SpecCorpus names the corpus that a spec came from, for a spec this model was given. It needs the
// provider to say (param.Layered can), and returns "" otherwise. Run and RunVerdicts stamp it onto
// every datasheet citation.
func (m *irModel) SpecCorpus(spec *parampb.PartSpec) string {
	if n, ok := m.specs.(param.CorpusNamer); ok {
		return n.CorpusOf(spec)
	}
	return ""
}

// Datasheet limit extractors. Each alias set below holds the vendor symbols that one limit is
// printed under, so vendor spelling lives in the model layer and never in rule text. Each *Limits
// extractor keeps a row only when its symbol is in the set, its unit reduces to the extractor's
// base unit through param.InBaseUnit, it states a max (RecommendedOperatingLimits takes a min
// instead), and it passes param.UnderSpecified and param.MachineComparable. A row failing any gate
// is skipped, never coerced. docsite/content/architecture/datasheet-layer.md#comparison-semantics
// says which extractors constrain the limit KIND, and why.

// supplySymbols is the alias set for a supply voltage, matched after upper-casing and stripping
// spaces, since producers split subscripts.
//
// IOVDD is an MCU's IO supply, the rail its pins and the board share (agni issue 1715). A core
// supply such as DVDD is left out on purpose. supply-exceeds-abs-max applies a part's tightest
// supply row to every supply pin, so an RP2040's 1.32 V DVDD maximum would fail its IOVDD pins on
// 3.3 V. A part with several supplies needs pin bindings, which pin-exceeds-abs-max reads.
var supplySymbols = map[string]bool{
	"VIN": true, "VDD": true, "VCC": true, "VDDA": true,
	"VBAT": true, "VSUP": true, "V+": true, "IOVDD": true,
}

// supplySymbolNames lists the supply alias set in the order a note prints it, for Rule.ParamSymbols.
// TestSupplySymbolsCoverTheAliasSet holds it to supplySymbols.
var supplySymbolNames = []string{"VIN", "VCC", "VDD", "VDDA", "VBAT", "VSUP", "V+", "IOVDD"}

// SupplySymbols returns the supply-voltage alias set for Rule.ParamSymbols (agni issue 1207). A run
// asks the datasheet tier for these symbols on every part, so a supply value no published spec states
// can be derived before the rail rules read it. A review also reads them to tell "every rail is in
// range" from "nothing on this design states a supply rating".
func SupplySymbols() []string {
	return slices.Clone(supplySymbolNames)
}

// fetBreakdownSymbols is the alias set for a MOSFET's drain-source breakdown voltage. VGSS is excluded
// because it is the gate-source rating, a different limit on different terminals and usually much
// lower, so comparing a rail against it would misreport which rating a design violates.
var fetBreakdownSymbols = map[string]bool{
	"VDSS": true, "VDS": true, "BVDSS": true, "V(BR)DSS": true,
}

// FetBreakdownLimits selects a spec's drain-source breakdown rows, kind ABSOLUTE_MAX, in volts.
// Breakdown is an absolute maximum on a real datasheet (the voltage past which the part stops being a
// switch), so unlike OutputVoltageLimits the kind is constrained.
//
// It is the third connection-aware extractor. SupplyAbsMaxLimits reads what a part can WITHSTAND on
// its supply, OutputVoltageLimits what a part DELIVERS, and this what a switch can BLOCK.
func FetBreakdownLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.Parameters {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		if !fetBreakdownSymbols[sym] {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.LimitKind != parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX ||
			q.Unit != "V" || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// fetGateSourceSymbols is the alias set for a MOSFET's gate-source rating. VGS(th) is a threshold,
// a characteristic rather than a limit, so the absolute-max kind keeps it out.
var fetGateSourceSymbols = map[string]bool{
	"VGSS": true, "VGS": true, "V(GS)": true, "VGS(MAX)": true,
}

// FetGateSourceLimits selects a spec's gate-source rating rows, kind ABSOLUTE_MAX, in volts (agni
// issue 2012). A datasheet prints VGSS as a symmetric bound such as +/-20 V, and Value.Max holds its
// magnitude.
func FetGateSourceLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.GetParameters() {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		if !fetGateSourceSymbols[sym] {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.LimitKind != parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX ||
			q.Unit != "V" || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// ocpThresholdSymbols is the alias set for a switch controller's OVERCURRENT-PROTECTION sense
// threshold, the voltage across the external sense resistor at which the controller trips.
//
// Every symbol here must mean only that. The number is divided by a resistance and reported as an
// ampere rating, so a symbol that could also mean a clamp level or a comparator reference would
// produce a confident wrong current.
var ocpThresholdSymbols = map[string]bool{
	"VOCP": true, "V(OCP)": true, "VOCTH": true, "V(OC)": true,
	"VILIM": true, "V(ILIM)": true, "VCL": true, "V(CL)": true,
}

// ocpThresholdSymbolNames lists the alias set above as its DISTINCT symbols, one canonical spelling
// each, for a rule to declare in Rule.ParamSymbols (WS3-085 sizing).
//
// The two consumers normalize differently. OcpThresholdLimits upper-cases and strips spaces, so V(OCP)
// and VOCP are two keys there, while SeedsAnySymbol uses alnumUpper, which also strips parentheses, so
// they are one key there. Listing both would print the symbol twice in a review's needs-data note.
// TestOcpThresholdSymbolsCoverTheAliasSet holds the two forms to each other. It is a slice for
// outputCurrentSymbols' reason.
var ocpThresholdSymbolNames = []string{"V(OCP)", "V(OC)", "VOCTH", "V(ILIM)", "V(CL)"}

// OcpThresholdSymbols returns the overcurrent-threshold alias set for Rule.ParamSymbols, so a review
// runner can tell "this switch trips high enough" from "nothing on this design states a trip
// threshold". Without it, a design that seeds no controller resolves no load switch, the rule reports
// nothing, and the bound item scores a pass on a check that never ran.
func OcpThresholdSymbols() []string {
	return slices.Clone(ocpThresholdSymbolNames)
}

// OcpThresholdLimits selects a controller spec's overcurrent-threshold rows, in volts. Real controller
// sheets print this row in MILLIVOLTS and param.InBaseUnit converts it (agni issue 148). The limit kind
// is not constrained, since a trip threshold is a characteristic or recommended-operating row rather
// than an absolute maximum.
func OcpThresholdLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.GetParameters() {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		if !ocpThresholdSymbols[sym] {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.Unit != "V" || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// drainCurrentSymbols is the alias set for a MOSFET's CONTINUOUS drain-current rating. Pulsed drain
// current (IDM, ID(pulse)) is excluded. It is a much larger number under a duty-cycle condition, and
// crediting it against a steady trip current would turn a real over-current into a pass.
var drainCurrentSymbols = map[string]bool{
	"ID": true, "IDMAX": true, "ID(MAX)": true, "IDCONT": true, "ID(CONT)": true, "IDC": true,
}

// DrainCurrentSymbols returns the continuous drain-current alias set, sorted, for a rule to declare in
// Rule.ParamSymbols and to name in an unmet dependency (agni issue 2507).
func DrainCurrentSymbols() []string {
	return slices.Sorted(maps.Keys(drainCurrentSymbols))
}

// DrainCurrentLimits selects a spec's continuous drain-current rows, kind ABSOLUTE_MAX, in amps.
//
// The vendor states the rating at a case or ambient temperature, which the conditions record. A
// real design derates well below it. This returns the vendor's number as printed, so a rule
// comparing against it can report only a current limit set above the part's own rating. It says
// nothing about whether a limit below the rating is derated enough.
func DrainCurrentLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.GetParameters() {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		if !drainCurrentSymbols[sym] {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.LimitKind != parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX ||
			q.Unit != "A" || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// onResistanceSymbols is the alias set for a MOSFET's static drain-source ON-resistance.
var onResistanceSymbols = map[string]bool{
	"RDS(ON)": true, "RDSON": true, "RON": true,
}

// OnResistanceLimits selects a spec's RDS(on) rows, in ohms, any limit kind since RDS(on) is a
// characteristic row. A sheet ordinarily prints a modern FET's RDS(on) in milliohms, and
// param.InBaseUnit converts it (agni issue 148).
//
// A real sheet states RDS(on) several times under different gate drives and junction temperatures (the
// seeded BSS138 carries three), so a caller gets several rows and must pick the one it means. There is
// no single on-resistance to return.
func OnResistanceLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.GetParameters() {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		if !onResistanceSymbols[sym] {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.Unit != param.UnitOhm || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// outputSymbols is the alias set for a regulator's OUTPUT voltage. Only symbols for what a downstream
// part is fed BY belong here. A symbol that could mean an input would make a connection-aware rule
// compare the wrong end of the part against its neighbour.
var outputSymbols = map[string]bool{
	"VOUT": true, "VO": true, "VOUT1": true, "VOUT2": true, "VOUTA": true, "VOUTB": true,
}

// OutputVoltageLimits selects a spec's OUTPUT-voltage rows, in volts, of a recommended-operating,
// characteristic or unlabelled kind, since a regulator states its output as one of those. A
// downstream part is exposed to the max, and a compatibility check needs that number.
//
// An absolute-maximum row is left out. It says what the VOUT pin withstands, and a buck's VOUT sense
// pin rated to 22 V does not put 22 V on the rail (agni issue 2559).
//
// SupplyAbsMaxLimits reads what a part can WITHSTAND, and this counterpart reads what it DELIVERS. A
// connection-aware rule joins one of each across the net between two parts (WS3-028).
func OutputVoltageLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.Parameters {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		if !outputSymbols[sym] {
			continue
		}
		if p.GetLimitKind() == parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.Unit != "V" || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// outputCurrentSymbols is the alias set for a regulator's OUTPUT CURRENT rating, matched after
// alnumUpper so I_OUT, I OUT and IOUT(MAX) all reduce to a key here.
//
// Like outputSymbols it holds only ratings for what the part DELIVERS. An input current (IIN, IQ,
// ISD) would compare a rail's demand against the wrong number. ILIM is excluded too, because a part
// folds back at its current LIMIT. The limit is not what the part is rated to deliver continuously,
// and crediting it as capacity would over-rate every part that states both.
//
// It is a slice rather than a map because OutputCurrentSymbols reads it back out into a review's
// needs-data message, where the ordinary spelling should come first. Sorting would lead with ICONT.
var outputCurrentSymbols = []string{"IOUT", "IO", "IOUTMAX", "IOMAX", "ICONT", "ICONTMAX", "ILOAD", "IOUTDC"}

// OutputCurrentSymbols returns the output-current alias set, for a rule to declare in
// Rule.ParamSymbols so the review runner can tell "the design is within budget" from "nothing on
// this design states an output current" (WS3-095). OutputCurrentLimits matches on the same list, so
// the seeding gate and the extractor cannot drift apart.
func OutputCurrentSymbols() []string {
	return slices.Clone(outputCurrentSymbols)
}

// OutputCurrentLimits selects a spec's OUTPUT-CURRENT rows, in amps, any limit kind for
// OutputVoltageLimits' reason. Milliamps are the ordinary spelling for a sub-amp regulator and
// param.InBaseUnit converts them (agni issue 148).
func OutputCurrentLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.Parameters {
		if !slices.Contains(outputCurrentSymbols, param.SymbolKey(p.Symbol)) {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.Unit != "A" || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// SeedsAnySymbol reports whether ANY component on the design carries a seeded datasheet parameter for
// one of syms, compared after alnumUpper so a spec written I_OUT answers for a declared IOUT. It is the
// review runner's WS3-097 gate for a rule that declares Rule.ParamSymbols. False means the rule had
// nothing to join against, so zero findings is a data gap and not a clean design.
//
// Callers pass the symbols they want and never the rules for matching them, since symbol spelling is a
// model-layer concern.
func SeedsAnySymbol(m Model, syms []string) bool {
	if len(syms) == 0 {
		return false
	}
	want := make(map[string]bool, len(syms))
	for _, s := range syms {
		want[param.SymbolKey(s)] = true
	}
	for _, c := range m.Components() {
		spec := m.PartSpec(c.RefDes)
		if spec == nil {
			continue
		}
		for _, p := range spec.GetParameters() {
			if want[param.SymbolKey(p.GetSymbol())] {
				return true
			}
		}
	}
	return false
}

// UnmetDependency names one datasheet fact that a check reached for and did not find. It records
// the part, the symbol, and whether the part has any seeded spec at all. The unit is the PART, not
// the placement. A PartSpec is per-MPN, so ten instances of one component are one thing to seed,
// and deduplicating by MPN keeps this a work list rather than a copy of the bill of materials.
type UnmetDependency struct {
	MPN          string
	Manufacturer string // as the seeded spec states it; empty when SpecAbsent
	Symbol       string
	// SpecAbsent separates "no spec for this part" from "a spec that states no such symbol", because the
	// next step differs (extract a document, versus find one fact in one already read).
	SpecAbsent bool
	// PartMaker and DatasheetMakers are set when SpecAbsent is only because the datasheets have the part
	// number from other makers than the part's (agni issue 2551). The fix is then a lexicon entry, not a
	// document. PartMaker is the part's maker as the design states it, and DatasheetMakers the makers
	// the entries name.
	// Both are left out of JSON when empty, so a results record made before them reads unchanged.
	PartMaker       string   `json:",omitempty"`
	DatasheetMakers []string `json:",omitempty"`
	// Source is how the datasheet tier answered when the run asked for the symbol, and Document is
	// the part's datasheet when the tier knows one (agni issue 1207). Both are zero when the tier does
	// not resolve.
	Source   parampb.ResolutionSource
	Document string
}

// MissingParams describes what a rule lacked to judge a part: the part, the symbols it looked for,
// joined with "/" as a needs-data note joins them, and how the datasheet tier answered. A rule sets
// it on a not-considered verdict, and a review lists it as the item's unmet dependency, whatever the
// item's outcome (agni issue 1207).
//
// The tier's answers for each symbol fold into one. A person is needed when any symbol's document
// is known and nothing automatic found it. Otherwise the first answer the tier gave stands.
func MissingParams(m Model, refDes string, symbols []string) UnmetDependency {
	spec := m.PartSpec(refDes)
	d := UnmetDependency{
		MPN: strings.TrimSpace(m.ComponentMPN(refDes)), Manufacturer: spec.GetManufacturer(),
		Symbol: strings.Join(symbols, "/"), SpecAbsent: spec == nil,
	}
	if spec == nil {
		if miss := makerMissOf(m, refDes); miss != nil {
			d.PartMaker, d.DatasheetMakers = miss.Maker, miss.Datasheets
		}
	}
	for _, s := range symbols {
		r := m.ParamResolution(refDes, s)
		if r == nil {
			continue
		}
		if d.Document == "" {
			d.Document = r.GetDocument()
		}
		if d.Source == parampb.ResolutionSource_RESOLUTION_SOURCE_UNSPECIFIED ||
			r.GetSource() == parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON {
			d.Source = r.GetSource()
		}
	}
	return d
}

// UnseededSymbols reports the (part, symbol) pairs that SeedsAnySymbol found nothing for. It makes
// the same walk and keeps what SeedsAnySymbol discards. "Does ANY part seed this" decides the
// verdict, but it gives nothing to act on.
//
// classes gates the walk to an item's applies_to_class when it declares one, as the computed-n/a path
// does. Without it a symbol needed by three parts would name every part on the design that lacks it.
// The result is deduplicated by (mpn, symbol) and sorted, so a run written and re-read reproduces byte
// for byte. A component with no resolvable MPN yields nothing.
func UnseededSymbols(m Model, syms []string, classes []string) []UnmetDependency {
	if len(syms) == 0 {
		return nil
	}
	seen := map[string]bool{}
	var out []UnmetDependency
	for _, c := range m.Components() {
		if len(classes) > 0 && !hasAnyClass(m, c.RefDes, classes) {
			continue
		}
		mpn := m.ComponentMPN(c.RefDes)
		if mpn == "" {
			continue
		}
		spec := m.PartSpec(c.RefDes)
		have := map[string]bool{}
		for _, prm := range spec.GetParameters() {
			have[param.SymbolKey(prm.GetSymbol())] = true
		}
		for _, s := range syms {
			if s == "" || have[param.SymbolKey(s)] {
				continue
			}
			key := strings.ToUpper(mpn) + "\x00" + param.SymbolKey(s)
			if seen[key] {
				continue
			}
			seen[key] = true
			d := UnmetDependency{
				MPN: mpn, Manufacturer: spec.GetManufacturer(), Symbol: s, SpecAbsent: spec == nil,
			}
			if miss := makerMissOf(m, c.RefDes); spec == nil && miss != nil {
				d.PartMaker, d.DatasheetMakers = miss.Maker, miss.Datasheets
			}
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].MPN != out[j].MPN {
			return out[i].MPN < out[j].MPN
		}
		return out[i].Symbol < out[j].Symbol
	})
	return out
}

// UnconvertedParam names one seeded datasheet value whose number never reaches a comparison, because
// its printed unit has no SI conversion (agni issue 1686). Unit is the printed spelling, and "" means
// the row printed none.
type UnconvertedParam struct {
	MPN, Symbol, Unit string
}

// UnconvertedSymbols reports the seeded rows for syms that carry a number in a unit param.InBaseUnit
// cannot convert. Such a row publishes an empty value, every ordering comparison against it refuses,
// and a threshold query over it answers nothing, which a review would read as a pass.
//
// classes gates the walk as UnseededSymbols does. The result is deduplicated by (mpn, symbol, unit)
// and sorted.
func UnconvertedSymbols(m Model, syms []string, classes []string) []UnconvertedParam {
	if len(syms) == 0 {
		return nil
	}
	want := make(map[string]bool, len(syms))
	for _, s := range syms {
		want[param.SymbolKey(s)] = true
	}
	return unconverted(m, want, classes)
}

// UnconvertedParams reports every seeded row on m's parts that carries a number in a unit
// param.InBaseUnit cannot convert, deduplicated and sorted as UnconvertedSymbols sorts. A query over
// a numeric param relation reads such a row with an empty value (agni issue 1960).
func UnconvertedParams(m Model) []UnconvertedParam { return unconverted(m, nil, nil) }

// UnconvertedNote states each seeded value that never reached a comparison, with its printed unit.
// A review item and a query warning say it in these words.
func UnconvertedNote(bad []UnconvertedParam) string {
	parts := make([]string, 0, len(bad))
	for _, b := range bad {
		unit := strconv.Quote(b.Unit)
		if b.Unit == "" {
			unit = "no unit"
		}
		parts = append(parts, b.Symbol+" on "+b.MPN+" is seeded in "+unit)
	}
	return strings.Join(parts, "; ") + ", which agni cannot convert to an SI base unit, so nothing was compared"
}

// unconverted walks the seeded rows of m's parts in classes, or every part when classes is empty,
// for the symbols in want, or every symbol when want is nil.
func unconverted(m Model, want map[string]bool, classes []string) []UnconvertedParam {
	seen := map[UnconvertedParam]bool{}
	var out []UnconvertedParam
	for _, c := range m.Components() {
		if len(classes) > 0 && !hasAnyClass(m, c.RefDes, classes) {
			continue
		}
		spec := m.PartSpec(c.RefDes)
		for _, p := range spec.GetParameters() {
			if want != nil && !want[param.SymbolKey(p.GetSymbol())] {
				continue
			}
			unit, bad := param.UnconvertedUnit(p)
			if !bad {
				continue
			}
			u := UnconvertedParam{MPN: spec.GetMpn(), Symbol: p.GetSymbol(), Unit: unit}
			if !seen[u] {
				seen[u] = true
				out = append(out, u)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.MPN != b.MPN {
			return a.MPN < b.MPN
		}
		if a.Symbol != b.Symbol {
			return a.Symbol < b.Symbol
		}
		return a.Unit < b.Unit
	})
	return out
}

func hasAnyClass(m Model, refDes string, classes []string) bool {
	for _, cl := range classes {
		if m.HasClass(refDes, ComponentClass(cl)) {
			return true
		}
	}
	return false
}

// esdSymbols is the alias set for a part's ESD-tolerance rating, under both the ESD-gun and the
// handling models.
var esdSymbols = map[string]bool{
	"VESD": true, "V(ESD)": true, "ESD": true,
	"VESDHBM": true, "ESDHBM": true, "VESDCDM": true, "ESDCDM": true,
	"VESDIEC": true, "ESDIEC": true, "VESDCONTACT": true, "VESDAIR": true,
}

// icEsdFloorVolts is the minimum declared ESD tolerance that credits a connector-facing signal as
// IC-protected (WS3-073). It is conservative, since bus transceivers rate far higher (IEC ±8kV). The
// rating is matched to the PART, not to the connector-facing PIN, and matching the pin is a deliberate
// follow-up.
const icEsdFloorVolts = 2000

// EsdRatingLimits selects a spec's ESD-rating rows, kind ABSOLUTE_MAX (an ESD rating is a max
// survivable stress), in volts, at or above icEsdFloorVolts, and system-level only. An ESD rating is
// printed in KILOVOLTS as often as in volts, and param.InBaseUnit converts it (agni issue 148).
func EsdRatingLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.Parameters {
		sym := param.SymbolKey(p.Symbol)
		if !esdSymbols[sym] {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.Unit != "V" || q.LimitKind != parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX ||
			q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		if q.Value.GetMax() < icEsdFloorVolts {
			continue
		}
		// Only a SYSTEM-level rating (IEC 61000-4-2) protects a connector-exposed signal. A handling model
		// (HBM/CDM) rates the part for assembly, not a field strike (WS3-077 test-model gate).
		if !esdIsSystemLevel(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// esdSystemLevelModels are the ESD test-model tokens for a SYSTEM-level strike, the IEC 61000-4-2
// family. A connector exposes a part to these strikes. A handling model (HBM/CDM/MM) rates the part
// for assembly ONLY, so it must not credit a harness-exposed signal.
var esdSystemLevelModels = map[string]bool{"IEC": true, "CONTACT": true, "AIR": true, "SYSTEM": true}

// esdIsSystemLevel reports whether an ESD-rating row is a system-level (IEC) rating. The test model is
// a DECLARED attribute (esd_test_model = iec | hbm | cdm | ...), never parsed from the Name text, and
// an unstated or handling-model rating does not credit (WS3-077).
func esdIsSystemLevel(p *parampb.Parameter) bool {
	return esdSystemLevelModels[param.SymbolKey(p.Attributes["esd_test_model"])]
}

// SupplyInputPin reports whether a pin consumes a supply rail, format-neutrally. Both datasheet rail
// rules quantify over this entity (supply-exceeds-abs-max, rail-nominal-out-of-recommended).
// PinDir == POWER_IN suffices because classify.StampPowerInPins fills POWER_IN at ingestion on a
// supply-named input pin that a reader (EDIF) left under-typed (WS3-072).
//
// A passive, a test point or a diode draws no supply whatever its pin is typed, so its pin is not a
// supply input (agni issue 1953).
func SupplyInputPin(m Model, refDes, designator string) bool {
	return m.PinDir(refDes, designator) == ir.PinDirection_PIN_DIRECTION_POWER_IN && !DrawsNoSupply(m, refDes)
}

// SupplyRatedPin reports whether a part's supply rating row applies to a pin. It is a supply input
// whose name is not a cable's bus. An IC's VBUS sense pin typed power_in has its own rating, so the
// part's lowest supply maximum does not bind it (agni issue 1953). The two datasheet rules that apply
// a part-level supply row to every supply pin read this.
func SupplyRatedPin(m Model, refDes, designator string) bool {
	return SupplyInputPin(m, refDes, designator) && !m.IsCableSupplyPinName(m.PinName(refDes, designator))
}

// SupplyAbsMaxLimits selects a spec's supply-pin rows, kind ABSOLUTE_MAX, in volts. It is the datasheet
// lookup behind supply-exceeds-abs-max.
func SupplyAbsMaxLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.Parameters {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		if !supplySymbols[sym] {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.LimitKind != parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX ||
			q.Unit != "V" || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// RecommendedOperatingLimits selects a spec's supply-voltage rows, kind RECOMMENDED_OPERATING, in
// volts, with at least one of min/max present. The range is two-sided where SupplyAbsMaxLimits is a
// one-sided ceiling. So its consumer, rail-nominal-out-of-recommended, acts only on a part
// declaring a single such row. See singleRecommendedRow in
// stdlib/rules/builtin/rule_rail_nominal.go.
func RecommendedOperatingLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.Parameters {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		if !supplySymbols[sym] {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok || q.LimitKind != parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING ||
			q.Unit != "V" || q.Value == nil || (q.Value.Min == nil && q.Value.Max == nil) ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// capRatedVoltageSymbols is the alias set for a capacitor's rated voltage.
var capRatedVoltageSymbols = map[string]bool{
	"VDC": true, "WV": true, "VR": true, "VRATED": true,
}

// CapRatedVoltageSymbols returns a capacitor's rated-voltage alias set, sorted, for a rule to declare
// in Rule.ParamSymbols and to name in an unmet dependency (agni issue 2507).
func CapRatedVoltageSymbols() []string {
	return slices.Sorted(maps.Keys(capRatedVoltageSymbols))
}

// CapRatedVoltageLimits selects a cap spec's rated-voltage rows, in volts. A row matches on the alias
// set or on a printed name containing "rated voltage", since vendors print one limit as "VDC", "WV" or
// "Rated Voltage". The kind may be recommended-operating or absolute-max, because a rated voltage is the
// operating envelope and some sheets state it as a maximum.
func CapRatedVoltageLimits(spec *parampb.PartSpec) []*parampb.Parameter {
	var out []*parampb.Parameter
	for _, p := range spec.Parameters {
		sym := strings.ToUpper(strings.ReplaceAll(p.Symbol, " ", ""))
		named := strings.Contains(strings.ToLower(p.Name), "rated voltage")
		if !capRatedVoltageSymbols[sym] && !named {
			continue
		}
		q, ok := param.InBaseUnit(p)
		if !ok ||
			(q.LimitKind != parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING &&
				q.LimitKind != parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX) ||
			q.Unit != "V" || q.Value == nil || q.Value.Max == nil ||
			param.UnderSpecified(q) || !param.MachineComparable(q) {
			continue
		}
		out = append(out, q)
	}
	return out
}

// boughtOtherParts reports whether any part's number, as the checks join on it, differs from the
// number the schematic gives it, as when a BOM orders a substitute.
func (m *irModel) boughtOtherParts() bool {
	for _, c := range m.d.GetComponents() {
		if n := m.mpn[c.GetRefDes()]; n != "" && param.MPNKey(n) != param.MPNKey(c.GetMpn()) {
			return true
		}
	}
	return false
}

// RailMaxVoltage is the "net.max_voltage" fact, the rail voltage that a net declares. A max_voltage
// attribute wins when present. Otherwise NominalVoltage reads a voltage off the net's name under this
// model's lexicon, the only evidence a netlist carries. ok is false when neither yields a number, and
// consumers skip rather than guess.
func (m *irModel) RailMaxVoltage(n *ir.Net) (volts float64, ok bool) {
	if v := n.Attributes["max_voltage"]; v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f, true
		}
	}
	return m.NominalVoltage(n.GetName())
}

// NominalVoltage reads a rail's nominal voltage off a net name under this model's voltage vocabulary
// (classify.RoleVocab.NominalVoltage has the contract).
func (m *irModel) NominalVoltage(name string) (volts float64, ok bool) {
	return m.lexicon().RoleVocab().NominalVoltage(name)
}

// NetClaims implements Model.NetClaims through classify.RoleVocab.NetClaims.
func (m *irModel) NetClaims(n *ir.Net) []*ir.Property {
	return m.lexicon().RoleVocab().NetClaims(n)
}

// NameVoltage implements Model.NameVoltage through classify.RoleVocab.NameVolts.
func (m *irModel) NameVoltage(n *ir.Net) (volts float64, ok bool) {
	return m.lexicon().RoleVocab().NameVolts(n)
}
