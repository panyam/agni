package classify

import (
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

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
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{{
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
	} {
		_, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: c.a})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want one saying %q", c.why, err, c.want)
		}
	}
}

// An exact name selects one net, and its sets apply to that net alone.
func TestNameIsSelectsOneNet(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{{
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
