package builtin

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// makers is a corpus holding an entry per maker for each part number, as a corpus with two makers'
// 2N7002 does.
type makers map[string][]*parampb.PartSpec

func (c makers) Lookup(mpn string) *parampb.PartSpec {
	if s := c[param.MPNKey(mpn)]; len(s) > 0 {
		return s[0]
	}
	return nil
}

func (c makers) Candidates(mpn string) []*parampb.PartSpec { return c[param.MPNKey(mpn)] }

func fetBy(maker string, vdss float64) *parampb.PartSpec {
	s := fetSpec("2N7002", vdss)
	s.Manufacturer = maker
	return s
}

// runFET checks Q1, a 2N7002 on rail, naming maker, against the corpus.
func runFET(t *testing.T, corpus param.ParamProvider, rail, maker string) ([]check.Finding, []check.Verdict) {
	t.Helper()
	d := fetDesign(rail, "")
	d.Components[0].Mpn, d.Components[0].Manufacturer = "2N7002", maker
	fs, vs, err := check.RunAll(context.Background(), check.NewModel(d, check.WithParamProvider(corpus)), []*check.Rule{fetVdssBelowRail})
	if err != nil {
		t.Fatal(err)
	}
	return fs, vs
}

func citedMakers(v check.Verdict) []string {
	var out []string
	if v.Witness != nil {
		for _, c := range v.Witness.Datasheet {
			out = append(out, c.Manufacturer)
		}
	}
	return out
}

// A 2N7002 on a 55 V rail, from a corpus holding onsemi's (60 V) and Diodes' (50 V) entries (agni
// issue 2503). Naming no maker, the part is judged against both, and it fails on Diodes' figures.
// Naming one, it is judged against that maker's alone.
func TestAPartNamingNoMakerIsJudgedAgainstEveryMakersEntry(t *testing.T) {
	both := makers{"2N7002": {fetBy("onsemi", 60), fetBy("Diodes Incorporated", 50)}}
	onsemiOnly := makers{"2N7002": {fetBy("onsemi", 60)}}

	if fs, _ := runFET(t, onsemiOnly, "+55V", ""); len(fs) != 0 {
		t.Fatalf("onsemi's entry alone: %d findings; want a pass (the control)", len(fs))
	}

	fs, vs := runFET(t, both, "+55V", "")
	if len(fs) != 1 || len(vs) != 1 {
		t.Fatalf("both makers' entries: %d findings and %d verdicts; want one failing verdict for Q1", len(fs), len(vs))
	}
	if vs[0].Outcome != check.Fail {
		t.Errorf("Q1's verdict = %s; want fail, since Diodes' 50 V is under the 55 V rail", vs[0].Outcome)
	}
	if got := citedMakers(vs[0]); len(got) != 1 || got[0] != "Diodes Incorporated" {
		t.Errorf("the failure cites %v; want Diodes' entry, whose figures failed", got)
	}

	if fs, _ := runFET(t, both, "+55V", "ON Semi"); len(fs) != 0 {
		t.Errorf("Q1 naming ON Semi (onsemi through the lexicon): %d findings; want onsemi's entry alone, a pass", len(fs))
	}
	if fs, _ := runFET(t, both, "+55V", "Diodes Inc."); len(fs) != 1 {
		t.Errorf("Q1 naming Diodes Inc.: %d findings; want Diodes' entry alone, a failure", len(fs))
	}
	if fs, vs := runFET(t, both, "+55V", "Nexperia"); len(fs) != 0 || len(vs) != 1 || vs[0].Outcome == check.Pass {
		t.Errorf("Q1 naming Nexperia, which has no entry: %d findings, verdicts %+v; want it unjudged rather than judged on another maker's figures", len(fs), vs)
	}

	_, vs = runFET(t, both, "+40V", "")
	if len(vs) != 1 || vs[0].Outcome != check.Pass {
		t.Fatalf("both makers' entries on a 40 V rail: %+v; want one pass", vs)
	}
	if got := citedMakers(vs[0]); len(got) != 2 {
		t.Errorf("the pass cites %v; want both makers' entries, since both were judged", got)
	}
}
