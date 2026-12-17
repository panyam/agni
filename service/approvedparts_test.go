package service

import (
	"context"
	"strings"
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

func approved(pn string, sources ...string) *ir.ApprovedPart {
	ap := &ir.ApprovedPart{PartNumber: pn}
	for _, s := range sources {
		mpn, maker, _ := strings.Cut(s, "@")
		ap.Sources = append(ap.Sources, &ir.PartSource{Mpn: mpn, Manufacturer: maker})
	}
	return ap
}

func approvedText(aps []*ir.ApprovedPart) string {
	var out []string
	for _, ap := range aps {
		var srcs []string
		for _, s := range ap.GetSources() {
			srcs = append(srcs, s.GetMpn())
		}
		out = append(out, ap.GetPartNumber()+"="+strings.Join(srcs, "+"))
	}
	return strings.Join(out, " ")
}

// A design read under a project and the part list its read config names carries the parts they
// approve (agni issues 2503, 2692). The project's entry wins over the part list's for one part
// number, the part list adds the part numbers the project leaves, and a request's entry wins over both. A host's read stamps the list on the
// design, with or without a BOM.
func TestADesignReadCarriesItsApprovedParts(t *testing.T) {
	ctx := context.Background()
	p := &webapi.Project{Name: "projects/team", Config: &webapi.AnalysisConfig{ApprovedParts: []*ir.ApprovedPart{
		approved("GRM155R61H104KE14D", "GRM155R61H104KE14D@Murata", "CL05B104KB5NNNC@Samsung"),
	}}}
	lib := partListsKind.record("partLists/house", "", &webapi.SectionConfig{ApprovedParts: []*ir.ApprovedPart{
		approved("grm155r61h104ke14d", "GRM155R61H104KE14D@Murata"),
		approved("CAP-10U-0603", "CL10A106KP8NNNC@Samsung"),
	}})
	o, err := overlayFor(ctx, digestResolver{digest: "sha256:cfg"}, nil, p, &webapi.Design{Name: "designs/dv0"}, []*storepb.KeptRecord{lib}, &webapi.OverlayConfig{}, "house")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := approvedText(o.ApprovedParts), "GRM155R61H104KE14D=GRM155R61H104KE14D+CL05B104KB5NNNC CAP-10U-0603=CL10A106KP8NNNC"; got != want {
		t.Errorf("approved parts = %s\nwant %s", got, want)
	}
	d := &ir.Design{}
	if err := AttachBom(ctx, nil, d, o.ReadOptions()...); err != nil {
		t.Fatal(err)
	}
	if approvedText(d.GetApprovedParts()) != approvedText(o.ApprovedParts) {
		t.Errorf("the read stamped %s; want the overlay's", approvedText(d.GetApprovedParts()))
	}

	req := &webapi.OverlayConfig{Config: &webapi.AnalysisConfig{ApprovedParts: []*ir.ApprovedPart{approved("CAP-10U-0603", "GRM188R61A106KE69D@Murata")}}}
	o2, err := overlayFor(ctx, digestResolver{digest: "sha256:cfg"}, nil, p, &webapi.Design{Name: "designs/dv0"}, []*storepb.KeptRecord{lib}, req, "house")
	if err != nil {
		t.Fatal(err)
	}
	if got := approvedText(o2.ApprovedParts); !strings.Contains(got, "CAP-10U-0603=GRM188R61A106KE69D") {
		t.Errorf("with a request's entry, approved parts = %s; want the request's to win", got)
	}
	id1, _ := o.Identity()
	id2, _ := o2.Identity()
	if id1 == "" || id1 == id2 {
		t.Errorf("identities %q and %q; want a request's approved parts to change the read's identity", id1, id2)
	}
}
