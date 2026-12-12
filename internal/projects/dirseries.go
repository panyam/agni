package projects

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// DirSeries keeps stored series as one JSON record each, `<id>.json` (agni issue 2429). A record
// is a title, a project and the series' revisions by number, so it grows by one short line a
// revision. The records sit in a folder or a database, as records.Store keeps them.
type DirSeries struct {
	recs records.Store
}

// NewSeries returns series kept in recs, each at `<id>.json`.
func NewSeries(recs records.Store) *DirSeries { return &DirSeries{recs: recs} }

var _ service.SeriesRecords = (*DirSeries)(nil)

func (r *DirSeries) key(id string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", fmt.Errorf("%w: series id %q is not a valid id", service.ErrInvalidArgument, id)
	}
	return id + ".json", nil
}

func notFoundSeries(id string) error {
	return fmt.Errorf("%w: no series %s", service.ErrNotFound, service.SeriesName(id))
}

func decodeSeries(id string, b []byte) (*service.SeriesRecord, error) {
	out := &service.SeriesRecord{}
	if err := json.Unmarshal(b, out); err != nil {
		return nil, fmt.Errorf("series %s: %w", id, err)
	}
	return out, nil
}

// Get reads one record, or answers ErrNotFound.
func (r *DirSeries) Get(ctx context.Context, id string) (*service.SeriesRecord, error) {
	k, err := r.key(id)
	if err != nil {
		return nil, notFoundSeries(id)
	}
	b, err := r.recs.Get(ctx, k)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, notFoundSeries(id)
	}
	if err != nil {
		return nil, err
	}
	return decodeSeries(id, b)
}

// List reads every record, by id ascending.
func (r *DirSeries) List(ctx context.Context) ([]string, []*service.SeriesRecord, error) {
	entries, err := r.recs.List(ctx, "")
	if err != nil {
		return nil, nil, err
	}
	var ids []string
	var recs []*service.SeriesRecord
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name, ".json")
		if !ok || e.Dir || !idPattern.MatchString(id) {
			continue
		}
		rec, err := r.Get(ctx, id)
		if errors.Is(err, service.ErrNotFound) {
			continue // deleted since the listing
		}
		if err != nil {
			return nil, nil, err
		}
		ids = append(ids, id)
		recs = append(recs, rec)
	}
	return ids, recs, nil
}

// Create writes a new record, or answers ErrAlreadyExists, across servers sharing the records.
func (r *DirSeries) Create(ctx context.Context, id string, rec *service.SeriesRecord) error {
	k, err := r.key(id)
	if err != nil {
		return err
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if err := r.recs.Create(ctx, k, b); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %s", service.ErrAlreadyExists, service.SeriesName(id))
	} else if err != nil {
		return err
	}
	return nil
}

// Update changes a record as one change of it (records.Update), running update again when another
// writer changed the record in between.
func (r *DirSeries) Update(ctx context.Context, id string, update func(*service.SeriesRecord) error) (*service.SeriesRecord, error) {
	k, err := r.key(id)
	if err != nil {
		return nil, notFoundSeries(id)
	}
	var out *service.SeriesRecord
	err = records.Update(ctx, r.recs, k, func(old []byte, exists bool) ([]byte, error) {
		if !exists {
			return nil, notFoundSeries(id)
		}
		if out, err = decodeSeries(id, old); err != nil {
			return nil, err
		}
		if err := update(out); err != nil {
			return nil, err
		}
		return json.Marshal(out)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a record, or answers ErrNotFound.
func (r *DirSeries) Delete(ctx context.Context, id string) error {
	k, err := r.key(id)
	if err != nil {
		return notFoundSeries(id)
	}
	if err := r.recs.Delete(ctx, k); errors.Is(err, fs.ErrNotExist) {
		return notFoundSeries(id)
	} else if err != nil {
		return err
	}
	return nil
}
