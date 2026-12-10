package service

import (
	"context"
	"fmt"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/agni/core/num"
	"sort"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/diff"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/readers/formats"
)

// sharedPlacementCap bounds the alignment sample (WS9-007) to enough shared components to judge
// whether two revisions share a coordinate frame, without shipping a large board's full placement
// table. The sample is deterministic (sorted ref_des, first placement per side).
const sharedPlacementCap = 50

// DesignLoader is the slice of Loader that the diff tier needs. It reads the netlist IR for both
// sides, plus each side's default-layout geometry for the sheet-membership annotation (WS9-006).
// Geometry is best-effort there (see annotateDiffSheets). Any Loader satisfies it.
type DesignLoader interface {
	Design(ctx context.Context, uri mounts.URI, opts ...ReadOption) (*ir.Design, error)
	Geometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...ReadOption) (*geom.SchematicGeometry, error)
}

// DiffService computes the semantic diff between two designs over an injected loader (C13). It
// reads both sides' netlist IR, runs the pure diff.Designs, and owns the wire shape, which the
// CLI's `diff --format json` shares through DiffResponseProto. See
// docsite/content/architecture/semantic-diff.md.
type DiffService struct {
	loader DesignLoader
	// projects resolves each side's project config (see ProjectResolver); nil resolves none. It
	// applies to the NETLIST reads too, since without the project's symbol libraries a changed
	// connection through an unresolved part shows no change (agni issue 347).
	projects *ProjectResolver
	// sheetParts places a diff's components and nets on sheets from each side's index part (agni
	// issue 2334). See WithSheetParts.
	sheetParts SheetPartsReader
}

// WithSheetParts has the service place a diff on sheets from each side's sheet index part when r
// serves it, rather than from the drawing (agni issue 2334). It returns s.
func (s *DiffService) WithSheetParts(r SheetPartsReader) *DiffService {
	s.sheetParts = r
	return s
}

// NewDiffService returns a DiffService backed by the given loader. A nil projects resolver means
// this deployment resolves no projects.
func NewDiffService(loader DesignLoader, projects *ProjectResolver) *DiffService {
	projects = orEmptyResolver(projects)
	return &DiffService{loader: loader, projects: projects}
}

// DiffDesigns loads both designs' netlist IR and returns the classified report plus the
// highlight maps. Either side failing to load fails the whole call with the classified error
// (unknown mount -> ErrNotFound, escaping path or parse failure -> invalid argument); there
// is no partial diff.
//
// With views_snapshot set it compares one design's schematic with its board instead (CompareViews).
func (s *DiffService) DiffDesigns(ctx context.Context, req *webapi.DiffDesignsRequest) (*webapi.DiffDesignsResponse, error) {
	if req.GetViewsSnapshot() != "" {
		if req.GetASnapshot() != "" || req.GetBSnapshot() != "" {
			return nil, fmt.Errorf("%w: views_snapshot compares one design's own views, so name it alone, without a_snapshot or b_snapshot", ErrInvalidArgument)
		}
		return s.compareViews(ctx, req.GetViewsSnapshot())
	}
	// Each side is its own snapshot with its own config, because a diff may span two projects, and
	// each side's reads are recorded on its own snapshot.
	actx, as, err := s.projects.Snapshot(ctx, req.GetASnapshot())
	if err != nil {
		return nil, err
	}
	bctx, bs, err := s.projects.Snapshot(ctx, req.GetBSnapshot())
	if err != nil {
		return nil, err
	}
	aOpts, bOpts := as.Overlay.ReadOptions(), bs.Overlay.ReadOptions()
	a, err := LoaderOr(as, s.loader).Design(actx, as.Netlist, aOpts...)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	b, err := LoaderOr(bs, s.loader).Design(bctx, bs.Netlist, bOpts...)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	rep := diff.Designs(a, b, RenameOptionsFromProto(req.GetNearRenames()))
	resp := DiffResponseProto(rep)
	if req.GetIncludeEqual() {
		AppendEqualNets(resp, rep)
	}
	sideA := sheetsOf(actx, s.sheetParts, as, func() (*geom.SchematicGeometry, bool) {
		return BuildGeometry(actx, LoaderOr(as, s.loader), as.Geometry, aOpts...), false
	})
	sideB := sheetsOf(bctx, s.sheetParts, bs, func() (*geom.SchematicGeometry, bool) {
		return BuildGeometry(bctx, LoaderOr(bs, s.loader), bs.Geometry, bOpts...), false
	})
	// Plain netlist models, NOT BuildModel. Diff runs no rules and annotateDiffSheets reads only
	// Nets(), so the board and params tiers would be dead weight. No other exception to the WS9-048
	// full-model rule is intended.
	annotateDiffSheets(resp, check.NewModel(a), sideA, check.NewModel(b), sideB)
	annotateSharedPlacements(resp, sideA, sideB)
	return resp, nil
}

// annotateDiffSheets fills the response's per-side sheet maps (WS9-006) for exactly the keys of
// the status maps, using sheetIndex as findings do (WS9-024). It runs after
// DiffResponseProto so that conversion reads no geometry, and a nil geometry side gets empty
// maps. A renamed net is keyed under both names, and each side's geometry knows only its own name,
// so the old name goes into a's map and the new name into b's with no special casing.
//
// Each side passes its design as the NetSource so wireless sub-sheet nets get a sheet too
// (WS9-027, WS9-028); see indexSheets.
func annotateDiffSheets(resp *webapi.DiffDesignsResponse, mA NetSource, a sheetSource, mB NetSource, b sheetSource) {
	side := func(m NetSource, src sheetSource) (comps, nets map[string]*webapi.DiffDesignsResponse_SheetIds) {
		if !src.drawn() {
			return nil, nil
		}
		ix := src.index(m)
		comps = map[string]*webapi.DiffDesignsResponse_SheetIds{}
		for ref := range resp.GetComponentStatus() {
			if ids := ix.comps[ref]; len(ids) > 0 {
				comps[ref] = &webapi.DiffDesignsResponse_SheetIds{Ids: ids}
			}
		}
		nets = map[string]*webapi.DiffDesignsResponse_SheetIds{}
		for name := range resp.GetNetStatus() {
			if ids := ix.nets[name]; len(ids) > 0 {
				nets[name] = &webapi.DiffDesignsResponse_SheetIds{Ids: ids}
			}
		}
		return comps, nets
	}
	resp.ComponentSheetsA, resp.NetSheetsA = side(mA, a)
	resp.ComponentSheetsB, resp.NetSheetsB = side(mB, b)
}

// annotateSharedPlacements fills the overlay-alignment sample (WS9-007) with the components placed
// in BOTH sides' geometry, unchanged ones included, each with its side's sheet id and origin. A
// missing geometry on either side leaves the sample empty rather than half-filled, and the viewer
// falls back to frame-size evidence. The viewer computes the verdict, because it owns sheet
// pairing and so owns which placements are comparable.
func annotateSharedPlacements(resp *webapi.DiffDesignsResponse, a, b sheetSource) {
	if !a.drawn() || !b.drawn() {
		return
	}
	pa, pb := a.firstPlacements(), b.firstPlacements()
	shared := make([]string, 0, len(pa))
	for ref := range pa {
		if _, ok := pb[ref]; ok {
			shared = append(shared, ref)
		}
	}
	if len(shared) == 0 {
		return
	}
	sort.Strings(shared)
	if len(shared) > sharedPlacementCap {
		shared = shared[:sharedPlacementCap]
	}
	resp.SharedPlacementsA = map[string]*webapi.DiffDesignsResponse_Placement{}
	resp.SharedPlacementsB = map[string]*webapi.DiffDesignsResponse_Placement{}
	for _, ref := range shared {
		resp.SharedPlacementsA[ref] = pa[ref]
		resp.SharedPlacementsB[ref] = pb[ref]
	}
}

// DiffResponseProto converts a diff.Report into its webapi wire form, and no other code does. The
// RPC and the CLI's `diff --format json` share it (C31). It also derives the highlight maps, ref_des
// -> added|removed|changed and net name -> new|deleted|renamed|hard|soft. A renamed net is keyed
// under BOTH names, so each side of a visual diff joins by the name in its own geometry.
func DiffResponseProto(r *diff.Report) *webapi.DiffDesignsResponse {
	rep := &webapi.DiffReport{
		ComponentsAdded:   r.ComponentsAdded,
		ComponentsRemoved: r.ComponentsRemoved,
	}
	comp := map[string]string{}
	for _, ref := range r.ComponentsAdded {
		comp[ref] = "added"
	}
	for _, ref := range r.ComponentsRemoved {
		comp[ref] = "removed"
	}
	for _, c := range r.ComponentsChanged {
		rep.ComponentsChanged = append(rep.ComponentsChanged, &webapi.DiffReport_ComponentChange{
			RefDes: c.RefDes, Field: c.Field, Old: c.Old, New: c.New,
		})
		comp[c.RefDes] = "changed"
	}
	nets := map[string]string{}
	for _, nc := range r.Nets {
		rep.Nets = append(rep.Nets, &webapi.DiffReport_NetChange{
			Kind:    string(nc.Kind),
			Name:    nc.Name,
			OldName: nc.OldName,
			Added:   nc.Added,
			Removed: nc.Removed,
			OldProv: nc.OldProv,
			NewProv: nc.NewProv,
			Approx:  renameEvidenceProto(nc.Approx),
		})
		nets[nc.Name] = string(nc.Kind)
		// BOTH rename kinds carry an old name, which the viewer joins to the OLD design's geometry.
		// Skipping the approximate kind would hide it on the side a reader checks to judge it.
		if nc.Kind == diff.NetRenamed || nc.Kind == diff.NetRenamedApprox {
			nets[nc.OldName] = string(nc.Kind)
		}
	}
	return &webapi.DiffDesignsResponse{Report: rep, ComponentStatus: comp, NetStatus: nets}
}

// renameEvidenceProto carries a near-match pairing's arithmetic onto the wire, nil-safe because
// every other net-change kind has none.
func renameEvidenceProto(e *diff.RenameEvidence) *webapi.DiffReport_RenameEvidence {
	if e == nil {
		return nil
	}
	return &webapi.DiffReport_RenameEvidence{
		OldCoverage:            e.OldCoverage,
		OldCoverageSignificant: e.OldCoverageSignificant,
		NewCoverageSignificant: e.NewCoverageSignificant,
		Overlap:                num.Int32(e.Overlap),
		OverlapSignificant:     num.Int32(e.OverlapSignificant),
		OldEndpoints:           num.Int32(e.OldEndpoints),
		NewEndpoints:           num.Int32(e.NewEndpoints),
		OldSignificant:         num.Int32(e.OldSignificant),
		NewSignificant:         num.Int32(e.NewSignificant),
	}
}

// RenameOptionsFromProto turns a request's near-rename options into the diff's. A nil message turns
// the pass off. An empty message selects the calibrated defaults, and each set field overrides one
// threshold.
func RenameOptionsFromProto(p *webapi.NearRenameOptions) diff.RenameOptions {
	opts := diff.DefaultRenameOptions()
	if p == nil {
		return opts
	}
	opts.Enabled = true
	if p.MinOldCoverage != nil {
		opts.MinOldCoverage = p.GetMinOldCoverage()
	}
	if p.MinOldCoverageSignificant != nil {
		opts.MinOldCoverageSignificant = p.GetMinOldCoverageSignificant()
	}
	if p.MinNewCoverage != nil {
		opts.MinNewCoverage = p.GetMinNewCoverage()
	}
	if p.MinNewCoverageSignificant != nil {
		opts.MinNewCoverageSignificant = p.GetMinNewCoverageSignificant()
	}
	if p.MaxAddedSignificantFloor != nil {
		opts.MaxAddedSignificantFloor = int(p.GetMaxAddedSignificantFloor())
	}
	if p.MinSignificantEndpoints != nil {
		opts.MinSignificantEndpoints = int(p.GetMinSignificantEndpoints())
	}
	if len(p.GetInsignificantClasses()) > 0 {
		opts.InsignificantClasses = p.GetInsignificantClasses()
	}
	return opts
}

// AppendEqualNets adds the nets that did not change to a response's report, as kind "equal" after
// the changes (agni issue 818). The status maps are left alone, so a viewer tinting by status does
// not mark every unchanged net.
func AppendEqualNets(resp *webapi.DiffDesignsResponse, r *diff.Report) {
	for _, nc := range r.Equal {
		resp.Report.Nets = append(resp.Report.Nets, &webapi.DiffReport_NetChange{
			Kind: string(nc.Kind), Name: nc.Name, OldProv: nc.OldProv, NewProv: nc.NewProv,
		})
	}
}

// compareViews says how well a design's schematic and its board agree (agni issue 1590). The
// schematic is the old side of the report and the board the new one. A design that lacks either
// view, or whose view fails to read, answers not compared with the reason, rather than failing,
// so a viewer can say why it shows no count. An unknown snapshot still fails.
func (s *DiffService) compareViews(ctx context.Context, name string) (*webapi.DiffDesignsResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, name)
	if err != nil {
		return nil, err
	}
	notCompared := func(why string) (*webapi.DiffDesignsResponse, error) {
		return &webapi.DiffDesignsResponse{Report: &webapi.DiffReport{}, Views: &webapi.ViewAgreement{NotCompared: why}}, nil
	}
	if !snap.twoViews() {
		if formats.HasBoard(snap.Netlist.Path) {
			return notCompared("the design is its board alone, with no schematic to compare it with")
		}
		return notCompared("the design has no board to compare its schematic with")
	}
	loader := LoaderOr(snap, s.loader)
	bl, ok := loader.(boardReader)
	if !ok {
		return notCompared("this host reads no boards")
	}
	opts := snap.Overlay.ReadOptions()
	sch, err := loader.Design(ctx, snap.Netlist, opts...)
	if err != nil {
		return notCompared("the schematic did not read: " + ClassifyLoadErr(err).Error())
	}
	b, _, err := readOnlyBoard(ctx, bl, snap.BoardRead())
	if err != nil {
		return notCompared("the board did not read: " + ClassifyLoadErr(err).Error())
	}
	if b == nil {
		return notCompared("the design has no board to compare its schematic with")
	}
	v := diff.Views(sch, b)
	resp := DiffResponseProto(v.Report)
	resp.Views = viewAgreementProto(v)
	src := sheetsOf(ctx, s.sheetParts, snap, func() (*geom.SchematicGeometry, bool) {
		return BuildGeometry(ctx, loader, snap.Geometry, opts...), false
	})
	annotateDiffSheets(resp, check.NewModel(sch), src, nil, sheetSource{})
	return resp, nil
}

// viewAgreementProto is the wire form of a diff.ViewReport's counts.
func viewAgreementProto(v *diff.ViewReport) *webapi.ViewAgreement {
	t := func(x diff.Tally) *webapi.ViewAgreement_Tally {
		return &webapi.ViewAgreement_Tally{Matched: num.Int32(x.Matched), Schematic: num.Int32(x.Schematic), Board: num.Int32(x.Board)}
	}
	return &webapi.ViewAgreement{
		Compared: true, Parts: t(v.Parts), Pins: t(v.Pins), Nets: t(v.Nets),
		SchematicOnlyPins: v.SchematicOnlyPins, BoardOnlyPins: v.BoardOnlyPins,
	}
}

// firstPlacements is each ref-des's first placement in g, in sheet order: its sheet and origin. A
// multi-section part places several times, and the first wins.
func firstPlacements(g *geom.SchematicGeometry) map[string]*webapi.DiffDesignsResponse_Placement {
	m := map[string]*webapi.DiffDesignsResponse_Placement{}
	for _, sh := range g.GetSheets() {
		for _, pl := range sh.GetPlacements() {
			ref := pl.GetRefDes()
			if ref == "" {
				continue
			}
			if _, ok := m[ref]; ok {
				continue
			}
			o := pl.GetTransform().GetOrigin()
			m[ref] = &webapi.DiffDesignsResponse_Placement{Sheet: sh.GetId(), X: float64(o.GetX()), Y: float64(o.GetY())}
		}
	}
	return m
}
