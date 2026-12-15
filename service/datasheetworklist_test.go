package service_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/panyam/agni/core/param"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// fact is one work item: the part lacks symbol, which the checks named wait on.
func fact(mpn, symbol string, specAbsent bool, checks ...string) *checkspb.WorkItem {
	return &checkspb.WorkItem{Dependency: &checkspb.UnmetDependency{Mpn: mpn, Symbol: symbol, SpecAbsent: specAbsent}, Blocked: checks}
}

// putWork writes design's work list record.
func putWork(t *testing.T, work *service.DatasheetWorkStore, design string, items ...*checkspb.WorkItem) {
	t.Helper()
	if err := work.Put(context.Background(), &storepb.DatasheetWork{Design: design, Items: items}); err != nil {
		t.Fatal(err)
	}
}

// createDesign makes a stored design with id and title, in series when it is set, and answers it.
func createDesign(t *testing.T, ctx context.Context, svc *service.DesignService, id, title, series string) *webapi.Design {
	t.Helper()
	d, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: id, Design: &webapi.Design{Title: title, Series: series}})
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// listWork answers every page of ListDatasheetWork, one item per page so the paging is exercised.
func listWork(t *testing.T, ctx context.Context, svc *service.DesignService, all bool) []*webapi.DatasheetWorkItem {
	t.Helper()
	var out []*webapi.DatasheetWorkItem
	token := ""
	for range 100 {
		resp, err := svc.ListDatasheetWork(ctx, &webapi.ListDatasheetWorkRequest{AllRevisions: all, PageSize: 1, PageToken: token})
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, resp.GetItems()...)
		if token = resp.GetNextPageToken(); token == "" {
			return out
		}
	}
	t.Fatal("ListDatasheetWork kept answering a next page")
	return nil
}

// summary writes each item as "MPN blocks designs", such as "U1 2 a,b".
func summary(items []*webapi.DatasheetWorkItem) []string {
	var out []string
	for _, it := range items {
		var ds []string
		for _, d := range it.GetDesigns() {
			ds = append(ds, strings.TrimPrefix(d.GetName(), "designs/"))
		}
		out = append(out, it.GetMpn()+" "+string(rune('0'+len(it.GetBlocked())))+" "+strings.Join(ds, ","))
	}
	return out
}

// Two boards that place one part list it once, naming both boards, and its checks once each. The
// list puts the part blocking the most checks first, then the one the most boards place (agni issue
// 2578).
func TestListDatasheetWorkListsAPartTwoDesignsPlaceOnce(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := designService(t)
	work := service.NewMemoryDatasheetWork()
	svc.WithDatasheetWork(work, nil)
	createDesign(t, ctx, svc, "a", "Board A", "")
	createDesign(t, ctx, svc, "b", "Board B", "")
	putWork(t, work, "designs/a",
		fact("SIC437AED-T1-GE3", "VIN", true, "supply-exceeds-abs-max"),
		fact("TPS564247DRLR", "VIN", true, "rail-nominal-out-of-recommended", "supply-exceeds-abs-max"))
	putWork(t, work, "designs/b",
		fact("SIC437AED-T1-GE3", "VIN", true, "supply-exceeds-abs-max"),
		fact("AP22615AWU-7", "VIN", true, "supply-exceeds-abs-max"))

	got := listWork(t, ctx, svc, false)
	want := []string{"TPS564247DRLR 2 a", "SIC437AED-T1-GE3 1 a,b", "AP22615AWU-7 1 b"}
	if !slices.Equal(summary(got), want) {
		t.Fatalf("ListDatasheetWork = %q; want %q", summary(got), want)
	}
	sic := got[1]
	if d := sic.GetDesigns(); d[0].GetTitle() != "Board A" || d[1].GetTitle() != "Board B" || d[0].GetRevision() != 1 || d[0].GetSeries() == "" {
		t.Errorf("SIC437AED-T1-GE3's designs = %v; want both boards with their titles, series and revisions", d)
	}
	if !sic.GetSpecAbsent() || !slices.Equal(sic.GetSymbols(), []string{"VIN"}) || !slices.Equal(sic.GetBlocked(), []string{"supply-exceeds-abs-max"}) {
		t.Errorf("SIC437AED-T1-GE3 = %v; want spec absent, symbol VIN, blocking supply-exceeds-abs-max once", sic)
	}
	if _, err := svc.ListDatasheetWork(ctx, &webapi.ListDatasheetWorkRequest{PageToken: "not-a-token"}); !errors.Is(err, service.ErrInvalidArgument) {
		t.Errorf("a page token ListDatasheetWork never returned = %v; want invalid argument", err)
	}
}

// Only each series' latest revision counts by default, so rev 1.1.3's regulator is listed and rev
// 1.1.0's is not. all_revisions counts both. Archiving the latest makes the one before it the latest
// (agni issue 2578).
func TestListDatasheetWorkCountsEachSeriesLatestRevision(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := designService(t)
	work := service.NewMemoryDatasheetWork()
	svc.WithDatasheetWork(work, nil)
	old := createDesign(t, ctx, svc, "jetson-1-1-0", "Jetson rev 1.1.0", "")
	cur := createDesign(t, ctx, svc, "jetson-1-1-3", "Jetson rev 1.1.3", old.GetSeries())
	if cur.GetRevision() != 2 {
		t.Fatalf("rev 1.1.3 is revision %d of its series; want 2", cur.GetRevision())
	}
	putWork(t, work, old.GetName(), fact("SIC431AED-T1-GE3", "VIN", true, "supply-exceeds-abs-max"))
	putWork(t, work, cur.GetName(), fact("SIC437AED-T1-GE3", "VIN", true, "supply-exceeds-abs-max"))

	if got, want := summary(listWork(t, ctx, svc, false)), []string{"SIC437AED-T1-GE3 1 jetson-1-1-3"}; !slices.Equal(got, want) {
		t.Errorf("by default ListDatasheetWork = %q; want only the latest revision's %q", got, want)
	}
	if got, want := summary(listWork(t, ctx, svc, true)), []string{"SIC431AED-T1-GE3 1 jetson-1-1-0", "SIC437AED-T1-GE3 1 jetson-1-1-3"}; !slices.Equal(got, want) {
		t.Errorf("with all_revisions ListDatasheetWork = %q; want both revisions' %q", got, want)
	}
	if _, err := svc.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: &webapi.Design{Name: cur.GetName(), Archived: true}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"archived"}}}); err != nil {
		t.Fatal(err)
	}
	if got, want := summary(listWork(t, ctx, svc, false)), []string{"SIC431AED-T1-GE3 1 jetson-1-1-0"}; !slices.Equal(got, want) {
		t.Errorf("with rev 1.1.3 archived ListDatasheetWork = %q; want rev 1.1.0's %q", got, want)
	}
}

// A part the corpus had no spec for leaves the list on the read after its spec is published, with
// no preparation in between. A part whose spec lacked a symbol stays, since only its rule can say
// whether the spec now answers it (agni issue 2578).
func TestListDatasheetWorkLeavesOutAPartTheCorpusNowHasASpecFor(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := designService(t)
	work := service.NewMemoryDatasheetWork()
	published := map[string]*parampb.PartSpec{"ACME-LDO-1V8": {Mpn: "ACME-LDO-1V8"}}
	svc.WithDatasheetWork(work, param.ProviderFunc(func(mpn string) *parampb.PartSpec { return published[param.MPNKey(mpn)] }))
	createDesign(t, ctx, svc, "gw", "Gateway", "")
	putWork(t, work, "designs/gw",
		fact("ACME-MCU-G1", "VDD", true, "supply-exceeds-abs-max"),
		fact("ACME-CAN-XCVR", "VCC", true, "supply-exceeds-abs-max"),
		fact("ACME-LDO-1V8", "VIN", false, "rail-nominal-out-of-recommended"))

	if got, want := summary(listWork(t, ctx, svc, false)), []string{"ACME-CAN-XCVR 1 gw", "ACME-LDO-1V8 1 gw", "ACME-MCU-G1 1 gw"}; !slices.Equal(got, want) {
		t.Fatalf("before the publish ListDatasheetWork = %q; want %q", got, want)
	}
	published["ACME-MCU-G1"] = &parampb.PartSpec{Mpn: "ACME-MCU-G1"}
	if got, want := summary(listWork(t, ctx, svc, false)), []string{"ACME-CAN-XCVR 1 gw", "ACME-LDO-1V8 1 gw"}; !slices.Equal(got, want) {
		t.Errorf("after ACME-MCU-G1's spec is published ListDatasheetWork = %q; want %q", got, want)
	}
}

// A design the caller may not read adds nothing to the list: not its parts, and not its name on a
// part another design places too (agni issue 2578).
func TestListDatasheetWorkLeavesOutADesignTheCallerCannotRead(t *testing.T) {
	access := &fakeAccess{guarded: map[string]string{"board": "github://acme/board"}, readers: map[string][]string{"alice": {"github://acme/board"}}}
	svc, _ := guardedService(t, access)
	work := service.NewMemoryDatasheetWork()
	svc.WithDatasheetWork(work, nil)
	putWork(t, work, "designs/bb", fact("PRIVATE-PMIC", "VIN", true, "supply-exceeds-abs-max"), fact("SHARED-LDO", "VIN", true, "supply-exceeds-abs-max"))
	putWork(t, work, "designs/notes", fact("SHARED-LDO", "VIN", true, "supply-exceeds-abs-max"))

	if got, want := summary(listWork(t, as("alice"), svc, false)), []string{"SHARED-LDO 1 bb,notes", "PRIVATE-PMIC 1 bb"}; !slices.Equal(got, want) {
		t.Errorf("alice's ListDatasheetWork = %q; want %q", got, want)
	}
	if got, want := summary(listWork(t, as("bob"), svc, false)), []string{"SHARED-LDO 1 notes"}; !slices.Equal(got, want) {
		t.Errorf("bob's ListDatasheetWork = %q; want %q, with nothing from the design he can't read", got, want)
	}
}
