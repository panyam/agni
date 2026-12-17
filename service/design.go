package service

import (
	"context"
	"errors"
	"fmt"
	"github.com/panyam/agni/core/num"
	"github.com/panyam/goapplib/compress"
	"github.com/panyam/goapplib/storage/mounts"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/graph"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/core/report"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/expect"
	"github.com/panyam/agni/readers/formats"
)

// faithfulLayout is the layout name for an ingested faithful geometry (vs an auto-layout),
// shared with the CLI via the formats registry.
const faithfulLayout = formats.LayoutFaithful

// The implementations classify every failure with these error sentinels. The transport adapter in
// internal/server then maps them to its codes without knowing which port an error came from.
//
//	ErrNotFound        -> not found (unknown mount, absent resource, unknown sheet)
//	ErrInvalidPath     -> invalid argument (containment violation; declared in workspace.go)
//	ErrInvalidArgument -> invalid argument (unloadable design, unsupported operation)
//	ErrNative*         -> the native-render gate codes (declared below)
//	ErrInternal        -> internal (an unexpected failure in an otherwise-gated path)
//	ErrUnavailable     -> unavailable (a service this one depends on could not be reached, such as
//	                      the PartSpec service behind --params-url)
//	ErrResourceExhausted -> resource exhausted (a query stopped at its work budget)
//	ErrFailedPrecondition -> failed precondition (a write the resource's state refuses)
//	ErrPermissionDenied -> permission denied (the caller can't read the private source a design
//	                      or mount comes from)
//
// An unclassified error reaching a transport is treated as an invalid argument, the common
// case for load/parse failures.
var (
	ErrNotFound        = errors.New("not found")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrInternal        = errors.New("internal error")
	// ErrResourceExhausted marks a query that stopped at its work budget (agni issue 792). It may
	// well be a good question, but it costs more than this deployment or this request allows.
	ErrResourceExhausted = errors.New("resource exhausted")
	ErrUnavailable       = errors.New("unavailable")
	// ErrFailedPrecondition marks a request the resource's state refuses, such as a write to a
	// project declared in a mounted folder or a delete of a project that still holds designs (agni
	// issue 1693). The same request can succeed once that state changes.
	ErrFailedPrecondition = errors.New("failed precondition")
	// ErrPermissionDenied marks a request for something read from a private source the caller's own
	// connections can't read (agni issue 1728). It names the source, never the files.
	ErrPermissionDenied = errors.New("permission denied")
	// ErrConflict is a write guarded by a version that no longer holds, such as a publish whose files
	// changed since the client read them (agni issue 2006). The client reads again and asks again.
	ErrConflict = errors.New("conflict")
	// ErrUnimplemented marks an rpc this server's source cannot answer, such as a list of a corpus
	// that cannot be listed whole (agni issue 2523).
	ErrUnimplemented = errors.New("unimplemented")
)

// Loader materializes a design's read model from an mounts.URI. osLoader in cmd/agni is the
// os-backed server adapter. All file I/O lives in the adapter, never here (CONSTRAINTS C13).
type Loader interface {
	// Design returns the netlist IR (for counts and checks). A geometry-only file has none and
	// returns an error the caller treats as "no netlist".
	Design(ctx context.Context, uri mounts.URI, opts ...ReadOption) (*ir.Design, error)
	// Geometry resolves drawable geometry for the layout and symbol source (the design's own
	// symbols when faithfulSymbols, else synthetic glyphs). It takes ReadOptions because a symbol
	// library changes what the read CONTAINS (agni issue 347). An unresolved symbol contributes no
	// shapes, so its placement and pickable entity keys drop out while its ref-des still draws, and
	// the sheet looks complete with every component and pin on it silently unclickable.
	Geometry(ctx context.Context, uri mounts.URI, layout string, faithfulSymbols bool, opts ...ReadOption) (*geom.SchematicGeometry, error)
	// Report classifies how an auto-layout draws each component (the conversion report). It takes
	// ReadOptions for the same reason Geometry does. Report would REPORT an unresolved symbol, so a
	// read blind to the project's library would diagnose a problem it caused.
	Report(ctx context.Context, uri mounts.URI, faithfulSymbols bool, opts ...ReadOption) (*graph.ConversionReport, error)
	// Expectations loads a design's `<path>.expect.yaml` sidecar (WS6-006). A design with no sidecar
	// returns a nil map and a nil error, since absence is normal. The caller then renders an empty
	// panel rather than an error.
	Expectations(ctx context.Context, uri mounts.URI) (*expect.Expectations, error)
	// Bom reads a design's bill of materials file under the project's column mapping (agni issue 373).
	// A host reads it through service.LoaderIn, so a kept read records the file and goes stale when it
	// changes. A mapping with no designator column, or a file without that column, is an error.
	Bom(ctx context.Context, uri mounts.URI, mapping *configpb.BomMapping) ([]*ir.BomLine, error)
	// BoardProject applies the project of the KiCad board at uri to d, as
	// formats.Loader.AnnotateFromBoardProject does (agni issue 1107). A host reads the project through
	// service.LoaderIn, so a kept read records it. A board in another format, or one with no project,
	// leaves d unchanged and is not an error.
	BoardProject(ctx context.Context, d *ir.Design, uri mounts.URI) error
	// Board returns the physical board sidecar (WS1-006) for formats that carry one
	// (.kicad_pcb, IPC-2581 .xml/.cvg). nil with a nil error means the format has none. That is
	// normal, as with Expectations, and the design then lists no board sheet.
	Board(ctx context.Context, uri mounts.URI) (*geom.BoardGeometry, error)
	// DesignHash returns the design's identity, "sha256:<hex>" over every file in the folder that holds
	// its entry (fshost.FileSetHash, agni issue 1498). A verdict link is checked
	// against this revision identity (agni issue 392). The review service's port and `agni check
	// --url-base` use this same method, so both sides of the link compare values from one
	// implementation.
	//
	// THE CALLER PASSES A RESOLVED TIER, never the request. A design has three spellings, the
	// folder, the entry and a declared companion, and all three analyse the same bytes. So the
	// identity is the NETLIST tier that `TierURIs` returned (C32). Hashing the request gives a
	// companion the companion's digest and a folder no hash at all, so one spelling reports a wrong
	// revision and another reports none.
	//
	// An error means this server could not hash the file, and GetSummary then reports an empty
	// content_hash. That is a THIRD state, distinct from a match and a mismatch. The response's doc
	// comment binds the consumer to keep it distinct.
	DesignHash(ctx context.Context, uri mounts.URI) (string, error)
}

// boardSheetID is the synthetic sheet id the board renders under (WS7-034). It is a sheet,
// so navigation, deep links, the sheet overview, and the highlight RPCs apply unchanged. The id
// is non-numeric because a numeric selector reads as a positional index.
const boardSheetID = "board"

// boardFor loads the board sidecar for a sheet request, classifying "this file has no
// board" as not-found (the caller asked for a sheet that does not exist).
//
// It reads the board at the design's resolved board tier. GetSummary looked there when it listed
// the sheet (C32). Reading at the request URI refused the Board sheet of every design named
// by its folder or its netlist entry, since neither is the board (agni issue 865).
//
// A net the board names differently from the schematic, with the same pins, comes back under the
// schematic's name (viewRenames, agni issue 1590). So every drawing of the board, its picks and its
// highlights join that net to the schematic by name, as they join every other net.
func (s *DesignViewService) boardFor(ctx context.Context, snap Snap) (*geom.BoardGeometry, error) {
	loader := LoaderOr(snap, s.loader)
	b, _, err := readOnlyBoard(ctx, loader, snap.BoardRead())
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	if b == nil {
		return nil, fmt.Errorf("%w: no board geometry for this file", ErrNotFound)
	}
	return render.RenameBoardNets(b, viewRenames(ctx, loader, snap, b)), nil
}

// rawBoardFor is boardFor's board as its file reads, with no schematic name in it (agni issue 2048).
// packedBoardRead packs it, and packedBoardKeys joins its keys with the schematic.
func (s *DesignViewService) rawBoardFor(ctx context.Context, snap Snap) (*geom.BoardGeometry, error) {
	b, _, err := readOnlyBoard(ctx, LoaderOr(snap, s.loader), snap.BoardRead())
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	if b == nil {
		return nil, fmt.Errorf("%w: no board geometry for this file", ErrNotFound)
	}
	return b, nil
}

// styleOrDefault is the service's theme, falling back so a service constructed without one
// still renders.
func (s *DesignViewService) styleOrDefault() render.Style {
	if s.style == (render.Style{}) {
		return render.DefaultStyle
	}
	return s.style
}

// An adapter reports these native-render gate failures, so a transport maps them without importing
// the cmd tool cache. NoTool maps to unimplemented, and NotEnabled and NotFound map to failed
// precondition.
var (
	ErrNativeNoTool     = errors.New("no native renderer for this format")
	ErrNativeNotEnabled = errors.New("native renderer not enabled")
	ErrNativeNotFound   = errors.New("native renderer tool not found")
)

// NativeRenderer renders a page with the format's own golden tool (a shell-out platform effect).
// Available reports whether NATIVE can be offered for a file; Render returns the page's SVG or one
// of the ErrNative* gate errors.
type NativeRenderer interface {
	Available(uri mounts.URI) bool
	Render(ctx context.Context, uri mounts.URI, page int) (string, error)
}

// DesignViewService loads and renders one design over injected ports (CONSTRAINTS C13). It
// resolves a design's IR/geometry via a Loader, renders golden pages via a NativeRenderer,
// and does the pure select/pack/label itself. It performs no file I/O and knows no transport.
// Rule checks are the separate CheckService (checks.go).
type DesignViewService struct {
	// specs is the server's own datasheet corpus, --params or --params-url, which a design's project
	// params layer over (corpusOf). The board's class layer reads it (agni issue 2501).
	specs  param.ParamProvider
	loader Loader
	native NativeRenderer
	// style is the render palette/font applied to both the SVG and packed (WebGL) output. The zero
	// value renders with render.DefaultStyle.
	style render.Style
	// projects resolves a design to its project (see ProjectResolver). Nil means every design reads
	// under the engine defaults. A render needs it because a project's symbol library decides whether
	// a placement resolves, and an unresolved symbol keeps its ref-des while losing its pins, so the
	// read is missing connections rather than just artwork (agni issue 347).
	projects *ProjectResolver
	// meshes keeps GetBoardMeshes' fitted sets, so the pages of one request read the models once.
	meshes meshCache
	// layerKeys remembers which snapshot each layers_key GetBoardCatalog handed out came from, so
	// GetBoardLayers finds the layers by the key alone (agni issue 2044).
	layerKeys keyRegistry
	// parts keeps the parts GetParts lists (agni issue 2196). Nil keeps them in a
	// blobs.Memory, made on first use.
	parts     PartStore
	partsOnce sync.Once
	// partTokenKey signs the tokens GetParts hands out, good for partTokenTTL (see
	// WithPartTokens). Empty hands out none.
	partTokenKey []byte
	partTokenTTL time.Duration
	// fromParts answers the board rpcs from parts (see ServeFromParts).
	fromParts bool
	// noBuild answers only from parts already made (see BuildsNoParts).
	noBuild bool
	// manifests and stored find a stored design's prepared catalog by its manifest (see
	// WithManifests).
	manifests ManifestStore
	stored    func(ctx context.Context, name string) (*webapi.Design, []*webapi.Artifact, error)
	// copies writes the parts' brotli copies (see WithCompressStage). Nil makes a stage of one
	// worker on first use.
	copies *compress.Stage
	// copyEncoding names the encoder on copies that writes the parts' copies.
	copyEncoding string
	copiesOnce   sync.Once
}

// NewDesignViewService returns a DesignViewService backed by the given ports and render style. A nil
// projects resolver means this deployment resolves no projects.
func NewDesignViewService(loader Loader, native NativeRenderer, style render.Style, projects *ProjectResolver) *DesignViewService {
	projects = orEmptyResolver(projects)
	return &DesignViewService{loader: loader, native: native, style: style, projects: projects}
}

// ClassifyLoadErr keeps an already-classified loader error (unknown mount, containment, a private
// source the caller can't read, a source that didn't answer, a read past the design budget) and wraps
// anything else, such as a resolve or parse failure, as an invalid argument. It is exported for the datasheet service, which
// lives in another module (agni issue 744), so its errors map to the same sentinels.
func ClassifyLoadErr(err error) error {
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalidPath) || errors.Is(err, ErrPermissionDenied) || errors.Is(err, ErrUnavailable) || errors.Is(err, ErrResourceExhausted) {
		return err
	}
	return fmt.Errorf("%w: %s", ErrInvalidArgument, err)
}

// availableLayouts lists the layouts a file can render. "faithful" comes first when the file carries
// ingested geometry, then each auto-layout strategy when it has a netlist IR. The list derives from
// the extension.
func availableLayouts(path string) []string {
	var out []string
	if formats.HasFaithful(path) {
		out = append(out, faithfulLayout)
	}
	if formats.HasNetlist(path) {
		for _, s := range graph.Strategies() {
			out = append(out, s.Name)
		}
	}
	return out
}

// drawingNote says why a file's sheets are a computed layout and which file would draw them, or ""
// when the file carries its own drawing. The viewer hides its layout picker, so this sentence is how
// a reader learns that the sheet is agni's layout rather than the designer's.
func drawingNote(file string) string {
	if formats.HasFaithful(file) {
		return ""
	}
	name := path.Base(file)
	if by := formats.DrawnByExts(file); len(by) > 0 {
		return fmt.Sprintf("agni laid these sheets out itself, because %s holds no schematic drawing. Open the design's %s, or name it as a companion in design.yaml, to see the sheets as they were drawn.", name, orList(by))
	}
	return fmt.Sprintf("agni laid these sheets out itself, because %s holds no schematic drawing. agni reads drawn sheets from a %s file, and a design.yaml can name one beside it as a companion.", name, orList(formats.DrawingExts()))
}

// orList joins items as "a", "a or b", or "a, b or c".
func orList(items []string) string {
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " or " + items[len(items)-1]
}

// layoutForFile picks the effective layout. That is the requested one if the file has it, else the
// default. The default is faithful when the file carries geometry, and otherwise the default
// auto-layout.
func layoutForFile(path, requested string) string {
	if requested != "" {
		for _, l := range availableLayouts(path) {
			if l == requested {
				return requested
			}
		}
	}
	if formats.HasFaithful(path) {
		return faithfulLayout
	}
	return graph.DefaultStrategy
}

// GetSummary answers what a snapshot's design is. With no read_mask it returns the summary the viewer opens
// with, unchanged, holding counts, sheets, layout and content hash. With a mask it returns exactly
// the paths named, and those may include the design's IR (agni issue 836). `design` asks for all of
// it, `design.nets` or `design.components.mpn` for parts, and `*` for everything. A mask entirely
// under `design` skips the drawing and reads the netlist alone. nets and ref_des narrow which
// entities the IR carries.
func (s *DesignViewService) GetSummary(ctx context.Context, req *webapi.GetSummaryRequest) (*webapi.GetSummaryResponse, error) {
	paths := req.GetReadMask().GetPaths()
	if len(paths) == 0 {
		return s.designSummary(ctx, req)
	}
	tree, err := parseMask((&webapi.GetSummaryResponse{}).ProtoReflect().Descriptor(), paths)
	if err != nil {
		return nil, err
	}
	resp := &webapi.GetSummaryResponse{}
	if !onlyUnder(tree, "design") {
		if resp, err = s.designSummary(ctx, req); err != nil {
			return nil, err
		}
	}
	_, all := tree["*"]
	if _, want := tree["design"]; want || all {
		if resp.Design, err = s.designIR(ctx, req); err != nil {
			return nil, err
		}
	}
	prune(resp.ProtoReflect(), tree)
	return resp, nil
}

// designIR is the design's netlist tier read as every analysis reads it, narrowed to the requested
// nets and components. It is a copy, because the loader may hand the same message to later reads.
func (s *DesignViewService) designIR(ctx context.Context, req *webapi.GetSummaryRequest) (*ir.Design, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	d, err := LoaderOr(snap, s.loader).Design(ctx, snap.Netlist, snap.Overlay.ReadOptions()...)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	d = proto.Clone(d).(*ir.Design)
	d.Nets = keepNamed(d.GetNets(), req.GetNets(), (*ir.Net).GetName)
	d.Components = keepNamed(d.GetComponents(), req.GetRefDes(), (*ir.Component).GetRefDes)
	return d, nil
}

// designSummary loads a file, resolves its geometry, and returns the design summary plus the drawable
// sheets. Netlist formats also carry IR counts. A geometry-only .eds does not, so its name comes
// from the geometry's design ref and its counts are zero.
func (s *DesignViewService) designSummary(ctx context.Context, req *webapi.GetSummaryRequest) (*webapi.GetSummaryResponse, error) {
	// The snapshot's tiers decide which artifact each question reads, so a netlist entry whose
	// schematic lives in a declared companion renders that companion's sheets rather than falling
	// back to an auto-layout (agni issue 656). Every layout question below asks the GEOMETRY tier and
	// every netlist question asks the netlist tier.
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	u, gu, nu, bu := snap.Design, snap.Geometry, snap.Netlist, snap.BoardRead()
	layout := layoutForFile(gu.Path, req.GetLayout())
	opts := snap.Overlay.ReadOptions()
	resp := &webapi.GetSummaryResponse{NativeAvailable: s.native != nil && s.native.Available(u)}
	// A board-only design lists its board alone, so it lays nothing out (agni issue 1466). It has no
	// layout to offer, and no drawing note, since the board is the drawing.
	// The drawing's summary comes from its sheet parts when the service serves from parts, so a
	// viewer's open does not bring back a drawing the parts replaced (agni issue 2240).
	var drawn *drawingSummary
	if !snap.BoardOnly() {
		var err error
		if drawn, err = s.drawingSummary(ctx, snap, layout, opts); err != nil {
			return nil, err
		}
		resp.Layout = layout
		resp.AvailableLayouts = availableLayouts(gu.Path)
		// Taken straight off the geometry, which computed it with the renderer's own resolution. A
		// render that lost its symbols still draws every ref des and wire, so without this the
		// viewer has no way to tell a complete sheet from a bodyless one (agni issue 354).
		resp.Undrawn = drawn.undrawn
		resp.DrawingNote = drawingNote(gu.Path)
		resp.BackAnnotatedNote = report.BackAnnotatedNote(path.Base(gu.Path), drawn.backAnnotated)
	}
	// A hash failure is not a read failure. ContentHash goes empty and the rest of the response is
	// still sent. DesignRef.content_hash documents this case for a producer that did not hash. So
	// only link verification is lost, not the design.
	//
	// Hash the NETLIST tier, not the request, since every spelling of one design opens the same bytes
	// (C32). Hashing the request would give a companion ref its own digest, and the viewer would report
	// a stale link against a design that is in sync.
	if h, err := LoaderOr(snap, s.loader).DesignHash(ctx, nu); err == nil {
		resp.ContentHash = h
	}
	if drawn != nil {
		resp.Sheets = append(resp.Sheets, drawn.sheets...)
	}
	// A file with a board sidecar lists the physical board as one more sheet, after the drawable
	// ones, regardless of the layout axis, since the board is faithful by nature. Listing it reads
	// no copper. The format of the board tier's artifact decides whether the sheet is listed, and
	// the board is read when its sheet is asked for. Reading it here parsed the Jetson baseboard's
	// 85 MB board on every open, and in the browser that held the first sheet and the rule catalog
	// back by about 30 seconds (agni issue 943).
	if formats.HasBoard(bu.Path) {
		resp.Sheets = append(resp.Sheets, &webapi.SheetRef{Id: boardSheetID, Name: "Board"})
	}
	if layout == faithfulLayout && drawn != nil {
		resp.Name = drawn.designRef
	}
	// A declared companion makes the netlist tier a different artifact from the geometry tier.
	// WHENEVER the two differ, the netlist tier is read for the counts. Sheets then come from the
	// schematic export, and counts (3980 components on one board) from the netlist beside it.
	//
	// A faithful file that IS its own netlist tier reports counts unless its format nets what the
	// drawing draws (formats.DrawnNetlist). An EDIF schematic export does, counting per-sheet
	// segments that nothing joins, so the same board reads 5219 components and 4572 nets off its
	// .eds against 3980 and 1617 off its netlist. A KiCad schematic is its design's netlist, and
	// until agni issue 1342 it reported no counts either, so `agni trial` read every KiCad design
	// as empty.
	var netlist *ir.Design
	if layout != faithfulLayout || nu.String() != gu.String() || !formats.DrawnNetlist(nu.Path) {
		if d, err := LoaderOr(snap, s.loader).Design(ctx, nu, opts...); err == nil {
			netlist = d
			if resp.Name == "" {
				resp.Name = d.GetName()
			}
			resp.SourceFormat = d.GetSourceFormat()
			resp.ComponentCount = num.Int32(len(d.GetComponents()))
			resp.NetCount = num.Int32(len(d.GetNets()))
			resp.UnexpandedHierarchy = d.GetInputDiagnostics().GetUnexpandedHierarchy()
			// The viewer's strip shows this sentence as sent, so the page and the CLI say it in one
			// wording (agni issue 717).
			resp.HierarchyNote = report.HierarchyNote(nu.Path, resp.UnexpandedHierarchy)
			resp.FlattenReadsMore = report.FlattenReadsMore(resp.UnexpandedHierarchy)
		}
	}
	// The placements no datasheet entry can join to (agni issue 2503). A drawn KiCad schematic skips
	// the read above, so its netlist is read here, through the loader every analysis shares.
	if netlist == nil && nu.Path != "" && formats.DrawnNetlist(nu.Path) {
		netlist, _ = LoaderOr(snap, s.loader).Design(ctx, nu, opts...)
	}
	if netlist != nil {
		resp.UnnumberedParts = check.Unnumbered(netlist)
	}
	return resp, nil
}

// GetLayoutReport explains how an auto-layout would draw each component under the requested symbol
// source. A resolve error (unknown mount / escaping path) is returned. A file with no netlist has
// nothing to classify, so it gets an empty report rather than an error.
func (s *DesignViewService) GetLayoutReport(ctx context.Context, req *webapi.GetLayoutReportRequest) (*webapi.GetLayoutReportResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	faithful := req.GetSymbols() == webapi.SymbolSource_SYMBOL_SOURCE_FAITHFUL
	opts := snap.Overlay.ReadOptions()
	// The report explains a drawing, so it reads the GEOMETRY tier, as the CLI's render --report does.
	// Passing the design's name through read a design folder as no netlist at all (agni issue 736).
	gu := snap.Geometry
	rep, err := LoaderOr(snap, s.loader).Report(ctx, gu, faithful, opts...)
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalidPath) {
			return nil, err
		}
		// A build failure (e.g. no netlist to classify) yields an empty report, not an error.
		return &webapi.GetLayoutReportResponse{Report: &webapi.ConversionReport{}}, nil
	}
	return &webapi.GetLayoutReportResponse{Report: reportToProto(rep)}, nil
}

// reportToProto converts the engine's conversion report to the wire message.
func reportToProto(r *graph.ConversionReport) *webapi.ConversionReport {
	out := &webapi.ConversionReport{}
	for _, c := range r.Components {
		out.Components = append(out.Components, &webapi.ComponentReport{
			RefDes:      c.RefDes,
			Symbol:      c.Symbol,
			DeviceClass: c.Class,
			Cell:        c.Cell,
			Kind:        c.Kind,
			Label:       c.Label(),
		})
	}
	return out
}

// ReportFromProto is reportToProto's inverse. It gives the pair the deep-equality round-trip guard
// C26 asks of a hand-written twin, and lets `agni render --report --report-format json` emit the
// same message GetLayoutReport returns (#632).
func ReportFromProto(p *webapi.ConversionReport) *graph.ConversionReport {
	out := &graph.ConversionReport{}
	for _, c := range p.GetComponents() {
		out.Components = append(out.Components, graph.ComponentReport{
			RefDes: c.GetRefDes(),
			Symbol: c.GetSymbol(),
			Class:  c.GetDeviceClass(),
			Cell:   c.GetCell(),
			Kind:   c.GetKind(),
		})
	}
	return out
}

// ReportProto is reportToProto exported, for a caller outside this package that holds the engine's
// report and wants the wire form (the CLI's --report-format json).
func ReportProto(r *graph.ConversionReport) *webapi.ConversionReport { return reportToProto(r) }

// GetSheet resolves the file's geometry, selects one sheet, and renders it in the requested format.
// A sheet is selected by id, name, or 0-based index, and an empty selector picks the first. PACKED,
// the default, is tier-2 geometry for the WebGL viewer. SVG is the render.SheetSVG reference. NATIVE
// uses the format's own tool. A bad selector classifies as ErrNotFound. An unexpected native-render
// failure past the ErrNative* gates classifies as ErrInternal.
func (s *DesignViewService) GetSheet(ctx context.Context, req *webapi.GetSheetRequest) (*webapi.GetSheetResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	u := snap.Design
	// The synthetic board sheet renders from the board sidecar, not the schematic geometry. SVG
	// comes from BoardSVG. PACKED and UNSPECIFIED come from PackBoard, the WS7-035 tier. Its
	// envelope matches the schematic pack, so the canvas draws it with one extra draw mode.
	// NATIVE has no board pages and answers with the SVG document.
	if req.GetSheet() == boardSheetID {
		if req.GetLayersOnly() {
			return s.packedBoardRows(ctx, snap)
		}
		if f := req.GetFormat(); f != webapi.SheetFormat_SHEET_FORMAT_SVG && f != webapi.SheetFormat_SHEET_FORMAT_NATIVE {
			if first := req.GetFirstLayers(); first != nil {
				return s.packedBoardFirst(ctx, snap, first)
			}
			if len(req.GetLayers()) == 0 {
				return s.packedBoard(ctx, snap)
			}
			// A client that names layers asked for the rows already, through layers_only, so the
			// answer carries the chunks alone (agni issue 2010).
			chunks, err := s.packedBoardLayers(ctx, snap, req.GetLayers())
			if err != nil {
				return nil, err
			}
			return &webapi.GetSheetResponse{LayerSheets: chunks}, nil
		}
		b, err := s.boardFor(ctx, snap)
		if err != nil {
			return nil, err
		}
		classes, err := s.boardPartClasses(ctx, snap)
		if err != nil {
			return nil, err
		}
		return &webapi.GetSheetResponse{
			// The served viewer picks on the board as on a sheet, so the board carries the same keys
			// (render.Style.PickTargets).
			Content:     &webapi.GetSheetResponse_Svg{Svg: render.BoardSVG(b, render.WithStyle(s.styleOrDefault()), render.WithPickTargets(), s.boardNetIDs(ctx, snap))},
			BoardLayers: render.BoardLayers(b, render.WithStyle(s.styleOrDefault())),
			BoardStack:  render.BoardStack(b, render.WithStyle(s.styleOrDefault()), classes),
		}, nil
	}
	// Native renders the tool's own faithful pages, so its sheet selection comes from the faithful
	// geometry regardless of the requested layout. Other formats honor the request.
	requested := req.GetLayout()
	if req.GetFormat() == webapi.SheetFormat_SHEET_FORMAT_NATIVE {
		requested = faithfulLayout
	}
	faithful := req.GetSymbols() == webapi.SymbolSource_SYMBOL_SOURCE_FAITHFUL
	if f := req.GetFormat(); s.fromParts && f != webapi.SheetFormat_SHEET_FORMAT_SVG && f != webapi.SheetFormat_SHEET_FORMAT_NATIVE {
		// A packed sheet is its part, so the drawing need not be kept (agni issue 2240).
		return s.packedSheetFromParts(ctx, snap, sheetVariant(layoutForFile(snap.Geometry.Path, requested), faithful), req.GetSheet())
	}
	opts := snap.Overlay.ReadOptions()
	// Read the geometry tier, so a sheet request against a netlist entry renders the schematic
	// companion the design declares rather than an auto-layout of the netlist (agni issue 656).
	gu := snap.Geometry
	g, err := readOnlyGeometry(ctx, LoaderOr(snap, s.loader), gu, layoutForFile(gu.Path, requested), faithful, opts...)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	sel := req.GetSheet()
	if sel == "" {
		sel = "0"
	}
	sheet, err := render.PickSheet(g, sel)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, err)
	}

	style := s.style
	if style == (render.Style{}) {
		style = render.DefaultStyle // a service constructed without a theme still renders
	}
	resp := &webapi.GetSheetResponse{}
	if req.GetFormat() != webapi.SheetFormat_SHEET_FORMAT_NATIVE {
		// NATIVE finds the sheet's page by its place in g, so only the drawn formats take the copy.
		sheet = s.withWireNetIDs(ctx, snap, g, sheet)
	}
	switch req.GetFormat() {
	case webapi.SheetFormat_SHEET_FORMAT_SVG:
		// Only the served viewer PICKS, so only it asks for per-pin pick targets.
		// `agni render` writing a file and a report embedding a sheet skip them, since each would carry
		// an invisible element per pin for an interaction that never happens there
		// (render.Style.PickTargets).
		resp.Content = &webapi.GetSheetResponse_Svg{Svg: render.SheetSVG(g, sheet, render.WithStyle(style), render.WithPickTargets())}
	case webapi.SheetFormat_SHEET_FORMAT_NATIVE:
		svg, err := s.native.Render(ctx, u, render.SheetIndex(g, sheet)+1)
		if err != nil {
			if errors.Is(err, ErrNativeNoTool) || errors.Is(err, ErrNativeNotEnabled) || errors.Is(err, ErrNativeNotFound) {
				return nil, err
			}
			return nil, fmt.Errorf("%w: %s", ErrInternal, err)
		}
		resp.Content = &webapi.GetSheetResponse_Svg{Svg: svg}
	default: // UNSPECIFIED or PACKED
		resp.Content = &webapi.GetSheetResponse_Packed{Packed: render.PackSheet(g, sheet, render.WithStyle(style))}
	}
	return resp, nil
}

// HighlightSheet resolves highlight specs against one rendered sheet and returns the drawable
// overlay layer, apart from the base render. PACKED yields primitive-index groups that join the
// GetSheet PackedSheet by index. SVG yields a transparent overlay document framed exactly like the
// GetSheet SVG. The sheet/layout/symbols selection mirrors GetSheet, so the overlay describes the
// same geometry as the base render under it. NATIVE is a golden shell-out with no overlay concept,
// so it classifies as ErrInvalidArgument.
func (s *DesignViewService) HighlightSheet(ctx context.Context, req *webapi.HighlightSheetRequest) (*webapi.HighlightSheetResponse, error) {
	ctx, snap, err := s.projects.Snapshot(ctx, req.GetSnapshot())
	if err != nil {
		return nil, err
	}
	if req.GetFormat() == webapi.SheetFormat_SHEET_FORMAT_NATIVE {
		return nil, fmt.Errorf("%w: no highlight overlay for the NATIVE format", ErrInvalidArgument)
	}
	// The board sheet's overlay comes from the board join (net -> copper, ref_des -> pads), as a
	// transparent SVG framed exactly like the BoardSVG base or as primitive-index groups over the
	// SAME PackBoard primitive table that the PACKED GetSheet returned.
	if req.GetSheet() == boardSheetID {
		if req.GetFormat() == webapi.SheetFormat_SHEET_FORMAT_SVG {
			b, err := s.boardFor(ctx, snap)
			if err != nil {
				return nil, err
			}
			return &webapi.HighlightSheetResponse{
				Content: &webapi.HighlightSheetResponse_Svg{Svg: render.HighlightBoardSVG(b, req.GetSpecs(), s.boardNetIDs(ctx, snap))},
			}, nil
		}
		// The packed answer resolves against the kept packed board, or the kept chunks, rather than
		// packing the board again for every highlight (agni issue 2010).
		if len(req.GetLayers()) > 0 {
			chunks, err := s.packedBoardLayers(ctx, snap, req.GetLayers())
			if err != nil {
				return nil, err
			}
			out := &webapi.HighlightSheetResponse{}
			for _, c := range chunks {
				out.LayerHighlights = append(out.LayerHighlights, render.HighlightPacked(c, req.GetSpecs()))
			}
			return out, nil
		}
		whole, err := s.packedBoard(ctx, snap)
		if err != nil {
			return nil, err
		}
		return &webapi.HighlightSheetResponse{
			Content: &webapi.HighlightSheetResponse_Packed{Packed: render.HighlightPacked(whole.GetPacked(), req.GetSpecs())},
		}, nil
	}
	faithful := req.GetSymbols() == webapi.SymbolSource_SYMBOL_SOURCE_FAITHFUL
	if s.fromParts && req.GetFormat() != webapi.SheetFormat_SHEET_FORMAT_SVG {
		// A packed highlight reads the sheet's part alone, so the drawing need not be kept (agni issue
		// 2334).
		return s.packedHighlightFromParts(ctx, snap, sheetVariant(layoutForFile(snap.Geometry.Path, req.GetLayout()), faithful), req.GetSheet(), req.GetSpecs())
	}
	opts := snap.Overlay.ReadOptions()
	// Same tier as GetSheet's, so a highlight is drawn against the artifact the sheet came from.
	hu := snap.Geometry
	g, err := readOnlyGeometry(ctx, LoaderOr(snap, s.loader), hu, layoutForFile(hu.Path, req.GetLayout()), faithful, opts...)
	if err != nil {
		return nil, ClassifyLoadErr(err)
	}
	sel := req.GetSheet()
	if sel == "" {
		sel = "0"
	}
	sheet, err := render.PickSheet(g, sel)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrNotFound, err)
	}

	// A name-only canvas has its wires keyed by id here as GetSheet keys them, so a highlight joins
	// the packed keys the page holds. A net whose name another net shares keeps its name join.
	specs := req.GetSpecs()
	if nameOnlyCanvas(g) {
		names := s.readNetNames(ctx, snap)
		sheet = stampWireNetIDs(g, sheet, names)
		specs = sharedNameSpecs(names, sheet, specs)
	}

	resp := &webapi.HighlightSheetResponse{}
	if req.GetFormat() == webapi.SheetFormat_SHEET_FORMAT_SVG {
		resp.Content = &webapi.HighlightSheetResponse_Svg{Svg: render.HighlightSVG(g, sheet, specs)}
	} else { // UNSPECIFIED or PACKED
		// Style does not affect packing indices/keys, so the default-style pack joins the
		// styled GetSheet pack exactly (same primitive table).
		packed := render.PackSheet(g, sheet)
		resp.Content = &webapi.HighlightSheetResponse_Packed{Packed: render.HighlightPacked(packed, specs)}
	}
	return resp, nil
}

// nameOnlyCanvas reports whether a geometry names its wires by net but carries no per-instance
// net_id, as a faithful .eds companion does. Such a sheet takes its ids from withWireNetIDs.
func nameOnlyCanvas(g *geom.SchematicGeometry) bool {
	named := false
	for _, sh := range g.GetSheets() {
		for _, w := range sh.GetWires() {
			if w.GetNetId() != "" {
				return false // an id-capable canvas, where id-join works
			}
			if w.GetNet() != "" {
				named = true
			}
		}
	}
	return named
}

// ParseArtifactURI parses a request's artifact URI, classifying a malformed one for the transport.
// Every rpc naming an artifact goes through here, and a parsed URI cannot name a location outside
// its mount, so containment is a property of the type and the adapters below the ports do not
// re-check it (#179 replaced 26 separate containment checks). Exported for the same reason as
// ClassifyLoadErr.
func ParseArtifactURI(s string) (mounts.URI, error) {
	u, err := mounts.ParseURI(s)
	if err != nil {
		return mounts.URI{}, fmt.Errorf("%w: %s", ErrInvalidArgument, err)
	}
	return u, nil
}

// optionalArtifactURI is ParseArtifactURI for a field whose absence is legal, such as a board export
// a design may not have. An empty string yields the zero URI and no error. Anything else must still
// parse, so a typo is not silently read as "not supplied".
func optionalArtifactURI(s string) (mounts.URI, error) {
	if s == "" {
		return mounts.URI{}, nil
	}
	return ParseArtifactURI(s)
}

// AttachBoardProject applies the design's declared KiCad board companion's project to d, when the
// read options name one (agni issue 1107). Every host's design read calls it after the configuration
// passes, the caching loader inside its derive, so the parse stays free of configuration and the
// project is among what the kept read touched.
func AttachBoardProject(ctx context.Context, ld Loader, d *ir.Design, opts ...ReadOption) error {
	o := ReadOpts(opts...)
	if o.BoardProject.IsZero() || d == nil {
		return nil
	}
	if err := ld.BoardProject(ctx, d, o.BoardProject); err != nil {
		return fmt.Errorf("the design's board project %s: %w", o.BoardProject, err)
	}
	return nil
}

// AttachBom fills d's BOM tier from the read options' bill of materials, when they name one (agni
// issue 373). Every host's design read calls it after the configuration passes, the caching loader
// inside its derive so the BOM file is among what the kept read touched. It replaces whatever BOM
// the reader found, since a declared BOM is the team's own. Only IPC-2581 carries one in the file.
// It also stamps the parts the design's libraries approve, with or without a BOM (agni issue 2503).
func AttachBom(ctx context.Context, ld Loader, d *ir.Design, opts ...ReadOption) error {
	o := ReadOpts(opts...)
	if d != nil && len(o.ApprovedParts) > 0 {
		d.ApprovedParts = o.ApprovedParts
	}
	if o.Bom == nil || d == nil {
		return nil
	}
	lines, err := ld.Bom(ctx, o.Bom.URI, o.Bom.Mapping)
	if err != nil {
		if o.Bom.MappingFrom != "" {
			return fmt.Errorf("the design's bom %s, read under %s's bom mapping: %w", o.Bom.URI, o.Bom.MappingFrom, err)
		}
		return fmt.Errorf("the design's bom %s: %w", o.Bom.URI, err)
	}
	d.Bom = lines
	// The read now carries a BOM, so the bom-* rules can run (check.CapBom).
	if d.InputDiagnostics == nil {
		d.InputDiagnostics = &ir.InputDiagnostics{}
	}
	if !slices.Contains(d.InputDiagnostics.Supplied, "bom") {
		d.InputDiagnostics.Supplied = append(d.InputDiagnostics.Supplied, "bom")
	}
	return nil
}
