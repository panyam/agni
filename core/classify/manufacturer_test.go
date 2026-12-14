package classify

import (
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// A part's maker is stamped in the name the lexicon gives it, from the part or its part type, and a
// part that names none stays empty (agni issue 2503).
func TestStampManufacturerNamesTheMakerAsTheLexiconDoes(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{
			{RefDes: "U1", Attributes: map[string]string{"Manufacturer": " TI "}},
			{RefDes: "U2", Attributes: map[string]string{"MFR": "Vishay Siliconix"}},
			{RefDes: "U3", Sections: []*ir.ComponentSection{{LibraryRef: "lib", PartRef: "REG"}}},
			{RefDes: "R1"},
			{RefDes: "U4", Manufacturer: "Kept", Attributes: map[string]string{"Manufacturer": "TI"}},
		},
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{{Name: "REG", Attributes: map[string]string{"manufacturer": "ON Semiconductor"}}}}},
	}
	DefaultLexicon().StampManufacturer(d)
	want := map[string]string{"U1": "Texas Instruments", "U2": "Vishay Siliconix", "U3": "onsemi", "R1": "", "U4": "Kept"}
	for _, c := range d.GetComponents() {
		if got := c.GetManufacturer(); got != want[c.GetRefDes()] {
			t.Errorf("%s's manufacturer = %q; want %q", c.GetRefDes(), got, want[c.GetRefDes()])
		}
	}
}

// A convention adds a maker's aliases to the built-in ones, or replaces them, and the effective
// lexicon a server writes reads makers as the merge does.
func TestAConventionsMakerAliasesSurviveTheRoundTrip(t *testing.T) {
	over := &configpb.NamingLexicon{Manufacturer: map[string]*configpb.AttributeKeys{
		"Acme Power":        {Keys: []string{"ACME"}},
		"Texas Instruments": {Keys: []string{"Texas Inst."}, Replace: true},
	}}
	for name, v := range map[string]*RoleVocab{"merged": mustRoleVocab(t, over), "effective": mustRoleVocab(t, EffectiveLexicon(over))} {
		lex := &Lexicon{Role: v}
		for in, want := range map[string]string{
			"acme":         "Acme Power",
			"Texas Inst.":  "Texas Instruments",
			"TI":           "TI", // replaced away
			"STMicro":      "STMicroelectronics",
			"Nobody Known": "Nobody Known",
		} {
			if got := lex.Maker(in); got != want {
				t.Errorf("%s: Maker(%q) = %q; want %q", name, in, got, want)
			}
		}
	}
	es := EffectiveEntries(over)
	if e, ok := entryOf(es, "manufacturer.Texas Instruments", "alias", "TI"); !ok || !e.Replaced {
		t.Errorf("the built-in TI alias is listed %v as %+v; want it replaced", ok, e)
	}
	if e, ok := entryOf(es, "manufacturer.Acme Power", "alias", "ACME"); !ok || !e.FromConvention {
		t.Errorf("the convention's ACME alias is listed %v as %+v; want it from the convention", ok, e)
	}
}

func mustRoleVocab(t *testing.T, lx *configpb.NamingLexicon) *RoleVocab {
	t.Helper()
	v, err := BuildRoleVocab(lx)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
