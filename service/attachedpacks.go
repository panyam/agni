package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A design and its project each name what a read uses by kind in a read config, and a project names
// the rule sets a check of its designs applies (agni issues 2433, 2451, 2678). A read of a stored
// design layers its read config over its project's field by field, then the server's default, then
// its project's default rule sets, then the request's rule sets. Each design sits in one project, the
// one its series names, so a read finds the project's without being told.

// AttachedPacks lists what the stored design name reads under before a request's rule sets: each
// record its resolved read config names, then, when defaults is true, its project's default rule
// sets, each once, at its first place. name may be "series/{series}@{n}".
func (s *DesignService) AttachedPacks(ctx context.Context, name string, defaults bool) ([]string, error) {
	return s.attachedPacks(ctx, name, "", defaults)
}

// attachedPacks is AttachedPacks, with project standing in for the design's own when it is not "".
//
// A frozen design reads the versions it was frozen with alone. Its ship report read what the project
// named too, so its pins already hold them, and a record the project names later must not change
// what it reads (agni issue 2434).
func (s *DesignService) attachedPacks(ctx context.Context, name, project string, defaults bool) ([]string, error) {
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
	var p *webapi.Project
	if project != "" && s.projects != nil {
		p, err = s.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project})
		switch {
		case err == nil:
		case errors.Is(err, ErrNotFound) && d.GetSeries() != "":
			// The series names a project the server no longer holds.
			p = nil
		default:
			return nil, err
		}
	}
	var out []string
	// The design's read config layers over its project's field by field (agni issue 2678). A frozen
	// design names its pinned versions itself.
	rc := d.GetReadConfig()
	if d.GetShipReport() == "" {
		rc = layerReadConfig(p.GetReadConfig(), rc)
		// A field nothing names comes from the server's default, lexicons/default for the lexicon
		// (agni issue 2679).
		if s.defaultRead != nil {
			rc = layerReadConfig(s.defaultRead, rc)
		}
	}
	out = appendNew(out, readConfigRefs(rc)...)
	// The modules its check config names load with it, so a rule set or a query can call their
	// relations (agni issue 2692). A frozen design names its own.
	out = appendNew(out, checkModules(p, d)...)
	if defaults {
		out = appendNew(out, checkRuleSets(p, d)...)
	}
	return out, nil
}

// checkModules is the modules a read of d loads: d's own check_config modules when it names any,
// else its project's. A frozen design names its own alone.
func checkModules(p *webapi.Project, d *webapi.Design) []string {
	if mods := d.GetCheckConfig().GetModules(); len(mods) > 0 || d.GetShipReport() != "" {
		return mods
	}
	return p.GetCheckConfig().GetModules()
}

// checkRuleSets is the rule sets a check of d applies before a request's: d's own when it names
// any, else its project's check_config's, else its project's default rule sets.
func checkRuleSets(p *webapi.Project, d *webapi.Design) []string {
	if sets := d.GetCheckConfig().GetRuleSets(); len(sets) > 0 {
		return sets
	}
	if sets := p.GetCheckConfig().GetRuleSets(); len(sets) > 0 {
		return sets
	}
	return p.GetDefaultRuleSets()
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

// WithDefaultReadConfig sets the read config a read resolves a field from when the design and its
// project leave it empty, and returns s (agni issue 2679). Each reference must name a record the
// server keeps, or every read fails naming it. A frozen design reads only what it pinned.
func (s *DesignService) WithDefaultReadConfig(c *webapi.ReadConfig) *DesignService {
	s.defaultRead = c
	return s
}
