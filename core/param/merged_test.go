package param

import (
	"context"
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

const (
	recommended = parampb.LimitKind_LIMIT_KIND_RECOMMENDED_OPERATING
	absMax      = parampb.LimitKind_LIMIT_KIND_ABSOLUTE_MAX
	charact     = parampb.LimitKind_LIMIT_KIND_CHARACTERISTIC
)

func limitRow(symbol string, kind parampb.LimitKind, max float64, doc string) *parampb.Parameter {
	return &parampb.Parameter{Symbol: symbol, LimitKind: kind, Value: &parampb.RangeValue{Max: &max}, Prov: &parampb.ParamProvenance{DocRef: doc}}
}

func seeded(specs ...*parampb.PartSpec) ParamSet {
	s := ParamSet{}
	for _, sp := range specs {
		s.Seed(sp)
	}
	return s
}

// The seeded folder and the workbench of agni issue 2706: each states values the other lacks, and
// both cite a document under the id "ds".
func seedAndWorkbench() (seed, wb *parampb.PartSpec) {
	seed = &parampb.PartSpec{
		Mpn: "ACME-LDO-1V8", Manufacturer: "Acme",
		Docs:       []*parampb.SourceDoc{{Id: "ds", Title: "Rev A"}},
		Parameters: []*parampb.Parameter{limitRow("IOUT", recommended, 0.3, "ds"), limitRow("VIN", absMax, 6, "ds")},
	}
	wb = &parampb.PartSpec{
		Mpn: "ACME-LDO-1V8", Manufacturer: "Acme", DeviceClass: "regulator",
		Docs:       []*parampb.SourceDoc{{Id: "ds", Title: "Rev B"}},
		Parameters: []*parampb.Parameter{limitRow("UVLO", charact, 2.4, "ds"), limitRow("VIN", recommended, 5.5, "ds"), limitRow("IOUT", recommended, 0.25, "ds")},
	}
	return seed, wb
}

// rowsOf returns each row's symbol, limit kind, max and the title of the document it cites.
func rowsOf(s *parampb.PartSpec) map[paramKey]struct {
	max   float64
	title string
} {
	titles := map[string]string{}
	for _, d := range s.GetDocs() {
		titles[d.GetId()] = d.GetTitle()
	}
	out := map[paramKey]struct {
		max   float64
		title string
	}{}
	for _, p := range s.GetParameters() {
		out[keyOf(p)] = struct {
			max   float64
			title string
		}{p.GetValue().GetMax(), titles[p.GetProv().GetDocRef()]}
	}
	return out
}

func TestMergedFillsWhatTheFirstServiceLacks(t *testing.T) {
	seed, wb := seedAndWorkbench()
	m := Merge(setOf(seed), setOf(wb))

	got := m.Lookup("acme-ldo-1v8")
	if got == nil {
		t.Fatal("the merged corpus has no spec for the part")
	}
	rows := rowsOf(got)
	want := map[paramKey]struct {
		max   float64
		title string
	}{
		{"IOUT", recommended}: {0.3, "Rev A"},
		{"VIN", absMax}:       {6, "Rev A"},
		{"VIN", recommended}:  {5.5, "Rev B"},
		{"UVLO", charact}:     {2.4, "Rev B"},
	}
	if len(got.GetParameters()) != len(want) {
		t.Errorf("the merged spec has %d rows, want %d: %v", len(got.GetParameters()), len(want), rows)
	}
	for k, w := range want {
		if g, ok := rows[k]; !ok || g != w {
			t.Errorf("row %v = %+v (present %v), want %+v", k, g, ok, w)
		}
	}
	if got.GetDeviceClass() != "regulator" {
		t.Errorf("device class = %q, want the workbench's, since the seed states none", got.GetDeviceClass())
	}
	if len(seed.GetParameters()) != 2 || len(wb.GetParameters()) != 3 || wb.GetDocs()[0].GetId() != "ds" {
		t.Error("merging changed a member's own spec")
	}
	if again := m.Lookup("ACME-LDO-1V8"); again != got {
		t.Error("a second Lookup of unchanged members returned a different spec, so CorpusOf cannot match it")
	}
	l := Layered{{Name: CorpusShared, Provider: m}}
	if c := l.CorpusOf(got); c != CorpusShared {
		t.Errorf("CorpusOf(the merged spec) = %q, want shared", c)
	}
}

func TestMergedPutsTheProjectOverAMergedSharedCorpus(t *testing.T) {
	seed, wb := seedAndWorkbench()
	proj := &parampb.PartSpec{Mpn: "ACME-LDO-1V8", Parameters: []*parampb.Parameter{limitRow("COUT", recommended, 1e-4, "")}}
	l := Layered{{Name: CorpusProject, Provider: setOf(proj)}, {Name: CorpusShared, Provider: Merge(setOf(seed), setOf(wb))}}
	if got := l.Lookup("ACME-LDO-1V8"); got != proj {
		t.Errorf("Lookup = %v, want the project's own spec over the merged shared corpus", got)
	}
}

func TestMergedRemergesWhenAMemberAnswersAnew(t *testing.T) {
	seed, wb := seedAndWorkbench()
	wbSet := setOf(wb)
	m := Merge(setOf(seed), wbSet)
	before := m.Lookup("ACME-LDO-1V8")

	republished := &parampb.PartSpec{Mpn: "ACME-LDO-1V8", Manufacturer: "Acme", Parameters: []*parampb.Parameter{limitRow("TSD", charact, 150, "")}}
	wbSet["ACME-LDO-1V8"] = republished
	after := m.Lookup("ACME-LDO-1V8")
	if after == before {
		t.Fatal("the merged spec did not change when the workbench published a new one")
	}
	if _, ok := rowsOf(after)[paramKey{"TSD", charact}]; !ok {
		t.Error("the republished value is missing from the merge")
	}
	if _, ok := rowsOf(after)[paramKey{"UVLO", charact}]; ok {
		t.Error("a value the workbench no longer publishes is still in the merge")
	}
}

func TestMergedKeepsEachMakerApart(t *testing.T) {
	acme := &parampb.PartSpec{Mpn: "LDO", Manufacturer: "Acme Inc.", Parameters: []*parampb.Parameter{limitRow("IOUT", recommended, 0.3, "")}}
	acme2 := &parampb.PartSpec{Mpn: "LDO", Manufacturer: "Acme", Parameters: []*parampb.Parameter{limitRow("UVLO", charact, 2.4, "")}}
	other := &parampb.PartSpec{Mpn: "LDO", Manufacturer: "Other", Parameters: []*parampb.Parameter{limitRow("IOUT", recommended, 1, "")}}
	bare := &parampb.PartSpec{Mpn: "LDO", Parameters: []*parampb.Parameter{limitRow("VIN", absMax, 6, "")}}
	m := Merge(seeded(acme), seeded(other, acme2, bare))

	c := CandidatesOf(m, "LDO")
	if len(c) != 3 {
		t.Fatalf("Candidates = %d entries, want one each for Acme, Other and the one stating no maker", len(c))
	}
	if n := len(c[0].GetParameters()); c[0].GetManufacturer() != "Acme Inc." || n != 2 {
		t.Errorf("Acme's entry is %q with %d rows, want Acme Inc. with IOUT and UVLO", c[0].GetManufacturer(), n)
	}
	if c[1] != other {
		t.Error("Other's entry merged with another maker's")
	}
	if c[2] != bare {
		t.Error("the entry stating no maker merged with a maker's entry")
	}
	if f := ForMaker(c, "Other", nil); len(f) != 1 || rowsOf(f[0])[paramKey{"IOUT", recommended}].max != 1 {
		t.Error("ForMaker(Other) did not find Other's own figures")
	}
}

func TestMergeSpecsRenamesACollidingDocument(t *testing.T) {
	a := &parampb.PartSpec{Mpn: "P", Docs: []*parampb.SourceDoc{{Id: "ds", Title: "Rev A"}, {Id: "ds~2", Title: "App note"}}}
	b := &parampb.PartSpec{Mpn: "P", Docs: []*parampb.SourceDoc{{Id: "ds", Title: "Rev B"}, {Id: "an", Title: "Errata"}},
		Parameters: []*parampb.Parameter{limitRow("UVLO", charact, 2.4, "ds"), limitRow("TSD", charact, 150, "an")}}
	same := &parampb.PartSpec{Mpn: "P", Docs: []*parampb.SourceDoc{{Id: "ds", Title: "Rev A"}}, Parameters: []*parampb.Parameter{limitRow("IQ", charact, 1e-6, "ds")}}

	got := MergeSpecs(a, b, same)
	if len(got.GetDocs()) != 4 {
		t.Errorf("the merged spec has %d documents, want Rev A, App note, Rev B and Errata", len(got.GetDocs()))
	}
	rows := rowsOf(got)
	for k, title := range map[paramKey]string{{"UVLO", charact}: "Rev B", {"TSD", charact}: "Errata", {"IQ", charact}: "Rev A"} {
		if rows[k].title != title {
			t.Errorf("%v cites %q, want %q", k, rows[k].title, title)
		}
	}
	if got.GetDocs()[2].GetId() != "ds~3" {
		t.Errorf("Rev B's id is %q, want ds~3, since ds~2 is taken", got.GetDocs()[2].GetId())
	}
}

func TestMergeSpecsKeepsALowerRowOnlyWhenItsPinsMatch(t *testing.T) {
	pins := []*parampb.Pin{{Id: "p1", Name: "VIN"}, {Id: "p2", Name: "EN"}}
	pinned := func(symbol string, refs ...string) *parampb.Parameter {
		p := limitRow(symbol, recommended, 1, "")
		p.PinRefs = refs
		return p
	}
	upper := &parampb.PartSpec{Mpn: "P", Pins: pins}
	lower := &parampb.PartSpec{Mpn: "P",
		Pins:       []*parampb.Pin{{Id: "p1", Name: "VIN"}, {Id: "p2", Name: "PG"}, {Id: "p3", Name: "EN"}},
		Parameters: []*parampb.Parameter{pinned("VIH", "p1"), pinned("VIL", "p2"), pinned("IEN", "p3"), limitRow("TSD", charact, 150, "")}}

	got := MergeSpecs(upper, lower)
	rows := rowsOf(got)
	if len(got.GetParameters()) != 2 {
		t.Errorf("the merged spec has %d rows, want VIH and TSD: %v", len(got.GetParameters()), rows)
	}
	for _, k := range []paramKey{{"VIH", recommended}, {"TSD", charact}} {
		if _, ok := rows[k]; !ok {
			t.Errorf("%v is missing", k)
		}
	}
	if len(got.GetPins()) != 2 {
		t.Errorf("the merged pin table has %d pins, want the upper entry's 2", len(got.GetPins()))
	}

	got = MergeSpecs(&parampb.PartSpec{Mpn: "P"}, lower)
	if len(got.GetParameters()) != 4 || len(got.GetPins()) != 3 {
		t.Errorf("with no upper pin table, the merge has %d rows and %d pins, want the lower entry's 4 and 3", len(got.GetParameters()), len(got.GetPins()))
	}
}

func TestMergeReturnsALoneMemberItself(t *testing.T) {
	s := setOf(&parampb.PartSpec{Mpn: "P"})
	if Merge(nil, s, nil).(ParamSet) == nil {
		t.Error("Merge of one member did not return it")
	}
	if Merge(nil, nil) != nil {
		t.Error("Merge of no members is not nil")
	}
	one := &parampb.PartSpec{Mpn: "P"}
	if MergeSpecs(nil, one) != one {
		t.Error("MergeSpecs of one entry did not return it")
	}
}

func TestMergedFetchesOnlyWhenAMemberDoes(t *testing.T) {
	if Fetches(Merge(setOf(), setOf())) {
		t.Error("a merge of two local sets claims to fetch")
	}
	if !Fetches(Merge(setOf(), NewRemote(corpusOf("P"), 0))) {
		t.Error("a merge with a remote member claims not to fetch")
	}
}

func TestMergedResolvesFromTheMemberWithTheValue(t *testing.T) {
	ctx := context.Background()
	seed, wb := seedAndWorkbench()
	upper := NewRemote(setFetcher{setOf(seed)}, 0)
	lower := NewRemote(setFetcher{setOf(wb)}, 0)
	m := Merge(upper, lower).(*Merged)
	if err := m.PrefetchSymbols(ctx, []string{"ACME-LDO-1V8"}, []string{"UVLO"}); err != nil {
		t.Fatal(err)
	}
	if lower.Lookup("ACME-LDO-1V8") == nil {
		t.Fatal("the merge did not prefetch its second member")
	}
	if r := m.Resolution("ACME-LDO-1V8", "UVLO", ""); r.GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_CACHE {
		t.Errorf("UVLO resolves as %v, want cache, from the workbench", r.GetSource())
	}
	if r := m.Resolution("ACME-LDO-1V8", "TSD", ""); r.GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_UNRESOLVED {
		t.Errorf("TSD resolves as %v, want unresolved", r.GetSource())
	}
	if v := m.Version(); v != "0:1;1:1" {
		t.Errorf("Version = %q, want each member's generation by position", v)
	}
	if Merge(setOf(seed), setOf(wb)).(*Merged).Resolution("ACME-LDO-1V8", "UVLO", "") != nil {
		t.Error("a merge with no member that resolves answered a Resolution")
	}
}
