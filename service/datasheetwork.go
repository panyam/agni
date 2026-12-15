package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/review"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// Say a team keeps twenty boards on a server and seeds the datasheet corpus by hand. Each board's
// checks ask for facts the corpus lacks, and a person wants to start with the parts that block the
// most checks (agni issue 2578). When the Preparer prepares a design, it runs the rules that read
// datasheet facts over it, as a review runs them, and keeps the facts they asked for and the corpus
// lacked as a DatasheetWork record. ListDatasheetWork merges the records of the designs a caller may
// read with review.WorkListAcross.

// DatasheetWorkKind is the --store kind the work list records sit under.
const DatasheetWorkKind = "worklist"

// DatasheetWorkStore keeps one DatasheetWork record per design, keyed by the design's id.
type DatasheetWorkStore struct{ r OperationRecords }

// DatasheetWorkIn keeps work list records in r.
func DatasheetWorkIn(r OperationRecords) *DatasheetWorkStore { return &DatasheetWorkStore{r} }

// NewMemoryDatasheetWork keeps work list records in memory, for a server with no --store.
func NewMemoryDatasheetWork() *DatasheetWorkStore {
	return &DatasheetWorkStore{&memRecords{m: map[string][]byte{}}}
}

// Put writes w under its design, replacing the design's last record.
func (s *DatasheetWorkStore) Put(ctx context.Context, w *storepb.DatasheetWork) error {
	id, err := workKey(w.GetDesign())
	if err != nil {
		return err
	}
	w.UpdateTime = timestamppb.New(time.Now())
	b, err := protojson.Marshal(w)
	if err != nil {
		return err
	}
	return s.r.Put(ctx, id, b)
}

// Get answers the design's record, or an error wrapping ErrNotFound.
func (s *DatasheetWorkStore) Get(ctx context.Context, design string) (*storepb.DatasheetWork, error) {
	id, err := workKey(design)
	if err != nil {
		return nil, err
	}
	b, err := s.r.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	w := &storepb.DatasheetWork{}
	if err := protojson.Unmarshal(b, w); err != nil {
		return nil, fmt.Errorf("the datasheet work of %s: %w", design, err)
	}
	return w, nil
}

// List answers every record, ordered by design.
func (s *DatasheetWorkStore) List(ctx context.Context) ([]*storepb.DatasheetWork, error) {
	es, err := s.r.List(ctx, "")
	if err != nil {
		return nil, err
	}
	var out []*storepb.DatasheetWork
	for _, e := range es {
		if e.IsDir {
			continue
		}
		w, err := s.Get(ctx, StandaloneDesignName(e.Name))
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, nil
}

// workKey is the record key of a design's name, its id.
func workKey(design string) (string, error) {
	id, ok := strings.CutPrefix(design, designsNamePrefix)
	if !ok || id == "" || strings.Contains(id, "/") {
		return "", fmt.Errorf("%w: %q is not a design's name, designs/{design}", ErrInvalidArgument, design)
	}
	return id, nil
}

// memRecords is OperationRecords in memory, one level deep.
type memRecords struct {
	mu sync.Mutex
	m  map[string][]byte
}

func (r *memRecords) Get(_ context.Context, key string) ([]byte, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.m[key]
	if !ok {
		return nil, fmt.Errorf("%w: no record %q", ErrNotFound, key)
	}
	return slices.Clone(b), nil
}

func (r *memRecords) Put(_ context.Context, key string, body []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[key] = slices.Clone(body)
	return nil
}

func (r *memRecords) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.m[key]; !ok {
		return fmt.Errorf("%w: no record %q", ErrNotFound, key)
	}
	delete(r.m, key)
	return nil
}

func (r *memRecords) List(_ context.Context, dir string) ([]RecordEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if dir != "" {
		return nil, nil
	}
	out := make([]RecordEntry, 0, len(r.m))
	for k := range r.m {
		out = append(out, RecordEntry{Name: k})
	}
	slices.SortFunc(out, func(a, b RecordEntry) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// DatasheetWork runs the rules that read datasheet facts over the snapshot named, under its overlay,
// and answers the facts they asked for and the corpus lacked, one item per part and symbol (agni
// issue 2578). Each rule is one review item named for the rule, so an item's blocked names the
// rules that asked for its fact. A design whose catalog has no such rule answers none.
func (s *ReviewService) DatasheetWork(ctx context.Context, snapshot string) ([]*checkspb.WorkItem, error) {
	return withPartRun(ctx, func(ctx context.Context) ([]*checkspb.WorkItem, error) {
		ctx, snap, err := s.projects.Snapshot(ctx, snapshot)
		if err != nil {
			return nil, err
		}
		cat, err := snap.Overlay.Catalog(s.catalog)
		if err != nil {
			return nil, err
		}
		man := datasheetManifest(cat)
		if len(man.Areas) == 0 {
			return nil, nil
		}
		rep, _, _, err := s.runOne(ctx, LoaderOr(snap, s.loader), snap.Netlist, snap.Board, boardPartsFor(s.boardParts, snap), man, 0, snap.Overlay, nil)
		if err != nil {
			return nil, err
		}
		return review.WorkList(rep), nil
	})
}

// datasheetManifest is a checklist with one item per rule in cat that needs a datasheet fact to
// decide: one that reads the datasheet tier other than to exempt a finding, or that declares the
// symbols it joins on. Each item's id is its rule's name.
func datasheetManifest(cat *check.Catalog) review.Manifest {
	var items []review.Item
	for _, r := range cat.Rules() {
		if !needsDatasheet(r) {
			continue
		}
		items = append(items, review.Item{ID: r.Name, Title: r.Name, Binding: review.Binding{Rule: r.Name}})
	}
	if len(items) == 0 {
		return review.Manifest{}
	}
	return review.Manifest{Name: "datasheet work", Areas: []review.Area{{Name: "datasheets", Items: items}}}
}

// needsDatasheet reports whether r needs a datasheet fact to decide a subject.
func needsDatasheet(r *check.Rule) bool {
	if len(r.ParamSymbols) > 0 {
		return true
	}
	for _, f := range r.Reads {
		if check.TierOf(f) == check.TierParam && !slices.Contains(r.OptionalReads, f) {
			return true
		}
	}
	return false
}

// WithDatasheetWork has the Preparer record each design's datasheet work list in store as it
// prepares the design (agni issue 2578). compute answers a snapshot's work list, as
// ReviewService.DatasheetWork does, and stored answers the design's record, whose title, series and
// revision the work list keeps. It returns p.
func (p *Preparer) WithDatasheetWork(store *DatasheetWorkStore, compute func(ctx context.Context, snapshot string) ([]*checkspb.WorkItem, error), stored func(ctx context.Context, name string) (*webapi.Design, []*webapi.Artifact, error)) *Preparer {
	p.work, p.workOf, p.workDesign = store, compute, stored
	return p
}

// recordWork computes the design's work list from the snapshot and writes it. A failure is logged,
// since the parts the preparation made stand without it.
func (p *Preparer) recordWork(ctx context.Context, name, snapshot string) {
	if p.work == nil || p.workOf == nil {
		return
	}
	items, err := p.workOf(ctx, snapshot)
	if err != nil {
		if p.life.Err() == nil {
			p.log("note: listing %s's datasheet work: %v", name, err)
		}
		return
	}
	w := &storepb.DatasheetWork{Design: name, Items: items}
	if p.workDesign != nil {
		if d, _, err := p.workDesign(ctx, name); err == nil {
			w.Title, w.Series, w.Revision = d.GetTitle(), d.GetSeries(), d.GetRevision()
		}
	}
	if err := p.work.Put(context.WithoutCancel(ctx), w); err != nil {
		p.log("note: recording %s's datasheet work: %v", name, err)
	}
}

// needsWork reports whether the design has no work list record.
func (p *Preparer) needsWork(ctx context.Context, name string) (bool, error) {
	if p.work == nil {
		return false, nil
	}
	_, err := p.work.Get(ctx, name)
	if errors.Is(err, ErrNotFound) {
		return true, nil
	}
	return false, err
}
