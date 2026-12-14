package service

import (
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A nearer layer's group kind or edge class replaces a further one of the same name, and its assert
// replaces one of the same name in place (agni 2491).
func TestMergeConfigLayersGroupKindsAndAsserts(t *testing.T) {
	far := &webapi.AnalysisConfig{
		GroupKinds:  map[string]*configpb.GroupKind{"can-line": {Key: "bus"}, "spi": {Key: "bus"}},
		EdgeClasses: map[string]*configpb.EdgeClass{"tvs": {}},
		Asserts:     []*configpb.Assert{{Name: "a", Template: "not-dangling"}, {Name: "b", Template: "not-dangling"}},
	}
	near := &webapi.AnalysisConfig{
		GroupKinds: map[string]*configpb.GroupKind{"can-line": {Key: "segment"}},
		Asserts:    []*configpb.Assert{{Name: "a", Template: "roles-present"}, {Name: "c", Template: "not-dangling"}},
	}
	got := mergeConfig(far, near)
	if got.GetGroupKinds()["can-line"].GetKey() != "segment" || got.GetGroupKinds()["spi"] == nil || got.GetEdgeClasses()["tvs"] == nil {
		t.Errorf("group kinds %v, edge classes %v", got.GetGroupKinds(), got.GetEdgeClasses())
	}
	var names []string
	for _, a := range got.GetAsserts() {
		names = append(names, a.GetName()+"="+a.GetTemplate())
	}
	if len(names) != 3 || names[0] != "a=roles-present" || names[1] != "b=not-dangling" || names[2] != "c=not-dangling" {
		t.Errorf("asserts = %v, want a replaced in place, then b, then c", names)
	}
}
