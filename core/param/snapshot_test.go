package param

import (
	"context"
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

func TestSnapshotAnswersAsTheServiceListedIt(t *testing.T) {
	resp := &parampb.ListPartSpecsResponse{Generation: 7, Specs: []*parampb.PartSpec{
		{Mpn: "ACME-BUCK-3V3", Manufacturer: "Acme"},
		{Mpn: "GRM155", Manufacturer: "Murata"},
		{Mpn: "GRM155", Manufacturer: "Samsung"},
	}}
	s := NewSnapshot(resp)
	ctx := context.Background()

	got, gen, err := s.BatchGet(ctx, []string{" acme-buck-3v3", "GRM155", "NOT-SEEDED"})
	if err != nil || gen != 7 {
		t.Fatalf("BatchGet: generation %d, err %v; want 7, nil", gen, err)
	}
	var makers []string
	for _, spec := range got {
		makers = append(makers, spec.GetManufacturer())
	}
	if len(makers) != 3 || makers[0] != "Acme" || makers[1] != "Murata" || makers[2] != "Samsung" {
		t.Errorf("BatchGet answered makers %v, want [Acme Murata Samsung]: each maker's entry, and nothing for a part it does not hold", makers)
	}
	if g, _ := s.Generation(ctx); g != 7 {
		t.Errorf("Generation = %d, want 7", g)
	}
	all, _, _ := s.List(ctx)
	if len(all) != 3 {
		t.Errorf("List returned %d specs, want all 3", len(all))
	}
}

func TestOnLookupOverASnapshotFindsAPartNobodyPrefetched(t *testing.T) {
	s := NewSnapshot(&parampb.ListPartSpecsResponse{Generation: 1, Specs: []*parampb.PartSpec{{Mpn: "ACME-LDO-1V8"}}})
	r := OnLookup{Remote: NewRemote(s, 0)}
	if r.Lookup("ACME-LDO-1V8") == nil {
		t.Fatal("Lookup found nothing for a part the snapshot holds, so a read before any prefetch would class it as unseeded")
	}
	if r.Lookup("MISSING") != nil {
		t.Error("Lookup found a spec for a part the snapshot does not hold")
	}
}
