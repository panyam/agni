package service

import (
	"testing"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A part's name is minted when a build first makes its item and kept after (agni issue 2265). A
// later build updates an item whose bytes changed, keeps one whose bytes didn't, drops one it no
// longer makes, and mints a name for a new one. Another producer's names stay as they were.
func TestABuildKeepsEachItemsPartName(t *testing.T) {
	ref := func(h string) *webapi.PartRef { return &webapi.PartRef{Hash: "sha256:" + h} }
	t1, t2 := timestamppb.New(time.Unix(100, 0)), timestamppb.New(time.Unix(200, 0))
	m := &webapi.PartsManifest{}
	nameParts(m, "sheets", "native", []partItem{{"s1", ref("x")}}, t1)
	nameParts(m, "board", "", []partItem{{"F.Cu/geometry", ref("a")}, {"B.Cu/geometry", ref("b")}, {"stack", ref("c")}}, t1)
	if len(m.GetParts()) != 4 {
		t.Fatalf("parts = %v, want four names", m.GetParts())
	}
	before := map[string]*webapi.PartName{}
	for _, n := range m.GetParts() {
		before[n.GetProducer()+"|"+n.GetItem()] = n
		if n.GetPart() == "" || n.GetCreateTime().AsTime() != t1.AsTime() || n.GetUpdateTime().AsTime() != t1.AsTime() {
			t.Errorf("first build named %v; want a name made at the first build", n)
		}
	}
	ids := map[string]string{}
	for k, n := range before {
		ids[k] = n.GetPart()
	}

	nameParts(m, "board", "", []partItem{{"F.Cu/geometry", ref("a")}, {"B.Cu/geometry", ref("b2")}, {"outline", ref("d")}}, t2)
	after := map[string]*webapi.PartName{}
	seen := map[string]bool{}
	for _, n := range m.GetParts() {
		after[n.GetProducer()+"|"+n.GetItem()] = n
		if seen[n.GetPart()] {
			t.Errorf("two parts share the name %q", n.GetPart())
		}
		seen[n.GetPart()] = true
	}
	if n := after["board|F.Cu/geometry"]; n.GetPart() != ids["board|F.Cu/geometry"] || n.GetUpdateTime().AsTime() != t1.AsTime() {
		t.Errorf("an item with the same bytes = %v; want its name and its first update time", n)
	}
	if n := after["board|B.Cu/geometry"]; n.GetPart() != ids["board|B.Cu/geometry"] || n.GetCreateTime().AsTime() != t1.AsTime() || n.GetUpdateTime().AsTime() != t2.AsTime() || n.GetRef().GetHash() != "sha256:b2" {
		t.Errorf("an item whose bytes changed = %v; want its name, its create time, and the second build's update time and hash", n)
	}
	if n, ok := after["board|stack"]; ok {
		t.Errorf("an item the build no longer makes kept its name: %v", n)
	}
	if n := after["board|outline"]; n.GetPart() == "" || n.GetCreateTime().AsTime() != t2.AsTime() {
		t.Errorf("a new item = %v; want a name made at the second build", n)
	}
	if n := after["sheets|s1"]; n.GetPart() != ids["sheets|s1"] || n.GetUpdateTime().AsTime() != t1.AsTime() {
		t.Errorf("another producer's part = %v; want it as it was", n)
	}
	dropPartNames(m, map[[2]string]bool{{"board", ""}: true})
	if len(m.GetParts()) != 3 {
		t.Errorf("after the design lost its sheets, parts = %v; want the board's three", m.GetParts())
	}
}
