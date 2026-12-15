package storeurl_test

import (
	"context"
	"slices"
	"testing"

	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// A design's work list record outlives the handle that wrote it, on each backend --store takes, and
// a second write replaces it whole (agni issue 2578). `make test-stores` runs this on sqlite,
// postgres and Datastore.
func TestDatasheetWorkRecordsSurviveAReopen(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	open := func() *service.DatasheetWorkStore {
		return service.DatasheetWorkIn(storeurl.ServiceRecords{Store: recordstest.At(t, dir)})
	}
	item := func(mpn string) *checkspb.WorkItem {
		return &checkspb.WorkItem{Dependency: &checkspb.UnmetDependency{Mpn: mpn, Symbol: "VIN", SpecAbsent: true}, Blocked: []string{"supply-exceeds-abs-max"}}
	}
	first := open()
	for _, w := range []*storepb.DatasheetWork{
		{Design: "designs/a", Series: "series/s1", Revision: 1, Items: []*checkspb.WorkItem{item("SIC437AED-T1-GE3")}},
		{Design: "designs/b", Series: "series/s1", Revision: 2, Items: []*checkspb.WorkItem{item("TPS564247DRLR")}},
	} {
		if err := first.Put(ctx, w); err != nil {
			t.Fatal(err)
		}
	}
	if err := first.Put(ctx, &storepb.DatasheetWork{Design: "designs/a", Series: "series/s1", Revision: 1, Items: []*checkspb.WorkItem{item("SIC431AED-T1-GE3")}}); err != nil {
		t.Fatal(err)
	}

	all, err := open().List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, w := range all {
		for _, it := range w.GetItems() {
			got = append(got, w.GetDesign()+" "+it.GetDependency().GetMpn())
		}
	}
	if want := []string{"designs/a SIC431AED-T1-GE3", "designs/b TPS564247DRLR"}; !slices.Equal(got, want) {
		t.Errorf("after a reopen the records hold %v; want %v", got, want)
	}
	b, err := open().Get(ctx, "designs/b")
	if err != nil {
		t.Fatal(err)
	}
	if b.GetRevision() != 2 || b.GetUpdateTime() == nil {
		t.Errorf("designs/b reads revision %d, update time %v; want 2 and a time", b.GetRevision(), b.GetUpdateTime())
	}
}
