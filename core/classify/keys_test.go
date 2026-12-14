package classify

import (
	"math"
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// A pattern that sets an undeclared key fails at load and names the assignment and the key (agni
// 2413).
func TestAnUndeclaredKeyFailsAtLoad(t *testing.T) {
	for _, c := range []struct {
		why string
		a   *configpb.Assignment
	}{
		{"sets", &configpb.Assignment{Name: "house", Match: []string{"^X"}, Sets: map[string]string{"zone": "a"}}},
		{"a named group", &configpb.Assignment{Name: "house", Match: []string{"^(?P<zone>[A-Z])_"}}},
	} {
		_, err := BuildRoleVocab(&configpb.NamingLexicon{Assign: []*configpb.Assignment{c.a}})
		if err == nil || !strings.Contains(err.Error(), "assignment house") || !strings.Contains(err.Error(), "key zone") {
			t.Errorf("%s: error %v, want one naming assignment house and key zone", c.why, err)
		}
	}
	keys := map[string]*configpb.KeySpec{"zone": {Type: "string"}}
	if _, err := BuildRoleVocab(&configpb.NamingLexicon{Keys: keys, Assign: []*configpb.Assignment{{Name: "house", Match: []string{"^(?P<zone>[A-Z])_"}}}}); err != nil {
		t.Errorf("zone is declared, and the load failed: %v", err)
	}
}

// A value of the wrong type fails at load: a volts that reads as no voltage, and an enum value the key
// does not list.
func TestAWrongTypeValueFailsAtLoad(t *testing.T) {
	keys := map[string]*configpb.KeySpec{"zone": {Type: "enum", Values: []string{"pmc", "io"}}}
	for _, c := range []struct {
		sets map[string]string
		want string
	}{
		{map[string]string{"volts": "high"}, `sets volts "high", which does not read as a voltage`},
		{map[string]string{"zone": "aux"}, `sets zone "aux", which is not one of io, pmc`},
	} {
		_, err := BuildRoleVocab(&configpb.NamingLexicon{Keys: keys, Assign: []*configpb.Assignment{{Name: "a", Match: []string{"^X"}, Sets: c.sets}}})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("sets %v: error %v, want %q", c.sets, err, c.want)
		}
	}
}

// 0V9 reads as 0.9 V widened by the schema's tolerance: 5% by default, or the key's own.
func TestANamesVoltageIsARangeByTheKeysTolerance(t *testing.T) {
	assign := []*configpb.Assignment{{Name: "core", Match: []string{`^CORE_(?P<volts>\d+V\d+)$`}}}
	for _, c := range []struct {
		keys   map[string]*configpb.KeySpec
		lo, hi float64
	}{
		{nil, 0.855, 0.945},
		{map[string]*configpb.KeySpec{"volts": {Type: "voltage", Tolerance: ptr(0.1)}}, 0.81, 0.99},
	} {
		v, err := BuildRoleVocab(&configpb.NamingLexicon{Keys: c.keys, Assign: assign})
		if err != nil {
			t.Fatal(err)
		}
		got, ok := claimsByKey(v.NetNameClaims("CORE_0V9"))["volts=0.9"]
		if !ok || got.Min == nil || got.Max == nil || !near(*got.Min, c.lo) || !near(*got.Max, c.hi) || *got.Num != 0.9 {
			t.Errorf("CORE_0V9 volts claim %+v, want 0.9 V from %g to %g", got, c.lo, c.hi)
		}
	}
}

// An enum value reads without regard to case and takes the spelling the key declares.
func TestAnEnumValueTakesItsDeclaredSpelling(t *testing.T) {
	v, err := BuildRoleVocab(&configpb.NamingLexicon{
		Keys:   map[string]*configpb.KeySpec{"zone": {Type: "enum", Values: []string{"PMC", "IO"}}},
		Assign: []*configpb.Assignment{{Name: "z", Match: []string{`^(?P<zone>[A-Z]+)_`}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := claimsByKey(v.NetNameClaims("pmc_3V3"))["zone=PMC"]; !ok {
		t.Errorf("pmc_3V3 claims %v, want zone=PMC", v.NetNameClaims("pmc_3V3"))
	}
	if _, ok := claimsByKey(v.NetNameClaims("AUX_3V3"))["zone=AUX"]; ok {
		t.Error("AUX is not a zone, and the name claimed it")
	}
}

// A pack may tune an engine key but not retype it, and a bad declaration fails by key.
func TestAKeyDeclarationIsChecked(t *testing.T) {
	for _, c := range []struct {
		keys map[string]*configpb.KeySpec
		want string
	}{
		{map[string]*configpb.KeySpec{"volts": {Type: "string"}}, "the engine reads it as voltage"},
		{map[string]*configpb.KeySpec{"zone": {}}, "key zone needs a type"},
		{map[string]*configpb.KeySpec{"zone": {Type: "enum"}}, "needs values"},
		{map[string]*configpb.KeySpec{"zone": {Type: "string", Tolerance: ptr(0.1)}}, "takes no tolerance"},
		{map[string]*configpb.KeySpec{"amps": {Type: "current", Tolerance: ptr(1.5)}}, "not a fraction"},
	} {
		_, err := BuildRoleVocab(&configpb.NamingLexicon{Keys: c.keys})
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("keys %v: error %v, want %q", c.keys, err, c.want)
		}
	}
}

func TestParseAmps(t *testing.T) {
	for in, want := range map[string]float64{"2A": 2, "500MA": 0.5, "1A5": 1.5, "0.5A": 0.5, "3": 3} {
		if got, ok := ParseAmps(in); !ok || !near(got, want) {
			t.Errorf("ParseAmps(%q) = %g, %v, want %g", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "A", "fast", "-1A"} {
		if _, ok := ParseAmps(in); ok {
			t.Errorf("ParseAmps(%q) read, want no value", in)
		}
	}
}

func ptr(f float64) *float64 { return &f }

// A name's tolerance widens it for agreement only: volts.max and volts.min read the name's point, so
// supply-exceeds-abs-max judges the voltage a name states. A datasheet's range still reads whole.
func TestAMaxReadingTakesANamesPoint(t *testing.T) {
	v, err := BuildRoleVocab(nil)
	if err != nil {
		t.Fatal(err)
	}
	var props []*ir.Property
	for _, c := range v.NetNameClaims("+24V") {
		props = append(props, claimProperty(c, &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME}))
	}
	if r, ok := ReadProperty(props, PropVolts, ReadMax); !ok || r.Value != 24 {
		t.Errorf("+24V's max reading = %v, %v, want the name's 24 V, not its widened 25.2", r.Value, ok)
	}
	lo, hi := 23.0, 26.0
	props = append(props, &ir.Property{Key: PropVolts, Value: "24", Num: ptr(24), Min: &lo, Max: &hi,
		Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET}})
	if r, _ := ReadProperty(props, PropVolts, ReadMax); r.Value != 26 {
		t.Errorf("max reading with a datasheet range = %v, want its 26", r.Value)
	}
}
