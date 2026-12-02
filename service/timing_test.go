package service

import (
	"testing"
	"time"

	"github.com/panyam/agni/core/timing"
)

// TestARequestListsTheRulesThatAllocateMost covers agni issue 994. A request that asks for memory
// gets the rules that allocated most, beside the slowest rules. The rule raising a worker's memory
// is often fast.
func TestARequestListsTheRulesThatAllocateMost(t *testing.T) {
	var rules []timing.RuleTime
	for i := 0; i < timedRules+5; i++ {
		rules = append(rules, timing.RuleTime{Name: "slow" + string(rune('a'+i)), Dur: time.Duration(100-i) * time.Millisecond})
	}
	rules = append(rules, timing.RuleTime{Name: "allocator", Dur: time.Millisecond, Alloc: 900 << 20})
	got := TimingProto("p", timing.Snapshot{Rules: rules}).GetRules()
	if len(got) != timedRules+1 {
		t.Fatalf("listed %d rules, want the %d slowest and the allocator", len(got), timedRules)
	}
	last := got[len(got)-1]
	if last.GetRule() != "allocator" || last.GetAllocBytes() != 900<<20 {
		t.Errorf("last listed rule is %s with %d bytes, want the allocator with 900 MB", last.GetRule(), last.GetAllocBytes())
	}
	if n := len(TimingProto("p", timing.Snapshot{Rules: rules[:timedRules+5]}).GetRules()); n != timedRules {
		t.Errorf("with no allocation recorded, listed %d rules, want %d", n, timedRules)
	}
}

// The timing record a client reads carries each tiled shape (agni 2014).
func TestTheTimingRecordCarriesTiledShapes(t *testing.T) {
	s := timing.Snapshot{Tiled: []timing.TiledShape{{Layer: "In1.Cu", Net: "GND", Vertices: 82000, Holes: 1230, Cells: 32, LargestCell: 3900, Uncut: 1, SlitPairs: 2, Dur: 15 * time.Millisecond}}}
	got := TimingProto("p", s).GetTiledShapes()
	if len(got) != 1 {
		t.Fatalf("%d tiled shapes, want 1", len(got))
	}
	g := got[0]
	if g.GetLayer() != "In1.Cu" || g.GetNet() != "GND" || g.GetVertices() != 82000 || g.GetHoles() != 1230 || g.GetCells() != 32 ||
		g.GetLargestCell() != 3900 || g.GetUncut() != 1 || g.GetSlitPairs() != 2 || g.GetMicros() != 15000 {
		t.Errorf("tiled shape %v, want every field of the snapshot's", g)
	}
}
