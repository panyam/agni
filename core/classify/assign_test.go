package classify

import (
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// houseKeys declares the two keys the properties example's house sets beyond the engine's (agni 2413).
var houseKeys = map[string]*configpb.KeySpec{"domain": {Type: "string"}, "type": {Type: "string"}}

func claimsByKey(cs []NameClaim) map[string]NameClaim {
	out := map[string]NameClaim{}
	for _, c := range cs {
		out[c.Key+"="+c.Value] = c
	}
	return out
}

// The ticket's pattern sets three keys on PMIC_IO_1V8, each with the assignment as its producer, and
// reads the volts group as a number (agni 2412).
func TestAssignmentNamedGroupsSetKeys(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Keys: houseKeys, Assign: []*configpb.Assignment{{
		Name:  "rail-volts",
		Match: []string{`^(?P<domain>[A-Z]+)_(?P<type>IO|CORE)_(?P<volts>\d+V\d+)$`},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got := claimsByKey(v.NetNameClaims("PMIC_IO_1V8"))
	for _, want := range []string{"domain=PMIC", "type=IO", "volts=1.8"} {
		c, ok := got[want]
		if !ok {
			t.Errorf("PMIC_IO_1V8 has no %s claim, got %v", want, got)
			continue
		}
		if c.Producer != "assign:rail-volts" || c.Origin != OriginConventions || !strings.Contains(c.Rule, "rail-volts pattern") || c.OverriddenBy != "" {
			t.Errorf("%s claim %+v, want producer assign:rail-volts from conventions, counting", want, c)
		}
	}
	if c := got["volts=1.8"]; c.Num == nil || *c.Num != 1.8 || c.Unit != "V" {
		t.Errorf("volts claim %+v, want 1.8 V as a number", c)
	}
	// The default pack's voltage assignment reads the same token, so two producers agree.
	if c, ok := got["volts=1.8"]; ok && c.Producer == "assign:voltage" {
		t.Errorf("the first volts claim is the default pack's, want the project's assignment kept apart")
	}
	n := 0
	for _, c := range v.NetNameClaims("PMIC_IO_1V8") {
		if c.Key == PropVolts {
			n++
		}
	}
	if n != 2 {
		t.Errorf("PMIC_IO_1V8 has %d volts claims, want 2: the pack's voltage and rail-volts", n)
	}
}

// The default pack's feedback assignment overrides rail and voltage. On 12V_FB both beaten claims stay,
// marked, and the name's roles are feedback alone (agni 2414).
func TestOverridesMarkTheBeatenClaims(t *testing.T) {
	v := DefaultRoleVocab()
	got := claimsByKey(v.NetNameClaims("12V_FB"))
	for _, k := range []string{"role=rail", "volts=12"} {
		if got[k].OverriddenBy != "assign:feedback" {
			t.Errorf("12V_FB %s overridden by %q, want assign:feedback", k, got[k].OverriddenBy)
		}
	}
	if c, ok := got["role=feedback"]; !ok || c.OverriddenBy != "" {
		t.Errorf("12V_FB role=feedback %+v, want a claim that counts", c)
	}
	var roles []string
	for _, c := range v.NameRoles("12V_FB") {
		roles = append(roles, c.Value)
	}
	if strings.Join(roles, ",") != "feedback" {
		t.Errorf("12V_FB roles %v, want feedback alone", roles)
	}
	if !v.NameHasRole("+12V", ir.Role_ROLE_RAIL) || v.NameHasRole("12V_FB", ir.Role_ROLE_RAIL) {
		t.Error("+12V is a rail and 12V_FB is not")
	}
	if !v.OverridesAssignment("12V_SW", "rail") || v.OverridesAssignment("+12V", "rail") {
		t.Error("switching overrides rail on 12V_SW, and nothing overrides it on +12V")
	}
}

// A project that replaces the feedback vocabulary keeps the pack's overrides, since a vocabulary block
// edits the patterns of the pack's assignment of that name.
func TestVocabularyBlockKeepsThePacksOverrides(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Net: &configpb.NetNameVocab{
		Feedback: &configpb.VocabPatterns{Patterns: []string{`_TAP$`}, Replace: true},
	}})
	if err != nil {
		t.Fatal(err)
	}
	got := claimsByKey(v.NetNameClaims("12V_TAP"))
	if got["role=rail"].OverriddenBy != "assign:feedback" || got["role=feedback"].Origin != OriginConventions {
		t.Errorf("12V_TAP claims %v, want the project's feedback pattern overriding rail", got)
	}
	if v.NameHasRole("12V_FB", ir.Role_ROLE_FEEDBACK) {
		t.Error("the project replaced the feedback patterns, so _FB no longer reads")
	}
}

// Two tokens that read different voltages state none, as the voltage vocabulary always has.
func TestVoltageTokensThatDisagreeStateNone(t *testing.T) {
	v := DefaultRoleVocab()
	for name, want := range map[string]string{"12V_TO_5V": "", "3V3_PG": "3.3", "+5V": "5", "VDD_3.3V": "3.3", "USB5V": ""} {
		got := ""
		for _, c := range v.NetNameClaims(name) {
			if c.Key == PropVolts {
				got = c.Value
			}
		}
		if got != want {
			t.Errorf("%s volts %q, want %q", name, got, want)
		}
	}
}

func TestParseVolts(t *testing.T) {
	for in, want := range map[string]float64{"5V": 5, "+5V": 5, "3V3": 3.3, "12V0": 12, "3.3V": 3.3, "1V80": 1.8, "3.7": 3.7} {
		if got, ok := ParseVolts(in); !ok || got != want {
			t.Errorf("ParseVolts(%q) = %g, %v, want %g", in, got, ok, want)
		}
	}
	for _, in := range []string{"V", "3.3V3", "3VX", "", "EN"} {
		if got, ok := ParseVolts(in); ok {
			t.Errorf("ParseVolts(%q) = %g, want no reading", in, got)
		}
	}
}

// Each mistake in an assignment is a load error that names the assignment.
func TestAssignmentLoadErrors(t *testing.T) {
	for _, c := range []struct {
		why  string
		a    []*configpb.Assignment
		want string
	}{
		{"no name", []*configpb.Assignment{{Match: []string{"X"}, Sets: map[string]string{"k": "v"}}}, "needs a name"},
		{"no selector", []*configpb.Assignment{{Name: "a", Sets: map[string]string{"k": "v"}}}, "selects nothing"},
		{"nothing set", []*configpb.Assignment{{Name: "a", Match: []string{"X"}}}, "sets nothing"},
		{"bad group", []*configpb.Assignment{{Name: "a", Match: []string{`(?P<Domain>X)`}}}, "not a key name"},
		{"bad role", []*configpb.Assignment{{Name: "a", Match: []string{"X"}, Sets: map[string]string{"role": "bus"}}}, "not a net role"},
		{"bad volts", []*configpb.Assignment{{Name: "a", Match: []string{"X"}, Sets: map[string]string{"volts": "high"}}}, "does not read as a voltage"},
		{"unknown override", []*configpb.Assignment{{Name: "a", Match: []string{"X"}, Sets: map[string]string{"k": "v"}, Overrides: []string{"nope"}}}, "no assignment has that name"},
		{"twice", []*configpb.Assignment{{Name: "rail", Match: []string{"X"}, Sets: map[string]string{"k": "v"}}}, "named twice"},
		{"component", []*configpb.Assignment{{Name: "a", AppliesTo: "component", Match: []string{"X"}, Sets: map[string]string{"k": "v"}}}, "only net"},
		{"both selectors", []*configpb.Assignment{{Name: "a", Match: []string{"X"}, NameIs: "X", Sets: map[string]string{"k": "v"}}}, "not both"},
		{"bad pattern", []*configpb.Assignment{{Name: "a", Match: []string{"("}, Sets: map[string]string{"k": "v"}}}, "pattern"},
		{"unknown yield", []*configpb.Assignment{{Name: "a", Match: []string{"X"}, Sets: map[string]string{"k": "v"}, YieldsTo: []string{"nope"}}}, "yields to nope, and no assignment"},
	} {
		_, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: c.a})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one saying %q", c.why, err, c.want)
		}
	}
}

// An exact name selects one net, and its sets apply to that net alone.
func TestNameIsSelectsOneNet(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Keys: houseKeys, Assign: []*configpb.Assignment{{
		Name: "battery", NameIs: "VBAT", Sets: map[string]string{"domain": "battery", "volts": "3.7"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	got := claimsByKey(v.NetNameClaims("VBAT"))
	if c := got["volts=3.7"]; c.Producer != "assign:battery" || c.Rule != "the name is VBAT" {
		t.Errorf("VBAT volts claim %+v, want assign:battery saying the name is VBAT", c)
	}
	if _, ok := claimsByKey(v.NetNameClaims("VBAT2"))["domain=battery"]; ok {
		t.Error("name_is selected VBAT2")
	}
}

// claimBy finds the claim one producer makes for a key on a name.
func claimBy(cs []NameClaim, key, producer string) (NameClaim, bool) {
	for _, c := range cs {
		if c.Key == key && c.Producer == producer {
			return c, true
		}
	}
	return NameClaim{}, false
}

// railPrefix is exercise step 4's assignment: a rail for every net that starts with a voltage.
func railPrefix(yields ...string) *configpb.Assignment {
	return &configpb.Assignment{Name: "rail-prefix", Match: []string{`^[0-9]+V[0-9]*_`}, Sets: map[string]string{"role": "rail"}, YieldsTo: yields}
}

// rail-prefix and the pack's feedback set role on 3V3_FB to rail and feedback, and neither beats the
// other. Both claims are marked, each naming the other, and the name states no role (agni 2415).
func TestDisagreeingAssignmentsConflict(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{railPrefix()}})
	if err != nil {
		t.Fatal(err)
	}
	cs := v.NetNameClaims("3V3_FB")
	if c, ok := claimBy(cs, "role", "assign:rail-prefix"); !ok || c.ConflictsWith != "assign:feedback" {
		t.Errorf("rail-prefix's role claim on 3V3_FB = %+v, want it to conflict with assign:feedback", c)
	}
	if c, ok := claimBy(cs, "role", "assign:feedback"); !ok || c.ConflictsWith != "assign:rail-prefix" {
		t.Errorf("feedback's role claim on 3V3_FB = %+v, want it to conflict with assign:rail-prefix", c)
	}
	if c, _ := claimBy(cs, "role", "assign:rail"); c.ConflictsWith != "" || c.OverriddenBy != "assign:feedback" {
		t.Errorf("the pack's rail claim = %+v, want it beaten by feedback and in no conflict", c)
	}
	if roles := v.NameRoles("3V3_FB"); len(roles) != 0 {
		t.Errorf("NameRoles(3V3_FB) = %+v, want none while the overlap stands", roles)
	}
}

// Two assignments that set one key to one value are two claims and no conflict.
func TestAgreeingAssignmentsDoNotConflict(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{
		{Name: "house-rail", Match: []string{`^PMIC_`}, Sets: map[string]string{"role": "rail", "volts": "1.8"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	cs := v.NetNameClaims("PMIC_1V8")
	for _, p := range []string{"assign:house-rail", "assign:voltage"} {
		if c, ok := claimBy(cs, "volts", p); !ok || c.ConflictsWith != "" {
			t.Errorf("%s volts claim on PMIC_1V8 = %+v (found %v), want it present and in no conflict", p, c, ok)
		}
	}
	if !v.NameHasRole("PMIC_1V8", ir.Role_ROLE_RAIL) {
		t.Error("PMIC_1V8 lost its rail role to two agreeing claims")
	}
}

// Two volts claims that disagree leave the name stating no voltage.
func TestDisagreeingVoltsStateNone(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{
		{Name: "house-volts", Match: []string{`^PMIC_`}, Sets: map[string]string{"volts": "2.5"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := v.NameVolts(&ir.Net{Name: "PMIC_1V8"}); ok {
		t.Errorf("NameVolts(PMIC_1V8) = %v, want none while 1.8 and 2.5 disagree", got)
	}
}

// yields_to lets the pack's feedback and switching beat rail-prefix, so 3V3_FB is feedback alone and
// rail-prefix's claim stays, marked (agni 2415).
func TestYieldsToResolvesTheOverlap(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{railPrefix("feedback", "switching")}})
	if err != nil {
		t.Fatal(err)
	}
	cs := v.NetNameClaims("3V3_FB")
	if c, _ := claimBy(cs, "role", "assign:rail-prefix"); c.OverriddenBy != "assign:feedback" || c.ConflictsWith != "" {
		t.Errorf("rail-prefix's claim on 3V3_FB = %+v, want it beaten by assign:feedback", c)
	}
	if !v.NameHasRole("3V3_FB", ir.Role_ROLE_FEEDBACK) || v.NameHasRole("3V3_FB", ir.Role_ROLE_RAIL) {
		t.Errorf("3V3_FB roles = %+v, want feedback alone", v.NameRoles("3V3_FB"))
	}
	if !v.NameHasRole("3V3_CORE", ir.Role_ROLE_RAIL) {
		t.Error("rail-prefix no longer makes 3V3_CORE a rail, where nothing beats it")
	}
	if !v.OverridesAssignment("3V3_FB", "rail-prefix") {
		t.Error("OverridesAssignment(3V3_FB, rail-prefix) = false, want true through yields_to")
	}
}

// stbOverride is a design's override of a CAN transceiver's STB pin: the board drives it from a
// GPIO rather than the CAN controller (agni 2417).
func stbOverride() *configpb.Assignment {
	return &configpb.Assignment{Name: "stb-gpio", AppliesTo: "pin", Pin: &configpb.PinSelect{Part: "syn-can-dual", Pin: "stb"}, Sets: map[string]string{"interface": "GPIO"}}
}

// A pin assignment puts a declared claim on the pin of that part number and name, on every
// instance, and on no other pin.
func TestAPinAssignmentClaimsOnePinOfAPart(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{stbOverride()}})
	if err != nil {
		t.Fatal(err)
	}
	d := &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "CAN2", Pins: []*ir.Pin{{Name: "STB", Designator: "8"}, {Name: "TXD1", Designator: "1"}}}}}},
		Components: []*ir.Component{
			{RefDes: "U1", Mpn: "SYN-CAN-DUAL", Sections: []*ir.ComponentSection{{PartRef: "CAN2", LibraryRef: "lib"}}},
			{RefDes: "U2", Mpn: "OTHER", Sections: []*ir.ComponentSection{{PartRef: "CAN2", LibraryRef: "lib"}}},
		},
	}
	(&Lexicon{Role: v}).StampProperties(d)
	declared := func(c *ir.Component) []string {
		var out []string
		for _, pp := range c.GetPinProperties() {
			for _, p := range pp.GetProperties() {
				if p.GetSource().GetKind() == ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED {
					out = append(out, pp.GetDesignator()+" "+p.GetKey()+"="+p.GetValue()+" "+p.GetSource().GetProducer())
				}
			}
		}
		return out
	}
	if got := strings.Join(declared(d.Components[0]), "; "); got != "8 interface=GPIO assign:stb-gpio" {
		t.Errorf("U1 declared pin claims = %q", got)
	}
	if got := declared(d.Components[1]); len(got) != 0 {
		t.Errorf("U2, another part number, got %q", got)
	}
}

// A pin assignment's mistakes fail at load, naming the assignment.
func TestPinAssignmentLoadErrors(t *testing.T) {
	for _, c := range []struct {
		why  string
		a    *configpb.Assignment
		want string
	}{
		{"no pin", &configpb.Assignment{Name: "a", AppliesTo: "pin", Sets: map[string]string{"k": "v"}}, "needs pin: {part, pin}"},
		{"match too", &configpb.Assignment{Name: "a", AppliesTo: "pin", Pin: &configpb.PinSelect{Part: "P", Pin: "X"}, Match: []string{"X"}, Sets: map[string]string{"k": "v"}}, "selects with pin alone"},
		{"bad role", &configpb.Assignment{Name: "a", AppliesTo: "pin", Pin: &configpb.PinSelect{Part: "P", Pin: "X"}, Sets: map[string]string{"role": "rail"}}, "not a pin role"},
		{"pin on a net", &configpb.Assignment{Name: "a", Match: []string{"X"}, Pin: &configpb.PinSelect{Part: "P", Pin: "X"}, Sets: map[string]string{"k": "v"}}, "needs applies_to: pin"},
		{"overrides", &configpb.Assignment{Name: "a", AppliesTo: "pin", Pin: &configpb.PinSelect{Part: "P", Pin: "X"}, Overrides: []string{"rail"}, Sets: map[string]string{"k": "v"}}, "net assignments only"},
	} {
		_, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{c.a}})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one saying %q", c.why, err, c.want)
		}
	}
}
