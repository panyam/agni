package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A design in a series is one revision of a board (agni issue 2430). Creating it gives it the next
// number in the series, and stores the design it was made from as its predecessor. The series'
// record takes the number and the design's name in one write, so two designs saved at once never
// share a number, and a number given out is never given out again.

// WithSeries has the service append a design created into a series as its next revision, from
// records, and returns s. Without it, a create naming a series answers ErrFailedPrecondition.
// Its catalog then takes "series/{series}@{n}" wherever it takes a design's name.
func (s *DesignService) WithSeries(records SeriesRecords) *DesignService {
	s.series = records
	s.catalog.WithSeries(records)
	return s
}

// last returns the design with the highest number that is not archived, or "".
func (r *SeriesRecord) last() string {
	for i := len(r.Revisions) - 1; i >= 0; i-- {
		if !r.Revisions[i].Archived {
			return r.Revisions[i].Design
		}
	}
	return ""
}

// markArchived sets whether series' list counts design as archived.
func (s *DesignService) markArchived(ctx context.Context, series, design string, archived bool) error {
	sid, ok := SeriesID(series)
	if !ok || s.series == nil {
		return nil
	}
	_, err := s.series.Update(ctx, sid, func(r *SeriesRecord) error {
		for i := range r.Revisions {
			if r.Revisions[i].Design == design {
				r.Revisions[i].Archived = archived
			}
		}
		return nil
	})
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// createStored makes a stored design, under given or an id the server assigns, as the next revision
// of rec's series. A record naming no series gets a series of its own, titled after the design, in
// project, or in the global project when project is "", since two unrelated boards in one series
// would each read as the other's predecessor (agni issue 2429). A series that is not a series' name
// is refused. made names the series it made, or is "".
func (s *DesignService) createStored(ctx context.Context, given string, rec DesignRecord, project string) (out *webapi.Design, made string, err error) {
	if rec.Series != "" {
		if _, ok := SeriesID(rec.Series); !ok {
			return nil, "", fmt.Errorf("%w: series %q is not a series resource name, series/{series}; make one with CreateSeries", ErrInvalidArgument, rec.Series)
		}
	}
	_, err = CreateWithID(given, DesignKind, func(id string) error {
		r := rec
		made = ""
		if r.Series == "" {
			if s.projects == nil {
				return errNoSeriesStore
			}
			sr, err := s.projects.CreateSeries(ctx, &webapi.CreateSeriesRequest{Series: &webapi.Series{Title: orID(r.Title, id), Project: project}})
			if err != nil {
				return err
			}
			r.Series, made = sr.GetName(), sr.GetName()
		}
		var err error
		if out, err = s.appendDesign(ctx, id, r); err != nil && made != "" {
			err = errors.Join(err, s.projects.deleteSeries(context.WithoutCancel(ctx), &webapi.DeleteSeriesRequest{Name: made}))
			made = ""
		}
		return err
	})
	return out, made, err
}

// unmake deletes a design createStored made and then could not fill, takes it out of its series,
// and deletes the series createStored made for it, so a failed write leaves nothing behind.
func (s *DesignService) unmake(ctx context.Context, d *webapi.Design, made string) error {
	ctx = context.WithoutCancel(ctx)
	err := errors.Join(s.catalog.DeleteDesign(ctx, d.GetName()), s.dropRevision(ctx, d.GetSeries(), d.GetName()))
	if made != "" {
		err = errors.Join(err, s.projects.deleteSeries(ctx, &webapi.DeleteSeriesRequest{Name: made}))
	}
	return err
}

// appendDesign creates design id as the next revision of the series rec names. Its predecessor is
// rec's, or else the series' highest revision. A create the store refuses takes the design back out
// of the series, and its number stays given out.
func (s *DesignService) appendDesign(ctx context.Context, id string, rec DesignRecord) (*webapi.Design, error) {
	if s.series == nil {
		return nil, errNoSeriesStore
	}
	sid, ok := SeriesID(rec.Series)
	if !ok {
		return nil, fmt.Errorf("%w: series %q is not a series resource name, series/{series}", ErrInvalidArgument, rec.Series)
	}
	name := StandaloneDesignName(id)
	// A taken id would otherwise reach the series before the store refused it.
	if _, err := s.catalog.Design(ctx, name); err == nil {
		return nil, fmt.Errorf("%w: %s", ErrAlreadyExists, name)
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}
	_, err := s.series.Update(ctx, sid, func(r *SeriesRecord) error {
		if !r.ArchiveTime.IsZero() {
			return fmt.Errorf("%w: %s is archived; unarchive it with UpdateSeries before saving into it", ErrFailedPrecondition, rec.Series)
		}
		rec.Revision = r.Latest + 1
		if rec.Predecessor == "" {
			rec.Predecessor = r.last()
		}
		r.Latest = rec.Revision
		r.Revisions = append(r.Revisions, SeriesRevision{N: rec.Revision, Design: name})
		r.UpdateTime = time.Now().UTC()
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := s.inherit(ctx, &rec); err != nil {
		if derr := s.dropRevision(context.WithoutCancel(ctx), rec.Series, name); derr != nil {
			return nil, errors.Join(err, derr)
		}
		return nil, err
	}
	out, err := s.catalog.CreateDesign(ctx, id, rec)
	if err == nil && rec.Predecessor != "" {
		if out, err = s.copyForward(ctx, name, rec.Predecessor); err != nil {
			err = errors.Join(err, s.catalog.DeleteDesign(context.WithoutCancel(ctx), name))
		}
	}
	if err != nil {
		if derr := s.dropRevision(context.WithoutCancel(ctx), rec.Series, name); derr != nil {
			return nil, errors.Join(err, derr)
		}
		return nil, err
	}
	return out, nil
}

// copyForward gives design every artifact of from, by hash, so a new revision starts as its
// predecessor stood and a save replaces only what changed (agni issue 2430). Each artifact keeps its
// type and its source, so a linked one still follows its mount.
func (s *DesignService) copyForward(ctx context.Context, design, from string) (*webapi.Design, error) {
	arts, err := s.catalog.Artifacts(ctx, from)
	if err != nil {
		return nil, err
	}
	var writes []ArtifactWrite
	for _, a := range arts {
		_, aid, ok := ArtifactID(a.GetName())
		if !ok {
			continue
		}
		writes = append(writes, ArtifactWrite{ID: aid, Files: a.GetFiles(), AllowMissing: true, Source: a.GetSource(), Type: a.GetType()})
	}
	if len(writes) > 0 {
		if _, err := s.catalog.WriteArtifacts(ctx, design, writes, s.blobs); err != nil {
			return nil, fmt.Errorf("copying %s's artifacts forward: %w", from, err)
		}
	}
	return s.catalog.Design(ctx, design)
}

// inherit gives a new revision its predecessor's libraries and intent when the request names none,
// as it gets the predecessor's artifacts (agni issues 2433, 2451), and stamps when its libraries were
// set.
func (s *DesignService) inherit(ctx context.Context, rec *DesignRecord) error {
	if err := s.inheritReadConfig(ctx, rec); err != nil {
		return err
	}
	if rec.Predecessor != "" && (len(rec.Libraries) == 0 || rec.Intent == nil) {
		pred, err := s.catalog.Design(ctx, rec.Predecessor)
		if err != nil {
			return fmt.Errorf("reading the predecessor %s: %w", rec.Predecessor, err)
		}
		// A frozen predecessor reads pinned versions, and its next revision follows the latest ones
		// again (agni issue 2434). Its pins hold the libraries its project supplied, and the next
		// revision reads those from the project again rather than naming them itself (agni issue
		// 2607).
		if len(rec.Libraries) == 0 {
			rec.Libraries = unpinned(pred.GetLibraries())
			if pred.GetShipReport() != "" {
				supplied, err := s.projectLibraries(ctx, pred)
				if err != nil {
					return err
				}
				rec.Libraries = slices.DeleteFunc(rec.Libraries, func(n string) bool { return slices.Contains(supplied, n) })
			}
		}
		if rec.Intent == nil {
			rec.Intent = pred.GetConfig().GetIntent()
		}
	}
	if len(rec.Libraries) > 0 {
		rec.LibrariesUpdateTime = time.Now().UTC().Truncate(time.Second)
	}
	return nil
}

// dropRevision takes design out of series' list. Its number stays given out.
func (s *DesignService) dropRevision(ctx context.Context, series, design string) error {
	sid, ok := SeriesID(series)
	if !ok || s.series == nil {
		return nil
	}
	_, err := s.series.Update(ctx, sid, func(r *SeriesRecord) error {
		r.Revisions = slices.DeleteFunc(r.Revisions, func(v SeriesRevision) bool { return v.Design == design })
		r.UpdateTime = time.Now().UTC()
		return nil
	})
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

// checkLinks refuses a predecessor or a related design that is not a design's name, that names
// self, or that names no design. self is "" for a design not yet created.
func (s *DesignService) checkLinks(ctx context.Context, self, predecessor string, related []*webapi.RelatedDesign) ([]RelatedDesign, error) {
	exists := func(what, name string) error {
		if _, ok := StandaloneDesignID(name); !ok {
			return fmt.Errorf("%w: %s %q is not a design resource name, designs/{design}", ErrInvalidArgument, what, name)
		}
		if name == self {
			return fmt.Errorf("%w: %s %s names the design itself", ErrInvalidArgument, what, name)
		}
		if _, err := s.catalog.Design(ctx, name); errors.Is(err, ErrNotFound) {
			return fmt.Errorf("%w: %s %s names no design", ErrInvalidArgument, what, name)
		} else if err != nil {
			return err
		}
		return nil
	}
	if predecessor != "" {
		if err := exists("predecessor", predecessor); err != nil {
			return nil, err
		}
		if d, err := s.catalog.Design(ctx, predecessor); err == nil && d.GetArchived() {
			return nil, fmt.Errorf("%w: predecessor %s is archived; unarchive it, or name another", ErrFailedPrecondition, predecessor)
		}
	}
	var out []RelatedDesign
	for _, r := range related {
		if err := exists("related design", r.GetDesign()); err != nil {
			return nil, err
		}
		if r.GetKind() == webapi.RelatedKind_RELATED_KIND_UNSPECIFIED {
			return nil, fmt.Errorf("%w: related design %s has no kind; give incorporates or variant_of", ErrInvalidArgument, r.GetDesign())
		}
		out = append(out, RelatedDesign{Design: r.GetDesign(), Kind: r.GetKind()})
	}
	return out, nil
}

// checkNoCycle refuses predecessor when self is among its predecessors, since self would then come
// before itself. It visits each design at most once.
func (s *DesignService) checkNoCycle(ctx context.Context, self, predecessor string) error {
	var chain []string
	for at := predecessor; at != ""; {
		chain = append(chain, at)
		if at == self {
			return fmt.Errorf("%w: %s as the predecessor of %s makes a cycle: %s", ErrInvalidArgument, predecessor, self, strings.Join(chain, " <- "))
		}
		if slices.Contains(chain[:len(chain)-1], at) {
			return nil // a loop stored already, which does not reach self
		}
		d, err := s.catalog.Design(ctx, at)
		if errors.Is(err, ErrNotFound) {
			return nil
		} else if err != nil {
			return err
		}
		at = d.GetPredecessor()
	}
	return nil
}

// projectLibraries is the libraries d's project supplies to a read of d, the server's default ones
// when its project names none or it is in no project.
func (s *DesignService) projectLibraries(ctx context.Context, d *webapi.Design) ([]string, error) {
	if s.projects == nil {
		return nil, nil
	}
	project, err := s.projectOf(ctx, d)
	if err != nil {
		return nil, err
	}
	var p *webapi.Project
	if project != "" {
		if p, err = s.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project}); err != nil && !errors.Is(err, ErrNotFound) {
			return nil, err
		}
	}
	return s.projects.LibrariesFor(p), nil
}

// inheritReadConfig starts a new revision naming no read_config with its predecessor's, as it starts
// with its libraries (agni issue 2678). A frozen predecessor pinned what its project named too, and
// the next revision follows the latest versions again, leaving the project's fields to the project.
func (s *DesignService) inheritReadConfig(ctx context.Context, rec *DesignRecord) error {
	if rec.Predecessor == "" || rec.ReadConfig != nil {
		return nil
	}
	pred, err := s.catalog.Design(ctx, rec.Predecessor)
	if err != nil {
		return fmt.Errorf("reading the predecessor %s: %w", rec.Predecessor, err)
	}
	c := pred.GetReadConfig()
	if c == nil {
		return nil
	}
	if pred.GetShipReport() == "" {
		rec.ReadConfig = c
		return nil
	}
	project, err := s.projectReadConfig(ctx, pred)
	if err != nil {
		return err
	}
	own := func(ref, projects string) string {
		base, _ := SplitVersion(ref)
		if base == projects {
			return ""
		}
		return base
	}
	out := &webapi.ReadConfig{
		Lexicon:    own(c.GetLexicon(), project.GetLexicon()),
		BomMapping: own(c.GetBomMapping(), project.GetBomMapping()),
		PartList:   own(c.GetPartList(), project.GetPartList()),
	}
	if packs := unpinned(c.GetSymbolPacks()); !slices.Equal(packs, project.GetSymbolPacks()) {
		out.SymbolPacks = packs
	}
	rec.ReadConfig = nilIfEmptyRead(out)
	return nil
}

// projectReadConfig is the read_config d's project names, nil when it names none or d is in no
// project.
func (s *DesignService) projectReadConfig(ctx context.Context, d *webapi.Design) (*webapi.ReadConfig, error) {
	if s.projects == nil {
		return nil, nil
	}
	project, err := s.projectOf(ctx, d)
	if err != nil || project == "" {
		return nil, err
	}
	p, err := s.projects.GetProject(ctx, &webapi.GetProjectRequest{Name: project})
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p.GetReadConfig(), nil
}
