package service

import (
	"testing"

	"github.com/panyam/agni/core/check"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// An unmet dependency reaches the wire with how the datasheet tier answered and the document a
// person should open (agni issue 1207).
func TestUnmetProtosCarrySourceAndDocument(t *testing.T) {
	ps := unmetProtos([]check.UnmetDependency{{
		MPN: "AMS1117", Symbol: "VIN", SpecAbsent: true,
		Source: parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON, Document: "datasheets://ams1117.pdf",
	}})
	if len(ps) != 1 {
		t.Fatalf("got %d, want 1", len(ps))
	}
	p := ps[0]
	if p.GetMpn() != "AMS1117" || p.GetSymbol() != "VIN" || !p.GetSpecAbsent() ||
		p.GetSource() != parampb.ResolutionSource_RESOLUTION_SOURCE_NEEDS_PERSON || p.GetDocument() != "datasheets://ams1117.pdf" {
		t.Errorf("wire form = %v", p)
	}
}
