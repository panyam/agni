package classify

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// RoleToken renders a role as the lowercase token the query language and the config lexicon use, so
// ROLE_GATE_DRIVE becomes "gate_drive". It is DERIVED from the generated enum name rather than read
// from a table, so the tokens cannot drift from the vocabulary and another language can apply the
// same transform to its own generated enum.
//
// ROLE_UNSPECIFIED renders empty, so a zero value never reaches a fact row looking like a real role.
func RoleToken(r ir.Role) string {
	if r == ir.Role_ROLE_UNSPECIFIED {
		return ""
	}
	return strings.ToLower(strings.TrimPrefix(r.String(), "ROLE_"))
}

// ParseRole maps a token back to its role, reporting whether the vocabulary has one. A reader
// translating a format's netclass, or a config naming a role, gets false for an unknown token rather
// than a value that silently matches nothing (agni 677 is the same failure for classes).
func ParseRole(token string) (ir.Role, bool) {
	for _, r := range AllNetRoles() {
		if RoleToken(r) == token {
			return r, true
		}
	}
	return ir.Role_ROLE_UNSPECIFIED, false
}

// AllNetRoles is every role the engine stamps, in declaration order and without the zero value. It
// reads the GENERATED enum, so a role added to the proto is projected, parseable and configurable
// with no second list to update.
func AllNetRoles() []ir.Role {
	out := make([]ir.Role, 0, len(ir.Role_name)-1)
	for i := int32(1); ; i++ {
		name, ok := ir.Role_name[i]
		if !ok {
			break
		}
		_ = name
		out = append(out, ir.Role(i))
	}
	return out
}

// AttrDeclaredRole is the ir.Net.attributes key for a role that the SOURCE FILE stated outright. The
// reader that understood the format has already translated the role into the NetRole vocabulary
// above. StampNetRoles unions it with what the naming lexicon infers.
//
// A role can be KNOWN rather than guessed. IPC-2581 declares it on LogicalNet/@netClass as a closed
// enum, so a net called "N$17" can be authoritatively GROUND with nothing in the name to go on.
//
// The READER translates, per C9, so this package never learns a format's enum, and a second format
// that declares roles writes this same key. An UNMAPPABLE source term is not written (the reader
// keeps it verbatim in its own attribute), so this key holds a valid NetRole token or is absent. It
// is an attribute rather than a typed field because C9 admits a typed field only once a second format
// populates it.
const AttrDeclaredRole = "declared_role"

// RoleVocab is the naming lexicon. Its regex sets decide a net's electrical ROLE by name (rail,
// ground, feedback), for the cases where a directionless netlist has only the name as evidence. A
// project whose house naming differs extends or replaces each vocabulary via config
// (WS3-069). check re-exports the names (WS3-072).
//
// Matching is on the hierarchy LEAF ("/psu/12V" -> "12V", the WS3-006 convention) and case-insensitive.
// The zero value is not usable; build one with DefaultRoleVocab or BuildRoleVocab.
//
// The net vocabularies classify NET names; supplyPin classifies a component's PIN names (which supply
// a part CONSUMES, for the WS3-072 POWER_IN stamp). supplyPin is stricter than rail. A supply PIN is
// named VDD/VIN, never "3V3", and a bare "+" is a polarized-part terminal, so the net-name forms (^+,
// digit-then-V) and the supply OUTPUT name VOUT are absent from it.
type RoleVocab struct {
	// These are the EFFECTIVE patterns the vocabulary was built from. A caller can read back what a
	// project installed rather than only asking yes/no questions. The message is embedded by POINTER
	// because a protobuf-go message holds a DoNotCopy. A value embedding would make every RoleVocab
	// copy a vet copylocks error.
	*configpb.NamingLexicon

	// The compiled form is derived from the patterns above at construction and never written again,
	// so it cannot go stale against them. Replace a vocabulary by building a new one, never by
	// reaching in.
	rail, ground, feedback, switching, control, gateDrive, i2c, supplyPin, exposedPad vocab
	// negativeRail names a rail below ground (agni issue 1953). It is not subtracted from rail.
	negativeRail vocab
	// Transistor TERMINAL pin names (WS3-117), each its own vocabulary because a house can spell them
	// independently. They are read ONLY where the component's class is a transistor (see classifyPinRole),
	// because bare "S" and "D" mean something on almost every part and an ungated match would mis-role
	// most of a design. A wrong role is worse than a missing one, since a topology rule then walks a
	// path that does not exist.
	gate, source, drain vocab
	// anode and cathode are the diode family's terminals, under the same gate. feedbackPin and
	// switchingPin read a regulator's own pins, and noConnect reads a net that its designer left open.
	anode, cathode, feedbackPin, switchingPin, noConnect vocab
	// cableSupply narrows supplyPin to the pins that draw on a cable's bus (agni issue 1934).
	cableSupply vocab
	// voltage reads a net name's tokens as a nominal voltage, through each pattern's capture groups.
	voltage vocab
	// keys is the key schema the assignments were checked against: the engine's and the lexicon's
	// (agni 2413).
	keys keySchema
	// attrs lists the attribute keys to read a part number, a value and a do-not-populate flag from.
	attrs attrVocab
	// makers maps each maker's name and alias, as makerKey compares them, to the maker's name.
	makers map[string]string
	// assigns are the default pack's assignments and the lexicon's own, compiled (agni 2412).
	assigns []*assignment
	// pinAssigns are the lexicon's assignments that select one pin of a part number (agni 2417).
	pinAssigns []*pinAssignment
	// inferRail is NetNameVocab.infer_rail_from_supply_pins, resolved (absent reads as on).
	inferRail bool
	// throughPairs are PinNameVocab.through_pair's templates, compiled.
	throughPairs []pinPair
}

// vocab is one compiled vocabulary. A name is in it when a pattern matches and no exclusion does.
// Each pattern keeps its source text, so a role can say which pattern gave it.
type vocab struct {
	pats, excl []*regexp.Regexp
	src        []string
}

// match returns the pattern that matched a name's hierarchy leaf, or "" when the name is not in v.
func (v vocab) match(name string) string { return v.matchWhole(roleLeaf(name)) }

// matchWhole is match over the name as written, for a vocabulary where a hierarchy separator means
// nothing.
func (v vocab) matchWhole(name string) string {
	for _, x := range v.excl {
		if x.MatchString(name) {
			return ""
		}
	}
	for i, p := range v.pats {
		if p.MatchString(name) {
			return v.src[i]
		}
	}
	return ""
}

// defaultLexicon is the built-in naming policy, in the SAME schema as a project's conventions
// section, so the engine, the wire and the viewer read one definition of the vocabularies (C2). A
// hand-written Go twin lost three vocabularies twice (WS3-117, agni 680).
// docsite/content/guide/naming-conventions.md explains the four "named after a rail, not a rail"
// roles.
func defaultLexicon() *configpb.NamingLexicon {
	vp := func(pats ...string) *configpb.VocabPatterns { return &configpb.VocabPatterns{Patterns: pats} }
	return &configpb.NamingLexicon{
		Net: &configpb.NetNameVocab{
			// The six role vocabularies and voltage are the default pack's assignments
			// (defaultpack.yaml), and the lexicon shows their patterns here (agni 2414).
			Rail:      packVocab("rail"),
			Ground:    packVocab("ground"),
			Feedback:  packVocab("feedback"),
			Switching: packVocab("switching"),
			Control:   packVocab("control"),
			GateDrive: packVocab("gate_drive"),
			// negativeRail matches a rail below ground: a VEE or VNEG prefix, or a "-" before the
			// digits-then-V form ("-12V", "-5V0"), so an LED to it is not read as reversed (agni 1953).
			NegativeRail: vp(`^VEE`, `^VNEG`, `^-[0-9]+V`),
			// i2c matches SDA or SCL as a whole token, so SPI_SCLK and MISCL do not match. An I2S data
			// line named after its SDA pin (I2S0_RX_SDA) is excluded (agni 1255).
			I2C: &configpb.VocabPatterns{
				Patterns: []string{`(^|[^A-Z])(SDA|SCL)([^A-Z]|$)`},
				Exclude:  []string{`(^|[^A-Z])I2S`},
			},
			InferRailFromSupplyPins: proto.Bool(true),
			// noConnect matches a designer's own no-connect spelling. A tool's stub name is not one, so
			// KiCad's "unconnected-(...)" is left out (agni 1019).
			NoConnect: vp(`^no_connect`, `^nc_`),
			// In diffPair, _DP is listed so a USB D+ spelled that way keeps its D.
			DiffPair: &configpb.DiffPairVocab{Pairs: []*configpb.DiffSuffix{
				{Positive: "_DP", Negative: "_DN"}, {Positive: "_P", Negative: "_N"}, {Positive: "+", Negative: "-"},
			}},
			Voltage: packVocab("voltage"),
		},
		// Attribute keys, each list matched without regard to case. A do-not-populate key's values
		// include KiCad's yes and a house field's own DNP or y (HackRF One, MNT Reform).
		Attribute: &configpb.AttributeVocab{
			Mpn:          &configpb.AttributeKeys{Keys: append([]string{}, MPNAliases...)},
			Value:        &configpb.AttributeKeys{Keys: append([]string{}, valueAttrKeys...)},
			Dnp:          &configpb.AttributeKeys{Keys: []string{"dnp"}},
			DnpValues:    &configpb.AttributeKeys{Keys: []string{"yes", "true", "1", "y", "dnp"}},
			Manufacturer: &configpb.AttributeKeys{Keys: append([]string{}, manufacturerAttrKeys...)},
		},
		// The other names a maker is stated under (agni issue 2503).
		Manufacturer: builtinMakerVocab(),
		Pin: &configpb.PinNameVocab{
			// supplyPin matches a power-supply INPUT pin name by prefix (VDD covers VDDA/VDDIO/VDDQ, VCC
			// covers VCCIO). It is stricter than rail (see the RoleVocab doc). Two families start with a
			// supply word and are signals (agni issue 1361). A numbered input port's pins are one, such
			// as a video port's VIN1A_D10 and VIN2A_CLK. A supply's detect or sense pin is the other, such
			// as VBUS_DET and VCC_SENSE.
			Supply: &configpb.VocabPatterns{
				Patterns: []string{`^(VCC|VDD|VIN|VBAT|VBUS|VSUP|VPP|AVDD|DVDD|VAUX|VCORE|VEE)`},
				Exclude:  []string{`^VIN[0-9]+[A-Z]_`, `_(DET|SENSE)$`},
			},
			// Transistor terminals, whole-name anchored, because even inside the class gate an
			// unanchored "S" would match SDA, SCLK and SENSE.
			Gate:   vp(`^G$`, `^GATE$`),
			Source: vp(`^S$`, `^SOURCE$`, `^SRC$`),
			Drain:  vp(`^D$`, `^DRAIN$`, `^DRN$`),
			// exposedPad matches a package's exposed thermal pad, whole-name anchored (agni 935).
			ExposedPad: vp(`^(EP|EPAD|EXP|PAD|EXPOSED_?PAD|THERMAL_?PAD)$`),
			// Diode polarity, whole-name anchored, because CLKA must not read as an anode. An RGB LED
			// names its per-channel anodes RA, GA, BA or its cathodes RK, GK, BK (agni 1960).
			Anode:   vp(`^(A|AN|ANODE|\+)$`, `^[RGB]A$`),
			Cathode: vp(`^(K|C|KATHODE|CATHODE|CAT|-)$`, `^[RGB]K$`),
			// A regulator's own pins, with an optional prefix and bank number (SW1, FB2, BUCK1_FB).
			Feedback:  vp(`(^|_)(FB|VFB|FEEDBACK|VSENSE|SENSE|SNS)[0-9]*$`),
			Switching: vp(`(^|_)(SW|BOOT|PHASE|LX)[0-9]*$`),
			// A supply pin fed from a cable's bus (agni 1934). A PD controller names its sink path
			// VBUS1 and VBUS2, and a USB device names its bus input VBUS.
			CableSupply: vp(`^VBUS`),
			// Pins that carry one signal across a part (agni 1338). A{n} and B{n} name a level
			// translator's two sides (TXS0104, 74LVC245), {n}A and {n}Y a buffer's input and output
			// (74LVC2G07), and SDA1/SDA2 and SCL1/SCL2 an I2C translator's (PCA9306).
			ThroughPair: &configpb.PinPairVocab{Pairs: []*configpb.PinPair{
				{A: "A{n}", B: "B{n}"}, {A: "{n}A", B: "{n}Y"}, {A: "SDA1", B: "SDA2"}, {A: "SCL1", B: "SCL2"},
			}},
		},
	}
}

// DefaultRoleVocab is the built-in lexicon, compiled. A project's config merges onto (or replaces)
// these; see BuildRoleVocab.
func DefaultRoleVocab() *RoleVocab {
	v, err := BuildRoleVocab(nil)
	if err != nil {
		panic("classify: the built-in naming lexicon does not compile: " + err.Error())
	}
	return v
}

func roleLeaf(name string) string {
	if i := strings.LastIndex(name, "/"); i >= 0 {
		return name[i+1:]
	}
	return name
}

// IsRail through IsGateDrive classify a NET name against the vocabulary. IsSupplyPin classifies a
// component's PIN name as a power-supply input, a stricter vocabulary (see the type doc).
func (v *RoleVocab) IsRail(name string) bool      { return v.rail.match(name) != "" }
func (v *RoleVocab) IsGround(name string) bool    { return v.ground.match(name) != "" }
func (v *RoleVocab) IsFeedback(name string) bool  { return v.feedback.match(name) != "" }
func (v *RoleVocab) IsSwitching(name string) bool { return v.switching.match(name) != "" }
func (v *RoleVocab) IsControl(name string) bool   { return v.control.match(name) != "" }
func (v *RoleVocab) IsGateDrive(name string) bool { return v.gateDrive.match(name) != "" }

// IsNegativeRail classifies a NET name as a rail below ground, such as VEE (agni issue 1953). Such a
// name is usually a rail too, so a rule asks this only where the rail's polarity matters.
func (v *RoleVocab) IsNegativeRail(name string) bool { return v.negativeRail.match(name) != "" }
func (v *RoleVocab) IsSupplyPin(name string) bool    { return v.supplyPin.match(name) != "" }

// IsI2C classifies a NET name as an I2C bus line, and IsExposedPad a PIN name as a package's exposed
// pad. InfersRails reports whether a supply-fed net may be read as a rail by a later name token.
func (v *RoleVocab) IsI2C(name string) bool        { return v.i2c.match(name) != "" }
func (v *RoleVocab) IsExposedPad(name string) bool { return v.exposedPad.match(name) != "" }
func (v *RoleVocab) InfersRails() bool             { return v.inferRail }

// IsGate / IsSource / IsDrain classify a TRANSISTOR's pin name. The caller must apply the class gate,
// because these vocabularies are short and collide on any other part (see the type doc).
func (v *RoleVocab) IsGate(name string) bool   { return v.gate.match(name) != "" }
func (v *RoleVocab) IsSource(name string) bool { return v.source.match(name) != "" }
func (v *RoleVocab) IsDrain(name string) bool  { return v.drain.match(name) != "" }

// IsAnode and IsCathode classify a diode-family pin name, whole, and the caller applies the class gate.
func (v *RoleVocab) IsAnode(name string) bool   { return v.anode.matchWhole(name) != "" }
func (v *RoleVocab) IsCathode(name string) bool { return v.cathode.matchWhole(name) != "" }

// IsFeedbackPin and IsSwitchingPin classify a part's PIN name as a regulator's feedback or switch pin.
func (v *RoleVocab) IsFeedbackPin(name string) bool  { return v.feedbackPin.match(name) != "" }
func (v *RoleVocab) IsSwitchingPin(name string) bool { return v.switchingPin.match(name) != "" }

// IsCableSupplyPin classifies a part's PIN name as a supply input fed from a cable's bus. The name has
// to be a supply pin as well, so supply's exclusions (VBUS_DET) hold here too.
func (v *RoleVocab) IsCableSupplyPin(name string) bool {
	return v.cableSupply.match(name) != "" && v.IsSupplyPin(name)
}

// IsNoConnect reports whether a net's name says its designer left it unconnected on purpose.
func (v *RoleVocab) IsNoConnect(name string) bool { return v.noConnect.match(name) != "" }

// DiffNegative returns the complementary net name for a differential pair's positive member, and
// ok=false when the name is not one. The longest matching positive suffix wins, and each letter of the
// complement's suffix takes the case of the letter it replaces, so usb_p reads usb_n and USB_dP reads
// USB_dN. A negative suffix longer than the positive takes the last letter's case for the rest.
func (v *RoleVocab) DiffNegative(name string) (string, bool) {
	var best *configpb.DiffSuffix
	up := strings.ToUpper(name)
	for _, p := range v.GetNet().GetDiffPair().GetPairs() {
		if strings.HasSuffix(up, strings.ToUpper(p.GetPositive())) && len(p.GetPositive()) > len(best.GetPositive()) {
			best = p
		}
	}
	if best == nil {
		return "", false
	}
	cut := len(name) - len(best.GetPositive())
	return name[:cut] + casedLike(best.GetNegative(), name[cut:]), true
}

// NominalVoltage reads a rail's nominal voltage off its net name (3V3 -> 3.3). A directionless
// netlist has no other voltage evidence. Each token is matched whole against the voltage
// vocabulary. ok is false when no token reads or two disagree ("12V_TO_5V"), and every voltage rule
// relies on that refusal.
func (v *RoleVocab) NominalVoltage(name string) (volts float64, ok bool) {
	volts, _, ok = v.NominalVoltageWhy(name)
	return volts, ok
}

// NominalVoltageWhy is NominalVoltage with the voltage pattern that read the name. When several
// tokens read the same voltage, the first token's pattern is the one returned.
func (v *RoleVocab) NominalVoltageWhy(name string) (volts float64, why string, ok bool) {
	found := false
	for _, tok := range strings.FieldsFunc(strings.ToUpper(name), func(r rune) bool {
		return !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r == '.' || r == '+')
	}) {
		got, pat, read := v.voltage.volts(tok)
		if !read {
			continue
		}
		if found && got != volts {
			return 0, "", false
		}
		if !found {
			why = pat
		}
		volts, found = got, true
	}
	return volts, why, found
}

// volts reads one token through the first pattern that matches it. The whole volts come from its
// first group, and the fraction from the first later group that matched. pat is that pattern's text.
func (v vocab) volts(tok string) (volts float64, pat string, ok bool) {
	for _, x := range v.excl {
		if x.MatchString(tok) {
			return 0, "", false
		}
	}
	for i, p := range v.pats {
		m := p.FindStringSubmatch(tok)
		if m == nil {
			continue
		}
		if g := p.SubexpIndex(PropVolts); g >= 0 {
			if f, ok := ParseVolts(m[g]); ok {
				return f, v.src[i], true
			}
			continue
		}
		num := m[1]
		for _, frac := range m[2:] {
			if frac != "" {
				num += "." + frac
				break
			}
		}
		if f, err := strconv.ParseFloat(num, 64); err == nil {
			return f, v.src[i], true
		}
	}
	return 0, "", false
}

// casedLike spells suffix in the case of like, letter by letter.
func casedLike(suffix, like string) string {
	out := []byte(suffix)
	for i := range out {
		j := min(i, len(like)-1)
		if c := like[j]; c >= 'a' && c <= 'z' {
			out[i] = strings.ToLower(string(out[i]))[0]
		} else if c >= 'A' && c <= 'Z' {
			out[i] = strings.ToUpper(string(out[i]))[0]
		}
	}
	return string(out)
}

// activeRoleVocab is the process-level lexicon, set once at startup and read by check's Is*Name
// helpers and by StampNetRoles. A read carrying its own conventions uses a Lexicon instead; see
// lexicon.go for the split.
var activeRoleVocab = DefaultRoleVocab()

// SetActiveRoleVocab replaces the process-level lexicon (agni serve installs its server default this
// way). Passing nil restores the defaults. It must run before ingestion (ReadDesign), since
// StampNetRoles stamps net.role with the active vocab.
func SetActiveRoleVocab(v *RoleVocab) {
	if v == nil {
		v = DefaultRoleVocab()
	}
	activeRoleVocab = v
}

// ActiveRoleVocab returns the process-level lexicon currently in effect (the defaults unless a project
// config replaced it), so a caller can inspect what was installed.
func ActiveRoleVocab() *RoleVocab { return activeRoleVocab }

// BuildRoleVocab merges a project's overrides onto the built-in lexicon and compiles the result,
// VALIDATING every pattern, since config is operator input and a bad regex should be a returned
// error rather than a panic. A nil override yields the built-ins. Patterns are RE2, matched
// case-insensitively on the hierarchy leaf (write ^/$ for whole-leaf anchoring).
func BuildRoleVocab(over *configpb.NamingLexicon) (*RoleVocab, error) {
	merged := mergeLexicon(defaultLexicon(), over)
	v := &RoleVocab{NamingLexicon: merged}
	net, pin := merged.GetNet(), merged.GetPin()
	for _, d := range []struct {
		name string
		src  *configpb.VocabPatterns
		dst  *vocab
	}{
		{"rail", net.GetRail(), &v.rail},
		{"ground", net.GetGround(), &v.ground},
		{"feedback", net.GetFeedback(), &v.feedback},
		{"switching", net.GetSwitching(), &v.switching},
		{"control", net.GetControl(), &v.control},
		{"gate_drive", net.GetGateDrive(), &v.gateDrive},
		{"negative_rail", net.GetNegativeRail(), &v.negativeRail},
		{"i2c", net.GetI2C(), &v.i2c},
		{"supply_pin", pin.GetSupply(), &v.supplyPin},
		{"exposed_pad", pin.GetExposedPad(), &v.exposedPad},
		{"gate", pin.GetGate(), &v.gate},
		{"source", pin.GetSource(), &v.source},
		{"drain", pin.GetDrain(), &v.drain},
		{"no_connect", net.GetNoConnect(), &v.noConnect},
		{"anode", pin.GetAnode(), &v.anode},
		{"cathode", pin.GetCathode(), &v.cathode},
		{"feedback_pin", pin.GetFeedback(), &v.feedbackPin},
		{"switching_pin", pin.GetSwitching(), &v.switchingPin},
		{"cable_supply", pin.GetCableSupply(), &v.cableSupply},
		{"voltage", net.GetVoltage(), &v.voltage},
	} {
		out, err := compileVocab(d.src)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", d.name, err)
		}
		*d.dst = out
	}
	for i, re := range v.voltage.pats {
		if re.NumSubexp() == 0 {
			return nil, fmt.Errorf("voltage: pattern %q has no capture group, so it cannot say how many volts", v.voltage.src[i])
		}
	}
	for _, p := range net.GetDiffPair().GetPairs() {
		if p.GetPositive() == "" || p.GetNegative() == "" {
			return nil, fmt.Errorf("diff_pair: a pair needs both a positive and a negative suffix, got %q and %q", p.GetPositive(), p.GetNegative())
		}
	}
	for _, p := range pin.GetThroughPair().GetPairs() {
		pp, err := compilePinPair(p)
		if err != nil {
			return nil, fmt.Errorf("through_pair: %w", err)
		}
		v.throughPairs = append(v.throughPairs, pp)
	}
	v.inferRail = net.GetInferRailFromSupplyPins()
	v.attrs = buildAttrVocab(merged.GetAttribute())
	v.makers = compileMakers(merged.GetManufacturer())
	keys, err := compileKeys(defaultPack().GetKeys(), merged.GetKeys())
	if err != nil {
		return nil, err
	}
	v.keys = keys
	assigns, err := buildAssignments(merged, over)
	if err != nil {
		return nil, err
	}
	for _, a := range assigns {
		if err := a.checkKeys(keys); err != nil {
			return nil, err
		}
		a.keys = keys
	}
	v.assigns = assigns
	pins, err := buildPinAssignments(merged, assigns)
	if err != nil {
		return nil, err
	}
	for _, p := range pins {
		for _, kv := range p.sets {
			if err := keys.checkSet(p.name, kv[0], kv[1]); err != nil {
				return nil, err
			}
		}
	}
	v.pinAssigns = pins
	return v, nil
}

// mergeLexicon resolves a project's overrides against the built-ins, vocabulary by vocabulary, and
// returns the EFFECTIVE lexicon. RoleVocab embeds that value, so reading the patterns back off a
// vocabulary answers what it actually matches rather than what was shipped.
func mergeLexicon(base, over *configpb.NamingLexicon) *configpb.NamingLexicon {
	if over == nil {
		return base
	}
	bn, bp := base.GetNet(), base.GetPin()
	on, op := over.GetNet(), over.GetPin()
	out := &configpb.NamingLexicon{
		Net: &configpb.NetNameVocab{
			Rail:         mergeVocab(bn.GetRail(), on.GetRail()),
			Ground:       mergeVocab(bn.GetGround(), on.GetGround()),
			Feedback:     mergeVocab(bn.GetFeedback(), on.GetFeedback()),
			Switching:    mergeVocab(bn.GetSwitching(), on.GetSwitching()),
			Control:      mergeVocab(bn.GetControl(), on.GetControl()),
			GateDrive:    mergeVocab(bn.GetGateDrive(), on.GetGateDrive()),
			NegativeRail: mergeVocab(bn.GetNegativeRail(), on.GetNegativeRail()),
			I2C:          mergeVocab(bn.GetI2C(), on.GetI2C()),
			NoConnect:    mergeVocab(bn.GetNoConnect(), on.GetNoConnect()),
			DiffPair:     mergeDiffPairs(bn.GetDiffPair(), on.GetDiffPair()),
			Voltage:      mergeVocab(bn.GetVoltage(), on.GetVoltage()),
			// A project that says nothing keeps the built-in setting; one that says false turns it off.
			InferRailFromSupplyPins: bn.InferRailFromSupplyPins,
		},
		Pin: &configpb.PinNameVocab{
			Supply:      mergeVocab(bp.GetSupply(), op.GetSupply()),
			Gate:        mergeVocab(bp.GetGate(), op.GetGate()),
			Source:      mergeVocab(bp.GetSource(), op.GetSource()),
			Drain:       mergeVocab(bp.GetDrain(), op.GetDrain()),
			ExposedPad:  mergeVocab(bp.GetExposedPad(), op.GetExposedPad()),
			Anode:       mergeVocab(bp.GetAnode(), op.GetAnode()),
			Cathode:     mergeVocab(bp.GetCathode(), op.GetCathode()),
			Feedback:    mergeVocab(bp.GetFeedback(), op.GetFeedback()),
			Switching:   mergeVocab(bp.GetSwitching(), op.GetSwitching()),
			ThroughPair: mergePinPairs(bp.GetThroughPair(), op.GetThroughPair()),
			CableSupply: mergeVocab(bp.GetCableSupply(), op.GetCableSupply()),
		},
	}
	if on != nil && on.InferRailFromSupplyPins != nil {
		out.Net.InferRailFromSupplyPins = on.InferRailFromSupplyPins
	}
	out.Attribute = mergeAttributes(base.GetAttribute(), over.GetAttribute())
	out.Manufacturer = mergeMakers(base.GetManufacturer(), over.GetManufacturer())
	// A project's keys are added to the base's, and a key both declare takes the project's.
	if len(base.GetKeys())+len(over.GetKeys()) > 0 {
		out.Keys = map[string]*configpb.KeySpec{}
		for k, v := range base.GetKeys() {
			out.Keys[k] = v
		}
		for k, v := range over.GetKeys() {
			out.Keys[k] = v
		}
	}
	// A project's assignments follow the base's.
	out.Assign = append(append([]*configpb.Assignment{}, base.GetAssign()...), over.GetAssign()...)
	// The class block is a project's alone; there is no built-in set to merge it against.
	if cls := over.GetClass(); len(cls) > 0 {
		out.Class = cls
	}
	return out
}

// mergeVocab applies one vocabulary's override. Patterns are ADDED to the built-ins unless replace is
// set, in which case they become the whole set. Replace with no patterns yields an empty vocabulary,
// and a project turns a built-in role off that way.
func mergeVocab(base, over *configpb.VocabPatterns) *configpb.VocabPatterns {
	if over == nil || (len(over.GetPatterns()) == 0 && len(over.GetExclude()) == 0 && !over.GetReplace()) {
		return base
	}
	if over.GetReplace() {
		return &configpb.VocabPatterns{Patterns: over.GetPatterns(), Exclude: over.GetExclude(), Replace: true}
	}
	return &configpb.VocabPatterns{
		Patterns: append(append([]string{}, base.GetPatterns()...), over.GetPatterns()...),
		Exclude:  append(append([]string{}, base.GetExclude()...), over.GetExclude()...),
	}
}

// mergeDiffPairs is mergeVocab for the suffix pairs.
func mergeDiffPairs(base, over *configpb.DiffPairVocab) *configpb.DiffPairVocab {
	if over == nil {
		return base
	}
	if over.GetReplace() {
		return over
	}
	return &configpb.DiffPairVocab{Pairs: append(append([]*configpb.DiffSuffix{}, base.GetPairs()...), over.GetPairs()...)}
}

// mergePinPairs is mergeVocab for the through pairs.
func mergePinPairs(base, over *configpb.PinPairVocab) *configpb.PinPairVocab {
	if over == nil {
		return base
	}
	if over.GetReplace() {
		return over
	}
	return &configpb.PinPairVocab{Pairs: append(append([]*configpb.PinPair{}, base.GetPairs()...), over.GetPairs()...)}
}

// pinPair is one through pair, compiled. Each side matches a whole pin name, and a "{n}" in the
// template captures the channel number the other side is spelled with.
type pinPair struct {
	src  *configpb.PinPair
	a, b *regexp.Regexp
}

func compilePinPair(p *configpb.PinPair) (pinPair, error) {
	a, b := p.GetA(), p.GetB()
	if a == "" || b == "" {
		return pinPair{}, fmt.Errorf("a pair needs both names, got %q and %q", a, b)
	}
	if strings.Contains(a, "{n}") != strings.Contains(b, "{n}") {
		return pinPair{}, fmt.Errorf("%q and %q: {n} must appear in both names or neither", a, b)
	}
	re := func(t string) *regexp.Regexp {
		head, tail, _ := strings.Cut(t, "{n}")
		pat := regexp.QuoteMeta(head)
		if strings.Contains(t, "{n}") {
			pat += `(\d+)` + regexp.QuoteMeta(tail)
		}
		return regexp.MustCompile(`(?i)^` + pat + `$`)
	}
	return pinPair{src: p, a: re(a), b: re(b)}, nil
}

// spell writes a template with its channel number.
func spell(t, n string) string { return strings.Replace(t, "{n}", n, 1) }

// ThroughPartners returns the pin names that carry a pin's signal across its part, from the through
// pairs, in the order the pairs are listed. A name on neither side of any pair answers none. The
// caller looks the names up among the part's own pins, since a pair only holds where the part has
// both.
func (v *RoleVocab) ThroughPartners(name string) []string {
	var out []string
	name = strings.TrimSpace(name)
	for _, p := range v.throughPairs {
		if m := p.a.FindStringSubmatch(name); m != nil {
			out = append(out, spell(p.src.GetB(), at(m, 1)))
		}
		if m := p.b.FindStringSubmatch(name); m != nil {
			out = append(out, spell(p.src.GetA(), at(m, 1)))
		}
	}
	return out
}

func at(m []string, i int) string {
	if i < len(m) {
		return m[i]
	}
	return ""
}

// compileVocab compiles one vocabulary's patterns and exclusions, case-insensitively.
func compileVocab(v *configpb.VocabPatterns) (vocab, error) {
	pats, err := compilePatterns(v.GetPatterns())
	if err != nil {
		return vocab{}, err
	}
	excl, err := compilePatterns(v.GetExclude())
	if err != nil {
		return vocab{}, fmt.Errorf("exclude: %w", err)
	}
	return vocab{pats: pats, excl: excl, src: v.GetPatterns()}, nil
}

func compilePatterns(pats []string) ([]*regexp.Regexp, error) {
	if len(pats) == 0 {
		return nil, nil
	}
	out := make([]*regexp.Regexp, 0, len(pats))
	for _, p := range pats {
		re, err := regexp.Compile("(?i)" + p)
		if err != nil {
			return nil, fmt.Errorf("pattern %q: %w", p, err)
		}
		out = append(out, re)
	}
	return out, nil
}

// StampNetRoles fills each net's roles SET once at ingestion (WS3-072), so the core reads a normalized
// net.role fact instead of re-running name matching per net per rule. It recomputes and overwrites. A
// net matching no vocabulary gets an empty set. Consumers read that as "no role", the same way an
// empty device_classes reads as "unknown". This is the process-level form of (*Lexicon).StampNetRoles.
func StampNetRoles(d *ir.Design) { ActiveLexicon().StampNetRoles(d) }

// RoleTokens returns a net's role tokens, dropping the evidence. It is for the many callers that ask
// WHICH roles rather than how each was established. A caller that needs the source reads the NetRole
// values, or asks check.NetRoleSource.
func RoleTokens(n *ir.Net) []string {
	roles := n.GetRoles()
	if len(roles) == 0 {
		return nil
	}
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		out = append(out, RoleToken(r.GetRoleKind()))
	}
	return out
}

// NetRoles returns a net's roles, dropping the evidence. It is the typed counterpart of RoleTokens,
// for a caller comparing against the vocabulary rather than rendering it.
func NetRoles(n *ir.Net) []ir.Role {
	roles := n.GetRoles()
	if len(roles) == 0 {
		return nil
	}
	out := make([]ir.Role, 0, len(roles))
	for _, r := range roles {
		out = append(out, r.GetRoleKind())
	}
	return out
}

// ConventionRoles builds a role set as a naming convention would stamp it, for an IR assembled by hand
// rather than by the ingestion pass (a test fixture, an overlay composing a design in memory). It
// names CONVENTION explicitly rather than leaving the source unspecified, so a hand-built net states
// the same thing the pass would have stated about the same name.
func ConventionRoles(roles ...ir.Role) []*ir.NetRole {
	out := make([]*ir.NetRole, 0, len(roles))
	for _, r := range roles {
		out = append(out, &ir.NetRole{RoleKind: r, Source: ir.RoleSource_ROLE_SOURCE_CONVENTION})
	}
	return out
}

// AddNetRole merges one role fact into a net's set, keeping the STRONGER evidence when that role is
// already present. Every evidence tier merges through it, both the ingestion pass (names and format
// declarations) and the params tier (a datasheet's pin functions). A declared ground whose name also
// spells "GND" keeps its declared source, and running a pass twice merges rather than duplicating.
func AddNetRole(n *ir.Net, role ir.Role, src ir.RoleSource) { addNetRoleWhy(n, role, src, "", "") }

// AddNetRoleWhy is AddNetRole with a reason for the role and the producer that made the claim, in
// PropertySource.producer's form. The reason and the producer go with the stronger evidence, so a
// role upgraded to a stronger source takes that source's reason and producer.
func AddNetRoleWhy(n *ir.Net, role ir.Role, src ir.RoleSource, why, producer string) {
	addNetRoleWhy(n, role, src, why, producer)
}

func addNetRoleWhy(n *ir.Net, role ir.Role, src ir.RoleSource, why, producer string) {
	if role == ir.Role_ROLE_UNSPECIFIED {
		return
	}
	for _, r := range n.GetRoles() {
		if r.GetRoleKind() == role {
			if src > r.GetSource() {
				r.Source = src
				r.Reason = why
				r.Producer = producer
			}
			return
		}
	}
	n.Roles = append(n.Roles, &ir.NetRole{RoleKind: role, Source: src, Reason: why, Producer: producer})
}

// rolesFor is the per-net projection StampNetRoles applies. It emits the role the SOURCE declared
// (if any), then every role the NAME's assignments establish once overrides apply, in the default
// pack's order and without repeats. A rail-named feedback node ("VCC1V2_FB") gets feedback alone,
// since the pack's feedback assignment overrides rail (agni 2414). The declared role is UNIONED with
// the name reading rather than replacing it, because a source that says GROUND does not thereby say
// "and nothing else".
func rolesFor(v *RoleVocab, n *ir.Net) []*ir.NetRole {
	stub := &ir.Net{}
	// A token outside the enum is a reader bug. It is dropped because StampNetRoles has no error
	// channel, and AttrDeclaredRole's contract is a valid token or nothing.
	if declared, ok := ParseRole(n.GetAttributes()[AttrDeclaredRole]); ok {
		AddNetRole(stub, declared, ir.RoleSource_ROLE_SOURCE_DECLARED)
	}
	for _, c := range v.NameRoles(n.GetName()) {
		role, _ := ParseRole(c.Value)
		addNetRoleWhy(stub, role, ir.RoleSource_ROLE_SOURCE_CONVENTION, c.Rule, c.Producer)
	}
	return stub.Roles
}
