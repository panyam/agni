package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A pack attaches to a project or to a design (agni issue 2433). A read of a stored design layers
// its own intent, then its project's default packs, then its own packs, then the request's. Each
// design sits in one project, the one its series names, so a read finds the project's packs without
// being told.

// AttachedPacks lists the packs attached to the stored design name: its project's default packs,
// then its own, each once, at its first place. name may be "series/{series}@{n}". A design whose
// series or project the server no longer holds reads under its own packs alone.
func (s *DesignService) AttachedPacks(ctx context.Context, name string) ([]string, error) {
	return s.attachedPacks(ctx, name, "")
}

// attachedPacks is AttachedPacks, with project standing in for the design's own when it is not "".
func (s *DesignService) attachedPacks(ctx context.Context, name, project string) ([]string, error) {
	d, err := s.catalog.Design(ctx, name)
	if err != nil {
		return nil, err
	}
	if project == "" {
		if project, err = s.projectOf(ctx, d); err != nil {
			return nil, err
		}
	} else if s.projects == nil {
		return nil, fmt.Errorf("%w: this server resolves no projects, so it cannot read %s", ErrFailedPrecondition, project)
	}
	var out []string
	if project != "" && s.projects != nil {
		p, err := s.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project})
		switch {
		case err == nil:
			out = p.GetDefaultPacks()
		case errors.Is(err, ErrNotFound) && d.GetSeries() != "":
			// The series names a project the server no longer holds.
		default:
			return nil, err
		}
	}
	return appendNew(out, d.GetPacks()...), nil
}

// projectOf is the project d's series names, or "" when d is in no series the server holds.
func (s *DesignService) projectOf(ctx context.Context, d *webapi.Design) (string, error) {
	sid, ok := SeriesID(d.GetSeries())
	if !ok || s.series == nil {
		return "", nil
	}
	r, err := s.series.Get(ctx, sid)
	if errors.Is(err, ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return r.Project, nil
}
