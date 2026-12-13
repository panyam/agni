package service

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A design names the libraries it reads under, and a project names the rule sets a check of its
// designs applies (agni issues 2433, 2451). A read of a stored design layers its own config, then its
// libraries, then its project's default rule sets, then the request's rule sets. Each design sits in
// one project, the one its series names, so a read finds the project's rule sets without being told.

// AttachedPacks lists what the stored design name reads under before a request's rule sets: its own
// libraries, then, when defaults is true, its project's default rule sets, each once, at its first
// place. name may be "series/{series}@{n}". A design whose series or project the server no longer
// holds reads under its own libraries alone.
func (s *DesignService) AttachedPacks(ctx context.Context, name string, defaults bool) ([]string, error) {
	return s.attachedPacks(ctx, name, "", defaults)
}

// attachedPacks is AttachedPacks, with project standing in for the design's own when it is not "".
func (s *DesignService) attachedPacks(ctx context.Context, name, project string, defaults bool) ([]string, error) {
	d, err := s.catalog.Design(ctx, name)
	if err != nil {
		return nil, err
	}
	if !defaults {
		return slices.Clone(d.GetLibraries()), nil
	}
	if project == "" {
		if project, err = s.projectOf(ctx, d); err != nil {
			return nil, err
		}
	} else if s.projects == nil {
		return nil, fmt.Errorf("%w: this server resolves no projects, so it cannot read %s", ErrFailedPrecondition, project)
	}
	var defaultSets []string
	if project != "" && s.projects != nil {
		p, err := s.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project})
		switch {
		case err == nil:
			defaultSets = p.GetDefaultRuleSets()
		case errors.Is(err, ErrNotFound) && d.GetSeries() != "":
			// The series names a project the server no longer holds.
		default:
			return nil, err
		}
	}
	return appendNew(d.GetLibraries(), defaultSets...), nil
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
