package classify

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// ProducerAssign prefixes an assignment's name in a claim's producer, such as "assign:rail".
const ProducerAssign = "assign:"

// keyName is the spelling a property key takes, in a group name or in sets.
var keyName = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// NameClaim is one property an assignment claims for a net, read off the net's name (agni 2412).
type NameClaim struct {
	Key, Value string
	// Num and Unit hold a numeric key's value, such as 3.3 and "V" for volts. Num is nil otherwise.
	Num  *float64
	Unit string
	// Min and Max widen Num by the key's tolerance, so a 3V3 name reads 3.135 to 3.465 V under the
	// default 5% (agni 2413). Both are nil for a key that is not a voltage or a current.
	Min, Max *float64
	// Producer is "assign:<name>", Origin is "builtin" or "conventions" for the pattern that matched,
	// and Rule says which pattern matched, as a sentence.
	Producer, Origin, Rule string
	// OverriddenBy is the producer of an assignment that beat this one on this net, or "".
	OverriddenBy string
	// ConflictsWith is the producer of another assignment that sets this key on this net to a
	// different value, where neither beats the other (agni 2415). Neither claim counts. It is "" for
	// a claim with no such conflict.
	ConflictsWith string
}

// assignPattern is one compiled pattern of an assignment, with the layer it came from.
type assignPattern struct {
	re     *regexp.Regexp
	src    string
	origin string
	// positional reads the first group as whole volts and the first later group that matched as the
	// fraction, as a voltage vocabulary pattern with no named group always has.
	positional bool
}

// assignment is one compiled Assignment.
type assignment struct {
	name      string
	pats      []assignPattern
	excl      []*regexp.Regexp
	nameIs    string
	isOrigin  string
	sets      [][2]string
	overrides []string
	yieldsTo  []string
	tokens    bool
	// keys is the schema the assignment's values are read under. Nil reads volts alone as a number,
	// as before keys had types.
	keys keySchema
}

// beats reports whether a beats b on a net both select: a names b in its overrides, or b names a in
// its yields_to.
func (a *assignment) beats(b *assignment) bool {
	return slices.Contains(a.overrides, b.name) || slices.Contains(b.yieldsTo, a.name)
}

// compileAssignment compiles one Assignment from a layer. The patterns come from the message unless
// pats is given.
func compileAssignment(a *configpb.Assignment, origin string) (*assignment, error) {
	if a.GetName() == "" {
		return nil, fmt.Errorf("an assignment needs a name")
	}
	if t := a.GetAppliesTo(); t != "" && t != "net" {
		return nil, fmt.Errorf("assignment %s: applies_to %q, but only net and pin are read today", a.GetName(), t)
	}
	if a.GetPin() != nil {
		return nil, fmt.Errorf("assignment %s: pin selects a part's pin, so it needs applies_to: pin", a.GetName())
	}
	if len(a.GetMatch()) > 0 && a.GetNameIs() != "" {
		return nil, fmt.Errorf("assignment %s: give match or name_is, not both", a.GetName())
	}
	out := &assignment{name: a.GetName(), overrides: a.GetOverrides(), yieldsTo: a.GetYieldsTo(), tokens: a.GetTokens(), nameIs: a.GetNameIs(), isOrigin: origin}
	for _, p := range a.GetMatch() {
		re, err := regexp.Compile("(?i)" + p)
		if err != nil {
			return nil, fmt.Errorf("assignment %s: pattern %q: %w", a.GetName(), p, err)
		}
		out.pats = append(out.pats, assignPattern{re: re, src: p, origin: origin})
	}
	excl, err := compilePatterns(a.GetExclude())
	if err != nil {
		return nil, fmt.Errorf("assignment %s: exclude: %w", a.GetName(), err)
	}
	out.excl = excl
	keys := make([]string, 0, len(a.GetSets()))
	for k := range a.GetSets() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out.sets = append(out.sets, [2]string{k, a.GetSets()[k]})
	}
	return out, out.check()
}

// check validates what a compiled assignment says: every key is spelled as a key, a role it sets is a
// role, a volts it sets reads as a voltage, and it sets something.
func (a *assignment) check() error {
	if len(a.pats) == 0 && a.nameIs == "" {
		return fmt.Errorf("assignment %s selects nothing: give match or name_is", a.name)
	}
	groups := false
	for _, p := range a.pats {
		for _, g := range p.re.SubexpNames()[1:] {
			if g == "" {
				continue
			}
			if !keyName.MatchString(g) {
				return fmt.Errorf("assignment %s: group %q is not a key name (lowercase letters, digits and _)", a.name, g)
			}
			groups = true
		}
		if p.positional {
			groups = true
		}
	}
	for _, kv := range a.sets {
		if !keyName.MatchString(kv[0]) {
			return fmt.Errorf("assignment %s: sets key %q is not a key name (lowercase letters, digits and _)", a.name, kv[0])
		}
		if kv[0] == PropRole {
			if _, ok := ParseRole(kv[1]); !ok {
				return fmt.Errorf("assignment %s: sets role %q, which is not a net role", a.name, kv[1])
			}
		}
		if kv[0] == PropVolts {
			if _, ok := ParseVolts(kv[1]); !ok {
				return fmt.Errorf("assignment %s: sets volts %q, which does not read as a voltage", a.name, kv[1])
			}
		}
	}
	if !groups && len(a.sets) == 0 {
		return fmt.Errorf("assignment %s sets nothing: give sets or a named group", a.name)
	}
	return nil
}

// checkKeys checks every key the assignment sets against the schema: each key its sets name, with
// its value, and each key a named group of a pattern reads (agni 2413). A group's text is read at
// match time, and a text that is not of the key's type makes no claim.
func (a *assignment) checkKeys(keys keySchema) error {
	for _, kv := range a.sets {
		if err := keys.checkSet(a.name, kv[0], kv[1]); err != nil {
			return err
		}
	}
	for _, p := range a.pats {
		if p.positional {
			if err := keys.checkGroup(a.name, PropVolts); err != nil {
				return err
			}
			continue
		}
		for _, g := range p.re.SubexpNames()[1:] {
			if g == "" {
				continue
			}
			if err := keys.checkGroup(a.name, g); err != nil {
				return err
			}
		}
	}
	return nil
}

// ParseVolts reads a voltage as a name spells it: 5V, +5V, 3V3, 12V0, 3.3V, or a bare number. It is
// the parser of the volts key until keys get types in a pack (agni 2413).
func ParseVolts(s string) (float64, bool) {
	s = strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(s)), "+")
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, true
	}
	whole, frac, ok := strings.Cut(s, "V")
	if !ok || whole == "" || !allDigits(frac) {
		return 0, false
	}
	if strings.Contains(whole, ".") && frac != "" {
		return 0, false
	}
	num := whole
	if frac != "" {
		num += "." + frac
	}
	f, err := strconv.ParseFloat(num, 64)
	return f, err == nil
}

func allDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// claim builds one claim, reading a volts value as a number. ok is false for a volts value that does
// not read, and that claim is dropped.
func (a *assignment) claim(key, value string, p assignPattern) (NameClaim, bool) {
	c := NameClaim{Key: key, Value: value, Producer: ProducerAssign + a.name, Origin: p.origin,
		Rule: "the name matches the " + a.name + " pattern " + p.src}
	if p.src == "" {
		c.Origin, c.Rule = a.isOrigin, "the name is "+a.nameIs
	}
	if spec, ok := a.keys[key]; ok {
		v, ok := spec.read(value)
		if !ok {
			return NameClaim{}, false
		}
		c.Value, c.Num, c.Unit = v.text, v.num, v.unit
		if v.num != nil {
			lo, hi := spec.widen(*v.num)
			c.Min, c.Max = &lo, &hi
		}
		return c, true
	}
	if key == PropVolts {
		v, ok := ParseVolts(value)
		if !ok {
			return NameClaim{}, false
		}
		c.Value, c.Num, c.Unit = strconv.FormatFloat(v, 'g', -1, 64), &v, "V"
	}
	return c, true
}

// read returns the claims the assignment makes from one matched text, or nil when nothing matches.
func (a *assignment) read(text string) []NameClaim {
	for _, x := range a.excl {
		if x.MatchString(text) {
			return nil
		}
	}
	for _, p := range a.pats {
		m := p.re.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		var out []NameClaim
		for _, kv := range a.sets {
			if c, ok := a.claim(kv[0], kv[1], p); ok {
				out = append(out, c)
			}
		}
		if p.positional {
			num := m[1]
			for _, frac := range m[2:] {
				if frac != "" {
					num += "." + frac
					break
				}
			}
			if c, ok := a.claim(PropVolts, num, p); ok {
				out = append(out, c)
			}
			return out
		}
		for i, g := range p.re.SubexpNames() {
			if i == 0 || g == "" || m[i] == "" {
				continue
			}
			if c, ok := a.claim(g, m[i], p); ok {
				out = append(out, c)
			}
		}
		return out
	}
	return nil
}

// claims returns the claims the assignment makes about a net name, before overrides.
func (a *assignment) claims(name string) []NameClaim {
	if a.nameIs != "" {
		if name != a.nameIs {
			return nil
		}
		var out []NameClaim
		for _, kv := range a.sets {
			if c, ok := a.claim(kv[0], kv[1], assignPattern{}); ok {
				out = append(out, c)
			}
		}
		return out
	}
	if !a.tokens {
		return a.read(roleLeaf(name))
	}
	// Token by token. A key that two tokens read differently reads nothing, and the first token to
	// read a key supplies its claim.
	var out []NameClaim
	seen := map[string]int{}
	conflict := map[string]bool{}
	for _, tok := range nameTokensOf(name) {
		for _, c := range a.read(tok) {
			if i, ok := seen[c.Key]; ok {
				if out[i].Value != c.Value {
					conflict[c.Key] = true
				}
				continue
			}
			seen[c.Key] = len(out)
			out = append(out, c)
		}
	}
	return slices.DeleteFunc(out, func(c NameClaim) bool { return conflict[c.Key] })
}

// nameTokensOf splits a name into the tokens a voltage is read from: runs of letters, digits, "." and
// "+", upper-cased.
func nameTokensOf(name string) []string {
	return strings.FieldsFunc(strings.ToUpper(name), func(r rune) bool {
		return !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r == '.' || r == '+')
	})
}

// NetNameClaims returns every claim the assignments make about a net name, in assignment order, with
// each claim that another matching assignment overrides marked by that assignment's producer (agni
// 2412, 2414). Then, among the claims no override beat, a key that two assignments set to different
// values marks every such claim with the producer of one that disagrees (agni 2415). Two assignments
// that agree on a value are two claims and no conflict.
func (v *RoleVocab) NetNameClaims(name string) []NameClaim {
	type matched struct {
		a      *assignment
		claims []NameClaim
	}
	var ms []matched
	for _, a := range v.assigns {
		if cs := a.claims(name); len(cs) > 0 {
			ms = append(ms, matched{a, cs})
		}
	}
	var out []NameClaim
	for _, m := range ms {
		by := ""
		for _, o := range ms {
			if o.a != m.a && o.a.beats(m.a) {
				by = ProducerAssign + o.a.name
				break
			}
		}
		for _, c := range m.claims {
			c.OverriddenBy = by
			out = append(out, c)
		}
	}
	markConflicts(out)
	return out
}

// markConflicts marks each counting claim whose key another assignment's counting claim sets to a
// different value. Each gets the producer of the first claim that disagrees with it.
func markConflicts(claims []NameClaim) {
	for i := range claims {
		c := &claims[i]
		if c.OverriddenBy != "" {
			continue
		}
		for _, o := range claims {
			if o.OverriddenBy == "" && o.Key == c.Key && o.Value != c.Value && o.Producer != c.Producer {
				c.ConflictsWith = o.Producer
				break
			}
		}
	}
}

// NameRoles returns the net roles a name's claims establish once overrides apply, in assignment
// order and without repeats. It is the reading StampNetRoles stamps, and the fallback a model uses
// for a net that skipped ingestion.
func (v *RoleVocab) NameRoles(name string) []NameClaim {
	var out []NameClaim
	seen := map[string]bool{}
	for _, c := range v.NetNameClaims(name) {
		if c.Key != PropRole || c.OverriddenBy != "" || c.ConflictsWith != "" || seen[c.Value] {
			continue
		}
		if _, ok := ParseRole(c.Value); !ok {
			continue
		}
		seen[c.Value] = true
		out = append(out, c)
	}
	return out
}

// NameHasRole reports whether a name's claims establish a role once overrides apply.
func (v *RoleVocab) NameHasRole(name string, role ir.Role) bool {
	for _, c := range v.NameRoles(name) {
		if c.Value == RoleToken(role) {
			return true
		}
	}
	return false
}

// OverridesAssignment reports whether an assignment that matches the name overrides the named
// assignment. The supply-pin pass asks it about rail, so a rail it infers is beaten where a name rail
// would be.
func (v *RoleVocab) OverridesAssignment(name, target string) bool {
	i := slices.IndexFunc(v.assigns, func(a *assignment) bool { return a.name == target })
	if i < 0 {
		return false
	}
	for _, a := range v.assigns {
		if a != v.assigns[i] && a.beats(v.assigns[i]) && len(a.claims(name)) > 0 {
			return true
		}
	}
	return false
}

// buildAssignments compiles the default pack's assignments with the effective lexicon's patterns for
// the vocabularies, then the lexicon's own assign list. over is the project's lexicon, read to tell
// which patterns came from it.
func buildAssignments(merged, over *configpb.NamingLexicon) ([]*assignment, error) {
	var out []*assignment
	names := map[string]bool{}
	add := func(a *assignment) error {
		if names[a.name] {
			return fmt.Errorf("assignment %s is named twice", a.name)
		}
		names[a.name] = true
		out = append(out, a)
		return nil
	}
	for _, pa := range defaultPack().GetAssign() {
		block := vocabBlock(merged.GetNet(), pa.GetName())
		if block == nil {
			a, err := compileAssignment(pa, OriginBuiltin)
			if err != nil {
				return nil, err
			}
			if err := add(a); err != nil {
				return nil, err
			}
			continue
		}
		// A vocabulary: the pack's sets and overrides, and the effective patterns. The project's
		// patterns follow the pack's, unless it replaced them.
		a := &assignment{name: pa.GetName(), overrides: pa.GetOverrides(), yieldsTo: pa.GetYieldsTo(), tokens: pa.GetTokens(), isOrigin: OriginBuiltin}
		for k, val := range pa.GetSets() {
			a.sets = append(a.sets, [2]string{k, val})
		}
		sort.Slice(a.sets, func(i, j int) bool { return a.sets[i][0] < a.sets[j][0] })
		excl, err := compilePatterns(block.GetExclude())
		if err != nil {
			return nil, fmt.Errorf("%s: exclude: %w", pa.GetName(), err)
		}
		a.excl = excl
		fromProject := len(vocabBlock(over.GetNet(), pa.GetName()).GetPatterns())
		builtin := len(block.GetPatterns()) - fromProject
		for i, p := range block.GetPatterns() {
			re, err := regexp.Compile("(?i)" + p)
			if err != nil {
				return nil, fmt.Errorf("%s: pattern %q: %w", pa.GetName(), p, err)
			}
			origin := OriginBuiltin
			if i >= builtin {
				origin = OriginConventions
			}
			positional := pa.GetName() == "voltage" && re.SubexpIndex(PropVolts) < 0
			a.pats = append(a.pats, assignPattern{re: re, src: p, origin: origin, positional: positional})
		}
		// A project may replace a vocabulary with nothing, and then the assignment selects nothing.
		if len(a.pats) > 0 {
			if err := a.check(); err != nil {
				return nil, err
			}
		}
		if err := add(a); err != nil {
			return nil, err
		}
	}
	for _, ua := range merged.GetAssign() {
		if ua.GetAppliesTo() == "pin" {
			continue
		}
		a, err := compileAssignment(ua, OriginConventions)
		if err != nil {
			return nil, err
		}
		if err := add(a); err != nil {
			return nil, err
		}
	}
	for _, a := range out {
		for _, o := range a.overrides {
			if !names[o] {
				return nil, fmt.Errorf("assignment %s overrides %s, and no assignment has that name", a.name, o)
			}
		}
		for _, o := range a.yieldsTo {
			if !names[o] {
				return nil, fmt.Errorf("assignment %s yields to %s, and no assignment has that name", a.name, o)
			}
		}
	}
	return out, nil
}

// vocabBlock returns the net vocabulary block an assignment of the default pack is written as, or nil
// when the name is not a vocabulary. The net vocabularies rail, ground, feedback, switching, control,
// gate_drive and voltage are assignments of the default pack under the same names. A vocabulary block
// in a conventions file adds patterns to the assignment of its name, and the assignment keeps the
// pack's sets and overrides (agni 2414).
func vocabBlock(net *configpb.NetNameVocab, name string) *configpb.VocabPatterns {
	switch name {
	case "rail":
		return orEmpty(net.GetRail())
	case "ground":
		return orEmpty(net.GetGround())
	case "feedback":
		return orEmpty(net.GetFeedback())
	case "switching":
		return orEmpty(net.GetSwitching())
	case "control":
		return orEmpty(net.GetControl())
	case "gate_drive":
		return orEmpty(net.GetGateDrive())
	case "voltage":
		return orEmpty(net.GetVoltage())
	}
	return nil
}

func orEmpty(v *configpb.VocabPatterns) *configpb.VocabPatterns {
	if v == nil {
		return &configpb.VocabPatterns{}
	}
	return v
}

// PinRoles are the values a pin's role takes from a datasheet's pin table, one per pin function. A
// pin assignment that sets role must use one (agni 2417).
var PinRoles = []string{"power_in", "power_out", "ground", "input", "output", "bidirectional", "passive", "no_connect"}

// pinAssignment is a compiled assignment that selects one pin of a part number. Its claims override,
// on this design, what the part's datasheet says of the pin. They are declared claims, and
// pin-claims-agree reports one that differs from the datasheet.
type pinAssignment struct {
	name, part, pin string
	sets            [][2]string
}

// buildPinAssignments compiles the lexicon's applies_to: pin assignments. nets are the net
// assignments already compiled, so a name used by both is refused.
func buildPinAssignments(merged *configpb.NamingLexicon, nets []*assignment) ([]*pinAssignment, error) {
	names := map[string]bool{}
	for _, a := range nets {
		names[a.name] = true
	}
	var out []*pinAssignment
	for _, a := range merged.GetAssign() {
		if a.GetAppliesTo() != "pin" {
			continue
		}
		name := a.GetName()
		switch {
		case name == "":
			return nil, fmt.Errorf("an assignment needs a name")
		case names[name]:
			return nil, fmt.Errorf("assignment %s is named twice", name)
		case a.GetPin().GetPart() == "" || a.GetPin().GetPin() == "":
			return nil, fmt.Errorf("assignment %s applies to a pin, so it needs pin: {part, pin}", name)
		case len(a.GetMatch()) > 0 || a.GetNameIs() != "" || len(a.GetExclude()) > 0 || a.GetTokens():
			return nil, fmt.Errorf("assignment %s applies to a pin, so it selects with pin alone", name)
		case len(a.GetOverrides()) > 0 || len(a.GetYieldsTo()) > 0:
			return nil, fmt.Errorf("assignment %s applies to a pin; overrides and yields_to rank net assignments only", name)
		case len(a.GetSets()) == 0:
			return nil, fmt.Errorf("assignment %s sets nothing: give sets", name)
		}
		names[name] = true
		p := &pinAssignment{name: name, part: a.GetPin().GetPart(), pin: a.GetPin().GetPin()}
		for k, val := range a.GetSets() {
			if !keyName.MatchString(k) {
				return nil, fmt.Errorf("assignment %s: sets key %q is not a key name (lowercase letters, digits and _)", name, k)
			}
			if k == PropRole && !slices.Contains(PinRoles, val) {
				return nil, fmt.Errorf("assignment %s: sets role %q, which is not a pin role (%s)", name, val, strings.Join(PinRoles, ", "))
			}
			p.sets = append(p.sets, [2]string{k, val})
		}
		sort.Slice(p.sets, func(i, j int) bool { return p.sets[i][0] < p.sets[j][0] })
		out = append(out, p)
	}
	return out, nil
}

// pinClaims returns the declared claims the pin assignments make about one pin of a part, keyed by
// the part number and the pin's name, both compared without regard to case.
func (v *RoleVocab) pinClaims(mpn, pinName string) []*ir.Property {
	var out []*ir.Property
	for _, a := range v.pinAssigns {
		if mpn == "" || !strings.EqualFold(a.part, mpn) || !strings.EqualFold(a.pin, pinName) {
			continue
		}
		for _, kv := range a.sets {
			out = append(out, &ir.Property{Key: kv[0], Value: kv[1], Source: &ir.PropertySource{
				Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED, Origin: OriginConventions,
				Producer: ProducerAssign + a.name, Rule: "the assignment " + a.name + " sets it for " + a.part + " pin " + a.pin,
			}})
		}
	}
	return out
}
