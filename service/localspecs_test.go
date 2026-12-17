package service

import (
	"testing"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A read classes a part through the corpus before any model prefetches. A merged corpus keeps its
// on-machine members for that read and leaves out a member across a network (agni issues 2523, 2706).
func TestAClassReadKeepsAMergedCorpusOnThisMachine(t *testing.T) {
	folder := func(specs ...*parampb.PartSpec) param.ParamProvider {
		return param.OnLookup{Remote: param.NewRemote(param.NewSnapshot(&parampb.ListPartSpecsResponse{Specs: specs, Generation: 1}), 0)}
	}
	seed := folder(&parampb.PartSpec{Mpn: "LM1117"})
	workbench := folder(&parampb.PartSpec{Mpn: "LM1117", DeviceClass: "ldo"})
	network := param.NewRemote(param.NewSnapshot(&parampb.ListPartSpecsResponse{Specs: []*parampb.PartSpec{{Mpn: "LM1117", DeviceClass: "fet"}}, Generation: 1}), 0)
	shared := param.Layered{{Name: param.CorpusShared, Provider: param.Merge(seed, network, workbench)}}

	class := DeviceClassLookup(shared)
	if class == nil {
		t.Fatal("the class read left out every member of the merged corpus")
	}
	if got := class("LM1117", ""); got != "ldo" {
		t.Errorf("LM1117's class = %q, want the workbench's ldo, with the network member left out", got)
	}
}
