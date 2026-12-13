package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// A series is an ordered list of one board's revisions, such as a generation called "DV0" (agni
// issue 2429). Each revision is a design. The series names the project it belongs to, and keeps its
// revisions by number so that "series/{series}@{n}" finds one without reading every design.

// SeriesRecord is a stored series. Its id is not in it: a store keeps it under the id.
type SeriesRecord struct {
	// Title is the label people know the series by. Nothing stores it as a reference.
	Title string `json:"title,omitempty"`
	// Project names the project the series belongs to, "projects/{project}".
	Project string `json:"project"`
	// Latest is the highest revision number given out, 0 before the first. A number is given out
	// once, so a revision whose design was deleted keeps its number from being used again.
	Latest int32 `json:"latest_revision,omitempty"`
	// Revisions are the series' designs by number, ascending.
	Revisions []SeriesRevision `json:"revisions,omitempty"`
	// UpdateTime is when the series last changed.
	UpdateTime time.Time `json:"update_time"`
	// ArchiveTime is when a forced delete archived the series, and zero on one that is not (agni
	// issue 2431).
	ArchiveTime time.Time `json:"archive_time,omitempty"`
}

// SeriesRevision is one design of a series and its number.
type SeriesRevision struct {
	N      int32  `json:"n"`
	Design string `json:"design"` // "designs/{design}"
	// Archived marks an archived design, which an append's default predecessor skips (agni issue
	// 2431).
	Archived bool `json:"archived,omitempty"`
}

// SeriesRecords keeps the series a server stores (agni issue 2429). Get of an id it does not hold is
// ErrNotFound, and so are Update and Delete. Create of a taken id is ErrAlreadyExists. List returns
// every record by id, ascending.
//
// Create and Update hold across servers sharing the records, as ProjectRecords' do. Update runs
// update again on the newer record when another writer changed it in between, so update must keep
// no side effects.
type SeriesRecords interface {
	Get(ctx context.Context, id string) (*SeriesRecord, error)
	List(ctx context.Context) ([]string, []*SeriesRecord, error)
	Create(ctx context.Context, id string, rec *SeriesRecord) error
	Update(ctx context.Context, id string, update func(*SeriesRecord) error) (*SeriesRecord, error)
	Delete(ctx context.Context, id string) error
}

const seriesNamePrefix = "series/"

// SeriesName builds a series' resource name, "series/{series}".
func SeriesName(id string) string { return seriesNamePrefix + id }

// SeriesID extracts the id from "series/{series}".
func SeriesID(name string) (string, bool) {
	id, ok := strings.CutPrefix(name, seriesNamePrefix)
	if !ok || !validResourceID(id) {
		return "", false
	}
	return id, true
}

// GlobalProject is the project the server makes the first time a design or a series arrives with
// none, so every series has a project (agni issue 2429).
const GlobalProject = "projects/global"

// WithSeries keeps the series callers create in records, and returns s. Without it, a series call
// answers ErrFailedPrecondition.
func (s *ProjectService) WithSeries(records SeriesRecords) *ProjectService {
	s.series = records
	return s
}

var errNoSeriesStore = fmt.Errorf("%w: this server keeps no series; start it with --store", ErrFailedPrecondition)

// seriesWire is a stored series as the wire carries it.
func seriesWire(id string, r *SeriesRecord) *webapi.Series {
	return &webapi.Series{
		Name:           SeriesName(id),
		Title:          r.Title,
		Project:        r.Project,
		LatestRevision: r.Latest,
		UpdateTime:     timestamppb.New(r.UpdateTime),
		Archived:       !r.ArchiveTime.IsZero(),
	}
}

// project checks that name names a project the server knows, mounted or stored. Empty is the global
// project, which is made here the first time it is needed.
func (s *ProjectService) project(ctx context.Context, name string) (string, error) {
	if name == "" || name == GlobalProject {
		return GlobalProject, s.ensureGlobal(ctx)
	}
	if _, err := s.GetProject(ctx, &webapi.GetProjectRequest{Name: name}); err != nil {
		return "", err
	}
	return name, nil
}

// ensureGlobal makes the global project unless it exists.
func (s *ProjectService) ensureGlobal(ctx context.Context) error {
	if s.records == nil {
		return errNoProjectStore
	}
	id, _ := ProjectID(GlobalProject)
	err := s.records.Create(ctx, id, &webapi.Project{Name: GlobalProject, Title: "Global"})
	if errors.Is(err, ErrAlreadyExists) {
		return nil
	}
	return err
}

// CreateSeries stores a new series. An empty project puts it in the global project.
func (s *ProjectService) CreateSeries(ctx context.Context, req *webapi.CreateSeriesRequest) (*webapi.Series, error) {
	if s.series == nil {
		return nil, errNoSeriesStore
	}
	given := req.GetSeriesId()
	if given != "" && !newIDPattern.MatchString(given) {
		return nil, fmt.Errorf("%w: series id %q must be lowercase letters, digits, '.', '_' or '-', starting with a letter or digit", ErrInvalidArgument, given)
	}
	project, err := s.project(ctx, req.GetSeries().GetProject())
	if err != nil {
		return nil, err
	}
	rec := &SeriesRecord{Title: req.GetSeries().GetTitle(), Project: project, UpdateTime: time.Now().UTC()}
	id, err := CreateWithID(given, SeriesKind, func(id string) error { return s.series.Create(ctx, id, rec) })
	if err != nil {
		return nil, err
	}
	return seriesWire(id, rec), nil
}

// GetSeries returns one stored series.
func (s *ProjectService) GetSeries(ctx context.Context, req *webapi.GetSeriesRequest) (*webapi.Series, error) {
	id, err := s.seriesID(req.GetName())
	if err != nil {
		return nil, err
	}
	r, err := s.series.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return seriesWire(id, r), nil
}

// seriesID checks a series name and that the server keeps series.
func (s *ProjectService) seriesID(name string) (string, error) {
	if s.series == nil {
		return "", errNoSeriesStore
	}
	id, ok := SeriesID(name)
	if !ok {
		return "", fmt.Errorf("%w: %q is not a series resource name (want \"series/{series}\")", ErrInvalidArgument, name)
	}
	return id, nil
}

var seriesFilterPattern = regexp.MustCompile(`^\s*(project|title)\s*=\s*"([^"]*)"\s*$`)

// ListSeries returns the stored series, ordered by name, narrowed by `project = "..."` or
// `title = "..."`. Any other filter is ErrInvalidArgument.
func (s *ProjectService) ListSeries(ctx context.Context, req *webapi.ListSeriesRequest) (*webapi.ListSeriesResponse, error) {
	if s.series == nil {
		return nil, errNoSeriesStore
	}
	keep := func(*SeriesRecord) bool { return true }
	if f := strings.TrimSpace(req.GetFilter()); f != "" {
		m := seriesFilterPattern.FindStringSubmatch(f)
		if m == nil {
			return nil, fmt.Errorf(`%w: filter %q is not supported; the supported filters are project = "projects/<project>" and title = "<title>"`, ErrInvalidArgument, req.GetFilter())
		}
		want := m[2]
		if m[1] == "project" {
			keep = func(r *SeriesRecord) bool { return r.Project == want }
		} else {
			keep = func(r *SeriesRecord) bool { return r.Title == want }
		}
	}
	ids, recs, err := s.series.List(ctx)
	if err != nil {
		return nil, err
	}
	var kept []*webapi.Series
	for i, r := range recs {
		if keep(r) && (r.ArchiveTime.IsZero() || req.GetShowArchived()) {
			kept = append(kept, seriesWire(ids[i], r))
		}
	}
	page, next := paginate(len(kept), req.GetPageSize(), req.GetPageToken(), func(i int) string { return kept[i].GetName() })
	resp := &webapi.ListSeriesResponse{NextPageToken: next}
	for _, i := range page {
		resp.Series = append(resp.Series, kept[i])
	}
	return resp, nil
}

// UpdateSeries changes a series' title or project. Its name and revisions stay, so every link to it
// still resolves.
func (s *ProjectService) UpdateSeries(ctx context.Context, req *webapi.UpdateSeriesRequest) (*webapi.Series, error) {
	id, err := s.seriesID(req.GetSeries().GetName())
	if err != nil {
		return nil, err
	}
	paths := req.GetUpdateMask().GetPaths()
	if len(paths) == 0 {
		paths = []string{"title"}
	}
	project := ""
	for _, p := range paths {
		switch p {
		case "title", "archived":
		case "project":
			if project, err = s.project(ctx, req.GetSeries().GetProject()); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("%w: update_mask names %q; a series' title, project and archived can change", ErrInvalidArgument, p)
		}
	}
	r, err := s.series.Update(ctx, id, func(r *SeriesRecord) error {
		for _, p := range paths {
			switch p {
			case "title":
				r.Title = req.GetSeries().GetTitle()
			case "project":
				r.Project = project
			case "archived":
				switch {
				case !req.GetSeries().GetArchived():
					r.ArchiveTime = time.Time{}
				case r.ArchiveTime.IsZero():
					r.ArchiveTime = time.Now().UTC().Truncate(time.Second)
				}
			}
		}
		r.UpdateTime = time.Now().UTC()
		return nil
	})
	if err != nil {
		return nil, err
	}
	return seriesWire(id, r), nil
}

// DeleteSeries removes a series that holds no designs, and refuses one that does, naming them. A
// forced delete of one that does archives it and every design in it, and keeps them, so every link
// to them still resolves (agni issue 2431).
func (s *ProjectService) DeleteSeries(ctx context.Context, req *webapi.DeleteSeriesRequest) (*emptypb.Empty, error) {
	return emptied(s.deleteSeries(ctx, req))
}

// deleteSeries is DeleteSeries for the service's own callers, which want only the error.
func (s *ProjectService) deleteSeries(ctx context.Context, req *webapi.DeleteSeriesRequest) error {
	id, err := s.seriesID(req.GetName())
	if err != nil {
		return err
	}
	r, err := s.series.Get(ctx, id)
	if err != nil {
		return err
	}
	if len(r.Revisions) > 0 && req.GetForce() {
		return s.archiveSeries(ctx, id, r)
	}
	if len(r.Revisions) > 0 {
		var names []string
		for _, v := range r.Revisions {
			names = append(names, v.Design)
		}
		return fmt.Errorf("%w: %s holds %s; delete or move its designs first", ErrFailedPrecondition, req.GetName(), strings.Join(names, ", "))
	}
	return s.series.Delete(ctx, id)
}

// WithDesigns lets a forced DeleteSeries or DeleteProject archive the designs it holds, and returns
// s. Without it, a forced delete of a series holding designs answers ErrFailedPrecondition.
func (s *ProjectService) WithDesigns(designs *DesignService) *ProjectService {
	s.designs = designs
	return s
}

// archiveSeries archives every design in series id, then the series itself, so a design saved into
// it meanwhile is refused rather than left unarchived.
func (s *ProjectService) archiveSeries(ctx context.Context, id string, r *SeriesRecord) error {
	if s.designs == nil {
		return fmt.Errorf("%w: this server archives no designs", ErrFailedPrecondition)
	}
	if _, err := s.UpdateSeries(ctx, &webapi.UpdateSeriesRequest{Series: &webapi.Series{Name: SeriesName(id), Archived: true}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"archived"}}}); err != nil {
		return err
	}
	for _, v := range r.Revisions {
		if v.Archived {
			continue
		}
		in := &webapi.Design{Name: v.Design, Archived: true}
		if _, err := s.designs.UpdateDesign(ctx, &webapi.UpdateDesignRequest{Design: in, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"archived"}}}); err != nil {
			return fmt.Errorf("archiving %s: %w", v.Design, err)
		}
	}
	return nil
}

// seriesOf returns the series that name project, by name.
func (s *ProjectService) seriesOf(ctx context.Context, project string) ([]string, error) {
	if s.series == nil {
		return nil, nil
	}
	ids, recs, err := s.series.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for i, r := range recs {
		if r.Project == project {
			out = append(out, SeriesName(ids[i]))
		}
	}
	return out, nil
}

// MemSeriesRecords keeps stored series in memory, for tests and for a host whose series end with the
// process.
type MemSeriesRecords struct {
	mu sync.Mutex
	m  map[string]SeriesRecord
}

// NewMemSeriesRecords returns an empty MemSeriesRecords.
func NewMemSeriesRecords() *MemSeriesRecords {
	return &MemSeriesRecords{m: map[string]SeriesRecord{}}
}

var _ SeriesRecords = (*MemSeriesRecords)(nil)

func cloneSeries(r SeriesRecord) *SeriesRecord {
	r.Revisions = append([]SeriesRevision(nil), r.Revisions...)
	return &r
}

// Get returns one record, or ErrNotFound.
func (m *MemSeriesRecords) Get(_ context.Context, id string) (*SeriesRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.m[id]
	if !ok {
		return nil, fmt.Errorf("%w: no series %s", ErrNotFound, SeriesName(id))
	}
	return cloneSeries(r), nil
}

// List returns every record by id, ascending.
func (m *MemSeriesRecords) List(context.Context) ([]string, []*SeriesRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.m))
	for id := range m.m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	recs := make([]*SeriesRecord, len(ids))
	for i, id := range ids {
		recs[i] = cloneSeries(m.m[id])
	}
	return ids, recs, nil
}

// Create adds a record, or answers ErrAlreadyExists for a taken id.
func (m *MemSeriesRecords) Create(_ context.Context, id string, rec *SeriesRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.m[id]; ok {
		return fmt.Errorf("%w: %s", ErrAlreadyExists, SeriesName(id))
	}
	m.m[id] = *cloneSeries(*rec)
	return nil
}

// Update changes a record under the lock, so update runs once.
func (m *MemSeriesRecords) Update(_ context.Context, id string, update func(*SeriesRecord) error) (*SeriesRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.m[id]
	if !ok {
		return nil, fmt.Errorf("%w: no series %s", ErrNotFound, SeriesName(id))
	}
	next := cloneSeries(r)
	if err := update(next); err != nil {
		return nil, err
	}
	m.m[id] = *cloneSeries(*next)
	return next, nil
}

// Delete removes a record, or answers ErrNotFound.
func (m *MemSeriesRecords) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.m[id]; !ok {
		return fmt.Errorf("%w: no series %s", ErrNotFound, SeriesName(id))
	}
	delete(m.m, id)
	return nil
}
