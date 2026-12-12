package projects

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/panyam/agni/internal/records/recordstest"
	"github.com/panyam/agni/service"
)

func TestDirSeriesKeepARecordAcrossAReopen(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	r := NewSeries(recordstest.At(t, dir))
	rec := &service.SeriesRecord{Title: "DV0", Project: "projects/mb", Latest: 2,
		Revisions: []service.SeriesRevision{{N: 1, Design: "designs/d1"}, {N: 2, Design: "designs/d2"}}, UpdateTime: time.Now().UTC()}
	if err := r.Create(ctx, "s1", rec); err != nil {
		t.Fatal(err)
	}
	if err := r.Create(ctx, "s1", rec); !errors.Is(err, service.ErrAlreadyExists) {
		t.Errorf("second Create = %v, want ErrAlreadyExists", err)
	}
	again := NewSeries(recordstest.At(t, dir))
	got, err := again.Get(ctx, "s1")
	if err != nil || got.Title != "DV0" || got.Project != "projects/mb" || got.Latest != 2 || len(got.Revisions) != 2 || got.Revisions[1].Design != "designs/d2" {
		t.Errorf("Get after reopening = %+v, %v; want DV0 in projects/mb holding two revisions", got, err)
	}
	ids, recs, err := again.List(ctx)
	if err != nil || len(ids) != 1 || ids[0] != "s1" || recs[0].Title != "DV0" {
		t.Errorf("List = %v, %v, %v; want s1 alone", ids, recs, err)
	}
	if err := again.Delete(ctx, "s1"); err != nil {
		t.Fatal(err)
	}
	if _, err := again.Get(ctx, "s1"); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Get after delete = %v, want ErrNotFound", err)
	}
	if err := again.Delete(ctx, "s1"); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("second Delete = %v, want ErrNotFound", err)
	}
	if _, err := again.Update(ctx, "s1", func(*service.SeriesRecord) error { return nil }); !errors.Is(err, service.ErrNotFound) {
		t.Errorf("Update of a deleted series = %v, want ErrNotFound", err)
	}
}

// Two servers appending to one series at once each take a number of their own, which is what keeps a
// revision number from ever naming two designs.
func TestTwoServersAppendingToOneSeriesTakeDistinctNumbers(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if err := NewSeries(recordstest.At(t, dir)).Create(ctx, "s1", &service.SeriesRecord{Project: "projects/mb"}); err != nil {
		t.Fatal(err)
	}
	const n = 8
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := NewSeries(recordstest.At(t, dir))
			_, errs[i] = r.Update(ctx, "s1", func(rec *service.SeriesRecord) error {
				rec.Latest++
				rec.Revisions = append(rec.Revisions, service.SeriesRevision{N: rec.Latest, Design: fmt.Sprintf("designs/d%d", i)})
				return nil
			})
		}()
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	got, err := NewSeries(recordstest.At(t, dir)).Get(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Latest != n || len(got.Revisions) != n {
		t.Fatalf("after %d appends: latest %d and %d revisions, want %d of each", n, got.Latest, len(got.Revisions), n)
	}
	for i, v := range got.Revisions {
		if v.N != int32(i+1) {
			t.Errorf("revision %d is numbered %d", i, v.N)
		}
	}
}
