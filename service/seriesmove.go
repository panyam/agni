package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A store written before series held each design's series as a label, such as "DV0", or none
// (agni issue 2435). MoveIntoSeries turns those into series, keeping every design's id, so every
// link to a design still resolves after the move.

// SeriesMove says what one MoveIntoSeries did.
type SeriesMove struct {
	// Moved is how many designs joined a series.
	Moved int
	// Made names the series it made, ordered.
	Made []string
	// Unsure names each design several stored projects list, whose series went into the global
	// project until an operator moves it with UpdateSeries.
	Unsure []string
}

// MoveIntoSeries puts every stored design whose series is not a series' name into a series. Designs
// sharing one label join one series, titled with the label, whose id is the label when that is a
// free id. A design with no label gets a series of its own, titled after it. Revision numbers
// follow each design's update time, then its name, and each design's predecessor is the one before.
//
// A series belongs to the stored project listing its designs, when exactly one does, and otherwise
// to the global project. A design another run already moved is left alone, so running it again, or
// after a crash part way, moves only what is left and numbers nothing twice.
func MoveIntoSeries(ctx context.Context, store DesignStore, series SeriesRecords, projects ProjectRecords) (SeriesMove, error) {
	var out SeriesMove
	all, err := store.Designs(ctx)
	if err != nil {
		return out, err
	}
	groups := map[string][]*webapi.Design{}
	var labels []string
	for _, d := range all {
		label := d.GetSeries()
		if strings.HasPrefix(label, seriesNamePrefix) {
			continue
		}
		if label == "" {
			label = "\x00" + d.GetName() // a group of its own
		}
		if _, ok := groups[label]; !ok {
			labels = append(labels, label)
		}
		groups[label] = append(groups[label], d)
	}
	if len(labels) == 0 {
		return out, nil
	}
	sort.Strings(labels)
	listedBy, err := projectsListing(ctx, projects)
	if err != nil {
		return out, err
	}
	for _, label := range labels {
		designs := groups[label]
		sort.SliceStable(designs, func(i, j int) bool {
			ti, tj := designs[i].GetUpdateTime().AsTime(), designs[j].GetUpdateTime().AsTime()
			if !ti.Equal(tj) {
				return ti.Before(tj)
			}
			return designs[i].GetName() < designs[j].GetName()
		})
		project, unsure := projectOf(designs, listedBy)
		out.Unsure = append(out.Unsure, unsure...)
		if project == GlobalProject {
			if err := projects.Create(ctx, "global", &webapi.Project{Name: GlobalProject, Title: "Global"}); err != nil && !errors.Is(err, ErrAlreadyExists) {
				return out, err
			}
		}
		title, wantID := label, label
		if strings.HasPrefix(label, "\x00") {
			id, _ := StandaloneDesignID(designs[0].GetName())
			title, wantID = orID(designs[0].GetTitle(), id), ""
		}
		sid, made, err := movedSeries(ctx, series, wantID, title, project)
		if err != nil {
			return out, err
		}
		if made {
			out.Made = append(out.Made, SeriesName(sid))
		}
		for _, d := range designs {
			if err := moveDesign(ctx, store, series, sid, d.GetName()); err != nil {
				return out, fmt.Errorf("moving %s into %s: %w", d.GetName(), SeriesName(sid), err)
			}
			out.Moved++
		}
	}
	return out, nil
}

// projectsListing maps each design name to the stored projects listing it.
func projectsListing(ctx context.Context, projects ProjectRecords) (map[string][]string, error) {
	listed := map[string][]string{}
	if projects == nil {
		return listed, nil
	}
	all, err := projects.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range all {
		for _, d := range p.GetDesigns() {
			listed[d] = append(listed[d], p.GetName())
		}
	}
	return listed, nil
}

// projectOf is the one project listing any of designs, or the global project when none does or
// more than one does. unsure names the designs several projects list.
func projectOf(designs []*webapi.Design, listedBy map[string][]string) (project string, unsure []string) {
	var found []string
	for _, d := range designs {
		ps := listedBy[d.GetName()]
		if len(ps) > 1 {
			unsure = append(unsure, d.GetName())
		}
		for _, p := range ps {
			if !slices.Contains(found, p) {
				found = append(found, p)
			}
		}
	}
	if len(found) == 1 && len(unsure) == 0 {
		return found[0], nil
	}
	if len(found) > 1 && len(unsure) == 0 {
		for _, d := range designs {
			unsure = append(unsure, d.GetName())
		}
	}
	return GlobalProject, unsure
}

// movedSeries returns the series a label moves into. A label that is a free series id, or names a
// series an earlier run made for it, is used as the id. Any other label finds the series an earlier
// run made with its title in project, or gets a fresh id. A design with no label passes no wantID
// and always gets a series of its own.
func movedSeries(ctx context.Context, series SeriesRecords, wantID, title, project string) (string, bool, error) {
	if wantID != "" && newIDPattern.MatchString(wantID) {
		r, err := series.Get(ctx, wantID)
		switch {
		case err == nil && r.Title == title && r.Project == project:
			return wantID, false, nil
		case errors.Is(err, ErrNotFound):
			rec := &SeriesRecord{Title: title, Project: project, UpdateTime: time.Now().UTC()}
			if err := series.Create(ctx, wantID, rec); err == nil {
				return wantID, true, nil
			} else if !errors.Is(err, ErrAlreadyExists) {
				return "", false, err
			}
		case err != nil:
			return "", false, err
		}
	}
	if wantID != "" {
		// A label that is no id finds the series an earlier run made for it by its title.
		ids, recs, err := series.List(ctx)
		if err != nil {
			return "", false, err
		}
		for i, r := range recs {
			if r.Title == title && r.Project == project {
				return ids[i], false, nil
			}
		}
	}
	rec := &SeriesRecord{Title: title, Project: project, UpdateTime: time.Now().UTC()}
	id, err := CreateWithID("", SeriesKind, func(id string) error { return series.Create(ctx, id, rec) })
	return id, err == nil, err
}

// moveDesign appends design to series sid, unless sid already holds it, and writes the series,
// number and predecessor onto the design's record.
func moveDesign(ctx context.Context, store DesignStore, series SeriesRecords, sid, design string) error {
	var n int32
	var pred string
	_, err := series.Update(ctx, sid, func(r *SeriesRecord) error {
		n, pred = 0, ""
		for i, v := range r.Revisions {
			if v.Design == design {
				n = v.N
				if i > 0 {
					pred = r.Revisions[i-1].Design
				}
				return nil
			}
		}
		n, pred = r.Latest+1, r.last()
		r.Latest = n
		r.Revisions = append(r.Revisions, SeriesRevision{N: n, Design: design})
		r.UpdateTime = time.Now().UTC()
		return nil
	})
	if err != nil {
		return err
	}
	id, _ := StandaloneDesignID(design)
	_, err = store.UpdateDesign(ctx, id, func(r *DesignRecord) {
		r.Series, r.Revision = SeriesName(sid), n
		if r.Predecessor == "" {
			r.Predecessor = pred
		}
	})
	return err
}
