package classify

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"sort"
	"strings"

	"github.com/panyam/agni/core/model"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"google.golang.org/protobuf/proto"
)

// The property keys the ingestion pass fills (agni 2411). A key schema in packs replaces this list
// with agni 2413.
const (
	// PropRole is a net's role (rail, ground, feedback) or a pin's role (power, anode, gate).
	PropRole = "role"
	// PropVolts is the voltage a net's name states, in volts.
	PropVolts = "volts"
	// PropClass is a component's device class.
	PropClass = "class"
	// PropDomain is the voltage domain a rail belongs to, such as "io".
	PropDomain = "domain"
	// PropInterface, PropSignal and PropChannel are a pin's bus, its role on it and the copy of the
	// function it belongs to, from a part's pin table (agni 2417), such as CAN, CANH and 1.
	PropInterface = "interface"
	PropSignal    = "signal"
	PropChannel   = "channel"
)

// The origins a PropertySource names for the claims this pass stamps.
const (
	OriginBuiltin     = "builtin"
	OriginConventions = "conventions"
	OriginDatasheet   = "datasheet"
	OriginIntent      = "intent"
)

// The prefixes of PropertySource.producer (agni 2412). A producer is a prefix and a name, such as
// "assign:voltage", so a query can match the claims of one assignment, one datasheet or one format.
const (
	// ProducerVocab prefixes a lexicon vocabulary that is not an assignment yet, such as "vocab:anode"
	// for a pin's name.
	ProducerVocab = "vocab:"
	// ProducerDatasheet prefixes a part number whose datasheet made the claim.
	ProducerDatasheet = "datasheet:"
	// ProducerFormat prefixes the source format that declared the claim.
	ProducerFormat = "format:"
	// ProducerSupplyPinInference names the pass that reads a rail off a later supply token and a fed
	// supply pin.
	ProducerSupplyPinInference = "infer:supply_pin"
	// ProducerClassifier names the component classifier's lexicon reading.
	ProducerClassifier = "vocab:class"
	// ProducerIntent prefixes the key of a design intent row, such as "intent:io_rail" (agni 2416).
	ProducerIntent = "intent:"
)

// StampProperties fills each net's, component's and pin's properties from the evidence the earlier
// passes stamped, so every claim carries its source (agni 2411). It reads the net roles, the device
// classes and the pin names, so it runs after StampNetRoles and StampClassesFromSpecs. It replaces
// the properties rather than adding to them, so a re-stamp after a datasheet tier is idempotent.
//
// A net gets a "role" per stamped role and every claim its name's assignments make, such as "volts"
// (agni 2412). On a regulator internal such as 12V_FB, the feedback assignment overrides rail and
// voltage, since the number in its name is another net's voltage. Those two claims stay, marked
// overridden (agni 2414). A component gets a "class" per device-class tag. A pin of a placed part
// gets a "role" when its name reads one.
func (l *Lexicon) StampProperties(d *ir.Design) {
	v := l.role()
	name := nameSource(v)
	for _, n := range d.GetNets() {
		n.Properties = netProperties(v, n, name, d.GetSourceFormat())
	}
	index := PartIndex(d)
	for _, c := range d.GetComponents() {
		c.Properties = componentProperties(c, name)
		c.PinProperties = pinProperties(v, index, c, name)
	}
}

// nameSource is the source every NAME claim under this vocabulary shares, without its rule.
func nameSource(v *RoleVocab) *ir.PropertySource {
	origin := OriginConventions
	if proto.Equal(v.NamingLexicon, defaultLexicon()) {
		origin = OriginBuiltin
	}
	return &ir.PropertySource{
		Kind:       ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME,
		Origin:     origin,
		OriginHash: lexiconHash(v.NamingLexicon),
	}
}

// lexiconHash is a short content hash of a lexicon, so two snapshots read under different conventions
// are told apart. Deterministic marshalling keeps it stable across runs of one binary.
func lexiconHash(lex *configpb.NamingLexicon) string {
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(lex)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:6])
}

// SourceKindToken is the lowercase word a query reads for a property's source kind: "name",
// "declared" or "datasheet". An unspecified kind reads as "name", as RoleSource's contract says.
func SourceKindToken(k ir.PropertySourceKind) string {
	switch k {
	case ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED:
		return "declared"
	case ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET:
		return "datasheet"
	}
	return "name"
}

// withRule copies a shared source and names the rule that spoke and its producer.
func withRule(src *ir.PropertySource, rule, producer string) *ir.PropertySource {
	out := proto.Clone(src).(*ir.PropertySource)
	out.Rule = rule
	out.Producer = producer
	return out
}

// netProperties lists a net's claims. Each stamped role comes first, in the role set's order: a
// role from a name assignment as that assignment's claim, and any other role from its own evidence.
// Then come the name's other claims, such as volts and the claims an override beat, which stay marked
// (agni 2414).
func netProperties(v *RoleVocab, n *ir.Net, name *ir.PropertySource, format string) []*ir.Property {
	claims := v.NetNameClaims(n.GetName())
	used := make([]bool, len(claims))
	var out []*ir.Property
	for _, r := range n.GetRoles() {
		if fromName(r) {
			if i := slices.IndexFunc(claims, func(c NameClaim) bool {
				return c.Key == PropRole && c.Value == RoleToken(r.GetRoleKind()) && c.OverriddenBy == "" && c.Producer == r.GetProducer()
			}); i >= 0 {
				out = append(out, claimProperty(claims[i], name))
				used[i] = true
				continue
			}
		}
		out = append(out, &ir.Property{Key: PropRole, Value: RoleToken(r.GetRoleKind()), Source: roleSource(r, name, format)})
	}
	for i, c := range claims {
		if !used[i] {
			out = append(out, claimProperty(c, name))
		}
	}
	return out
}

// fromName reports whether a stamped role came from a name assignment, so its property is that
// assignment's claim.
func fromName(r *ir.NetRole) bool {
	return r.GetSource() == ir.RoleSource_ROLE_SOURCE_CONVENTION && strings.HasPrefix(r.GetProducer(), ProducerAssign)
}

// claimProperty is one name claim as a property.
func claimProperty(c NameClaim, name *ir.PropertySource) *ir.Property {
	src := withRule(name, c.Rule, c.Producer)
	if c.Origin != "" {
		src.Origin = c.Origin
	}
	return &ir.Property{Key: c.Key, Value: c.Value, Num: c.Num, Unit: c.Unit, Min: c.Min, Max: c.Max, Source: src, OverriddenBy: c.OverriddenBy, ConflictsWith: c.ConflictsWith}
}

// roleSource maps a role's evidence onto a property source. A role with no stated source was a
// convention historically, so it reads as a NAME claim, as RoleSource's contract says. A role with no
// producer, such as a declared role or one a test fixture built, takes its kind's default producer.
func roleSource(r *ir.NetRole, name *ir.PropertySource, format string) *ir.PropertySource {
	producer := r.GetProducer()
	switch r.GetSource() {
	case ir.RoleSource_ROLE_SOURCE_DECLARED:
		if producer == "" {
			producer = ProducerFormat + format
		}
		return &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED, Origin: format, Rule: r.GetReason(), Producer: producer}
	case ir.RoleSource_ROLE_SOURCE_DATASHEET:
		if producer == "" {
			producer = strings.TrimSuffix(ProducerDatasheet, ":")
		}
		return &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET, Origin: OriginDatasheet, Rule: r.GetReason(), Producer: producer}
	}
	if producer == "" {
		producer = ProducerAssign + RoleToken(r.GetRoleKind())
	}
	return withRule(name, r.GetReason(), producer)
}

func componentProperties(c *ir.Component, name *ir.PropertySource) []*ir.Property {
	var out []*ir.Property
	for _, t := range c.GetDeviceClasses() {
		src := withRule(name, "", ProducerClassifier)
		if t.GetSource() == ir.ClassSource_CLASS_SOURCE_DATASHEET {
			src = &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET, Origin: OriginDatasheet, Rule: c.GetMpn(), Producer: ProducerDatasheet + c.GetMpn()}
		}
		out = append(out, &ir.Property{Key: PropClass, Value: t.GetClass(), Source: src})
	}
	return out
}

// pinRoleVocab names the vocabulary PinRole reads each role from. A power pin reads the net rail
// vocabulary.
var pinRoleVocab = map[model.PinRole]string{
	model.RoleAnode: "anode", model.RoleCathode: "cathode",
	model.RoleGate: "gate", model.RoleSource: "source", model.RoleDrain: "drain",
	model.RoleGround: "ground", model.RolePower: "rail",
}

// pinProperties stamps each declared pin's role, deduplicated by designator the way check.Model
// lists pins, since a multi-section part repeats its shared power pins in each section's symbol. The
// last section to name a pin wins, as Model.PinName reads it.
func pinProperties(v *RoleVocab, index map[string]*ir.PartType, c *ir.Component, name *ir.PropertySource) []*ir.PinProperties {
	names := map[string]string{}
	for _, s := range c.GetSections() {
		p := index[s.GetLibraryRef()+"/"+s.GetPartRef()]
		if p == nil {
			p = index["/"+s.GetPartRef()]
		}
		for _, pin := range p.GetPins() {
			names[pin.GetDesignator()] = pin.GetName()
		}
	}
	class := MostSpecific(ClassNames(c))
	var out []*ir.PinProperties
	for des, pinName := range names {
		var props []*ir.Property
		if role, why := v.PinRole(pinName, class); role != model.RoleUnknown {
			props = append(props, &ir.Property{Key: PropRole, Value: string(role), Source: withRule(name, "the pin name matches the "+string(role)+" pattern "+why, ProducerVocab+pinRoleVocab[role])})
		}
		// A pin assignment's override, keyed by the part number and the pin's name (agni 2417).
		props = append(props, v.pinClaims(c.GetMpn(), pinName)...)
		if len(props) == 0 {
			continue
		}
		out = append(out, &ir.PinProperties{Designator: des, Properties: props})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GetDesignator() < out[j].GetDesignator() })
	return out
}

// NameVolts is the voltage a net's name states, read from the volts claims that count: its stamped
// properties when it has any, and its name's assignments otherwise, for a net built without the
// ingestion pass (agni 2414). The first counting claim answers. A regulator internal such as 12V_FB
// states none, since the feedback assignment beats its voltage claim. The two name-voltage relations
// read it.
func (v *RoleVocab) NameVolts(n *ir.Net) (float64, bool) {
	if ps := n.GetProperties(); len(ps) > 0 {
		for _, p := range ps {
			if p.GetKey() == PropVolts && p.GetOverriddenBy() == "" && p.GetConflictsWith() == "" && p.Num != nil &&
				p.GetSource().GetKind() == ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME {
				return p.GetNum(), true
			}
		}
		return 0, false
	}
	for _, c := range v.NetNameClaims(n.GetName()) {
		if c.Key == PropVolts && c.OverriddenBy == "" && c.ConflictsWith == "" && c.Num != nil {
			return *c.Num, true
		}
	}
	return 0, false
}
