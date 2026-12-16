package builtin

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A part a team approves with alternates is judged against each, and passes only when every one
// passes. A failure names the alternate whose figures fail (agni issue 2503).

func approvedCap(sources ...string) *ir.ApprovedPart {
	ap := &ir.ApprovedPart{PartNumber: "GRM155R61H104KE14D"}
	for _, s := range sources {
		mpn, maker, _ := strings.Cut(s, "@")
		ap.Sources = append(ap.Sources, &ir.PartSource{Mpn: mpn, Manufacturer: maker})
	}
	return ap
}

func capSpecBy(mpn, maker string, rated float64) *parampb.PartSpec {
	s := capSpec(mpn, rated)
	s.Manufacturer = maker
	return s
}

func TestAnApprovedCapIsJudgedAgainstEachAlternate(t *testing.T) {
	d := capDesign("+10V", "GRM155R61H104KE14D")
	d.ApprovedParts = []*ir.ApprovedPart{approvedCap("GRM155R61H104KE14D@Murata", "CL05B104KB5NNNC@Samsung")}
	verdict := func(set param.ParamSet) check.Verdict {
		t.Helper()
		vs := check.RunVerdictsBackground(check.NewModel(d, check.WithParamProvider(set)), []*check.Rule{capVoltage})
		if len(vs) != 1 {
			t.Fatalf("%d verdicts, want one for C1", len(vs))
		}
		return vs[0]
	}
	murata := capSpecBy("GRM155R61H104KE14D", "Murata", 50)

	// Both rated above the rail: a pass.
	// The pass cites each maker's rated-voltage row, so a reader sees both were read (agni issue 2639).
	v := verdict(param.ParamSet{"GRM155R61H104KE14D": murata, "CL05B104KB5NNNC": capSpecBy("CL05B104KB5NNNC", "Samsung", 50)})
	if v.Outcome != check.Pass {
		t.Errorf("both alternates rated 50 V: %v (%s), want pass", v.Outcome, v.Reason)
	}
	var makers []string
	if v.Witness != nil {
		for _, c := range v.Witness.Datasheet {
			makers = append(makers, c.Manufacturer)
		}
	}
	if strings.Join(makers, ",") != "Murata,Samsung" {
		t.Errorf("the pass cites %v, want Murata's and Samsung's rows", makers)
	}
	// The alternate rated below the rail fails the part, and the finding names it.
	v = verdict(param.ParamSet{"GRM155R61H104KE14D": murata, "CL05B104KB5NNNC": capSpecBy("CL05B104KB5NNNC", "Samsung", 6.3)})
	if v.Outcome != check.Fail || v.Finding == nil {
		t.Fatalf("Samsung rated 6.3 V on a 10 V rail: %v, want a fail", v.Outcome)
	}
	if !strings.Contains(v.Finding.Message, "CL05B104KB5NNNC") || strings.Contains(v.Finding.Message, "GRM155R61H104KE14D") {
		t.Errorf("the failure says %q; want it to name CL05B104KB5NNNC alone", v.Finding.Message)
	}
	// An alternate the corpus has no entry for is the value the part lacks, named as that alternate.
	v = verdict(param.ParamSet{"GRM155R61H104KE14D": murata})
	if v.Outcome != check.NotConsidered || v.Missing == nil || v.Missing.MPN != "CL05B104KB5NNNC" || !v.Missing.SpecAbsent {
		t.Errorf("an unseeded alternate: %v, Missing %+v; want NotConsidered naming CL05B104KB5NNNC", v.Outcome, v.Missing)
	}
}

// A BOM line may name only the team's own number. Its approved part numbers the placement, so the
// part is judged rather than left unnumbered.
func TestABomLineNamingOnlyATeamNumberIsJudged(t *testing.T) {
	d := capDesign("+10V", "")
	d.ApprovedParts = []*ir.ApprovedPart{{PartNumber: "CAP-100N-0402", Sources: approvedCap("GRM155R61H104KE14D@Murata").Sources}}
	d.Bom = []*ir.BomLine{{RefDes: []string{"C1"}, PartNumber: "CAP-100N-0402"}}
	if got := check.Unnumbered(d); len(got) != 0 {
		t.Errorf("unnumbered = %v; want C1 numbered by its approved part", got)
	}
	vs := check.RunVerdictsBackground(check.NewModel(d, check.WithParamProvider(param.ParamSet{"GRM155R61H104KE14D": capSpecBy("GRM155R61H104KE14D", "Murata", 6.3)})), []*check.Rule{capVoltage})
	if len(vs) != 1 || vs[0].Outcome != check.Fail {
		t.Errorf("verdicts = %+v; want C1 judged and failing", vs)
	}
	if got := check.LookupNumbers(d); strings.Join(got, ",") != "GRM155R61H104KE14D" {
		t.Errorf("LookupNumbers = %v", got)
	}
}
