package storeurl

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// ServiceRecords adapts --store's records to service.OperationRecords (agni issue 2318), with a
// missing record as service.ErrNotFound. agni serve keeps operations and drafts through it, and
// agnids its pushed datasheets and their blob references (agni issue 2577).
type ServiceRecords struct{ records.Store }

func (r ServiceRecords) Get(ctx context.Context, key string) ([]byte, error) {
	b, err := r.Store.Get(ctx, key)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %v", service.ErrNotFound, err)
	}
	return b, err
}

func (r ServiceRecords) Delete(ctx context.Context, key string) error {
	err := r.Store.Delete(ctx, key)
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %v", service.ErrNotFound, err)
	}
	return err
}

func (r ServiceRecords) List(ctx context.Context, dir string) ([]service.RecordEntry, error) {
	es, err := r.Store.List(ctx, dir)
	if err != nil {
		return nil, err
	}
	out := make([]service.RecordEntry, 0, len(es))
	for _, e := range es {
		out = append(out, service.RecordEntry{Name: e.Name, IsDir: e.Dir})
	}
	return out, nil
}
