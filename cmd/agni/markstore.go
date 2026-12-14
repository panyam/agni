package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/encoding/protojson"
)

// storeMarksDir is the folder, or the sqlite name, marks are kept under in --store (agni issue 2397).
const storeMarksDir = "marks"

// markFileSuffix ends every mark's record. Anything else under the folder is skipped, so a stray
// file beside the volume never breaks a listing.
const markFileSuffix = ".json"

// markStoreFor is where a server keeps marks: in --store's marks folder, or else in o.marksDir as a
// folder of records, or nowhere, and then every mark method answers FAILED_PRECONDITION.
func markStoreFor(o viewerOpts) (service.MarkStore, error) {
	switch {
	case o.store != nil:
		recs, err := storeRecords(o.store, storeMarksDir)
		if err != nil {
			return nil, err
		}
		return recordsMarkStore{recs: recs}, nil
	case o.marksDir != "":
		recs, err := records.NewDir(o.marksDir)
		if err != nil {
			return nil, fmt.Errorf("the marks folder %s: %w", o.marksDir, err)
		}
		return recordsMarkStore{recs: recs}, nil
	}
	return nil, nil
}

// recordsMarkStore is the service.MarkStore under agni serve --store. Each mark is one protojson
// record at "{series key}/{id}.json", so two people marking at once write two records, and an
// update reads the record's version and writes it back with Replace.
type recordsMarkStore struct{ recs records.Store }

var _ service.MarkStore = recordsMarkStore{}

func markKey(key, id string) string { return key + "/" + id + markFileSuffix }

func (s recordsMarkStore) Create(ctx context.Context, key string, m *webapi.Mark) (*webapi.Mark, error) {
	var kept *webapi.Mark
	_, err := service.CreateWithID("", service.MarkKind, func(id string) error {
		m.Name = service.MarkName(key, id)
		b, err := protojson.Marshal(m)
		if err != nil {
			return err
		}
		if err := s.recs.Create(ctx, markKey(key, id), b); errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("%w: %s", service.ErrAlreadyExists, m.Name)
		} else if err != nil {
			return err
		}
		kept = m
		return nil
	})
	return kept, err
}

func (s recordsMarkStore) read(ctx context.Context, name string) (*webapi.Mark, records.Version, error) {
	key, id, ok := service.SplitMarkName(name)
	if !ok {
		return nil, "", fmt.Errorf("%w: %q is not a mark's name", service.ErrInvalidArgument, name)
	}
	b, ver, err := s.recs.Read(ctx, markKey(key, id))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ver, fmt.Errorf("%w: no mark %s", service.ErrNotFound, name)
	}
	if err != nil {
		return nil, ver, err
	}
	m := &webapi.Mark{}
	if err := protojson.Unmarshal(b, m); err != nil {
		return nil, ver, fmt.Errorf("mark %s: %w", name, err)
	}
	return m, ver, nil
}

func (s recordsMarkStore) Get(ctx context.Context, name string) (*webapi.Mark, error) {
	m, _, err := s.read(ctx, name)
	return m, err
}

// List reads every record in the series' folder. A record that will not parse is skipped, so one
// damaged file cannot hide the rest of a series' marks.
func (s recordsMarkStore) List(ctx context.Context, key string) ([]*webapi.Mark, error) {
	entries, err := s.recs.List(ctx, key)
	if err != nil {
		return nil, err
	}
	var out []*webapi.Mark
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name, markFileSuffix)
		if e.Dir || !ok {
			continue
		}
		if m, err := s.Get(ctx, service.MarkName(key, id)); err == nil {
			out = append(out, m)
		}
	}
	return out, nil
}

func (s recordsMarkStore) Update(ctx context.Context, name string, change func(*webapi.Mark) error) (*webapi.Mark, error) {
	m, ver, err := s.read(ctx, name)
	if err != nil {
		return nil, err
	}
	if err := change(m); err != nil {
		return nil, err
	}
	b, err := protojson.Marshal(m)
	if err != nil {
		return nil, err
	}
	key, id, _ := service.SplitMarkName(name)
	switch err := s.recs.Replace(ctx, markKey(key, id), b, ver); {
	case errors.Is(err, records.ErrConflict):
		return nil, fmt.Errorf("%w: %s changed while it was being updated; read it again", service.ErrConflict, name)
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("%w: no mark %s", service.ErrNotFound, name)
	case err != nil:
		return nil, err
	}
	return m, nil
}

func (s recordsMarkStore) Delete(ctx context.Context, name string) error {
	key, id, ok := service.SplitMarkName(name)
	if !ok {
		return fmt.Errorf("%w: %q is not a mark's name", service.ErrInvalidArgument, name)
	}
	err := s.recs.Delete(ctx, markKey(key, id))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: no mark %s", service.ErrNotFound, name)
	}
	return err
}
