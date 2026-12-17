package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// ReportStore keeps the reports run on stored designs (agni issue 1704). A report is a check of one
// design against packs, kept as "designs/{design}/reports/{report}". Like ReviewStore it is a port,
// and the folder adapter is `internal/projects.DirReports`.
//
// Errors:
//   - ErrInvalidArgument: a malformed design or report id.
//   - ErrAlreadyExists: a create whose report id the design already holds.
//   - ErrNotFound: a report the store does not keep.
type ReportStore interface {
	// CreateReport keeps r under design. An empty id has the store mint one that sorts by creation
	// time. It returns r with name and create_time set, and the store owns both.
	CreateReport(ctx context.Context, design, id string, r *webapi.Report) (*webapi.Report, error)
	// Report returns one report as kept.
	Report(ctx context.Context, design, id string) (*webapi.Report, error)
	// Reports returns every report of design, newest first. A design with none returns none.
	Reports(ctx context.Context, design string) ([]*webapi.Report, error)
	// DeleteReport removes one report.
	DeleteReport(ctx context.Context, design, id string) error
	// DeleteReports removes every report of design. A design with none is not an error.
	DeleteReports(ctx context.Context, design string) error
}

const reportsSegment = "/reports/"

// ReportName builds a report's resource name, "designs/{design}/reports/{report}".
func ReportName(design, id string) string {
	return StandaloneDesignName(design) + reportsSegment + id
}

// ReportID splits "designs/{design}/reports/{report}" into its two ids.
func ReportID(name string) (design, report string, ok bool) {
	parent, r, found := strings.Cut(name, reportsSegment)
	if !found {
		return "", "", false
	}
	d, ok := StandaloneDesignID(parent)
	if !ok || !validResourceID(r) {
		return "", "", false
	}
	return d, r, true
}

// WithReports lets the service keep reports in store, running each with checks, and returns s (agni
// issue 1704). checks must share the resolver whose Designs and Packs this service's snapshots read.
// Without it, every report method answers FAILED_PRECONDITION.
func (s *DesignService) WithReports(store ReportStore, checks *CheckService, packs KeptLookup) *DesignService {
	s.reports, s.checks, s.packs = store, checks, packs
	return s
}

var errNoReports = fmt.Errorf("%w: this server keeps no reports; start it with --store", ErrFailedPrecondition)

// CreateReport checks a stored design against packs and keeps the run.
func (s *DesignService) CreateReport(ctx context.Context, req *webapi.CreateReportRequest) (*webapi.Report, error) {
	if s.reports == nil || s.checks == nil {
		return nil, errNoReports
	}
	if id := req.GetReportId(); id != "" && !newIDPattern.MatchString(id) {
		return nil, fmt.Errorf("%w: report id %q must be lowercase letters, digits, '.', '_' or '-', starting with a letter or digit", ErrInvalidArgument, id)
	}
	design, revision, err := s.reportable(ctx, req.GetParent())
	if err != nil {
		return nil, err
	}
	// An archived design takes no new report (agni issue 2431).
	if err := s.catalog.notArchived(ctx, req.GetParent()); err != nil {
		return nil, err
	}
	// A report on a revision reads it by its id, which names the same files whatever a ref does next.
	parent := req.GetParent()
	if base, rev := SplitRevision(parent); rev != "" {
		parent = RevisionName(base, revision)
	}
	// A report reads under the design's libraries, then its project's default rule sets, then its
	// own, as a snapshot naming the design does (agni issues 1756, 2433, 2451). A project the request
	// names stands in for the design's.
	attached, err := s.attachedPacks(ctx, parent, req.GetProject(), !req.GetIgnoreDefaultRuleSets())
	if err != nil {
		return nil, err
	}
	packs, err := s.reportPacks(attached, req.GetReport().GetRuleSets())
	if err != nil {
		return nil, err
	}
	read, err := ResolveKept(ctx, s.packs, packs)
	if err != nil {
		return nil, err
	}
	before, err := s.designHash(ctx, parent)
	if err != nil {
		return nil, err
	}
	results, err := s.runReport(ctx, parent, packs)
	if err != nil {
		return nil, err
	}
	// A write between the hash and the read would record the run against files it never read.
	if after, err := s.designHash(ctx, parent); err != nil {
		return nil, err
	} else if after != before {
		return nil, fmt.Errorf("%w: %s changed while its report ran; ask again", ErrFailedPrecondition, parent)
	}
	r := &webapi.Report{Project: req.GetProject(), DesignHash: before, Results: results, Revision: revision}
	// The report names the commit each linked artifact was read at, so it says what it ran on after a
	// sync moves the design (agni issue 1725).
	arts, err := s.catalog.Artifacts(ctx, parent)
	if err != nil {
		return nil, err
	}
	r.SourceVersions = sourceVersions(arts)
	// It names each rule set it read with its hash, and the commit each linked one was read at, so a
	// report after a push says which rules it ran (agni issues 1801, 2451). A lexicon, BOM mapping,
	// part list or symbol pack goes in its read_config, at its version (agni issue 2678).
	var sets []*storepb.KeptRecord
	r.ReadConfig = resolvedReadConfig(read)
	for _, p := range read {
		if isReadConfigKind(p.GetName()) {
			continue
		}
		// A module the check config named loads beside the rule sets, and keeps its version apart
		// from them (agni issue 2692).
		if base, _ := SplitVersion(p.GetName()); hasKind(modulesKind, base) {
			r.Modules = append(r.Modules, fmt.Sprintf("%s@%s", base, PackVersion(p.GetHash())))
			continue
		}
		sets = append(sets, p)
		r.RuleSets, r.RuleSetHashes = append(r.RuleSets, p.GetName()), append(r.RuleSetHashes, p.GetHash())
	}
	r.RuleSetVersions = KeptVersions(sets)
	kept, err := s.reports.CreateReport(ctx, design, req.GetReportId(), r)
	if err != nil {
		return nil, err
	}
	return inView(kept, webapi.ReportView_REPORT_VIEW_FULL, webapi.ReportView_REPORT_VIEW_FULL), nil
}

// reportable returns the id of a design the store holds, and the id of the revision a report on
// name reads (agni issue 1774). name is "designs/{design}", whose current revision it reads, or
// "designs/{design}@{rev}", which it reads and keeps first. A design only a mounted reader holds has
// no artifacts to hash, so it takes no report. A design with no revisions reads "".
func (s *DesignService) reportable(ctx context.Context, name string) (string, string, error) {
	base, rev := SplitRevision(name)
	id, ok := StandaloneDesignID(base)
	if !ok {
		return "", "", fmt.Errorf("%w: %q is not a design resource name, designs/{design}", ErrInvalidArgument, name)
	}
	_, stored, err := s.catalog.holder(ctx, base)
	if err != nil {
		return "", "", err
	}
	if !stored {
		return "", "", fmt.Errorf("%w: %s is declared in a mounted folder, and a report needs a design the server stores; add it with AddDesigns", ErrFailedPrecondition, base)
	}
	rs := s.catalog.revisionStore()
	if rev != "" {
		// Reading the design at rev keeps the revision when the server hadn't read it yet.
		if _, err := s.catalog.Design(ctx, name); err != nil {
			return "", "", err
		}
		kept, _, err := rs.Revision(ctx, id, rev)
		if err != nil {
			return "", "", err
		}
		return id, kept.GetRevisionId(), nil
	}
	if rs == nil {
		return id, "", nil
	}
	revs, err := rs.Revisions(ctx, id)
	if err != nil {
		return "", "", err
	}
	for _, r := range revs {
		if r.GetCurrent() {
			return id, r.GetRevisionId(), nil
		}
	}
	return id, "", nil
}

// reportPacks lists what a report reads under: the attached libraries and rule sets, then the
// request's rule sets. A name given twice applies once, at its first place.
func (s *DesignService) reportPacks(attached, named []string) ([]string, error) {
	for _, n := range named {
		if _, ok := ruleSetsKind.id(n); !ok {
			return nil, ruleSetsKind.badName(n)
		}
	}
	return appendNew(attached, named...), nil
}

// runReport ingests the design under packs, checks the whole catalog, and drops the snapshot.
func (s *DesignService) runReport(ctx context.Context, design string, packs []string) (*webapi.CheckDesignResponse, error) {
	snaps := s.checks.Snapshots()
	// The snapshot reads under the design's libraries itself, and under exactly the rule sets this
	// report chose, so a project the request names stands in for the design's.
	var sets []string
	for _, n := range packs {
		if _, ok := ruleSetsKind.id(n); ok {
			sets = append(sets, n)
		}
	}
	snap, err := snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: design, RuleSets: sets, IgnoreDefaultRuleSets: true}})
	if err != nil {
		return nil, err
	}
	defer func() {
		_, _ = snaps.DeleteSnapshot(context.WithoutCancel(ctx), &webapi.DeleteSnapshotRequest{Name: snap.GetName()})
	}()
	return s.checks.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap.GetName()})
}

// designHash names a stored design's content: its intent and each artifact's files, by path and
// hash. A change to any file, to the set of artifacts, or to the intent moves it.
func (s *DesignService) designHash(ctx context.Context, name string) (string, error) {
	var d *webapi.Design
	var err error
	if base, rev := SplitRevision(name); rev != "" {
		// Only a kept revision is hashed, so asking whether a report changed never reads a source.
		rs := s.catalog.revisionStore()
		if rs == nil {
			return "", fmt.Errorf("%w: no revision %s", ErrNotFound, name)
		}
		id, _ := StandaloneDesignID(base)
		_, d, err = rs.Revision(ctx, id, rev)
	} else {
		d, err = s.catalog.Design(ctx, name)
	}
	if err != nil {
		return "", err
	}
	arts, err := s.catalog.Artifacts(ctx, name)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	b, _ := proto.MarshalOptions{Deterministic: true}.Marshal(d.GetConfig().GetIntent())
	h.Write(b)
	for _, a := range arts {
		fmt.Fprintf(h, "\x01%s", a.GetName())
		for _, f := range a.GetFiles() {
			fmt.Fprintf(h, "\x00%s\x00%s", f.GetPath(), f.GetSha256())
		}
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// GetReport returns one report, saying what changed since it ran.
func (s *DesignService) GetReport(ctx context.Context, req *webapi.GetReportRequest) (*webapi.Report, error) {
	if s.reports == nil {
		return nil, errNoReports
	}
	design, id, ok := ReportID(req.GetName())
	if !ok {
		return nil, fmt.Errorf("%w: %q is not a report resource name, designs/{design}/reports/{report}", ErrInvalidArgument, req.GetName())
	}
	r, err := s.reports.Report(ctx, design, id)
	if err != nil {
		return nil, err
	}
	out, err := s.withChanges(ctx, r, newHashes(s))
	if err != nil {
		return nil, err
	}
	return inView(out, req.GetView(), webapi.ReportView_REPORT_VIEW_FULL), nil
}

// inView returns r as view asks, with fallback standing for an unspecified view. Every view sets
// finding_count, and BASIC leaves results out.
func inView(r *webapi.Report, view, fallback webapi.ReportView) *webapi.Report {
	if view == webapi.ReportView_REPORT_VIEW_UNSPECIFIED {
		view = fallback
	}
	r.FindingCount = int32(min(len(r.GetResults().GetFindings()), math.MaxInt32)) // #nosec G115 -- clamped
	if view == webapi.ReportView_REPORT_VIEW_BASIC {
		r.Results = nil
	}
	return r
}

// ListReports returns a design's reports, newest first, each saying what changed since it ran.
func (s *DesignService) ListReports(ctx context.Context, req *webapi.ListReportsRequest) (*webapi.ListReportsResponse, error) {
	if s.reports == nil {
		return nil, errNoReports
	}
	design, ok := StandaloneDesignID(req.GetParent())
	if !ok {
		return nil, fmt.Errorf("%w: %q is not a design resource name, designs/{design}", ErrInvalidArgument, req.GetParent())
	}
	if err := noFilter("reports", req.GetFilter()); err != nil {
		return nil, err
	}
	all, err := s.reports.Reports(ctx, design)
	if err != nil {
		return nil, err
	}
	page, next := paginate(len(all), req.GetPageSize(), req.GetPageToken(), func(i int) string { return all[i].GetName() })
	resp := &webapi.ListReportsResponse{NextPageToken: next}
	hashes := newHashes(s)
	for _, i := range page {
		r, err := s.withChanges(ctx, all[i], hashes)
		if err != nil {
			return nil, err
		}
		resp.Reports = append(resp.Reports, inView(r, req.GetView(), webapi.ReportView_REPORT_VIEW_BASIC))
	}
	return resp, nil
}

// DeleteReport removes one report.
func (s *DesignService) DeleteReport(ctx context.Context, req *webapi.DeleteReportRequest) (*emptypb.Empty, error) {
	return emptied(s.deleteReport(ctx, req))
}

// deleteReport is DeleteReport for the service's own callers, which want only the error.
func (s *DesignService) deleteReport(ctx context.Context, req *webapi.DeleteReportRequest) error {
	if s.reports == nil {
		return errNoReports
	}
	design, id, ok := ReportID(req.GetName())
	if !ok {
		return fmt.Errorf("%w: %q is not a report resource name, designs/{design}/reports/{report}", ErrInvalidArgument, req.GetName())
	}
	return s.reports.DeleteReport(ctx, design, id)
}

// currentHashes looks up each design and pack hash once per request, so a listing of many reports
// hashes a design once.
type currentHashes struct {
	s      *DesignService
	design map[string]string
	pack   map[string]string
}

func newHashes(s *DesignService) *currentHashes {
	return &currentHashes{s: s, design: map[string]string{}, pack: map[string]string{}}
}

// designNow is the design's hash now, "" when it is gone.
func (c *currentHashes) designNow(ctx context.Context, name string) (string, error) {
	if h, ok := c.design[name]; ok {
		return h, nil
	}
	h, err := c.s.designHash(ctx, name)
	if errors.Is(err, ErrNotFound) {
		h, err = "", nil
	}
	if err != nil {
		return "", err
	}
	c.design[name] = h
	return h, nil
}

// packNow is the pack's hash now, "" when it is gone or the host keeps no packs.
func (c *currentHashes) packNow(ctx context.Context, name string) (string, error) {
	if h, ok := c.pack[name]; ok {
		return h, nil
	}
	h := ""
	if c.s.packs != nil {
		p, err := c.s.packs.Kept(ctx, name)
		switch {
		case err == nil:
			h = p.GetHash()
		case !errors.Is(err, ErrNotFound):
			return "", err
		}
	}
	c.pack[name] = h
	return h, nil
}

// withChanges returns a copy of r with design_changed and packs_changed set from the hashes now.
func (s *DesignService) withChanges(ctx context.Context, r *webapi.Report, hashes *currentHashes) (*webapi.Report, error) {
	out := proto.Clone(r).(*webapi.Report)
	design, _, _ := ReportID(r.GetName())
	now, err := hashes.designNow(ctx, StandaloneDesignName(design))
	if err != nil {
		return nil, err
	}
	out.DesignChanged = now != r.GetDesignHash()
	if out.ReadConfigChanged, err = versionsChangedSince(ctx, hashes, readConfigRefs(r.GetReadConfig())); err != nil {
		return nil, err
	}
	if out.ModulesChanged, err = versionsChangedSince(ctx, hashes, r.GetModules()); err != nil {
		return nil, err
	}
	if out.RuleSetsChanged, err = changedSince(ctx, hashes, r.GetRuleSets(), r.GetRuleSetHashes()); err != nil {
		return nil, err
	}
	return out, nil
}

// changedSince names each of names whose hash now differs from the one at its place in was, or which
// is gone.
func changedSince(ctx context.Context, hashes *currentHashes, names, was []string) ([]string, error) {
	var out []string
	for i, p := range names {
		h, err := hashes.packNow(ctx, p)
		if err != nil {
			return nil, err
		}
		if i >= len(was) || h != was[i] {
			out = append(out, p)
		}
	}
	return out, nil
}

// versionsChangedSince names each of refs, records a report read, each "{name}@{version}", whose
// version differs now, or which is gone, without its version (agni issue 2692).
func versionsChangedSince(ctx context.Context, hashes *currentHashes, refs []string) ([]string, error) {
	var out []string
	for _, ref := range refs {
		name, version := SplitVersion(ref)
		h, err := hashes.packNow(ctx, name)
		if err != nil {
			return nil, err
		}
		if h == "" || PackVersion(h) != version {
			out = append(out, name)
		}
	}
	return out, nil
}
