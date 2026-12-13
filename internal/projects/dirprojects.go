package projects

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// DirProjects keeps stored projects as one protojson record each, `<id>.json` (agni issues 1694,
// 1733). A stored project is a title and a list of design names, a few hundred bytes. The records
// sit in a folder or in sqlite, as records.Store keeps them, and each write replaces a record whole.
type DirProjects struct {
	recs records.Store
}

// NewDirProjects returns records kept as files in dir, created if absent.
func NewDirProjects(dir string) (*DirProjects, error) {
	d, err := records.NewDir(dir)
	if err != nil {
		return nil, err
	}
	return NewProjects(d), nil
}

// NewProjects returns projects kept in recs, each at `<id>.json`.
func NewProjects(recs records.Store) *DirProjects { return &DirProjects{recs: recs} }

var _ service.ProjectRecords = (*DirProjects)(nil)

func (r *DirProjects) key(id string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", fmt.Errorf("%w: project id %q is not a valid id", service.ErrInvalidArgument, id)
	}
	return id + ".json", nil
}

// Get reads one record, or answers ErrNotFound.
func (r *DirProjects) Get(ctx context.Context, id string) (*webapi.Project, error) {
	k, err := r.key(id)
	if err != nil {
		return nil, err
	}
	b, err := r.recs.Get(ctx, k)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: no project %s", service.ErrNotFound, service.ProjectName(id))
	}
	if err != nil {
		return nil, err
	}
	out, _, err := decodeProject(b)
	if err != nil {
		return nil, fmt.Errorf("project %s: %w", id, err)
	}
	return out, nil
}

// decodeProject reads a record. A record written before agni issue 2441 lists its designs under
// "designs", a field Project no longer has, and decodeProject returns that list beside the project.
func decodeProject(b []byte) (*webapi.Project, []string, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(b, &fields); err != nil {
		return nil, nil, err
	}
	var listed []string
	if raw, ok := fields["designs"]; ok {
		if err := json.Unmarshal(raw, &listed); err != nil {
			return nil, nil, fmt.Errorf("designs: %w", err)
		}
		delete(fields, "designs")
		var err error
		if b, err = json.Marshal(fields); err != nil {
			return nil, nil, err
		}
	}
	out := &webapi.Project{}
	if err := protojson.Unmarshal(b, out); err != nil {
		return nil, nil, err
	}
	return out, listed, nil
}

// ListedDesigns maps each design name to the projects whose records list it, ordered by project
// name. Only records written before agni issue 2441 list designs, and MoveIntoSeries reads this to
// put each design's series in the project that listed it.
func (r *DirProjects) ListedDesigns(ctx context.Context) (map[string][]string, error) {
	entries, err := r.recs.List(ctx, "")
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })
	out := map[string][]string{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name, ".json")
		if !ok || e.Dir || !idPattern.MatchString(id) {
			continue
		}
		b, err := r.recs.Get(ctx, e.Name)
		if err != nil {
			return nil, err
		}
		p, listed, err := decodeProject(b)
		if err != nil {
			return nil, fmt.Errorf("project %s: %w", id, err)
		}
		for _, d := range listed {
			out[d] = append(out[d], p.GetName())
		}
	}
	return out, nil
}

// List reads every record, ordered by name.
func (r *DirProjects) List(ctx context.Context) ([]*webapi.Project, error) {
	entries, err := r.recs.List(ctx, "")
	if err != nil {
		return nil, err
	}
	var out []*webapi.Project
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name, ".json")
		if !ok || e.Dir || !idPattern.MatchString(id) {
			continue
		}
		p, err := r.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GetName() < out[j].GetName() })
	return out, nil
}

// Put writes a record, replacing any it had.
func (r *DirProjects) Put(ctx context.Context, id string, p *webapi.Project) error {
	k, err := r.key(id)
	if err != nil {
		return err
	}
	b, err := protojson.Marshal(p)
	if err != nil {
		return err
	}
	return r.recs.Put(ctx, k, b)
}

// Create writes a new record, or answers ErrAlreadyExists, across servers sharing the records.
func (r *DirProjects) Create(ctx context.Context, id string, p *webapi.Project) error {
	k, err := r.key(id)
	if err != nil {
		return err
	}
	b, err := protojson.Marshal(p)
	if err != nil {
		return err
	}
	if err := r.recs.Create(ctx, k, b); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %s", service.ErrAlreadyExists, service.ProjectName(id))
	} else if err != nil {
		return err
	}
	return nil
}

// Update changes a record as one change of it (records.Update), running update again when another
// writer changed the record in between.
func (r *DirProjects) Update(ctx context.Context, id string, update func(*webapi.Project) error) (*webapi.Project, error) {
	k, err := r.key(id)
	if err != nil {
		return nil, fmt.Errorf("%w: no project %s", service.ErrNotFound, service.ProjectName(id))
	}
	var out *webapi.Project
	err = records.Update(ctx, r.recs, k, func(old []byte, exists bool) ([]byte, error) {
		if !exists {
			return nil, fmt.Errorf("%w: no project %s", service.ErrNotFound, service.ProjectName(id))
		}
		var err error
		if out, _, err = decodeProject(old); err != nil {
			return nil, fmt.Errorf("project %s: %w", id, err)
		}
		if err := update(out); err != nil {
			return nil, err
		}
		return protojson.Marshal(out)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a record, or answers ErrNotFound.
func (r *DirProjects) Delete(ctx context.Context, id string) error {
	k, err := r.key(id)
	if err != nil {
		return err
	}
	if err := r.recs.Delete(ctx, k); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: no project %s", service.ErrNotFound, service.ProjectName(id))
	} else if err != nil {
		return err
	}
	return nil
}
