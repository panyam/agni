package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// A revision that shipped keeps the report it shipped with as its ship report (agni issue 2434).
// Freezing pins the libraries the report read the design under, so the design reads as it shipped,
// and it keeps following its rule sets, so a rule added later reaches it. GetShipDelta then says what
// the later rules find that the ship report did not.

// Pinner keeps a version of a library or a rule set past the startup sweep, as KeptService.Pin does.
type Pinner interface {
	Pin(ctx context.Context, name, hash string) (string, error)
}

// WithShipping lets the service freeze designs, pinning libraries through libraries and rule sets
// through ruleSets, and returns s (agni issue 2434). Without it, FreezeDesign answers
// FAILED_PRECONDITION. Freezing also needs WithReports.
func (s *DesignService) WithShipping(libraries, ruleSets Pinner) *DesignService {
	s.libraryPins, s.ruleSetPins = libraries, ruleSets
	return s
}

// FreezeDesign marks a stored revision as shipped with a ship report.
func (s *DesignService) FreezeDesign(ctx context.Context, req *webapi.FreezeDesignRequest) (*webapi.Design, error) {
	if s.reports == nil || s.checks == nil {
		return nil, errNoReports
	}
	if s.libraryPins == nil || s.ruleSetPins == nil {
		return nil, fmt.Errorf("%w: this server keeps no libraries or rule sets to pin, so it freezes no design", ErrFailedPrecondition)
	}
	name := req.GetName()
	id, ok := StandaloneDesignID(name)
	if !ok || strings.Contains(name, "@") {
		return nil, fmt.Errorf("%w: %q is not a design resource name, designs/{design}", ErrInvalidArgument, name)
	}
	d, err := s.catalog.Design(ctx, name)
	if err != nil {
		return nil, err
	}
	name = d.GetName()
	if d.GetShipReport() != "" {
		return nil, fmt.Errorf("%w: %s is frozen already, with its ship report %s", ErrFailedPrecondition, name, d.GetShipReport())
	}
	if err := s.catalog.notArchived(ctx, name); err != nil {
		return nil, err
	}
	r, err := s.shipReport(ctx, id, name, req)
	if err != nil {
		return nil, err
	}
	libraries, err := s.pinAll(ctx, s.libraryPins, r.GetLibraries(), r.GetLibraryHashes())
	if err != nil {
		return nil, err
	}
	var ruleSets []string
	if req.GetPinRuleSets() {
		if ruleSets, err = s.pinAll(ctx, s.ruleSetPins, r.GetRuleSets(), r.GetRuleSetHashes()); err != nil {
			return nil, err
		}
	}
	// The design keeps the version of each lexicon, BOM mapping, part list and symbol pack the ship
	// report read, as its own read_config, so a later change to them or to its project leaves it
	// alone (agni issue 2678).
	readConfig, err := s.pinReadConfig(ctx, r.GetReadConfig())
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Second)
	out, err := s.catalog.UpdateDesign(ctx, name, func(rec *DesignRecord) {
		rec.Ship = &ShipRecord{Report: r.GetName(), Time: now, PinnedRuleSets: ruleSets}
		freezeLibraries(rec, libraries)
		if readConfig != nil {
			rec.ReadConfig = readConfig
		}
	})
	if err != nil {
		return nil, err
	}
	return s.routed(out), nil
}

// shipReport is the report a freeze keeps: the one req names, which must be current, or a new one.
func (s *DesignService) shipReport(ctx context.Context, id, name string, req *webapi.FreezeDesignRequest) (*webapi.Report, error) {
	if req.GetReport() == "" {
		return s.CreateReport(ctx, &webapi.CreateReportRequest{Parent: name, Report: &webapi.Report{RuleSets: req.GetRuleSets()}})
	}
	design, _, ok := ReportID(req.GetReport())
	if !ok {
		return nil, fmt.Errorf("%w: %q is not a report resource name, designs/{design}/reports/{report}", ErrInvalidArgument, req.GetReport())
	}
	if design != id {
		return nil, fmt.Errorf("%w: %s is a report on %s, not on %s", ErrFailedPrecondition, req.GetReport(), StandaloneDesignName(design), name)
	}
	r, err := s.GetReport(ctx, &webapi.GetReportRequest{Name: req.GetReport()})
	if err != nil {
		return nil, err
	}
	if r.GetDesignChanged() {
		return nil, fmt.Errorf("%w: %s changed after %s ran, so it would not ship what the report read; run a new report", ErrFailedPrecondition, name, r.GetName())
	}
	if len(r.GetLibrariesChanged()) > 0 {
		return nil, fmt.Errorf("%w: %s changed after %s read the design under it; run a new report", ErrFailedPrecondition, strings.Join(r.GetLibrariesChanged(), ", "), r.GetName())
	}
	return r, nil
}

// pinAll pins each of names at the hash hashes gives it, in order, and returns the versions' names.
func (s *DesignService) pinAll(ctx context.Context, p Pinner, names, hashes []string) ([]string, error) {
	if len(names) != len(hashes) {
		return nil, fmt.Errorf("%w: the ship report names %d and hashes %d", ErrInternal, len(names), len(hashes))
	}
	var out []string
	for i, n := range names {
		v, err := p.Pin(ctx, n, hashes[i])
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// unpinned names a pinned version's record, "libraries/mb" for "libraries/mb@3f2a9c1b7d0e", so a
// frozen design's next revision follows each library's latest version again.
func unpinned(names []string) []string {
	var out []string
	for _, n := range names {
		base, _, _ := strings.Cut(n, "@")
		out = append(out, base)
	}
	return out
}

// GetShipDelta says what changed for a frozen design since its ship report. It checks the design
// again under the ship report's rule sets as they are now, reading the libraries it was frozen with.
func (s *DesignService) GetShipDelta(ctx context.Context, req *webapi.GetShipDeltaRequest) (*webapi.ShipDelta, error) {
	if s.reports == nil || s.checks == nil {
		return nil, errNoReports
	}
	d, err := s.catalog.Design(ctx, req.GetName())
	if err != nil {
		return nil, err
	}
	if d.GetShipReport() == "" {
		return nil, fmt.Errorf("%w: %s is not frozen, so it has no ship report to compare with; freeze it with FreezeDesign", ErrFailedPrecondition, d.GetName())
	}
	ship, err := s.GetReport(ctx, &webapi.GetReportRequest{Name: d.GetShipReport()})
	if err != nil {
		return nil, err
	}
	sets := unpinned(ship.GetRuleSets())
	now, err := s.runReport(ctx, d.GetName(), sets)
	if err != nil {
		return nil, err
	}
	out := &webapi.ShipDelta{ShipReport: ship.GetName()}
	for i, n := range ship.GetRuleSets() {
		shipped := PackVersion(ship.GetRuleSetHashes()[i])
		cur := ""
		if p, err := s.packs.Kept(ctx, sets[i]); err == nil {
			cur = PackVersion(p.GetHash())
		} else if !errors.Is(err, ErrNotFound) {
			return nil, err
		}
		if cur != shipped {
			out.RuleSetChanges = append(out.RuleSetChanges, &webapi.RuleSetChange{RuleSet: unpinned([]string{n})[0], ShippedVersion: shipped, CurrentVersion: cur})
		}
	}
	var changed []string
	for _, c := range out.GetRuleSetChanges() {
		changed = append(changed, c.GetRuleSet())
	}
	added, resolved := findingsDelta(ship.GetResults().GetFindings(), now.GetFindings())
	for _, f := range added {
		out.NewFindings = append(out.NewFindings, &webapi.ShipFinding{Finding: f, RuleSets: changed})
	}
	out.ResolvedFindings = resolved
	out.Summary = shipSummary(ship, len(added), len(resolved), changed)
	return out, nil
}

// findingKey names a finding across two runs: its rule and its subject. A finding whose message
// changed and whose subject did not is the same finding.
func findingKey(f *checkspb.Finding) string {
	return f.GetRule() + "\x00" + f.GetSubject().GetKind() + "\x00" + f.GetSubject().GetRef()
}

// findingsDelta returns the findings in now and not in then, and those in then and not in now, each
// in its run's order.
func findingsDelta(then, now []*checkspb.Finding) (added, resolved []*checkspb.Finding) {
	had, has := map[string]bool{}, map[string]bool{}
	for _, f := range then {
		had[findingKey(f)] = true
	}
	for _, f := range now {
		has[findingKey(f)] = true
		if !had[findingKey(f)] {
			added = append(added, f)
		}
	}
	for _, f := range then {
		if !has[findingKey(f)] {
			resolved = append(resolved, f)
		}
	}
	return added, resolved
}

// shipSummary says a delta in one line: "ship report under rulesets/team@3f2a9c1b7d0e, 3 new
// findings since, from rulesets/team changes".
func shipSummary(ship *webapi.Report, added, resolved int, changed []string) string {
	var under []string
	for i, n := range unpinned(ship.GetRuleSets()) {
		under = append(under, n+"@"+PackVersion(ship.GetRuleSetHashes()[i]))
	}
	if len(under) == 0 {
		under = []string{"no rule sets"}
	}
	out := fmt.Sprintf("ship report under %s, %s since", strings.Join(under, ", "), fmt.Sprintf("%d %s", added, plural(added, "new finding", "new findings")))
	if resolved > 0 {
		out += fmt.Sprintf(", %d resolved", resolved)
	}
	switch {
	case len(changed) > 0:
		out += ", from " + strings.Join(changed, " and ") + " changes"
	case added+resolved > 0:
		out += ", from this server's own rules"
	}
	return out
}

// freezeLibraries points a design's libraries at the versions a freeze pinned.
func freezeLibraries(rec *DesignRecord, pinned []string) {
	if len(pinned) > 0 {
		rec.Libraries = pinned
	}
}

// pinReadConfig keeps the version of each reference c names, each "{name}@{version}", through the
// library pinner, which pins every kind a ReadConfig names when it is a Keepers. A nil c pins nothing.
func (s *DesignService) pinReadConfig(ctx context.Context, c *webapi.ReadConfig) (*webapi.ReadConfig, error) {
	if len(readConfigRefs(c)) == 0 {
		return nil, nil
	}
	pin := func(ref string) (string, error) {
		if ref == "" {
			return "", nil
		}
		base, version := SplitVersion(ref)
		return s.libraryPins.Pin(ctx, base, version)
	}
	out := &webapi.ReadConfig{}
	var err error
	if out.Lexicon, err = pin(c.GetLexicon()); err != nil {
		return nil, err
	}
	if out.BomMapping, err = pin(c.GetBomMapping()); err != nil {
		return nil, err
	}
	if out.PartList, err = pin(c.GetPartList()); err != nil {
		return nil, err
	}
	for _, n := range c.GetSymbolPacks() {
		p, err := pin(n)
		if err != nil {
			return nil, err
		}
		out.SymbolPacks = append(out.SymbolPacks, p)
	}
	return out, nil
}
