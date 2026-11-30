package results

import (
	"bytes"
	"strings"
	"testing"

	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
)

func verdict(id string, o checkspb.Outcome) *checkspb.VerdictOutcome {
	return &checkspb.VerdictOutcome{Id: id, Outcome: o}
}

// The #1967 upgrade, in two documents. Three nets failed on the earlier release. The later one marks
// two not-considered and says nothing about the third. Both runs have no finding left in common, and
// only the verdict join shows that nothing was fixed (agni issue 1974).
func TestCompareShowsASubjectARuleStoppedJudging(t *testing.T) {
	earlier := doc("agni", true, onNet("input-protection", "VIN"), onNet("input-protection", "VBUS"), onNet("input-protection", "VAUX"))
	earlier.VerdictOutcomes = []*checkspb.VerdictOutcome{
		verdict("input-protection:(net:VAUX)", checkspb.Outcome_OUTCOME_FAIL),
		verdict("input-protection:(net:VBUS)", checkspb.Outcome_OUTCOME_FAIL),
		verdict("input-protection:(net:VIN)", checkspb.Outcome_OUTCOME_FAIL),
	}
	later := doc("agni", true)
	later.VerdictOutcomes = []*checkspb.VerdictOutcome{
		verdict("input-protection:(net:VBUS)", checkspb.Outcome_OUTCOME_NOT_CONSIDERED),
		verdict("input-protection:(net:VIN)", checkspb.Outcome_OUTCOME_NOT_CONSIDERED),
		verdict("led-polarity:(component:D1)", checkspb.Outcome_OUTCOME_PASS),
	}
	vc := Compare(later, earlier).Verdicts
	if vc == nil {
		t.Fatal("both documents carry verdicts, and the comparison joined none")
	}
	if vc.Ours != 3 || vc.Theirs != 3 {
		t.Errorf("counts ours %d theirs %d, want 3 and 3", vc.Ours, vc.Theirs)
	}
	if len(vc.Changed) != 2 || vc.Changed[0].ID != "input-protection:(net:VBUS)" || vc.Changed[0].Theirs != "fail" || vc.Changed[0].Ours != "not-considered" {
		t.Errorf("changed = %+v, want VBUS and VIN from fail to not-considered", vc.Changed)
	}
	if len(vc.TheirsOnly) != 1 || vc.TheirsOnly[0].ID != "input-protection:(net:VAUX)" || vc.TheirsOnly[0].Theirs != "fail" {
		t.Errorf("theirs only = %+v, want the dropped VAUX with its earlier fail", vc.TheirsOnly)
	}
	if len(vc.OursOnly) != 1 || vc.OursOnly[0].ID != "led-polarity:(component:D1)" {
		t.Errorf("ours only = %+v, want the new led-polarity verdict", vc.OursOnly)
	}
	var b bytes.Buffer
	if err := WriteComparison(&b, Compare(later, earlier)); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"changed outcome  2", "theirs only      1", "input-protection:(net:VAUX)  fail", "fail -> not-considered"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the report does not say %q:\n%s", want, b.String())
		}
	}
}

// A document with no verdicts, such as an imported vendor report, joins nothing, and the report says
// so rather than reading the empty side as every subject dropped.
func TestCompareSaysWhenADocumentCarriesNoVerdicts(t *testing.T) {
	ours := doc("agni", true)
	ours.VerdictOutcomes = []*checkspb.VerdictOutcome{verdict("r:(net:A)", checkspb.Outcome_OUTCOME_PASS)}
	c := Compare(ours, doc("kicad", false))
	if c.Verdicts != nil {
		t.Errorf("a side with no verdicts produced a join: %+v", c.Verdicts)
	}
	var b bytes.Buffer
	if err := WriteComparison(&b, c); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "verdicts: not compared") {
		t.Errorf("the report does not say the verdicts were not compared:\n%s", b.String())
	}
}
