import type { Reach } from "./tracepick.js";
import type { LayerHost } from "./layerpopover.js";
import { partsFetch, snapshots } from "./api.js";
import { pageReadsParts, partsFeatures, partsHalves, type PartsSource } from "./boardparts.js";
import { SheetParts } from "./sheetparts.js";
import type { SnapshotSource } from "./snapshots.js";
import type { Busy } from "./busy.js";
import { Code, ConnectError, type Client } from "@connectrpc/connect";
import { textPosition } from "@panyam/agni-client";
import { emptyProject, type ProjectState, type ProjectBarView } from "./project.js";
import { artifactUri, uriPath } from "@agni/web-shared/uri.js";
import { DesignViewService, SheetFormat, SymbolSource, type SheetRef, type ConversionReport, type GetBoardFeaturesResponse } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { CheckService, CheckReportFormat, CheckDesignResponseSchema, type CheckDesignResponse } from "@panyam/agni-client/gen/agni/v1/webapi/checks_pb";
import { FindingSchema, type Finding } from "@panyam/agni-client/gen/agni/v1/checks/checks_pb";
import { BROWSER_MOUNT } from "./wasm/drop.js";
import { QueryService, type QuerySet, type RunQueryResponse } from "@panyam/agni-client/gen/agni/v1/webapi/query_pb";
import type { TableAnswer } from "./tables.js";
import { ReviewService, type Review } from "@panyam/agni-client/gen/agni/v1/webapi/review_pb";
import type { MessageInitShape } from "@bufbuild/protobuf";
import { MarkService, MarkReading, MarkStatus, type Mark, type MarkSchema } from "@panyam/agni-client/gen/agni/v1/webapi/marks_pb";
import { markArrival, markNote, withLinks, type MarkNote } from "./marklink.js";
import { ACK_LIST, anchorOf, listLabel, listsOf, markRow, sortMarks, type MarkRow, type MarksView } from "./marks.js";
import { csvFilename, importNote, listNameOf, matchMark, readMarksCsv, sortImport, writeMarksCsv, type CsvRow, type MarkNames } from "./markscsv.js";
import { ProjectService } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import type { ResolveDesignResponse } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { OverlayConfigSchema, type OverlayConfig } from "@panyam/agni-client/gen/agni/v1/webapi/config_pb";
import { type NamingConvention } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import { WorkspaceService } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import type { PackedSheet } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import type { SheetsView } from "./sheets.js";
import type { ControlsView } from "./controls.js";
import type { BoardLayerRow, BoardStackView, PayloadStats } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { type BoardSide, type EveryLayerSetting, type LayerPreset, type LayerStore, openHidden, presetHidden, sideRows, soloHidden, toggled } from "./boardlayers.js";
import type { LayerColours } from "./layercolours.js";
import { OTHER_CHUNK, boardOrigin, everyChunk, mergeBoardChunks, shownChunks, type Origin } from "./boardchunks.js";
import { joinStack } from "./boardstack.js";
import { featureSet, type FeatureSet } from "./measurefeatures.js";
import { boardParts, type BoardPart } from "./footprint.js";
import { type SubjectRef, type ViewerLocation, againstTarget, bindsFromLink, emptyLocation, subjectFromParam, subjectParam } from "./router.js";
import { DocumentStore, messageOf } from "./document.js";
import { type AckView, type FindingItem, type FindingsState, type FindingsView, type SheetBadge, type VerdictItem, subjectsToSpecs, findingSpec, entitySpecs, focusStack, selectionFromFinding, contextFromWire, outcomeWord, verdictProofStack, verdictFigures } from "./findings.js";
import { sheetTiles, type OverviewView } from "./sheetoverview.js";
import { reconcile, expectationSpecs, expectationCaption, type RuleExpectationItem, type ExpectationRow, type ExpectationCaption } from "./expectations.js";
import { undrawnNote, type UndrawnNote } from "./undrawn.js";
import { staleLinkNote, type StaleLinkNote } from "./stalelink.js";
import { hierarchyNote, type HierarchyNote } from "./hierarchy.js";
import { drawingNote } from "./drawingnote.js";
import { type RuleItem, type RulesView, defaultSelection } from "./rules.js";
import { type Selection, selectionFromCell } from "./selection.js";
import { withFocusShape, type FocusStyle, type HighlightSpec } from "./highlights.js";
import { chooseSheet } from "./sheetfollow.js";
import { type Bindings, type QueryResult, type QueryView, type RelationEntryItem, type WitnessItem, type WitnessValue, LocateReason, emptyResult, errorResult, reasonMessage, relationEntryItem, resultFromResponse, wireBinding } from "./query.js";
import { type CoverageView, coverageFromResponse, emptyCoverage } from "./coverage.js";
import { type WalkRequest, type WalkView, emptyWalk, errorWalk, goalRevealSpecs, goalSheet, loadingWalk, splitStart, walkFromResponse, walkSheet, walkSpecs, walkStartMarks } from "./walk.js";
import { type TraceView, errorTrace, loadingTrace, parseEndpoint, splitTraceParam, traceFromResponse, traceSubjects , traceSheet} from "./trace.js";
import { type PartsView, partsFromResponse, emptyParts } from "./parts.js";
import { create } from "@bufbuild/protobuf";
import { EDITED_REF, type ConventionBarView } from "./conventions.js";
import type { EmitViewerEvent } from "./viewerevents.js";
import { pageMeter } from "./bytemeter.js";
import { OpenPhases, downloadLabel } from "./openphases.js";
import { RENDER_BUSY_DELAY_MS, nextPaint } from "./busy.js";
import {
  type ChecklistOption,
  type ReviewState,
  type ReviewView,
  checklistOptions,
  projectChecklistOptions,
  emptyReview,
  findingKey,
  reviewFromWire,
  selectedRun,
} from "./review.js";

// NO_LONGER_HOLDS is what a review finding's derivation says when the open design gives its subject
// no row (agni issue 1166).
// MARK_BATCH is how many rows of an imported CSV go in one BatchCreateMarks, under the server's
// 1,000 a batch (agni issue 2720).
const MARK_BATCH = 500;
const NO_LONGER_HOLDS = "This finding no longer holds on the design as it is open now, so there is no derivation to show.";

type DesignClient = Client<typeof DesignViewService>;
type CheckClient = Client<typeof CheckService>;
type QueryClient = Client<typeof QueryService>;
type ReviewClient = Client<typeof ReviewService>;
type MarkClient = Client<typeof MarkService>;
type ProjectClient = Client<typeof ProjectService>;
type WorkspaceClient = Client<typeof WorkspaceService>;

// RenderMode selects which renderer draws the current sheet: the WebGL packer, the SVG
// verification backend, or the format's native tool (the golden reference). It maps to a
// GetSheet SheetFormat.
export type RenderMode = "webgl" | "svg" | "native";

// sheetToOpen picks the sheet to open before focusing something drawn on the sheets in `drawnOn`.
// It returns none when the shown sheet is one of them or nothing says where the thing is drawn, and
// else the first. A finding, a review finding and a verdict all choose this way, so the three behave
// alike (agni issue 1151).
function sheetToOpen(drawnOn: string[], current: string): string {
  return chooseSheet(current, drawnOn).open;
}

function formatFor(mode: RenderMode): SheetFormat {
  switch (mode) {
    case "svg":
      return SheetFormat.SVG;
    case "native":
      return SheetFormat.NATIVE;
    default:
      return SheetFormat.PACKED;
  }
}

// RenderView is the command-down surface the presenter uses to reveal a rendered sheet,
// without touching the DOM itself (CONSTRAINTS C3). The composition root implements it over
// the canvas and the SVG host.
export interface RenderView {
  showWebgl(): void;
  showSvg(markup: string): void;
  // setSvgOverlay stacks a transparent highlight-overlay SVG document (framed exactly like
  // the base document) above the shown sheet; "" clears it. Only meaningful in SVG mode.
  setSvgOverlay(markup: string): void;
  // setBusy shows or hides a loading indicator around a render, which is slow on large schematics
  // and slower for the native shell-out. label names the current phase (loading, rendering, running
  // checks) and is left unchanged when omitted. "soft" says work goes on with the sheet already on
  // screen, so the indicator must leave the page usable (busy.ts, agni issue 1454).
  setBusy(busy: Busy, label?: string): void;
  // getView / setView snapshot and restore the active renderer's pan/zoom for the given mode (WebGL
  // -> canvas, SVG/Native -> the SVG host). The value is opaque to the presenter, which stores and
  // replays whatever the renderer returns. getView returns null when there is nothing to snapshot
  // (no sheet drawn yet in that renderer).
  getView(mode: RenderMode): unknown;
  setView(mode: RenderMode, view: unknown): void;
  // setBoardLayers hides the board's hidden layer rows in the shown document (agni 1351). It is a
  // pure view concern, since each row names the SVG elements and the packed groups that draw it,
  // so the host hides them with no re-render. A schematic document matches none of them.
  setBoardLayers(rows: BoardLayerRow[], hidden: ReadonlySet<string>): void;
}

// BoardProgress is how a board open reports its phases (agni issue 2158). label names the phase on a
// loader, and phases, when given, times each one.
interface BoardProgress {
  label(text: string): void;
  phases?: OpenPhases;
}

// BoardChunks is the board's layers the page holds, shared by the canvas and the sheet views.
interface BoardChunks {
  snapshot: string;
  // geometryKey and keysKey name the board's two halves by their content (GetBoardCatalog's, agni
  // issues 2044 and 2048): what the board file draws, and what the board joined with its schematic
  // says each primitive is. The same layers are the same cached GETs on every open, and a schematic
  // edit changes keysKey alone.
  geometryKey: string;
  keysKey: string;
  rows: BoardLayerRow[];
  stack: BoardStackView | undefined;
  // stats counts each layer's chunk, by row name (agni issue 2038).
  stats: Record<string, PayloadStats>;
  sheets: Map<string, PackedSheet>;
  asked: Set<string>;
  // fetched names the chunks whose answer has come, those the answer held no sheet for included. A
  // chunk asked for and still on the way is in asked alone.
  fetched: Set<string>;
  // parts, when set, reads the board from its parts rather than through GetBoardLayers, GetBoardKeys
  // and GetBoardFeatures (unless ?parts=0, agni issues 2237 and 2320).
  parts?: PartsSource;
  origin: Origin | null;
}

// SheetCanvas is what the presenter hands a packed sheet and its highlight to. The page backs it with
// the canvas's SheetSurface (sheetsurface.ts), so the canvas draws as every sheet view draws.
export interface SheetCanvas {
  // showSheet draws sheet in place of the one drawn. keepStack keeps a stack view of the board open
  // across the redraw, for the same board drawn again with more of its layers (agni issue 2016).
  showSheet(sheet: PackedSheet, opts?: { keepStack?: boolean }): void;
  setHighlights(specs: HighlightSpec[]): void;
}

// ViewSink bundles every view surface the presenter pushes state to (WS9-019), one typed object
// instead of a positional callback per panel, so adding a panel is one field here and one line in
// the composition root. Each field is a command-down surface, which the presenter pushes state into
// and never reads back from. A panel field is that panel's framework-neutral view interface, so the
// presenter calls setState and never touches a DOM node or a Solid signal (C3). summary, report,
// and location are plain functions because their hosts are not islands.
export interface ViewSink {
  // sheetNavs are the sheet-navigation surfaces (the sheet tabs today), kept in sync from this one
  // source, so a second surface joins without presenter changes.
  sheetNavs: SheetsView[];
  summary: (text: string) => void;
  // controls receives the full control-bar state (active mode, native availability, layout
  // axis) whenever any of those change.
  controls: ControlsView;
  // findings receives the findings list + selection.
  findings: FindingsView;
  // marks receives the marks on the open design's series (agni issue 1594). Optional, so a host
  // without the panel constructs the presenter unchanged.
  marks?: MarksView;
  // openMark selects and frames a mark's anchor in every linked view and brings the Marks panel
  // forward, for a link to the mark (agni issue 1614).
  openMark?: (row: MarkRow) => void;
  // markNote shows the toast for a link to a mark that could not be selected, or clears it on null.
  markNote?: (note: MarkNote | null) => void;
  // expectationCaption receives the conformance sidecar's non-anchored verdict (WS9-045), meaning
  // the set-equality counts and the fires:{} silent assertion, shown as a canvas strip. null hides
  // it when there is no sidecar. The anchored assertions render as the status-colored highlight
  // overlay instead.
  expectationCaption: (caption: ExpectationCaption | null) => void;
  // undrawnNote receives "this drawing is incomplete" for the open design, or null when it is
  // complete (agni issue 354). A render that lost its symbols still draws every ref des and wire, so
  // this is the only thing on screen that can say the sheet is short.
  undrawnNote: (note: UndrawnNote | null) => void;
  // staleLinkNote receives "the link you arrived on was computed against different bytes", or null
  // when there is nothing to say (agni issue 392). Nothing else on screen can say it, because a
  // verdict id is derived from a rule name and a subject ref, so it resolves against an edited
  // design just as readily and draws its proof on whatever now answers to that ref.
  staleLinkNote: (note: StaleLinkNote | null) => void;
  // hierarchyNote receives the server's sentence saying the read left hierarchical blocks out, or
  // null for a design read whole (agni issues 707, 717). The drawing and the counts look complete
  // either way, so this is the only thing on screen that says they cover the top level alone.
  hierarchyNote: (note: HierarchyNote | null) => void;
  // backAnnotatedNote receives the server's sentence naming the parts the drawing shows under a
  // designator back-annotation replaced, or null when none was (agni issue 154).
  backAnnotatedNote?: (note: string | null) => void;
  // drawingNote receives the server's sentence saying agni laid the shown sheet out itself and which
  // file would draw it, or null on a drawn sheet or the board. The viewer offers no layout picker,
  // so this is how a reader learns the drawing is not the designer's.
  drawingNote: (note: string | null) => void;
  // rules receives the rule catalog + active selection.
  rules: RulesView;
  // report receives the auto-layout conversion report, or null to hide the panel (the
  // faithful layout draws real symbols, so there is nothing to classify).
  report: (report: ConversionReport | null) => void;
  // location receives the URL-addressable state (open file + sheet + view knobs) whenever it
  // changes, so the composition root can reflect it into the browser URL (deep-linkable
  // refresh/back-forward). Optional so tests and non-routed hosts need not wire it.
  location?: (loc: ViewerLocation) => void;
  // compare starts a comparison of the open design against another, as picking it in the Compare
  // picker does, when a link arrives naming one (agni issue 1126). Optional like location, since a
  // host without the Compare chrome has no comparison to start.
  // nearRenames holds a link's rename_approx, so the comparison's tables pair them as the diff did.
  // against names a stored design, "designs/<id>", in design alone, with mount and path empty.
  compare?: (against: { mount: string; path: string; design?: string }, opts?: { nearRenames?: boolean }) => void;
  // showPanel brings a panel's tab forward, for a link whose answer appears there rather than on the
  // drawing (agni issue 1236). A saved layout can leave a query link's answer behind the Trace tab.
  // Optional like compare, since a host without a dock shows every panel it has.
  showPanel?: (panel: "query" | "trace" | "marks") => void;
  // overview receives the per-sheet violation tiles (WS9-025) whenever the findings or the
  // shown sheet change. Optional like query.
  overview?: OverviewView;
  // query receives the datalog query results (WS9-036) after each run. Optional, since hosts
  // without the panel need not wire it; the presenter no-ops runQuery when it is absent.
  query?: QueryView;
  // coverage receives the per-interface coverage matrix (WS9-041) on each design load. Optional
  // like query; the presenter no-ops refreshCoverage when it is absent.
  coverage?: CoverageView;
  // trace receives each pin-to-pin answer (agni issue 600). Optional like coverage; runTrace no-ops
  // when the host left the panel out.
  trace?: TraceView;
  // walk receives each walk outwards from a part (agni issue 1341), shown in the Trace tab. Optional
  // like trace; runWalk no-ops when the host left it out.
  walk?: WalkView;
  // underlay hears what the sheet views beside the canvas light under their own selection: a walk's
  // shades (agni issue 1480) or a trace's route (agni issue 1551), whichever ran last. An empty list
  // says nothing is lit. reveal asks a following view to frame it, which a trace does and a walk
  // does not.
  underlay?: (specs: HighlightSpec[], reveal?: boolean) => void;
  // closeSheetViews closes every sheet view beside the canvas when another design opens, since each
  // view names a sheet of the design it was opened on (agni issue 1425). Optional like underlay.
  closeSheetViews?: () => void;
  // reveal zooms the canvas to the highlight on screen, as the host does after a locate. runWalk calls
  // it with the start alone lit, so the view zooms to the start before the walk is drawn around it.
  reveal?: () => void;
  // The datasheet-params panel (WS9-035), optional like coverage; refreshParts no-ops when absent.
  parts?: PartsView;
  // review receives the project's checklist verdict for the open design (WS9-052). Optional like
  // coverage; every review method no-ops when it is absent.
  review?: ReviewView;
  // conventionBar reports which naming vocabulary the answers were computed under (WS9-128).
  // Optional like the panels; setConvention no-ops when it is absent, so a host that offers no
  // convention picker always uses the server's default.
  conventionBar?: ConventionBarView;
  // vocabulary hears that the open design is read under a different vocabulary: a design opened or a
  // convention changed. The Lexicon panel lists it again and Properties reads its inventory again.
  vocabulary?: { changed: () => void };
  // projectBar states which project the open design resolved to and whether the built-in catalog is
  // in effect (agni issue 175). Optional like the rest; a host without it never says.
  projectBar?: ProjectBarView;
  // download hands a file the presenter wrote to the host to save, and linkBase is the viewer's own
  // base URL, which a saved report's rows link back to (agni issue 127). Optional like the panels;
  // saveReport no-ops when the host offers no download.
  download?: (file: SavedFile) => void;
  linkBase?: string;
  // events reports what a reader did, once the viewer has done it (viewerevents.ts). A guided tour
  // advances on these events. Optional; a host with no tour has nothing listening.
  events?: EmitViewerEvent;
}

// SavedFile is one file the presenter asks the host to save.
export interface SavedFile {
  filename: string;
  contentType: string;
  content: Uint8Array;
}

// ViewerPresenter coordinates the viewer's semantic loop. An opened file is loaded (GetSummary), its
// sheets fill the navigator, and the chosen sheet is rendered in the active mode (GetSheet ->
// WebGL, or GetSheetSvg -> the SVG reference). It is framework-neutral, calling the canvas, the
// navigator's view interface, and RenderView and never a DOM node or a Solid signal (C3). It runs
// in-process TS because file, sheet and mode switches are low-frequency (C7).
export class ViewerPresenter {
  // doc is the document half (agni issue 390). It holds what is true of the open design and its
  // config. This class is the interaction half and reads it; document.ts reads nothing back.
  readonly doc = new DocumentStore();
  private currentSheet = "";
  // The page sets the default with useDefaultMode (agni issue 1329): WebGL on a hardware GPU, and SVG
  // otherwise. A test that sets none draws in SVG. An address's ?mode= overrides both.
  private mode: RenderMode = "svg";
  // currentLayout is the geometry axis (faithful / grid / layered / ...), empty until the first
  // design load fills it with the effective layout. It is orthogonal to mode.
  private currentLayout = "";
  // faithfulSymbols draws an auto-layout's nodes with the design's own symbols instead of the
  // synthetic glyphs. Only meaningful when the design ships symbols (availableLayouts has
  // "faithful") and the current layout is an auto-layout.
  private faithfulSymbols = false;
  // flattened is whether this page reads hierarchical netlists whole, kept so every address it writes
  // says so too (agni issue 1102).
  private flattened = false;
  // attachedBoard is the board the page attaches to its design, kept so every address it writes keeps
  // it (agni issue 1367). The page's snapshots read it from the address at boot.
  private attachedBoard = "";
  // readDesign and readRuleSets are the stored design the page reads by name and its rule sets, kept so
  // every address it writes keeps them (agni issue 1697).
  private readDesign = "";
  private readRuleSets: string[] = [];
  // servedDrawingNote is the open design's GetSummaryResponse.drawing_note, shown on each sheet but
  // the board.
  private servedDrawingNote = "";

  // findings holds the rule findings for the open design, and selectedSubject the one the user
  // clicked (highlighted in the viewer), "" for none.
  private findings: FindingItem[] = [];
  // acknowledged are the findings the team acknowledged and whose judged facts are unchanged on this
  // revision, kept out of findings (agni issue 2397).
  private acknowledged: FindingItem[] = [];
  // marks is the MarkService client, set by useMarks. Without it, or on a server that keeps no
  // marks, the Checks panel offers no Acknowledge.
  private marks?: MarkClient;
  // acks are the open revision's acknowledgements by verdict id, from the last ListMarks.
  private acks = new Map<string, AckView>();
  // ackedFindings is each acknowledged finding as its mark recorded it, so an acknowledgement whose
  // finding the run no longer raises can still be listed (agni issue 2397's design table).
  private ackedFindings: FindingItem[] = [];
  private notRaised: FindingItem[] = [];
  // markRows are the Marks panel's rows from the last ListMarks, and marksAvailable says whether the
  // host keeps marks at all.
  private markRows: MarkRow[] = [];
  private marksAvailable = false;
  // focusedMark is the mark a link opened the page at, "" when none. Its row is highlighted.
  private focusedMark = "";
  // markList is the list the Marks panel shows, and madeLists the lists made on this page that hold
  // no mark yet (agni issue 2174). ackRows are the acknowledgements as their CSV writes them.
  private markList = "";
  private madeLists = new Set<string>();
  private ackRows: { mark: string; note: string; resolved: boolean }[] = [];
  private marksNote = "";
  // markNames finds the open design's parts, pins and nets for an import, null before they load.
  private markNames?: () => Promise<MarkNames | null>;
  private canAcknowledge = false;
  private selectedSubject = "";
  // selectedNetId is the per-instance net id of the focused finding (WS9), so focusing one of two
  // same-named nets targets ITS wires; "" when the focus is a component/pin or a name-only net.
  private selectedNetId = "";
  // checksRunning is true while runChecks is in flight (the on-demand Run), so the panel disables its
  // Run button and the presenter guards against a re-entrant run.
  private checksRunning = false;
  // checksAbort stops the run in flight (agni issue 918). On the browser engine aborting a request
  // ends the jobs lane's worker and starts a fresh one; on a server it cancels the request, whose
  // context stops the run. checksCancelled says the last run was stopped, until the next run or
  // design. The panel then does not read the rules the run left unanswered as clean.
  private checksAbort: AbortController | null = null;
  private checksCancelled = false;
  // reviewAbort stops a checklist run in flight, the same way.
  private reviewAbort: AbortController | null = null;

  // focusedVerdict is the id currently drawn as a proof, "" when none. It goes into the URL, so a link
  // reopens on the same proof. Anything that replaces the highlight clears it, since a stale id in
  // the address bar would promise a drawing the canvas is no longer showing.
  private focusedVerdict = "";
  // lastFocus is the focus layer the last locate lit, over whatever field lay under it. A panel that
  // zooms to what it located frames this alone, so a field of findings under it does not widen the
  // frame (agni issue 1539).
  private lastFocus: HighlightSpec[] = [];
  // linkHash is the design revision the viewer's URL claimed, "" when it claimed none.
  // designContentHash is the revision this server actually read, off GetSummary. The stale-link note
  // is computed from the pair. The two are kept apart rather than reduced to a boolean, so the note
  // can tell "different bytes" from "could not check".
  //
  // linkHash outlives the focused verdict. The claim is about the DESIGN this viewer read, so it
  // still holds after the reader dismisses a proof and re-focuses it; opening a different design
  // drops it.
  private linkHash = "";

  // tracedPins is the "from,to" the panel last asked about ("" when none), and tracedHops the radius
  // it asked at (0 for the server default). They are URL state in the same category as the focused
  // verdict, naming which question the open viewer is looking at.
  private tracedPins = "";
  // walked is the walk the Trace tab is showing, kept so the address bar holds it (agni issue 1341).
  private walked: WalkRequest = { start: "", kind: "", hops: 0, through: [] };
  private walkState = emptyWalk();
  private tracedHops = 0;
  // highlights are the active highlight layers (the selection API): each spec names
  // components/nets/pins and its color/alpha. The WebGL canvas resolves them locally against
  // the packed keys; SVG mode composites a server-rendered overlay (HighlightSheet).
  private highlights: HighlightSpec[] = [];
  // lensSpecs are the colour-by lens's layers, drawn under highlights (agni issue 2425).
  private lensSpecs: HighlightSpec[] = [];
  // The active user focus-highlighter style (WS9-044), or undefined for the built-in look.
  private highlightStyle: FocusStyle | undefined;

  private busyDepth = 0;
  // softDepth counts spans that go on after their sheet is drawn, which show without blocking.
  private softDepth = 0;
  // openSeq numbers each openFile, so an open that a newer one superseded stops between its phases.
  private openSeq = 0;

  // viewMemory remembers each renderer's pan/zoom keyed by mode|mount|path|sheet, so switching
  // renderer/sheet/file restores where you left it. shownKey/shownMode track what is currently
  // on screen, so its view can be saved just before the next render replaces it.
  private readonly viewMemory = new Map<string, unknown>();
  private shownKey = "";
  private shownMode: RenderMode = "svg";

  // viewKey includes the layout, so a design's faithful view and its grid view remember their
  // pan/zoom independently.
  private viewKey(mode: RenderMode, sheetId: string): string {
    // Include the symbol source, because faithful symbols scale the layout and need their own pan/zoom.
    return `${mode}|${this.currentLayout}|${this.faithfulSymbols ? "f" : "g"}|${this.doc.mount}|${this.doc.path}|${sheetId}`;
  }

  constructor(
    private readonly client: DesignClient,
    // checks is the CheckService client (rules, findings, expectations, the severity report), a
    // separate service (WS9-026).
    private readonly checks: CheckClient,
    private readonly canvas: SheetCanvas,
    private readonly render: RenderView,
    private readonly views: ViewSink,
    // query is the QueryService client for the datalog search panel (WS9-036). Optional so
    // hosts/tests without the panel construct the presenter unchanged; runQuery no-ops without it.
    private readonly query?: QueryClient,
    // reviews is the ReviewService client for the review panel (WS9-052), and workspace lists the
    // design's own directory to find the checklists beside it. Both optional, like query.
    private readonly reviews?: ReviewClient,
    private readonly workspace?: WorkspaceClient,
    // projects resolves the open design to its project, so a review is stored under the project
    // whose config scored it. Optional like the rest; without it a run stores unparented.
    private readonly projects?: ProjectClient,
    // snaps ingests each design this page asks about and names its snapshot (agni issue 1061). The
    // page's own registry unless a test hands one in.
    private readonly snaps: SnapshotSource = snapshots(),
  ) {}

  // drawn is the open design's snapshot under no overlay. Every drawing question names it, so a
  // change of convention draws nothing again.
  private drawn(): Promise<string> {
    return this.snaps.of(artifactUri(this.doc.mount, this.doc.path));
  }

  // drawing says how a sheet view draws a sheet of the open design so it matches the canvas, the
  // snapshot, layout and symbol source the canvas uses (agni issue 1326).
  drawing(): { snapshot: Promise<string>; layout: string; symbols: SymbolSource } {
    return { snapshot: this.drawn(), layout: this.currentLayout, symbols: this.faithfulSymbols ? SymbolSource.FAITHFUL : SymbolSource.GLYPH };
  }

  // sheetRefs lists the open design's sheets in the server's order, for a sheet view's picker.
  sheetRefs(): SheetRef[] {
    return this.doc.sheets;
  }

  // currentSheetId is the sheet on the canvas.
  // renderMode is the canvas's renderer. A sheet view opens in it (agni issue 1368).
  renderMode(): RenderMode {
    return this.mode;
  }

  // useMarks gives the presenter a MarkService client, so the Checks panel can acknowledge a finding
  // (agni issue 2397).
  useMarks(client: MarkClient): void {
    this.marks = client;
  }

  // loadMarks reads the marks on the open revision's series once, for both panels: the Checks
  // panel's acknowledgements and the Marks panel's notes (agni issues 2397, 1594). A server with no
  // store, or the browser engine, answers with an error, and then neither panel offers to add one.
  private async loadMarks(): Promise<void> {
    if (!this.marks) return;
    const design = artifactUri(this.doc.mount, this.doc.path);
    try {
      const resp = await this.marks.listMarks({ snapshot: await this.checked() });
      const acks = new Map<string, AckView>();
      const acked: FindingItem[] = [];
      const rows: MarkRow[] = [];
      this.ackRows = [];
      for (const m of resp.marks) {
        const view = ackView(m);
        if (view) {
          acks.set(view.id, view.ack);
          acked.push({ ...this.doc.findingItem(view.finding), ack: view.ack });
          this.ackRows.push({ mark: view.id, note: view.ack.reason, resolved: m.status === MarkStatus.RESOLVED });
        }
        const row = markRow(m, design);
        if (row) rows.push(row);
      }
      this.acks = acks;
      this.ackedFindings = acked;
      this.canAcknowledge = true;
      const here = this.currentLoc();
      this.markRows = sortMarks(rows).map((r) => withLinks(r, this.doc.mount, this.doc.path, here));
      this.marksAvailable = true;
    } catch {
      this.acks = new Map();
      this.ackedFindings = [];
      this.ackRows = [];
      this.canAcknowledge = false;
      this.markRows = [];
      this.marksAvailable = false;
    }
    this.pushMarks();
  }

  private pushMarks(error = ""): void {
    const list = this.markList;
    this.views.marks?.setState({
      marks: list === ACK_LIST ? [] : this.markRows.filter((r) => r.list === list),
      available: this.marksAvailable,
      error,
      focused: this.focusedMark,
      lists: listsOf(this.markRows, [...this.madeLists, list]),
      list,
      acks: this.ackRows.length,
      note: this.marksNote,
    });
  }

  // useMarkNames tells the presenter how to find the open design's parts, pins and nets for an
  // import (agni issue 2174). The page reads them from Properties' inventory.
  useMarkNames(names: () => Promise<MarkNames | null>): void {
    this.markNames = names;
  }

  // showMarkList shows one list in the Marks panel. A name no mark carries yet is a new list, and the
  // next mark made goes into it.
  showMarkList(list: string): void {
    this.markList = list;
    if (list && list !== ACK_LIST) this.madeLists.add(list);
    this.marksNote = "";
    this.pushMarks();
  }

  // importFailed clears the running import's line and says why it stopped before adding anything.
  private importFailed(error: string): void {
    this.marksNote = "";
    this.pushMarks(error);
  }

  // marksCsv writes the list the panel shows as a CSV file, the acknowledgements' list included.
  marksCsv(): { filename: string; contentType: string; content: Uint8Array } {
    const list = this.markList;
    const rows = list === ACK_LIST ? this.ackRows : this.markRows.filter((r) => r.list === list).map((r) => ({ mark: r.title, note: r.note, resolved: r.resolved }));
    return { filename: csvFilename(list === ACK_LIST ? "acknowledgements" : list), contentType: "text/csv", content: new TextEncoder().encode(writeMarksCsv(rows)) };
  }

  // importMarks makes a mark for each row of a CSV file that names something on the open revision
  // (agni issue 2174). The file becomes a list named after it, or, while the panel shows the
  // acknowledgements, each row acknowledges a finding of the last check run. A row the list already
  // holds adds nothing, so importing a file twice adds nothing new. The panel then says how many rows
  // it added and lists the rows that matched nothing.
  async importMarks(filename: string, text: string): Promise<void> {
    if (!this.marks) return;
    // The line says the import runs until it says what it did, so a second import of the same file
    // never shows the first one's count.
    this.marksNote = `importing ${filename}…`;
    this.pushMarks();
    const rows = readMarksCsv(text);
    const acks = this.markList === ACK_LIST;
    const list = acks ? ACK_LIST : listNameOf(filename);
    let added = 0;
    let sorted: { already: CsvRow[]; unmatched: CsvRow[] };
    // pending are the marks to make, each with the row it came from.
    let pending: { row: CsvRow; mark: MessageInitShape<typeof MarkSchema> }[];
    const status = (row: CsvRow) => (row.resolved ? MarkStatus.RESOLVED : MarkStatus.OPEN);
    if (acks) {
      if (!this.doc.run) return this.importFailed("Run the checks first. An acknowledgement in the file matches a finding of the last run.");
      const byId = new Map<string, { id: string; f: FindingItem }>();
      for (const raw of this.doc.run.resp.findings) {
        const f = this.doc.findingItem(raw);
        for (const id of f.verdictIds ?? []) byId.set(id.toLowerCase(), { id, f });
      }
      const s = sortImport(rows, (row) => {
        const hit = byId.get(row.mark.toLowerCase());
        return hit && { row, key: hit.id, f: hit.f };
      }, new Set(this.acks.keys()));
      sorted = s;
      pending = s.add.map((m) => ({
        row: m.row,
        mark: {
          anchor: { kind: { case: "finding", value: { verdictId: m.key, rule: m.f.rule, subject: { kind: m.f.kind, ref: m.f.subject, pin: m.f.pin } } } },
          acknowledgement: { reason: m.row.note },
          visibleTo: ["*"],
          status: status(m.row),
        },
      }));
    } else {
      const names = await this.markNames?.();
      if (!names) return this.importFailed("The design's parts and nets have not loaded yet. Try the import again in a moment.");
      const have = new Set(this.markRows.filter((r) => r.list === list).map((r) => r.key));
      const s = sortImport(rows, (row) => {
        const m = matchMark(row.mark, names);
        return m && { row, ...m };
      }, have);
      sorted = s;
      pending = s.add.map((m) => ({ row: m.row, mark: { anchor: m.anchor, note: m.row.note, visibleTo: ["*"], list, status: status(m.row) } }));
    }
    // One BatchCreateMarks per MARK_BATCH rows, so the server reads the design and counts the caps
    // once a batch (agni issue 2720). A row whose anchor the server can't find, such as a pin its
    // part doesn't have, joins the unmatched rows.
    const unmatched = [...sorted.unmatched];
    try {
      const snapshot = await this.checked();
      for (let i = 0; i < pending.length; i += MARK_BATCH) {
        const chunk = pending.slice(i, i + MARK_BATCH);
        const resp = await this.marks.batchCreateMarks({ snapshot, marks: chunk.map((p) => p.mark) });
        added += resp.marks.length;
        for (const j of resp.notFound) unmatched.push(chunk[j].row);
      }
    } catch (e) {
      this.markList = list;
      this.marksNote = "";
      await this.loadMarks();
      if (acks) this.assembleFindings();
      return this.pushMarks(`The import stopped after ${added} ${added === 1 ? "mark" : "marks"}: ${e instanceof Error ? e.message : String(e)}`);
    }
    unmatched.sort((a, b) => a.line - b.line);
    this.markList = list;
    if (!acks) this.madeLists.add(list);
    this.marksNote = importNote(listLabel(list), added, sorted.already.length, unmatched);
    await this.loadMarks();
    if (acks) this.assembleFindings();
  }

  // renameMarkList moves every mark in the list on show into the list named to, which may already
  // hold marks, and shows it (agni issue 2720). The acknowledgements' entry is no list to rename.
  async renameMarkList(to: string): Promise<void> {
    const from = this.markList;
    to = to.trim();
    if (!this.marks || from === ACK_LIST || to === ACK_LIST || to === from) return;
    try {
      await this.marks.renameMarkList({ snapshot: await this.checked(), list: from, newList: to });
    } catch (e) {
      return this.pushMarks(`The list was not renamed: ${e instanceof Error ? e.message : String(e)}`);
    }
    this.madeLists.delete(from);
    if (to) this.madeLists.add(to);
    this.markList = to;
    this.marksNote = `${listLabel(from)} is now ${listLabel(to)}.`;
    await this.loadMarks();
  }

  // deleteMarkList deletes the named list on show and every mark in it, then shows the default
  // list (agni issue 2720). The default list and the acknowledgements are never deleted whole.
  async deleteMarkList(): Promise<void> {
    const list = this.markList;
    if (!this.marks || !list || list === ACK_LIST) return;
    let deleted = 0;
    try {
      deleted = (await this.marks.deleteMarkList({ snapshot: await this.checked(), list })).deleted;
    } catch (e) {
      return this.pushMarks(`The list was not deleted: ${e instanceof Error ? e.message : String(e)}`);
    }
    this.madeLists.delete(list);
    this.markList = "";
    this.marksNote = `Deleted ${list} and its ${deleted} ${deleted === 1 ? "mark" : "marks"}.`;
    await this.loadMarks();
  }

  // markSelection keeps a team mark on a part, a pin or a net with the reader's note, and lists it
  // in the Marks panel. A selection a mark cannot hold, such as an area, is refused with a note.
  async markSelection(sel: Selection, note: string): Promise<void> {
    if (!this.marks) return;
    const anchor = anchorOf(sel);
    if (!anchor) return this.pushMarks("A mark holds one part, pin or net. Select one of those first.");
    try {
      const list = this.markList === ACK_LIST ? "" : this.markList;
      await this.marks.createMark({ snapshot: await this.checked(), mark: { anchor, note, visibleTo: ["*"], list } });
    } catch (e) {
      return this.pushMarks(`The mark was not kept: ${e instanceof Error ? e.message : String(e)}`);
    }
    await this.loadMarks();
  }

  // deleteMark removes a mark from every revision of the series.
  async deleteMark(name: string): Promise<void> {
    if (!this.marks) return;
    await this.marks.deleteMark({ name });
    await this.loadMarks();
  }

  // setMarkResolved resolves a mark, or reopens it, on every revision of the series (agni issue
  // 1615). Someone else's change in between answers ABORTED, and the panel reloads and says so.
  async setMarkResolved(name: string, resolved: boolean): Promise<void> {
    if (!this.marks) return;
    try {
      await this.marks.updateMark({ mark: { name, status: resolved ? MarkStatus.RESOLVED : MarkStatus.OPEN }, updateMask: { paths: ["status"] } });
    } catch (e) {
      await this.loadMarks();
      const aborted = e instanceof ConnectError && e.code === Code.Aborted;
      return this.pushMarks(aborted ? "Someone else changed this mark at the same time. The list is reloaded, so try again." : `The mark was not changed: ${e instanceof Error ? e.message : String(e)}`);
    }
    await this.loadMarks();
  }

  // arriveAtMark opens the page at the mark a link names (agni issue 1614). It selects the mark's
  // anchor and shows its row when the open revision has it. Otherwise a toast says the anchor is missing, and offers
  // the revision the mark was made on, or says the mark was deleted. A host that keeps no marks
  // answers nothing, since it cannot tell a deleted mark from one it never read.
  private arriveAtMark(name: string): void {
    if (!this.marksAvailable) return;
    const a = markArrival(this.markRows, name);
    this.focusedMark = a.kind === "deleted" ? "" : a.row.name;
    // The mark's own list shows, so its row is in the panel.
    if (a.kind !== "deleted") this.markList = a.row.list;
    this.pushMarks();
    this.views.markNote?.(markNote(a));
    // The Marks drawer would cover the toast and its offer, so only a mark found here brings it
    // forward.
    if (a.kind !== "found") return;
    this.views.showPanel?.("marks");
    this.views.openMark?.(a.row);
  }

  // acknowledge keeps an acknowledgement of a finding with the reader's reason, shown to visibleTo,
  // and lists the finding under Acknowledged. It keeps the finding's verdict. visibleTo is ["*"] for
  // everyone, or the reader alone or one of their groups (agni issue 2398).
  async acknowledge(f: FindingItem, reason: string, visibleTo: string[] = ["*"]): Promise<void> {
    const id = f.verdictIds?.[0];
    if (!this.marks || !id) return;
    await this.marks.createMark({
      snapshot: await this.checked(),
      mark: {
        anchor: { kind: { case: "finding", value: { verdictId: id, rule: f.rule, subject: { kind: f.kind, ref: f.subject, pin: f.pin } } } },
        acknowledgement: { reason },
        visibleTo,
      },
    });
    await this.loadMarks();
    this.assembleFindings();
  }

  // unacknowledge takes an acknowledgement back, and its finding returns to the failing list.
  async unacknowledge(name: string): Promise<void> {
    if (!this.marks) return;
    await this.marks.deleteMark({ name });
    await this.loadMarks();
    this.assembleFindings();
  }

  // useDefaultMode sets the renderer for an address that names none. Call it before restore.
  useDefaultMode(mode: RenderMode): void {
    this.mode = mode;
  }

  currentSheetId(): string {
    return this.currentSheet;
  }

  // locatedFocus is the focus layer the last locate lit, for a reveal to frame (agni issue 1539).
  locatedFocus(): HighlightSpec[] {
    return this.lastFocus;
  }

  // verdictSelection is what a verdict is about, its first subject, so a host can select it and a
  // board view follows a verdict click as it follows a finding's (agni issue 1539). Null for an
  // unknown id or a verdict with no subject.
  verdictSelection(id: string): Selection | null {
    const sub = this.doc.findVerdict(id)?.subjects[0];
    if (!sub) return null;
    return sub.kind === "pin" ? selectionFromCell("pin", sub.pin, sub.subject) : selectionFromCell(sub.kind, sub.subject);
  }

  // focusSpecs is the highlight a located entity gets on the canvas, so a sheet view paints a
  // selection the same way.
  focusSpecs(kind: string, subject: string, pin = ""): HighlightSpec[] {
    return withFocusShape(entitySpecs(kind, subject, pin), this.highlightStyle);
  }

  // checked is the open design's snapshot under the convention the page shows. Every rule-running
  // question names it. With no convention chosen it is the drawn one.
  private checked(): Promise<string> {
    return this.snaps.of(artifactUri(this.doc.mount, this.doc.path), this.overlay());
  }

  // describeRelation answers the relation picker's question about one place in the namespace (agni
  // issue 774), under the open design's snapshot so the design's project library lists beside the
  // shipped one. With no design open it asks about the shipped vocabulary alone.
  async describeRelation(path: string): Promise<RelationEntryItem> {
    if (!this.query) throw new Error("this page has no query service");
    const snapshot = this.doc.mount && this.doc.path ? await this.checked() : "";
    const resp = await this.query.listRelations({ snapshot, path });
    if (!resp.entry) throw new Error(`no relation or module at ${path}`);
    return relationEntryItem(resp.entry);
  }

  // runQuery evaluates an ad-hoc datalog query over the open design (WS9-036) and pushes the result
  // to the query panel. With no file open it reports that as the panel's error rather than calling
  // the service. A parse error or an unloadable design comes back as InvalidArgument, and the panel
  // shows its message inline rather than as a toast. The pushed result includes the busy flag, so the
  // panel disables Run while a query runs.
  //
  // bindings holds the values bound to the query's variables (agni issue 793). Each is sent as text,
  // and a list as a list of text values (agni issue 1121). limit caps the rows (agni issue 896), 0 for
  // the whole answer. tab names the query panel tab that asked (agni issue 902), and the answer goes
  // back to it. "" means the tab in front.
  //
  // answers holds each tab's answer as the engine sent it, so Save CSV tabulates the answer the
  // reader is looking at rather than running the query again (agni issues 898 and 956).
  private answers = new Map<string, RunQueryResponse>();
  // asked holds each tab's last question as it was sent, so a row opened later can ask the same
  // question again with witnesses (agni issue 794). The question is a query, or the one-query set
  // that a set's tab ran.
  private asked = new Map<string, { query: string; bindings: Record<string, ReturnType<typeof wireBinding>>; limit: number } | { set: QuerySet }>();
  // explaining holds the tabs whose witnessed answer is on its way, so opening a second row while the
  // first is pending asks nothing more.
  private explaining = new Set<string>();

  async runQuery(text: string, bindings: Bindings = {}, limit = 0, tab = ""): Promise<void> {
    if (!this.views.query || !this.query) return;
    const push = (r: QueryResult) => (tab ? this.views.query?.setState(r, tab) : this.views.query?.setState(r));
    if (!this.doc.mount || !this.doc.path) {
      push(errorResult("Open a design first."));
      return;
    }
    push(emptyResult(true));
    try {
      // The overlay goes here too. The vocabulary bar names the convention behind the answers on
      // screen, and a Query panel answering under the server's convention would contradict it
      // (WS3-113).
      const wire = Object.fromEntries(Object.entries(bindings).map(([k, value]) => [k, wireBinding(value)]));
      this.asked.set(tab, { query: text, bindings: wire, limit });
      const resp = await this.query.runQuery({ snapshot: await this.checked(), query: text, bindings: wire, limit });
      this.answers.set(tab, resp);
      push(resultFromResponse(resp, (ids) => this.doc.sheetBadges(ids)));
    } catch (e) {
      this.answers.delete(tab);
      // A query that would not parse reports where it stopped, as an error detail.
      const at = textPosition(e);
      push(errorResult(e instanceof Error ? e.message : String(e), at?.caret ?? ""));
    }
  }

  // loadQuerySets lists the query sets the design's project keeps (agni issue 745) for the query
  // panel's Sets menu. If the listing fails, or another design opens meanwhile, the menu shows none
  // rather than another design's sets.
  private async loadQuerySets(mount: string, path: string): Promise<void> {
    if (!this.views.query || !this.query) return;
    this.views.query.setQuerySets([]);
    try {
      const resp = await this.query.listQuerySets({ snapshot: await this.snaps.of(artifactUri(mount, path)) });
      if (mount !== this.doc.mount || path !== this.doc.path) return;
      this.views.query.setQuerySets(resp.querySets.filter((s) => s.set).map((s) => ({ name: s.name, source: s.source, set: s.set! })));
    } catch {
      // A project whose sets do not parse offers none; `agni query --set` names the file.
    }
  }

  // runQuerySet answers a set the query panel opened as tabs, one tab per query in the set's order,
  // over one read of the design (RunQueries). A query the engine could not answer shows its error in
  // its own tab, and the others still answer.
  async runQuerySet(set: QuerySet, tabs: string[]): Promise<void> {
    if (!this.views.query || !this.query) return;
    const push = (r: QueryResult, tab: string) => this.views.query?.setState(r, tab);
    if (!this.doc.mount || !this.doc.path) {
      for (const t of tabs) push(errorResult("Open a design first."), t);
      return;
    }
    for (const t of tabs) push(emptyResult(true), t);
    try {
      const resp = await this.query.runQueries({ snapshot: await this.checked(), set });
      resp.results.forEach((r, i) => {
        const tab = tabs[i];
        if (!tab) return;
        this.asked.set(tab, { set: { ...set, queries: [set.queries[i]] } });
        if (r.result) {
          this.answers.set(tab, r.result);
          push(resultFromResponse(r.result, (ids) => this.doc.sheetBadges(ids)), tab);
        } else {
          this.answers.delete(tab);
          push(errorResult(r.error || "This query was not answered.", r.errorAt?.caret ?? ""), tab);
        }
      });
    } catch (e) {
      for (const t of tabs) {
        this.answers.delete(t);
        push(errorResult(e instanceof Error ? e.message : String(e)), t);
      }
    }
  }

  // explainQuery asks a tab's last question again with witnesses (agni issue 794), when the reader
  // opens a row to see how it holds, and replaces the tab's answer with the witnessed one. The rows
  // are the same rows in the same order, so a row the reader opened remains open on its own tree. A
  // failure leaves the answer on screen as it was, with its citations.
  async explainQuery(tab: string): Promise<void> {
    const asked = this.asked.get(tab);
    if (!this.views.query || !this.query || !asked || this.explaining.has(tab)) return;
    this.explaining.add(tab);
    try {
      const snapshot = await this.checked();
      const resp =
        "set" in asked
          ? (await this.query.runQueries({ snapshot, set: asked.set, witnesses: true })).results[0]?.result
          : await this.query.runQuery({ snapshot, query: asked.query, bindings: asked.bindings, limit: asked.limit, witnesses: true });
      // If the tab asked something else meanwhile, or closed, it keeps the answer it has.
      if (!resp || this.asked.get(tab) !== asked) return;
      this.answers.set(tab, resp);
      this.views.query.setState(resultFromResponse(resp, (ids) => this.doc.sheetBadges(ids), true), tab);
    } catch {
      // The rows and their citations are left as they were.
    } finally {
      this.explaining.delete(tab);
    }
  }

  // forgetQueryTab drops a closed tab's answer.
  forgetQueryTab(tab: string): void {
    this.answers.delete(tab);
    this.asked.delete(tab);
  }

  // releaseFocus puts the drawing back to the findings alone, for a query tab coming forward that
  // has located nothing, so the canvas never shows a cell from an answer no longer in front.
  async releaseFocus(): Promise<void> {
    this.views.query?.setLocateNote("");
    await this.setHighlights(focusStack(this.field(), [], []));
  }

  // locateEntity focuses a query result cell's entity (WS9-038). It navigates to the given sheet (a
  // badge click), then stacks the entity as a translucent focus over any active findings highlight,
  // the same two-layer emphasis selectFinding uses. Native rendering shows the tool's own document
  // with no overlay, so it hops to SVG to reveal the tint. A query entity is not a finding, so
  // the highlight is built from the bare (kind, subject) via entitySpecs.
  async locateEntity(
    kind: string,
    subject: string,
    sheet?: string,
    reason: LocateReason = LocateReason.UNSPECIFIED,
    pin = "",
    noteTo: "query" | "review" = "query",
  ): Promise<void> {
    if (!subject) return;
    if (sheet && sheet !== this.currentSheet) await this.showSheet(sheet);
    if (this.mode === "native") await this.setMode("svg");
    // A picked PIN is a different target from its component, since the spec builder keys a pin
    // highlight by (ref, pin) and an empty pin would silently widen the focus to the whole part.
    // Net and component callers pass nothing.
    const focus = withFocusShape(entitySpecs(kind, subject, pin), this.highlightStyle);
    this.lastFocus = focus;
    await this.setHighlights(focusStack(this.field(), [{ kind, subject, pin: "" }], focus));
    // Explain an entity the faithful view doesn't draw (WS9-039). The server sets a reason only for
    // an entity absent from the geometry, so a drawn rail (e.g. VBUS) reports none; the note shows
    // only on a faithful layout, since an auto-layout draws every entity and always resolves.
    const faithful = this.currentLayout === "" || this.currentLayout === "faithful";
    const note = faithful && reason !== LocateReason.UNSPECIFIED ? reasonMessage(reason, kind, subject) : "";
    if (noteTo === "review") {
      this.reviewState.locateNote = note;
      this.pushReview();
    } else {
      this.views.query?.setLocateNote(note);
    }
  }

  // locateArea lights every member of an area at once (agni issue 904), meaning its parts, its loose
  // pins and the nets with a wire inside it. The area is on the sheet on screen, so nothing is opened.
  async locateArea(area: Selection): Promise<void> {
    const subjects = areaSubjects(area);
    if (subjects.length === 0) return;
    if (this.mode === "native") await this.setMode("svg");
    const focus = withFocusShape(subjectsToSpecs(subjects), this.highlightStyle);
    this.lastFocus = focus;
    await this.setHighlights(focusStack(this.field(), subjects, focus));
  }

  // locateReviewFinding focuses a Review finding the way a Checks click does (agni issue 1132). It
  // opens a sheet the subject is drawn on when the shown sheet has none of them, keeps a pin
  // subject's pin, and says in the Review panel why an undrawn subject highlights nothing.
  async locateReviewFinding(f: FindingItem): Promise<void> {
    const sheet = sheetToOpen(f.sheets.map((b) => b.id), this.currentSheet);
    await this.locateEntity(f.kind, f.subject, sheet || undefined, f.locateReason, f.pin, "review");
  }

  // explainReviewFinding works out how one finding of an inline-query checklist item holds (agni
  // issue 1166). It reads the item's own query off the run's checklist snapshot, and asks it with the
  // finding's subject bound and witnesses on. A scoped rule run makes the same binding, so the rows
  // are the rule's own rows for that subject. A finding is asked once; a failure is shown and asked
  // again the next time it opens. A stored run can predate the open design's revision, so a subject
  // with no row says the finding no longer holds rather than showing nothing.
  async explainReviewFinding(item: string, index: number): Promise<void> {
    const run = selectedRun(this.reviewState);
    const it = run?.areas.flatMap((a) => a.items).find((i) => i.id === item);
    const f = it?.findings[index];
    if (!this.views.review || !this.query || !run || !it?.query || !f?.subject) return;
    const key = findingKey(run.name, item, index);
    const had = this.reviewState.explained?.[key];
    if (had && (had.loading || had.rows.length > 0 || had.note === NO_LONGER_HOLDS)) return;
    const put = (ex: { loading: boolean; rows: { cells: string[]; witnesses: WitnessItem[] }[]; note: string }) => {
      this.reviewState.explained = { ...this.reviewState.explained, [key]: ex };
      this.pushReview();
    };
    put({ loading: true, rows: [], note: "" });
    try {
      const resp = await this.query.runQuery({
        snapshot: await this.checked(),
        query: it.query.match,
        bindings: { [it.query.subject.replace(/^\?/, "")]: wireBinding(f.subject) },
        witnesses: true,
      });
      const rows = resultFromResponse(resp, (ids) => this.doc.sheetBadges(ids), true).rows.map((r) => ({ cells: r.cells, witnesses: r.witnesses }));
      put({ loading: false, rows, note: rows.length === 0 ? NO_LONGER_HOLDS : "" });
    } catch (e) {
      put({ loading: false, rows: [], note: `Could not work out how this finding holds: ${messageOf(e)}` });
    }
  }

  // locateReviewValue locates one value of a finding's derivation, as a query panel's tree does.
  async locateReviewValue(v: WitnessValue, sheet?: string): Promise<void> {
    if (v.kind === "pin") await this.locateEntity(v.kind, v.ref, sheet, v.reason, v.text, "review");
    else await this.locateEntity(v.kind, v.text, sheet, v.reason, "", "review");
  }

  // locateVerdict focuses ONE verdict by its derived id and draws its proof, with the verdict's
  // context as ground and its subject as the figure on top.
  //
  // This is the CLI-to-viewer hop. A row printed by `agni check --verdicts` shows the same id that
  // this resolves. Both sides compute it independently from the same fields. An unknown id draws
  // nothing and returns false rather than clearing the canvas, because a stale or mistyped link
  // should leave what the reader was looking at alone.
  //
  // Returns whether the id resolved, so the caller can say so. A verdict whose rule has not run yet
  // is absent, the same "not computed" state the findings list models.
  //
  // It opens a sheet the verdict is drawn on when the shown sheet has none of its subjects, the same
  // choice selectFinding makes, so a link, a click and a page call behave alike (agni issue 1151).
  async locateVerdict(id: string): Promise<boolean> {
    const v = this.doc.findVerdict(id);
    if (!v) return false;
    const finding = this.findingForVerdict(v);
    if (finding) {
      await this.navigateToFindingItem(finding);
    } else {
      const sh = sheetToOpen(v.sheets, this.currentSheet);
      if (sh) await this.showSheet(sh);
    }
    if (this.mode === "native") await this.setMode("svg");
    // Every entity in the tuple is the figure, so a clearance verdict lights both nets rather than
    // half of a distance. A part number lights its instances. Proof stack replaces the finding tint
    // when both exist.
    const focus = withFocusShape(subjectsToSpecs(verdictFigures(v)), this.highlightStyle);
    this.lastFocus = focus;
    await this.setHighlights(verdictProofStack(v, focus));
    this.focusedVerdict = v.id;
    this.pushFindings();
    this.syncLocation();
    return true;
  }


  // verdictList is the considered set of the selected rules the last run answered, rule by rule in
  // the selection's order, for the panel to render.
  verdictList(): VerdictItem[] {
    return this.doc.verdictList();
  }

  private findingForVerdict(v: VerdictItem): FindingItem | undefined {
    const sub = v.subjects[0];
    if (!sub) return undefined;
    const match = (f: FindingItem) =>
      f.rule === v.rule && f.subject === sub.subject && (sub.kind === "pin" ? f.pin === sub.pin : f.kind === sub.kind);
    return this.doc.scopedFindings.find(match) ?? this.findings.find(match);
  }

  // resolveSheetForFinding picks the sheet that a Violations click or a verdict locate should open,
  // from the sheets the engine badged the finding with. With none, the engine found the subject drawn
  // nowhere, and the view stays where it is (agni issue 1635).
  private resolveSheetForFinding(f: FindingItem, explicit?: string): string {
    if (explicit) return explicit;
    return f.sheets.length > 0 ? sheetToOpen(f.sheets.map((b) => b.id), this.currentSheet) : "";
  }

  // navigateToFindingItem is what a Violations .check-locate click does (without toggle-off).
  private async navigateToFindingItem(f: FindingItem, explicitSheet?: string): Promise<void> {
    if (this.mode === "native") await this.setMode("svg");
    const faithful = this.currentLayout === "" || this.currentLayout === "faithful";
    const note =
      faithful && f.locateReason !== LocateReason.UNSPECIFIED ? reasonMessage(f.locateReason, f.kind, f.subject) : "";
    this.views.findings.setFindingLocateNote(note);
    const target = this.resolveSheetForFinding(f, explicitSheet);
    if (target && target !== this.currentSheet) await this.showSheet(target);
    this.selectedSubject = f.subject;
    this.selectedNetId = f.netId ?? "";
    this.pushFindings();
    await this.reapplyFocus(f.subject, f.netId ?? "");
  }

  // refreshReport fetches how the current auto-layout maps each component (device class,
  // glyph/box/provided/unresolved) under the active symbol source, and pushes it to the panel.
  // The faithful layout has no such classification, so it clears the panel.
  private async refreshReport(): Promise<void> {
    if (this.currentLayout === "" || this.currentLayout === "faithful") {
      this.views.report(null);
      return;
    }
    const symbols = this.faithfulSymbols ? SymbolSource.FAITHFUL : SymbolSource.GLYPH;
    const resp = await this.client.getLayoutReport({ snapshot: await this.drawn(), symbols });
    this.views.report(resp.report ?? null);
  }

  // pushSheets fans the current sheet state out to every navigation surface.
  private pushSheets(activeId: string): void {
    const state = { mount: this.doc.mount, path: this.doc.path, sheets: this.doc.sheets, activeId };
    for (const nav of this.views.sheetNavs) nav.setState(state);
    this.pushOverview(activeId);
  }

  // pushOverview reflects the per-sheet violation tiles (WS9-025), each sheet counted from the
  // current findings' sheet badges. Re-pushed when the sheet set, the shown sheet, or the findings
  // change.
  private pushOverview(activeId = this.currentSheet): void {
    this.views.overview?.setState({
      tiles: sheetTiles(this.doc.sheets, this.findings),
      activeId,
      ruleCount: this.doc.selectedRules.length,
      ranCount: this.doc.selectedRules.filter((n) => this.doc.ran(n)).length,
      boardLayers: this.boardRows,
      boardStack: this.boardStack,
      boardStats: this.boardChunks?.stats,
      hiddenLayers: [...this.hiddenLayers],
    });
  }

  // boardRows are the board's layer rows, from the last board GetSheet. hiddenLayers names the rows
  // hidden, kept across sheet switches and, through layerStore, across visits to the design.
  // layersFor is the design the hidden set was loaded for, so opening another design loads its own.
  private boardRows: BoardLayerRow[] = [];
  // boardStack is the board's physical stack from the same GetSheet, which the Board tile lists
  // under its rows (agni 1603).
  private boardStack: BoardStackView | undefined;
  private hiddenLayers = new Set<string>();
  private layersFor = "";
  // boardChunks holds the board's layers fetched one at a time (agni issue 2010): the snapshot they
  // belong to, the board's rows and stack, each layer's chunk, every layer asked for, which a layer
  // with nothing to draw never answers, and the origin the first merge used. The canvas and the sheet
  // views draw from the same chunks (agni issue 2016), so it outlives the canvas showing another
  // sheet. It is null until a board is drawn in WebGL, and a new snapshot replaces it.
  private boardChunks: BoardChunks | null = null;
  // sheetParts reads sheets from their parts unless ?parts=0 (agni issues 2240 and 2320), made on first use.
  private sheetParts: SheetParts | null = null;
  // boardDrawnFor is the snapshot whose board the page has drawn, in the canvas or a view.
  private boardDrawnFor: string | null = null;
  // canvasDrawsPacked says the canvas draws the board from packed layers, in WebGL. An SVG board
  // holds every layer already, and a layer fetch must not draw over it (agni issue 2533).
  private canvasDrawsPacked = false;
  // layerStore keeps a design's hidden layers in this browser. The composition root sets it, and
  // a presenter without one keeps the choice for the page alone.
  layerStore: LayerStore | null = null;
  // everyLayer opens a board with every layer rather than the side in view (agni issue 2185). The
  // composition root sets it, and a presenter without one opens the side in view.
  everyLayer: EveryLayerSetting | null = null;
  // layerColours is the reader's own layer colours (agni issue 2179), for the layer popup's swatches.
  layerColours: LayerColours | null = null;
  // openedBySide says the board opened with the side in view because the reader had chosen no layers,
  // so the other side's outer copper is fetched once the first frame is up.
  private openedBySide = false;
  // warmAhead fetches the back's outer copper after a side-in-view open. The composition root turns it
  // off on the browser engine, which has no HTTP cache for the answer to fill.
  warmAhead = true;

  // pushControls reflects the current renderer/native/layout state to the control bar.
  private pushControls(): void {
    this.views.controls.setState({
      mode: this.mode,
      nativeAvailable: this.doc.nativeAvailable,
      hasHighlights: this.highlights.length > 0,
    });
  }

  // toggleBoardLayer, soloBoardLayer and presetBoardLayers change which board layers are shown (agni
  // 1351). Each applies to the shown document with no re-render and is kept for the design.
  toggleBoardLayer(name: string): void {
    this.setHiddenLayers(toggled(this.hiddenLayers, name));
  }

  soloBoardLayer(name: string): void {
    this.setHiddenLayers(soloHidden(this.boardRows, name));
  }

  presetBoardLayers(preset: LayerPreset): void {
    this.setHiddenLayers(presetHidden(this.boardRows, preset));
  }

  // showSelectionSide shows a selection's side on the canvas's board: that side's copper and
  // silkscreen, and the copper layers it uses (agni issue 2185). The canvas has no turn, so a part on
  // a side the open hid would draw nothing. It only turns rows on, and keeps no choice for the design.
  showSelectionSide(side: string, layers: readonly string[]): void {
    if (this.currentSheet !== "board") return;
    const show = new Set(layers);
    if (side === "front" || side === "back") for (const name of sideRows(this.boardRows, side as BoardSide)) show.add(name);
    if (![...show].some((name) => this.hiddenLayers.has(name))) return;
    this.hiddenLayers = new Set([...this.hiddenLayers].filter((name) => !show.has(name)));
    this.render.setBoardLayers(this.boardRows, this.hiddenLayers);
    this.pushOverview();
    void this.fetchShownLayers();
  }

  private setHiddenLayers(hidden: Set<string>): void {
    this.hiddenLayers = hidden;
    this.layerStore?.save(this.doc.mount, this.doc.path, [...hidden].sort());
    if (this.currentSheet === "board") this.render.setBoardLayers(this.boardRows, this.hiddenLayers);
    this.pushOverview();
    void this.fetchShownLayers();
  }

  // layersToFetch names the board layers the view shows and has not asked for yet: each shown row
  // that holds its own chunk, and the chunk no row hides. The Pours and Zones rows hide groups of
  // the copper layers' chunks, so they hold none of their own.
  private layersToFetch(): string[] {
    const chunks = this.boardChunks;
    if (!chunks) return [];
    return everyChunk(this.boardRows.filter((r) => !this.hiddenLayers.has(r.name))).filter((n) => !chunks.asked.has(n));
  }

  // fetchBoardLayers asks for the named layers and keeps their chunks.
  private async fetchBoardLayers(names: string[], stack = false, progress?: BoardProgress): Promise<void> {
    const chunks = this.boardChunks;
    if (!chunks || (names.length === 0 && !stack)) return;
    for (const n of names) chunks.asked.add(n);
    let done = names;
    let got;
    try {
      got = await this.askBoardHalves(chunks, names, stack, progress);
    } catch (e) {
      const code = ConnectError.from(e).code;
      if (code !== Code.NotFound && code !== Code.FailedPrecondition) throw e;
      // The host no longer holds a key, after a restart or an eviction, or the board changed so a key
      // did. The catalog hands the keys out again. A geometry the catalog still names stays, since it
      // comes from the board file alone. Otherwise every layer held goes, and the layers asked so far
      // come again under the keys the catalog names.
      progress?.phases?.enter("preparing board");
      progress?.label("preparing board…");
      const fresh = await this.boardCatalog(chunks.snapshot);
      const again = [...new Set([...chunks.asked, ...names])];
      const sameGeometry = fresh.geometryKey === chunks.geometryKey;
      Object.assign(chunks, { geometryKey: fresh.geometryKey, keysKey: fresh.keysKey, rows: fresh.rows, stats: fresh.stats, parts: fresh.parts, asked: new Set(again), fetched: new Set() });
      if (!sameGeometry) Object.assign(chunks, { sheets: new Map(), origin: null });
      this.adoptBoardRows(fresh.rows);
      got = await this.askBoardHalves(chunks, again, true, progress);
      done = again;
    }
    for (const c of got.sheets) chunks.sheets.set(c.layer, c);
    for (const n of done) chunks.fetched.add(n);
    if (got.stack) chunks.stack = got.stack;
  }

  // askBoardHalves asks for the layers' geometry and their keys at once, each by its content key alone,
  // so each request is the same cacheable GET on every open (agni issues 2044 and 2048), and puts each
  // chunk's keys back in it. The stack comes in the same two halves, the stack as the board reads with
  // the geometry and what the schematic adds with the keys, and joinStack puts them back (agni issue
  // 2051).
  //
  // With progress, the loader counts the geometry's bytes as they arrive against the catalog's sizes
  // for the asked layers (agni issue 2158). The geometry is most of the bytes, and the catalog sizes
  // only it. Decoding starts when its last byte has arrived.
  private async askBoardHalves(chunks: BoardChunks, layers: string[], stack: boolean, progress?: BoardProgress): Promise<{ sheets: PackedSheet[]; stack: BoardStackView | undefined }> {
    const total = layers.reduce((sum, l) => sum + Number(chunks.stats?.[l]?.bytes ?? 0), 0);
    let got = 0;
    let lastByte: number | undefined;
    const phases = progress?.phases;
    phases?.enter("downloading board");
    progress?.label(downloadLabel(0, total));
    const stop = progress
      ? pageMeter.watch((url) => url.includes(chunks.parts ? "/parts/" : "/GetBoardLayers"), {
          onBytes: (n) => {
            got += n;
            progress.label(downloadLabel(got, total));
          },
          onDone: () => (lastByte = phases?.now()),
        })
      : () => {};
    if (chunks.parts) {
      try {
        const got = await partsHalves(chunks.parts, layers, stack);
        if (phases) phases.enter("decoding", lastByte);
        return got;
      } finally {
        stop();
        if (phases) phases.bytes += got;
      }
    }
    let geometry, keys;
    try {
      [geometry, keys] = await Promise.all([
        this.client.getBoardLayers({ geometryKey: chunks.geometryKey, layers, stackData: stack }),
        this.client.getBoardKeys({ keysKey: chunks.keysKey, layers, stack }),
      ]);
    } finally {
      stop();
    }
    if (phases) {
      phases.bytes += got;
      phases.enter("decoding", lastByte);
    }
    const keyed = new Map((keys.layerKeys ?? []).map((k) => [k.layer, k.keys]));
    return { sheets: (geometry.layerSheets ?? []).map((c) => ({ ...c, keyColumns: keyed.get(c.layer) })), stack: joinStack(geometry.stackData, keys.stackKeys) };
  }

  // boardFeatures asks for the board's copper features, by the geometry's key, for the measuring tool
  // (agni issue 2027). It asks once per board open, since the features come from the board file alone
  // and a browser keeps the answer. It answers null when the canvas shows no board.
  async boardFeatures(): Promise<FeatureSet | null> {
    if (this.currentSheet !== "board") return null;
    return this.designBoardFeatures();
  }

  // designBoardFeatures asks for the same features whatever sheet the canvas shows, for the measuring
  // tool of a board view beside it (agni issue 2056). A reader often keeps a schematic on the canvas
  // and the board in a view. The board catalog names the geometry's key by the design's snapshot, so
  // the canvas and every view ask under one key, and a browser answers the second ask from its cache.
  async designBoardFeatures(): Promise<FeatureSet> {
    const snapshot = await this.drawn();
    let chunks = this.boardChunks?.snapshot === snapshot ? this.boardChunks : null;
    if (!chunks) chunks = this.boardChunks = await this.boardCatalog(snapshot);
    const layers = everyChunk(chunks.rows).filter((n) => n !== OTHER_CHUNK);
    return featureSet(await this.askFeatures(snapshot, chunks, layers, false));
  }

  // designBoardParts asks for each placed part's footprint size, side and height, for Properties (agni
  // issue 2173). It asks with no layers, so the answer holds no features. It answers null until the
  // page has drawn the board, in the canvas or a view and in either renderer, since asking from a
  // schematic would have the host read a board the reader never opened, for one panel row (agni issue
  // 943).
  async designBoardParts(): Promise<BoardPart[] | null> {
    const snapshot = await this.drawn();
    if (this.boardDrawnFor !== snapshot) return null;
    let chunks = this.boardChunks?.snapshot === snapshot ? this.boardChunks : null;
    if (!chunks) chunks = this.boardChunks = await this.boardCatalog(snapshot);
    return boardParts(await this.askFeatures(snapshot, chunks, [], true));
  }

  // boardDrawn notes that a view drew the open design's board, as an SVG view does with no chunks.
  async boardDrawn(): Promise<void> {
    this.boardDrawnFor = await this.drawn();
  }

  // askFeatures asks for a board's features by the geometry's key. When the host no longer holds the
  // key, the catalog hands it out again, as for the layers.
  private async askFeatures(snapshot: string, chunks: BoardChunks, layers: string[], parts: boolean): Promise<GetBoardFeaturesResponse> {
    try {
      if (chunks.parts) return await partsFeatures(chunks.parts, layers, parts);
      // Measure's request names no parts, so it reads as it did before parts existed.
      return await this.client.getBoardFeatures({ geometryKey: chunks.geometryKey, layers, ...(parts ? { parts } : {}) });
    } catch (e) {
      const code = ConnectError.from(e).code;
      if (code !== Code.NotFound && code !== Code.FailedPrecondition) throw e;
      const fresh = await this.boardCatalog(snapshot);
      Object.assign(chunks, { geometryKey: fresh.geometryKey, keysKey: fresh.keysKey, parts: fresh.parts });
      if (fresh.parts) return partsFeatures(fresh.parts, layers, parts);
      return this.client.getBoardFeatures({ geometryKey: fresh.geometryKey, layers, ...(parts ? { parts } : {}) });
    }
  }

  // boardLayerHost is the canvas's board for the layer popup L opens (agni issue 2178): its rows when
  // the canvas shows the board, and none otherwise.
  boardLayerHost(): LayerHost {
    return {
      rows: () => (this.currentSheet === "board" ? this.boardRows : []),
      hidden: () => this.hiddenLayers,
      setHidden: (hidden) => this.setHiddenLayers(hidden),
      stack: () => this.boardStack,
      stats: () => this.boardChunks?.stats,
      everyLayer: this.everyLayer ?? undefined,
      colours: this.layerColours ?? undefined,
    };
  }

  // boardRowShown says the reader shows a board row, for the measuring tool to read only the copper on
  // show.
  boardRowShown(name: string): boolean {
    return !this.hiddenLayers.has(name);
  }

  // packedSheetFromParts answers a sheet's packed drawing from its part when the page reads parts
  // (unless ?parts=0) and its engine reaches /parts/, and null otherwise (agni issues 2240 and 2320).
  async packedSheetFromParts(snapshot: string, sheetId: string, layout: string, symbols: SymbolSource): Promise<PackedSheet | null> {
    if (!pageReadsParts(globalThis.location?.search ?? "")) return null;
    if (!this.sheetParts) {
      const fetch = partsFetch();
      if (!fetch) return null;
      this.sheetParts = new SheetParts(this.client, fetch);
    }
    return this.sheetParts.sheet(snapshot, sheetId, layout, symbols);
  }

  // boardCatalog asks for a board's rows and the keys of its two halves, and starts its chunks. A page
  // that reads parts, as every page does unless ?parts=0, asks GetParts for the board instead, and reads the chunks from the parts it lists, when its
  // engine reaches /parts/ (agni issue 2237).
  private async boardCatalog(snapshot: string): Promise<BoardChunks> {
    const fetch = pageReadsParts(globalThis.location?.search ?? "") ? partsFetch() : null;
    if (fetch) {
      const resp = await this.client.getParts({ snapshot, kind: { case: "board", value: {} } });
      if (resp.catalog.case !== "board") throw new Error("GetParts answered no board catalog");
      const cat = resp.catalog.value;
      const stats: Record<string, PayloadStats> = {};
      for (const lp of cat.layers) if (lp.stats) stats[lp.layer] = lp.stats;
      const parts = { cat, tokens: resp.tokens, fetch, base: "/parts" };
      return { snapshot, geometryKey: cat.geometryKey, keysKey: cat.keysKey, rows: cat.boardLayers, stack: undefined, stats, sheets: new Map(), asked: new Set(), fetched: new Set(), origin: null, parts };
    }
    const cat = await this.client.getBoardCatalog({ snapshot });
    return { snapshot, geometryKey: cat.geometryKey, keysKey: cat.keysKey, rows: cat.boardLayers, stack: undefined, stats: cat.layerStats, sheets: new Map(), asked: new Set(), fetched: new Set(), origin: null };
  }

  // mergedBoard is every fetched chunk merged in the whole board's order, about the origin the first
  // merge used, so a view kept across a merge still points at the same place.
  private mergedBoard(): PackedSheet {
    const chunks = this.boardChunks!;
    const sheets = [...chunks.sheets.values()];
    chunks.origin ??= boardOrigin(sheets);
    return mergeBoardChunks(sheets, chunks.origin ?? undefined);
  }

  // warmOtherSide asks for the back's outer copper and keeps nothing, so the browser and the server
  // hold the answer when a reader shows it. Only that layer: a fetch of every hidden layer would cost
  // the server the packing and the bytes the side-in-view open saves (agni issue 2185).
  private async warmOtherSide(): Promise<void> {
    const chunks = this.boardChunks;
    if (!chunks) return;
    const back = chunks.rows.filter((r) => r.kind === "copper" && r.side === "back" && !chunks.asked.has(r.name)).map((r) => r.name);
    if (back.length === 0) return;
    try {
      await this.askBoardHalves(chunks, back, false);
    } catch (e) {
      console.warn("agni: the back copper did not load ahead", e);
    }
  }

  // fetchShownLayers fetches the layers a newly shown row needs, and redraws the board with them. The
  // canvas keeps a view the reader moved and refits one they have not (agni issue 2105). The board
  // drawn whole, drawn in SVG, or another sheet drawn since, needs nothing.
  private async fetchShownLayers(): Promise<void> {
    const chunks = this.boardChunks;
    const missing = this.layersToFetch();
    if (!chunks || missing.length === 0 || this.currentSheet !== "board" || !this.canvasDrawsPacked) return;
    try {
      await this.fetchBoardLayers(missing);
    } catch (e) {
      this.views.summary(`error: ${String(e)}`);
      return;
    }
    if (this.boardChunks !== chunks || this.currentSheet !== "board" || !this.canvasDrawsPacked) return;
    this.canvas.showSheet(this.mergedBoard(), { keepStack: true });
    this.render.setBoardLayers(this.boardRows, this.hiddenLayers);
  }

  // boardForView answers a sheet view's WebGL board from the chunks the page holds (agni issue 2016).
  // A view hides layers on its own. hidden names the rows it hides, given the board's rows, and only
  // the shown rows' chunks the page lacks go over the network (agni issue 2185). Without hidden the
  // view gets every layer. chunks names every chunk the answer draws, which can be more than the view
  // asked for, since the canvas and the other views share the page's chunks.
  // label, when given, hears the phase the open is in, for the view's own loader (agni issue 2158).
  async boardForView(
    label?: (text: string) => void,
    hidden?: (rows: BoardLayerRow[]) => ReadonlySet<string>,
  ): Promise<{ packed: PackedSheet; chunks: string[]; boardLayers: BoardLayerRow[]; boardStack: BoardStackView | undefined; boardStats: Record<string, PayloadStats> }> {
    label?.("reading design…");
    const snapshot = await this.drawn();
    let chunks = this.boardChunks?.snapshot === snapshot ? this.boardChunks : null;
    if (!chunks) {
      label?.("preparing board…");
      chunks = this.boardChunks = await this.boardCatalog(snapshot);
    }
    const held = chunks;
    const wanted = hidden ? shownChunks(held.rows, hidden(held.rows)) : everyChunk(held.rows);
    await this.fetchBoardLayers(wanted.filter((n) => !held.asked.has(n)), held.stack === undefined, label ? { label } : undefined);
    label?.("decoding…");
    this.boardDrawnFor = snapshot;
    return { packed: this.mergedBoard(), chunks: [...held.fetched], boardLayers: held.rows, boardStack: held.stack, boardStats: held.stats };
  }

  // adoptBoardRows takes a board's rows from its sheet and loads the design's kept choice the first
  // time the design's board is drawn. A design with no kept choice opens with defaultHidden.
  private adoptBoardRows(rows: BoardLayerRow[]): void {
    this.boardRows = rows;
    const key = `${this.doc.mount}/${this.doc.path}`;
    if (this.layersFor !== key) {
      this.layersFor = key;
      const kept = this.layerStore?.load(this.doc.mount, this.doc.path) ?? null;
      const every = this.everyLayer?.on ?? false;
      this.hiddenLayers = kept ? new Set(kept) : openHidden(rows, "front", every);
      this.openedBySide = !kept && !every;
    }
  }

  // openFile loads a design, populates the sheet navigator, reports whether NATIVE is available for
  // it, and renders a sheet in the active mode. wantSheet names the sheet to open (a deep-link
  // restore), falling back to the first sheet when empty or absent from this design.
  //
  // A DIFFERENT design starts from the server's default layout (faithful when the file carries
  // geometry) instead of inheriting the previous design's, since a sticky auto-layout would draw a
  // geometry-bearing design as a graph. keepLayout opts out for deep-link restores, where the URL's
  // layout must win; a same-file re-open (setLayout) keeps the chosen layout because mount/path are
  // unchanged.
  async openFile(mount: string, path: string, wantSheet = "", keepLayout = false): Promise<void> {
    const seq = ++this.openSeq;
    const superseded = () => seq !== this.openSeq;
    const newFile = mount !== this.doc.mount || path !== this.doc.path;
    if (!keepLayout && newFile) this.currentLayout = "";
    // A different design retires the link's claim, since the hash described the bytes behind the
    // OLD path. restore() re-sets it after this call, so this code clears it rather than reading a
    // location.
    if (newFile) {
      this.linkHash = "";
      this.views.staleLinkNote(null);
      this.views.closeSheetViews?.();
      this.doc.catalogLoading = true;
      this.pushFindings();
    }
    const changed = mount !== this.doc.mount || path !== this.doc.path;
    if (changed) this.answers.clear();
    this.doc.mount = mount;
    this.doc.path = path;
    if (changed) void this.loadQuerySets(mount, path);
    this.setBusy(true, "loading design…");
    let soft = false;
    try {
      // A design opened on its board draws the board first (agni issue 1501). The board draws from the
      // board tier alone, while GetSummary lays out every schematic sheet. GetSummary waits for the draw.
      // A browser engine's worker runs its requests on one thread, so a GetSummary sent alongside
      // slowed the board's request to its own pace. The sheet list, the Properties panel's inventory
      // and the project wait too.
      // The previous design's sheets would otherwise be pushed with the board.
      if (wantSheet === "board" && newFile) this.doc.sheets = [];
      const drewBoard = wantSheet === "board" ? await this.showSheet("board") : false;
      if (superseded()) return;
      const d = await this.client.getSummary({ snapshot: await this.snaps.of(artifactUri(mount, path)), layout: this.currentLayout });
      if (superseded()) return;
      this.doc.sheets = d.sheets;
      // Adopt the effective layout the server chose (the request may have been empty or
      // unavailable for this file), and report the options to the UI.
      this.currentLayout = d.layout;
      this.doc.availableLayouts = d.availableLayouts ?? [];
      // Default the symbol source to faithful when a newly opened design provides its own
      // symbols (availableLayouts has "faithful"), so it draws with real artwork rather than
      // glyphs even after switching to an auto-layout. A restore keeps the URL's choice.
      if (!keepLayout && newFile) this.faithfulSymbols = this.doc.availableLayouts.includes("faithful");
      this.doc.summary = summaryLine(path, d.name, d.layout, d.sourceFormat, d.componentCount, d.netCount);
      this.views.summary(this.doc.summary);
      // Pushed with the summary because it is a property of THIS read, and a reader needs it before
      // trusting the drawing.
      this.views.undrawnNote(undrawnNote(d.undrawn));
      this.views.hierarchyNote(hierarchyNote(d.hierarchyNote, d.flattenReadsMore));
      this.views.backAnnotatedNote?.(d.backAnnotatedNote || null);
      this.servedDrawingNote = d.drawingNote ?? "";
      // "" means the server could not hash the file, and it MUST NOT be read as agreement with a
      // link that named a revision; staleLinkNote keeps it a third state.
      this.doc.designContentHash = d.contentHash ?? "";
      // If the newly opened file can't render natively but we're in native mode, fall back to
      // SVG (the always-works renderer) so switching files doesn't error.
      if (!d.nativeAvailable && this.mode === "native") this.mode = "svg";
      this.doc.nativeAvailable = d.nativeAvailable;
      this.pushControls();
      // Resolve the project before the report and parts work, since a reader wants to know whose
      // config is in effect while the rest loads, and the pickers below filter by it.
      await this.resolveProject();
      if (superseded()) return;
      const target = (wantSheet && d.sheets.find((s) => s.id === wantSheet)) || d.sheets[0];
      this.pushSheets(target?.id ?? "");
      if (drewBoard && target?.id === "board") this.views.drawingNote(drawingNote(this.servedDrawingNote, "board"));
      else if (target) await this.showSheet(target.id);
      else this.syncLocation(); // no sheets to render, but the file selection still owns the URL
      if (superseded()) return;
      // The sheet is on screen. What follows is the design's rules, report, parts and reviews, which
      // the reader need not wait for, so the loader stops blocking the page (agni issue 1454).
      this.soften();
      soft = true;
      this.doc.dropRun(); // a run is of one design, with its own tiers and so its own skipped rules
      this.checksCancelled = false;
      this.setBusyPhase("loading rules…");
      await this.loadRules(mount, path); // catalog + default selection; checks run on demand (Run button)
      if (superseded()) return;
      await this.loadMarks(); // the series' marks, read against this revision
      this.assembleFindings(); // empty until a run; pushes the "press Run" state + zero overview counts
      await this.setHighlights([]); // clear any highlight carried over from the previously open design
      if (superseded()) return;
      this.clearExpectations(); // the sidecar reconcile is part of the on-demand run, not the load
      this.setBusyPhase("building report…");
      await this.refreshReport(); // the auto-layout conversion report is not a check, so it stays eager
      if (superseded()) return;
      await this.refreshParts(); // the datasheet-params join is a per-design read, not a check
      if (superseded()) return;
      // One resolution feeds both pickers, each with the kind it can actually parse.
      const choices =
        this.views.conventionBar || this.views.review
          ? await this.pickerChoices()
          : { conventions: [], checklists: [] };
      if (superseded()) return;
      this.conventionChoices = choices.conventions;
      this.checklistChoices = choices.checklists;
      this.pushConvention();
      this.views.vocabulary?.changed();
      await this.refreshReviews(); // stored review runs for this design, so a reviewed board opens on its latest verdict
    } catch (e) {
      this.views.summary(`error: ${String(e)}`);
    } finally {
      if (soft) {
        this.softDepth--;
        this.pushBusy();
      } else this.setBusy(false);
      // An open that failed before loadRules would otherwise leave Run disabled for good. A superseded
      // open leaves the flag to the open that replaced it.
      if (!superseded() && this.doc.catalogLoading) {
        this.doc.catalogLoading = false;
        this.pushFindings();
      }
    }
  }

  // restore reopens the viewer at a URL-derived location. It adopts the mode/layout/symbol knobs
  // from the location (so the design loads and renders in that view) and opens the file at the
  // requested sheet. Used on initial load and on browser back/forward, so a refresh or a shared
  // link opens where you left off rather than on the empty shell. It sets the knobs directly (not
  // via setMode/setLayout) to avoid their re-render side effects, so the single openFile below does
  // one load and its native-unavailable guard still corrects an impossible mode.
  async restore(loc: ViewerLocation): Promise<void> {
    if (loc.mode) this.mode = loc.mode;
    this.currentLayout = loc.layout; // empty -> server picks the effective layout, as on a fresh open
    this.faithfulSymbols = loc.symbols;
    this.flattened = loc.flatten;
    this.attachedBoard = loc.board ?? "";
    this.readDesign = loc.design ?? "";
    this.readRuleSets = loc.ruleSets ?? [];
    const sameFile = loc.mount === this.doc.mount && loc.path === this.doc.path && !loc.isDir;
    if (!sameFile) {
      await this.openFile(loc.mount, loc.path, loc.sheet, true);
    } else if (loc.sheet && loc.sheet !== this.currentSheet) {
      await this.showSheet(loc.sheet);
    }
    // A verdict id in the link RUNS THE CHECKS before resolving it, a deliberate exception to
    // checks being on-demand (WS9). A cold load has an empty verdict cache, so without this a
    // pasted link opens on "Press Run checks" and resolves nothing
    // (docsite/content/architecture/web-client.md#a-panel-that-works-on-click-can-still-be-broken-on-arrival).
    // The hash is adopted and reported BEFORE the checks run and the proof is drawn, so the warning
    // is on screen before the highlight it warns about.
    this.linkHash = loc.hash;
    this.views.staleLinkNote(staleLinkNote(this.linkHash, this.doc.designContentHash));
    await this.arrive(loc);
  }

  // arrive asks what a location holds beyond the design and its view, such as a verdict, a trace, a
  // query, a set member or a comparison. restore calls it after opening the design, and
  // applyLocation calls it on the design already open, so a cold link and a hot call ask alike. It
  // answers whether the location's verdict resolved, false when it named none.
  private async arrive(loc: ViewerLocation): Promise<boolean> {
    let resolved = false;
    if (loc.verdict) resolved = await this.resolveVerdict(loc.verdict, loc.rule, loc.subjects);
    // A trace link needs no run first, because it holds the QUESTION rather than a derived id, so
    // the viewer just asks it.
    if (loc.trace) {
      const [from, to] = splitTraceParam(loc.trace);
      this.views.showPanel?.("trace");
      await this.runTrace(from, to, loc.traceHops);
    }
    // A walk link holds the question as a trace link does, so the viewer walks it again.
    if (loc.walk?.start) await this.runWalk(loc.walk);
    if (loc.mark) this.arriveAtMark(loc.mark);
    // A query link holds the question too (agni issue 634). The panel opens a tab holding it, asks it
    // whole as `agni query` did, and comes forward, since the answer appears there rather than on
    // the drawing (agni issue 1236).
    if (loc.query) {
      this.views.showPanel?.("query");
      this.views.query?.setQuery(loc.query, bindsFromLink(loc.binds), { title: loc.title, whole: true, arrived: true });
    }
    if (loc.set && loc.q) {
      this.views.showPanel?.("query");
      await this.openSetMember(loc.set, loc.q);
    }
    // A diff link names the design to compare against (agni issue 1126), and the host starts the
    // same comparison as its Compare picker. The open design itself is ignored, as the picker refuses
    // it.
    // A link from a design's page names the other design, "designs/<id>", and the host finds its entry.
    if (loc.against.startsWith("designs/")) {
      if (loc.against !== loc.design) this.views.compare?.({ mount: "", path: "", design: loc.against }, { nearRenames: loc.renameApprox });
    } else {
      const against = againstTarget(loc.against);
      if (against && !(against.mount === this.doc.mount && against.path === this.doc.path)) {
        this.views.compare?.(against, { nearRenames: loc.renameApprox });
      }
    }
    return resolved;
  }

  // resolveVerdict draws a verdict. If the page has not answered it, it first runs the one rule and
  // subjects a link names, or the catalog when the link names no rule, as a cold link does
  // (runChecksForLink). A verdict already answered is drawn with no run.
  //
  // With no hints and no answer it runs nothing and answers false, since a page call that names a
  // bare unknown id is more likely mistyped than unanswered, and running the whole catalog to find
  // out costs a reader seconds.
  async resolveVerdict(id: string, rule = "", subjects: string[] = [], runIfMissing = true): Promise<boolean> {
    if (!this.doc.findVerdict(id) && runIfMissing) await this.runChecksForLink(rule, subjects, id);
    return this.locateVerdict(id);
  }

  // applyLocation moves the page to a location without reloading it, the hot form of following a
  // link (ViewerPageService.ApplyLocation). A location naming another design, or another flatten,
  // opens it through restore. One naming the open design or none applies to the page as it stands,
  // where an empty field leaves its part alone, so a caller sends only what it wants changed.
  //
  // It answers whether the location's verdict resolved, false when it named none.
  async applyLocation(loc: Partial<ViewerLocation>): Promise<boolean> {
    const mount = loc.mount || this.doc.mount;
    const path = loc.path || this.doc.path;
    if (!mount || !path) throw new Error("no design is open and the location names none");
    const flatten = loc.flatten ?? this.flattened;
    if (mount !== this.doc.mount || path !== this.doc.path || flatten !== this.flattened) {
      await this.restore({
        ...emptyLocation(),
        ...loc,
        mount,
        path,
        isDir: false,
        symbols: loc.symbols ?? this.faithfulSymbols,
        flatten,
        subjects: loc.subjects ?? [],
        binds: loc.binds ?? [],
      });
      return loc.verdict ? this.focusedVerdict === loc.verdict : false;
    }
    if (loc.mode && loc.mode !== this.mode) await this.setMode(loc.mode);
    if (loc.layout && loc.layout !== this.currentLayout) await this.setLayout(loc.layout);
    if (loc.symbols !== undefined && loc.symbols !== this.faithfulSymbols) await this.setSymbols(loc.symbols);
    if (loc.sheet && loc.sheet !== this.currentSheet) {
      if (!this.doc.sheets.some((s) => s.id === loc.sheet)) throw new Error(`the open design has no sheet "${loc.sheet}"`);
      await this.showSheet(loc.sheet);
    }
    if (loc.hash) {
      this.linkHash = loc.hash;
      this.views.staleLinkNote(staleLinkNote(this.linkHash, this.doc.designContentHash));
    }
    return this.arrive({ ...emptyLocation(), ...loc, mount, path, subjects: loc.subjects ?? [], binds: loc.binds ?? [] });
  }

  // location is where the page is now, as its URL spells it.
  location(): ViewerLocation {
    return this.currentLoc();
  }

  // hasSheet says whether the open design has a sheet with this id.
  hasSheet(id: string): boolean {
    return this.doc.sheets.some((s) => s.id === id);
  }

  // hasFinding says whether the last run, or the expectation sidecar, has a finding about this
  // subject (and net instance, when given), the set selectFinding can focus.
  hasFinding(subject: string, netId = ""): boolean {
    return this.findFinding(subject, netId) !== undefined;
  }

  // focusedFinding is the subject and net instance of the focused finding, empty when none.
  focusedFinding(): { subject: string; netId: string } {
    return { subject: this.selectedSubject, netId: this.selectedNetId };
  }

  // openSetMember opens one query of the design's project sets, found by the set's name and the
  // query's, as the Sets menu would open it. A name the project no longer keeps says so in the panel
  // rather than opening nothing.
  private async openSetMember(setName: string, name: string): Promise<void> {
    if (!this.views.query || !this.query || !this.doc.mount || !this.doc.path) return;
    try {
      const resp = await this.query.listQuerySets({ snapshot: await this.drawn() });
      const set = resp.querySets.find((s) => s.name === setName)?.set;
      const member = set?.queries.find((q) => q.name === name);
      if (set && member) {
        this.views.query.openSet({ ...set, queries: [member] });
        return;
      }
    } catch {
      // Falls through to the note, so a link that cannot be followed says so.
    }
    this.views.query.setLocateNote(`This link asks "${name}" from the query set "${setName}", which this design's project does not keep.`);
  }

  // currentLoc snapshots the URL-addressable state.
  private currentLoc(): ViewerLocation {
    return {
      mount: this.doc.mount,
      path: this.doc.path,
      isDir: false, // the presenter only ever addresses an open file
      sheet: this.currentSheet,
      mode: this.mode,
      layout: this.currentLayout,
      symbols: this.faithfulSymbols,
      flatten: this.flattened,
      board: this.attachedBoard,
      design: this.readDesign,
      ruleSets: this.readRuleSets,
      verdict: this.focusedVerdict,
      hash: this.linkHash,
      // Named from the focused verdict rather than remembered from the URL, so a verdict reached by
      // clicking in the panel produces the same cheap link as one arrived at from a report.
      rule: this.focusedVerdict ? (this.doc.findVerdict(this.focusedVerdict)?.rule ?? "") : "",
      // Its subjects too, so the link asks the rule about them alone (agni issue 897).
      subjects: this.focusedVerdict ? (this.doc.findVerdict(this.focusedVerdict)?.subjects ?? []).map(subjectParam).filter((p) => p !== "") : [],
      // The trace the panel is showing, so a typed route is addressable and the address bar never
      // disagrees with the panel.
      trace: this.tracedPins,
      traceHops: this.tracedHops,
      walk: this.walked,
      // A query link is read on arrival and not written back, since the panel's tabs are the reader's
      // own from then on.
      query: "",
      title: "",
      binds: [],
      set: "",
      q: "",
      against: "",
      renameApprox: false,
    };
  }

  // syncLocation reports the current URL-addressable state to the host (which reflects it into the
  // browser URL). Cheap and idempotent, since the host dedupes against the address bar.
  private syncLocation(): void {
    this.views.location?.(this.currentLoc());
  }

  // loadRules fetches the rule catalog for the open design (ListRules), defaults the active ruleset
  // to every available rule, and pushes both to the rules panel. A failure leaves an empty catalog,
  // whose reason both panels show (agni issue 1117), rather than erroring the open.
  private async loadRules(mount: string, path: string): Promise<void> {
    if (!this.doc.catalogLoading) {
      this.doc.catalogLoading = true;
      this.pushFindings();
    }
    await this.doc.loadCatalog(this.checks, () => this.snaps.of(artifactUri(mount, path), this.overlay()));
    this.pushRules();
  }

  // pushRules reflects the current catalog, active selection and per-rule fired counts to the rules
  // panel. The fired count comes from the finding cache, so a rule's badge shows how many findings it
  // produced this run.
  private pushRules(): void {
    // fired counts only the currently selected rules, matching the checks panel, so a rule that ran
    // and was then deselected keeps its cached findings but drops out of the fired counts.
    const fired: Record<string, number> = {};
    const fs = this.doc.run?.resp.findings ?? [];
    for (const name of this.doc.selectedRules) fired[name] = fs.filter((f) => f.rule === name).length;
    this.views.rules.setState({ rules: this.doc.rules, selected: this.doc.selectedRules, fired, error: this.doc.catalogError });
  }

  // setRuleSelection adopts a new active ruleset (from the rules panel's checkboxes) and re-renders
  // the findings over just that subset of the last run. It fetches nothing (checks are on-demand), so
  // toggling a rule is instant. A selected rule the last run did not answer shows as pending until
  // the next Run; a deselected rule's findings are hidden.
  async setRuleSelection(names: string[]): Promise<void> {
    this.doc.selectedRules = names;
    this.assembleFindings();
    await this.setHighlights(subjectsToSpecs(this.field()));
  }

  // runChecksForLink resolves a verdict a URL named, running ONE rule when the link says which (see
  // ViewerLocation.rule in router.ts). A cold load has an empty verdict cache, so a link must run
  // something first. Running the whole catalog was 56 rules and about fifteen seconds per click on
  // the board this was measured against, since each click is a fresh page load.
  //
  // A link that also names the verdict's subjects asks that rule about them alone (agni issue 897),
  // and its answer is kept apart from the run, so the rule remains pending in the checks panel. A
  // link from an older revision can get an answer that lacks the verdict, and then the rule runs
  // whole, as before.
  //
  // A link may name no rule, because it is older or hand-typed, or name a rule the catalog does not
  // have. Either one falls back to the full run, because the alternative is resolving nothing and
  // reporting it as a stale link. The rest of the catalog remains PENDING afterwards; the reader who
  // wants it presses Run.
  private async runChecksForLink(rule: string, subjects: string[] = [], verdict = ""): Promise<void> {
    if (!rule || !this.doc.rulesByName.has(rule)) {
      await this.runChecks();
      return;
    }
    const refs = subjects.map(subjectFromParam).filter((s): s is SubjectRef => s !== null);
    if (refs.length > 0) {
      try {
        await this.checkScoped([rule], refs);
      } catch {
        // Falls through to the whole rule.
      }
      if (this.doc.findVerdict(verdict)) return;
    }
    const restore = this.doc.selectedRules;
    this.doc.selectedRules = [rule];
    try {
      await this.runChecks();
    } finally {
      this.doc.selectedRules = restore;
    }
    this.assembleFindings();
  }

  // checkScoped asks CheckDesign for rules about some subjects alone (agni issue 897) and keeps the
  // verdicts it answers apart from the run (Document.scoped), under the convention the run uses.
  async checkScoped(rules: string[], subjects: SubjectRef[]): Promise<CheckDesignResponse> {
    const resp = await this.checks.checkDesign({ snapshot: await this.checked(), rules, subjects });
    this.doc.keepScoped(resp.verdicts ?? []);
    this.doc.keepScopedFindings((resp.findings ?? []).map((f) => this.doc.findingItem(f)));
    return resp;
  }

  // checkSelection asks Properties' question about one selected net, part or pin. It asks the
  // selected rules about that entity alone, and answers null when no rule is selected. notAsked
  // lists the rules the scope left out (SkippedRule.design_wide), which conclude about the whole
  // design. The Checks panel reports a rule this design cannot run at all, and listing it per
  // selection would bury the rest.
  async checkSelection(sel: SubjectRef): Promise<{ resp: CheckDesignResponse; notAsked: { name: string; reason: string }[] } | null> {
    const rules = [...this.doc.selectedRules];
    if (rules.length === 0) return null;
    const resp = await this.checkScoped(rules, [sel]);
    const notAsked = (resp.skipped ?? [])
      .filter((sk) => sk.designWide)
      .map((sk) => ({ name: sk.name, reason: sk.reason }));
    return { resp, notAsked };
  }

  // checkKey names what a selection's checks were asked under, the selected rules and the
  // vocabulary, so Properties asks again when either changes.
  checkKey(): string {
    return `${this.doc.conventionRef}\u0000${this.doc.selectedRules.join(",")}`;
  }

  // runChecks is the on-demand check trigger (the Run button). It fetches the selected rules not
  // yet cached, reconciles the expectation sidecar (a full run), and refreshes interface coverage.
  // It is the only place a design is evaluated, so a large design does not stall the open.
  // Re-entrancy, a catalog still loading and no-open-file are guarded, and running disables the
  // button meanwhile.
  async runChecks(): Promise<void> {
    if (this.checksRunning || this.doc.catalogLoading || !this.doc.mount || !this.doc.path) return;
    const abort = new AbortController();
    this.checksAbort = abort;
    this.checksCancelled = false;
    this.checksRunning = true;
    // No page overlay. The Checks panel says the run is under way and offers Cancel, and the rest of
    // the page remains usable. The engine's separate lanes exist for that (agni issues 911, 918).
    this.pushFindings(); // reflect running=true (the Run button becomes Cancel)
    try {
      await this.runSelection(abort.signal);
      // the sidecar reconcile's full run is deferred to here too
      if (!abort.signal.aborted) await this.refreshExpectations(abort.signal);
      if (!abort.signal.aborted) await this.refreshCoverage(abort.signal);
    } finally {
      this.checksAbort = null;
      this.checksCancelled = abort.signal.aborted;
      this.checksRunning = false;
      this.pushFindings(); // running=false + refreshed pending count
      this.views.events?.("checks.ran", { findings: this.findings.length, cancelled: abort.signal.aborted });
    }
  }

  // cancelChecks stops the run in flight (agni issue 918). The rules it had not answered remain
  // pending, and what it had answered is kept, since each rule's answer arrives whole.
  cancelChecks(): void {
    this.checksAbort?.abort();
  }

  // runSelection asks CheckDesign for the selected rules the run lacks and folds the answer into it,
  // then assembles the visible list and lights up every current finding when the reader asked for
  // that. A failed CheckDesign leaves the run as it was and those rules pending, with the reason on
  // the store's runError (agni issue 1117).
  private async runSelection(signal?: AbortSignal): Promise<void> {
    await this.doc.runMissing(this.checks, () => this.checked(), signal);
    await this.loadMarks();
    this.assembleFindings();
    await this.setHighlights(subjectsToSpecs(this.field())); // every finding at once, when the reader asked for it
  }

  // assembleFindings rebuilds the visible list from the last run for the active ruleset, in a stable
  // rule-then-subject base order that the panel re-sorts. It clears the focus, and pushes the checks,
  // rules (fired counts), and overview (per-sheet counts) panels. It fetches nothing.
  private assembleFindings(): void {
    const selected = new Set(this.doc.selectedRules);
    const all = (this.doc.run?.resp.findings ?? [])
      .filter((f) => selected.has(f.rule))
      .map((f) => this.doc.findingItem(f))
      .map((f) => {
        const ack = (f.verdictIds ?? []).map((id) => this.acks.get(id)).find((a) => a);
        return ack ? { ...f, ack } : f;
      });
    this.acknowledged = all.filter((f) => f.ack?.state === "acknowledged");
    // An acknowledgement of a rule the run answered, on a finding it no longer raises, is listed
    // apart, saying whether its subject is missing or no longer fails.
    const raised = new Set(all.flatMap((f) => f.verdictIds ?? []));
    this.notRaised = this.ackedFindings.filter((f) => selected.has(f.rule) && this.doc.ran(f.rule) && !(f.verdictIds ?? []).some((id) => raised.has(id)));
    this.findings = all
      .filter((f) => f.ack?.state !== "acknowledged")
      .sort((a, b) => (a.rule !== b.rule ? (a.rule < b.rule ? -1 : 1) : a.subject < b.subject ? -1 : a.subject > b.subject ? 1 : 0));
    this.selectedSubject = "";
    this.pushFindings();
    this.pushRules(); // fired counts changed
    this.pushOverview(); // per-sheet counts follow the same findings
  }

  // pushFindings reflects the current findings, focus and selection to the checks panel. It includes
  // the pending count, which counts the selected rules not yet run. That count badges the Run button
  // and tells "press Run" from "ran clean". It also includes the rule catalog summaries, the per-rule
  // one-liners that the merged panel shows.
  private pushFindings(): void {
    const pending = this.doc.selectedRules.filter((n) => !this.doc.ran(n)).length;
    // A failed run names the rules it left pending among those still selected and unanswered, so
    // unticking one drops it from the message.
    const failed = this.doc.runError;
    const failedRules = failed?.rules.filter((n) => this.doc.selectedRules.includes(n) && !this.doc.ran(n)) ?? [];
    const skippedAt = new Map((this.doc.run?.resp.skipped ?? []).map((sk) => [sk.name, sk.reason]));
    const ruleSummaries: Record<string, string> = {};
    const ruleDocs: Record<string, string> = {};
    for (const r of this.doc.rules) {
      if (r.summary) ruleSummaries[r.name] = r.summary;
      if (r.docUrl) ruleDocs[r.name] = r.docUrl;
    }
    const state: FindingsState = {
      findings: this.findings,
      acknowledged: this.acknowledged,
      notRaised: this.notRaised,
      canAcknowledge: this.canAcknowledge,
      verdicts: this.doc.panelVerdictList(),
      focusedVerdict: this.focusedVerdict,
      selected: this.selectedSubject,
      ruleCount: this.doc.selectedRules.length,
      pending,
      running: this.checksRunning,
      cancelled: this.checksCancelled,
      runError: failed && failedRules.length > 0 ? { message: failed.message, rules: failedRules } : undefined,
      catalogLoading: this.doc.catalogLoading,
      catalogError: this.doc.catalogError,
      // These are the rules this design cannot run. The catalog lists them as unavailable and leaves
      // them unticked (agni issue 950). A selected rule that a run skipped joins them all the same. A
      // rule the reader unticked themselves is not news, so it is left out. The list is named here,
      // on the panel that opens by default, because an unanswered question otherwise reads as a clean
      // board. It is sorted, so it does not change between runs with the response order.
      skipped: [
        ...this.doc.rules.filter((r) => !r.available).map((r) => ({ rule: r.name, reason: r.unavailableReason })),
        ...this.doc.selectedRules
          .filter((n) => skippedAt.has(n) && this.doc.rulesByName.get(n)?.available !== false)
          .map((n) => ({ rule: n, reason: skippedAt.get(n) ?? "" })),
      ].sort((a, b) => a.rule.localeCompare(b.rule)),
      ruleSummaries,
      ruleDocs,
      saveNote: this.saveNote,
    };
    this.views.findings.setState(state);
    // The query panel projects the SAME state onto whatever is selected (agni issue 259), so an
    // entity view is a projection of one pass rather than a second evaluation. It gets the whole
    // state rather than a count because only pending/running separate "nothing is wrong with this
    // net" from "nobody has checked it", and this code does not know the selection.
    this.views.query?.setFindings(state);
  }


  private saveNote = "";

  // saveReport writes the selection's run as a file to keep, the check report page or the results
  // document, the same bytes `agni check` writes. The engine renders it from the run the page holds,
  // so saving runs no rules. It needs every selected rule run, which the panel enforces by enabling
  // the control only then.
  async saveReport(format: "html" | "json"): Promise<void> {
    if (!this.doc.mount || !this.doc.path || !this.views.download) return;
    const held = this.doc.heldRun();
    if (!held) return;
    const { names, run } = held;
    const links = this.reportLinks();
    try {
      const resp = await this.checks.renderCheckReport({
        snapshot: await this.checked(),
        rules: names,
        run,
        format: format === "html" ? CheckReportFormat.HTML : CheckReportFormat.RESULTS_JSON,
        links,
      });
      this.views.download({ filename: resp.filename, contentType: resp.contentType, content: resp.content });
      this.saveNote = "";
    } catch (err) {
      this.saveNote = `Could not save the report: ${err instanceof Error ? err.message : String(err)}`;
    }
    this.pushFindings();
  }

  // reportLinks points a saved report's rows back at this viewer, under the page's own base. A
  // dropped design exists only in this tab's worker, so a link to it would open nothing later.
  private reportLinks(): { withheld?: string; urlBase?: string; designUri?: string } {
    return this.doc.mount === BROWSER_MOUNT
      ? { withheld: "This design was opened from the reader's own files, which the browser keeps only in the tab that opened them, so a link to it would open nothing." }
      : { urlBase: this.views.linkBase ?? "", designUri: artifactUri(this.doc.mount, this.doc.path) };
  }

  // reviewWire holds each run the review panel shows as the server returned it, by name, so Save
  // report sends the run itself and nothing is scored again (agni issue 1030).
  private reviewWire = new Map<string, Review>();
  // pageRuns numbers the runs this page holds because the engine stored none (agni issue 931).
  private pageRuns = 0;

  // saveReviewReport writes the selected checklist run as the page `agni review --format html` writes,
  // through the same rpc, and downloads it. A failure is said in the panel.
  async saveReviewReport(): Promise<void> {
    if (!this.reviews || !this.views.download) return;
    const review = this.reviewWire.get(this.reviewState.selected);
    if (!review) return;
    try {
      const resp = await this.reviews.renderReviewReport({ review, links: this.reportLinks() });
      this.views.download({ filename: resp.filename, contentType: resp.contentType, content: resp.content });
      this.reviewState.saveNote = "";
      this.views.events?.("report.saved", { checklist: this.checklistLabel() });
    } catch (err) {
      this.reviewState.saveNote = `Could not save the report: ${err instanceof Error ? err.message : String(err)}`;
    }
    this.pushReview();
  }


  // checksAnswer is the held run as an answer for Tabulate, undefined until the selection has run.
  checksAnswer(): TableAnswer | undefined {
    const held = this.doc.heldRun();
    return held ? { case: "check", value: held.run } : undefined;
  }

  // queryAnswer is one query tab's answer for Tabulate, undefined before it has answered.
  queryAnswer(tab = ""): TableAnswer | undefined {
    const answer = this.answers.get(tab);
    return answer ? { case: "query", value: answer } : undefined;
  }

  // designStem names a saved file after the open design, its file name without the extension.
  designStem(): string {
    const base = (this.doc.path ?? "").split("/").filter(Boolean).pop() ?? "";
    return base.replace(/\.[^.]+$/, "") || "agni";
  }

  // saveChecksCSV saves the held run's findings and verdicts as csv through save, the Tables
  // presenter's saveAnswer (agni issue 956), and shows a failure where Save report shows its own.
  async saveChecksCSV(save: (answer: TableAnswer, stem: string, names: string[]) => Promise<string>): Promise<void> {
    const answer = this.checksAnswer();
    if (!answer) return;
    this.saveNote = await save(answer, this.designStem(), ["findings", "verdicts"]);
    this.pushFindings();
  }

  // saveQueryCSV saves one query tab's answer as csv the same way.
  async saveQueryCSV(save: (answer: TableAnswer, stem: string, names: string[]) => Promise<string>, tab = ""): Promise<void> {
    const answer = this.queryAnswer(tab);
    if (!answer) return;
    const note = await save(answer, this.designStem(), []);
    if (note) this.views.query?.setLocateNote(note);
  }


  // ---- Naming convention (WS9-128) -----------------------------------------------------------
  //
  // A request convention REPLACES the server's startup default (WS3-124; see conventions.ts). The
  // presenter holds the chosen one and stamps it onto every rule-running call, so the checks panel,
  // the report, and a review run answer under one vocabulary.


  // overlayConfig is the overlay for a rule-running call that the composition root makes on the
  // page's behalf, such as the Tables panel running the checks over a comparison's side. That call
  // then checks under the convention the page shows.
  overlayConfig(): OverlayConfig | undefined {
    return this.overlay();
  }

  // overlay builds the overlay that every rule-running call sends. Every call site that runs rules
  // goes through it, so one that did not would stand out from its neighbours.
  private overlay(): OverlayConfig | undefined {
    if (!this.doc.convention && !this.projectState.plain) return undefined;
    return create(OverlayConfigSchema, {
      // The convention goes inside the shared AnalysisConfig, the same message a Project declares. So
      // a request can send any config tier added there, with no second edit here.
      config: { conventions: this.doc.convention ?? undefined },
      // ignore_project is the "show me the built-in catalog" choice. It goes on every rule-running
      // request because each surface composes its own overlay, and a toggle that reached only some
      // would show findings from one catalog beside the rule set of another.
      ignoreProject: this.projectState.plain,
    });
  }

  // resolveProject asks which project the open design belongs to and pushes the answer to the bar.
  // The viewer resolves and SHOWS rather than letting the server's loader silently swap in the
  // design's entry, because the user picked one file and would be looking at a different one (see
  // project.ts).
  private async resolveProject(): Promise<void> {
    if (!this.views.projectBar && !this.views.review && !this.views.conventionBar) return;
    const plain = this.projectState.plain;
    this.projectState = { ...emptyProject(), plain, busy: true };
    this.pushProject();
    if (!this.projects || !this.doc.mount || !this.doc.path) {
      this.projectState = { ...emptyProject(), plain };
      this.pushProject();
      return;
    }
    const uri = artifactUri(this.doc.mount, this.doc.path);
    try {
      const resp = await this.projects.resolveDesign({ uri });
      const d = resp.design;
      this.projectState = {
        ...emptyProject(),
        plain,
        project: resp.project?.name ?? "",
        title: resp.project?.title ?? "",
        design: d?.name ?? "",
        entry: d?.entryUri ?? "",
        // A design that resolved to nothing has no entry to differ from, so the file the user opened
        // is trivially the one being read.
        namedIsEntry: !d || d.entryUri === "" || d.entryUri === uri,
      };
      this.projectResolved = resp;
    } catch (e) {
      this.projectState = { ...emptyProject(), plain, error: messageOf(e) };
      this.projectResolved = undefined;
    }
    this.pushProject();
  }

  private pushProject(): void {
    this.views.projectBar?.setState(this.projectState);
  }

  // setPlainCatalog switches between this design's project config and the built-in catalog, then
  // re-runs whatever is on screen. The toggle answers "whose rules are these" by subtraction, which
  // needs the second run.
  async setPlainCatalog(plain: boolean): Promise<void> {
    if (this.projectState.plain === plain) return;
    this.projectState = { ...this.projectState, plain };
    this.pushProject();
    // The rule LIST is recomposed too, or the panel would list one catalog's rules beside the
    // other's findings.
    await this.loadRules(this.doc.mount, this.doc.path);
    this.views.vocabulary?.changed();
    await this.runChecks();
  }

  // setConvention resolves a stored convention config and applies it to subsequent runs, or clears
  // back to the server's default when ref is empty.
  //
  // It resolves through the SERVER (GetNamingConvention) rather than parsing YAML here, because the
  // browser holds a ref and no filesystem, and a pattern that will not compile is then rejected
  // once instead of on every run.
  //
  // Cached findings are dropped because a convention changes which rules exist and what the engine
  // believes a rail IS, so every cached finding answered a different question.
  async setConvention(ref: string): Promise<void> {
    if (!this.views.conventionBar) return;
    if (ref === "") {
      this.doc.convention = null;
      this.doc.conventionRef = "";
      await this.reloadForConvention();
      this.pushConvention();
      return;
    }
    this.pushConvention(true);
    try {
      const resp = await this.checks.getNamingConvention({ uri: artifactUri(this.doc.mount, ref) });
      this.doc.convention = resp.convention ?? null;
      this.doc.conventionRef = ref;
      await this.reloadForConvention();
      this.pushConvention();
    } catch (e) {
      this.pushConvention(false, messageOf(e));
    }
  }

  // applyConvention puts a convention the Lexicon panel edited in effect, as setConvention does for a
  // file. The value is already compiled, since the panel's last edit was listed through GetLexicon.
  async applyConvention(convention: NamingConvention): Promise<void> {
    this.doc.convention = convention;
    this.doc.conventionRef = EDITED_REF;
    await this.reloadForConvention();
    this.pushConvention();
  }

  // checkedSnapshot is the open design's snapshot under the convention the page shows, "" with no
  // design open.
  async checkedSnapshot(): Promise<string> {
    return this.doc.mount && this.doc.path ? this.checked() : "";
  }

  // reloadForConvention re-reads the rule CATALOG and drops the held run after the vocabulary
  // changes. The catalog reload, dropping the run, and the query-result reset must happen together.
  // A request convention changes which rules EXIST (docsite/content/architecture/web-client.md, "Two
  // caches for one answer will drift"). A client
  // that kept the old catalog would run none of the selected naming rules, which reads as a design
  // with no naming problems.
  private async reloadForConvention(): Promise<void> {
    // A verdict is keyed by rule name, and a convention changes the rule names. So a surviving run
    // could claim coverage for a rule nobody ran.
    this.doc.dropRun();
    this.focusedVerdict = "";
    // Query results were computed under the previous vocabulary too (`net.rail` answers differently),
    // so leaving them would show two vocabularies at once.
    this.answers.clear();
    this.views.query?.clearAnswers();
    if (this.doc.mount && this.doc.path) await this.loadRules(this.doc.mount, this.doc.path);
    this.assembleFindings();
    await this.refreshParts(); // a part's class in the join comes from the read this convention names
    this.views.vocabulary?.changed();
  }

  // pushConvention reports which vocabulary is in effect (WS9-128). Nothing in a findings list
  // distinguishes a finding that changed with the vocabulary from one that changed with the design,
  // so the bar has to say.
  private pushConvention(busy = false, error = ""): void {
    this.views.conventionBar?.setState({
      choices: this.conventionChoices,
      active: this.doc.conventionRef,
      name: this.doc.convention?.name ?? "",
      busy,
      error,
    });
  }

  // conventionChoices and checklistChoices are what each picker offers, filled on load. They are
  // separate fields rather than one shared list because the two pickers resolve their ref through
  // different rpcs against different schemas, so a file that is a valid answer to one is a parse
  // error in the other.
  private conventionChoices: ChecklistOption[] = [];
  private checklistChoices: ChecklistOption[] = [];
  // projectState is what the project bar shows, and projectResolved is the resolution it came from,
  // kept so the pickers can offer what the PROJECT declares rather than every YAML beside the design.
  private projectState: ProjectState = emptyProject();
  private projectResolved?: ResolveDesignResponse;

  // ---- Review (WS9-052) ----------------------------------------------------------------------
  //
  // A review RUN is a resource (WS9-053; see review.ts), so the panel shows the runs already stored
  // for this design and creating one is an explicit act.

  // reviewState is the panel's pushed state, held here because the presenter owns the interaction
  // loop (which run is selected, which checklist is chosen) and the panel is a humble view (C3).
  private reviewState: ReviewState = emptyReview();

  // pushReview sends the current state to the panel, a no-op when the panel is unwired.
  private pushReview(): void {
    this.views.review?.setState({ ...this.reviewState });
  }

  // refreshReviews loads the runs stored for the open design plus the checklists sitting beside it.
  // It runs on each design load, so opening a reviewed board shows its latest verdict rather than
  // an empty panel.
  //
  // A server started without --store answers FailedPrecondition, recorded as
  // storeConfigured=false rather than as an error, because "this deployment keeps no runs" and
  // "nobody has reviewed this board" look identical in an empty list.
  private async refreshReviews(): Promise<void> {
    if (!this.views.review || !this.reviews) return;
    this.reviewState = emptyReview();
    this.reviewWire.clear();
    if (!this.doc.mount || !this.doc.path) {
      this.pushReview();
      return;
    }
    this.reviewState.checklists = this.checklistChoices;
    this.reviewState.checklist = this.reviewState.checklists[0]?.ref ?? "";
    try {
      const resp = await this.reviews.listReviews({ filter: `design="${artifactUri(this.doc.mount, this.doc.path)}"` });
      this.reviewState.runs = resp.reviews.map(reviewFromWire);
      for (const r of resp.reviews) this.reviewWire.set(r.name, r);
      // Newest first comes from the server, so the head is the latest run.
      this.reviewState.selected = this.reviewState.runs[0]?.name ?? "";
    } catch (e) {
      if (isStoreUnconfigured(e)) this.reviewState.storeConfigured = false;
      else this.reviewState.error = messageOf(e);
    }
    this.pushReview();
  }

  // pickerChoices fills the convention and checklist pickers, ONE LIST PER KIND. When the design
  // resolves to a project that declares either, the lists hold what the PROJECT declares. That means
  // its named checklists, sent as values, and no convention files. The project's conventions are a
  // section of project.yaml that every run already composes (agni issue 828).
  //
  // The kinds are kept APART because a checklist and a naming convention are parsed by different rpcs,
  // and offering a checklist in the vocabulary picker fails with a YAML error naming a field the
  // other schema has never heard of. Profiles appear in NEITHER, since a profile is composed into
  // the catalog rather than selected.
  //
  // A page reading a stored design, or checking under rule sets, offers their checklists, which
  // ListChecklists lists ahead of any project's (agni issue 1851).
  //
  // A design with no project and no rule set falls back to listing the siblings for both. Nothing
  // declared anything, and offering a file that turns out not to be a checklist costs one clear error
  // where hiding a real one costs a user their own file.
  private async pickerChoices(): Promise<{ conventions: ChecklistOption[]; checklists: ChecklistOption[] }> {
    const cfg = this.projectResolved?.project?.config;
    let declared = cfg?.checklists ?? [];
    // The descriptor's own config misses what the project inherits through extends, so the checklists
    // come from ListChecklists, which answers from the composed config the CLI's review reads (agni
    // issues 829, 859). A failure keeps the descriptor's own list rather than offering nothing.
    const packed = this.readDesign !== "" || this.readRuleSets.length > 0;
    if ((this.projectResolved?.project || packed) && this.reviews) {
      try {
        declared = (await this.reviews.listChecklists({ snapshot: await this.drawn() })).checklists;
      } catch {
        // the descriptor's own checklists stand
      }
    }
    if ((cfg && cfg.conventions) || declared.length > 0) {
      return { conventions: [], checklists: projectChecklistOptions(declared) };
    }
    const siblings = await this.yamlSiblings();
    return { conventions: siblings, checklists: siblings };
  }

  // yamlSiblings lists the design's own directory and keeps the YAML files. It does not read them,
  // because the server decides whether a YAML file is a checklist or a naming convention
  // (GetReviewManifest / GetNamingConvention), and guessing here would either hide a user's real
  // file or duplicate two parsers in the browser. One listing feeds BOTH pickers, since a project
  // keeps its review.yaml and its conventions.yaml side by side.
  private async yamlSiblings(): Promise<ChecklistOption[]> {
    if (!this.workspace) return [];
    const slash = this.doc.path.lastIndexOf("/");
    const dir = slash < 0 ? "" : this.doc.path.slice(0, slash);
    try {
      const resp = await this.workspace.listDir({ uri: artifactUri(this.doc.mount, dir) });
      return checklistOptions(resp.entries.map((e) => ({ name: e.name, path: uriPath(e.uri), isDir: e.isDir })));
    } catch {
      return [];
    }
  }

  // designParent is the project resource name the open design belongs to, "" when it belongs to
  // none or when resolution fails. A failure is not surfaced, because the run still stores
  // unparented, which beats refusing to record a review that ran.
  private async designParent(): Promise<string> {
    if (!this.projects || !this.doc.mount || !this.doc.path) return "";
    try {
      const resp = await this.projects.resolveDesign({ uri: artifactUri(this.doc.mount, this.doc.path) });
      return resp.project?.name ?? "";
    } catch {
      return "";
    }
  }

  // createReview runs the chosen checklist against the open design and stores the result, then
  // shows it. The manifest is sent as a VALUE (C22). A project's checklist already is one. A file
  // beside the design is resolved server-side first (GetReviewManifest), because the browser holds a
  // ref and no filesystem.
  async createReview(): Promise<void> {
    if (!this.views.review || !this.reviews) return;
    if (this.reviewState.running) return;
    if (!this.doc.mount || !this.doc.path || !this.reviewState.checklist) return;
    const abort = new AbortController();
    this.reviewAbort = abort;
    const signal = abort.signal;
    this.reviewState = { ...this.reviewState, running: true, error: "", cancelled: false };
    // As with a check run, the Review panel shows the run and its Cancel, and nothing covers the page.
    this.pushReview();
    try {
      // A project's checklist is already a value. Only a file found beside the design is resolved.
      const chosen = this.checklistChoices.find((c) => c.ref === this.reviewState.checklist);
      const manifest =
        chosen?.manifest ??
        (await this.reviews.getReviewManifest({ uri: artifactUri(this.doc.mount, this.reviewState.checklist) })).manifest;
      const req = {
        // Resolved here rather than re-derived by the server, so the run is filed under the project
        // whose config scored it. An empty parent is a real answer, since a design on a mounted
        // folder often belongs to no project.
        parent: await this.designParent(),
        snapshot: await this.checked(),
        manifest,
      };
      // An engine that keeps no store still scores a checklist with validate_only (agni issue 931).
      // The browser engine is always one of these. This page then holds the run instead of a store.
      let created: Review;
      if (this.reviewState.storeConfigured) {
        try {
          created = await this.reviews.createReview(req, { signal });
        } catch (e) {
          if (!isStoreUnconfigured(e)) throw e;
          this.reviewState.storeConfigured = false;
          created = await this.reviews.createReview({ ...req, validateOnly: true }, { signal });
        }
      } else {
        created = await this.reviews.createReview({ ...req, validateOnly: true }, { signal });
      }
      // An unstored run has no name, so the page names it to tell its runs apart.
      if (!created.name) created.name = `page/${++this.pageRuns}`;
      const run = reviewFromWire(created);
      // An unstored run has no stored time, so the page labels it with when it scored it.
      if (!run.createdAt) run.createdAt = new Date().toISOString().replace(/\.\d+Z$/, "Z");
      this.reviewWire.set(created.name, created);
      // Prepend rather than refetch, since the new run is the newest and the server already handed
      // back the whole document.
      this.reviewState.runs = [run, ...this.reviewState.runs];
      this.reviewState.selected = run.name;
    } catch (e) {
      // A run the reader stopped is not a failure to report.
      if (signal.aborted) this.reviewState.cancelled = true;
      else this.reviewState.error = messageOf(e);
    } finally {
      this.reviewAbort = null;
      this.reviewState.running = false;
      this.pushReview();
      this.views.events?.("checklist.ran", {
        checklist: this.checklistLabel(),
        ok: !this.reviewState.error && !this.reviewState.cancelled,
      });
    }
  }

  // checklistLabel is the picker's name for the chosen checklist, as a reader sees it.
  private checklistLabel(): string {
    const ref = this.reviewState.checklist;
    return this.checklistChoices.find((c) => c.ref === ref)?.label ?? ref;
  }

  // cancelReview stops the checklist run in flight, which shares the jobs lane with a check run
  // (agni issue 918).
  cancelReview(): void {
    this.reviewAbort?.abort();
  }

  // showReview selects a stored run. The document is already held, so this is local.
  showReview(name: string): void {
    if (!this.views.review) return;
    this.reviewState.selected = name;
    this.pushReview();
  }

  // setChecklist chooses which manifest the next run scores.
  setChecklist(ref: string): void {
    if (!this.views.review) return;
    this.reviewState.checklist = ref;
    this.pushReview();
  }

  // runTrace walks from one named pin to another over the open design and lights the answer.
  //
  // The highlight goes through the SAME two-layer stack a query cell and a verdict use, with the
  // findings layer as context underneath and the route as the figure on top. traceSubjects decides
  // what to light for each outcome (see trace.ts), including the two nets that fail to join on a
  // no-route.
  //
  // A malformed pin is caught HERE rather than at the server, since it is a typo in the box the
  // panel is showing.
  async runTrace(fromText: string, toText: string, hops = 0): Promise<void> {
    const view = this.views.trace;
    if (!view) return;
    const from = parseEndpoint(fromText);
    const to = parseEndpoint(toText);
    if (!from || !to) {
      view.setState(errorTrace("Name each end as <ref-des>.<pin>, for example U1.3"));
      return;
    }
    if (!this.doc.mount || !this.doc.path) {
      view.setState(errorTrace("Open a design first"));
      return;
    }
    view.setState(loadingTrace());
    let state;
    try {
      const resp = await this.client.traceDesign({ snapshot: await this.drawn(), from, to, hops });
      if (!resp.trace) {
        view.setState(errorTrace("The server answered with no trace"));
        return;
      }
      state = traceFromResponse(resp.trace);
    } catch (e) {
      view.setState(errorTrace(e instanceof Error ? e.message : String(e)));
      return;
    }
    view.setState(state);
    // Recorded whatever the outcome, so a link can hold a NEGATIVE answer too.
    this.tracedPins = `${from.refDes}.${from.pin},${to.refDes}.${to.pin}`;
    this.tracedHops = hops;
    this.syncLocation();
    const subjects = traceSubjects(state);
    if (subjects.length === 0) {
      this.views.underlay?.([], false);
      return;
    }
    if (this.mode === "native") await this.setMode("svg");
    // Go to a sheet the answer is ON, the way selectFinding does, or a cold link draws on the
    // design's first sheet, which on an 82-sheet export is a table of contents with no wires (agni
    // issue 657). traceSheet prefers the FROM endpoint's sheet (see trace.ts), and an answer drawn
    // nowhere leaves the view alone.
    const target = traceSheet(state);
    if (target && target !== this.currentSheet) await this.showSheet(target);
    const focus = withFocusShape(subjectsToSpecs(subjects), this.highlightStyle);
    this.lastFocus = focus;
    await this.setHighlights(focusStack(this.field(), subjects, focus));
    // The sheet views light the route too, and a following one frames it (agni issue 1551).
    this.views.underlay?.(focus, true);
  }

  // reachFrom asks what a trace from one pin reaches within hops crossings, for the Trace panel's end
  // pin list (agni issue 1541). It answers null for text that names no pin, before a design is open,
  // and when the engine fails, so the list falls back to every pin. A start pin the design does not
  // have comes back with its reason.
  async reachFrom(fromText: string, hops: number): Promise<Reach | null> {
    const from = parseEndpoint(fromText);
    if (!from || !this.doc.mount || !this.doc.path) return null;
    try {
      const r = await this.client.reachablePins({ snapshot: await this.drawn(), from, hops });
      return {
        from: fromText,
        hops,
        reason: r.reason,
        pins: r.pins.map((p) => ({ ref: p.end?.endpoint?.refDes ?? "", pin: p.end?.endpoint?.pin ?? "", name: p.end?.pinName ?? "", net: p.end?.net ?? "", depth: p.depth })),
        rails: r.rails.map((x) => ({ net: x.net, depth: x.depth, pins: x.pins })),
      };
    } catch {
      return null;
    }
  }

  // runWalk walks outwards from a part or pin (agni issue 1341) and shows the walk in the Trace tab.
  // The canvas moves to the sheet the walk starts on and lights the start alone, the host zooms to
  // it, and then each hop lights around it in its own shade. A start that names nothing is an answer
  // the tab states, and the canvas is left alone.
  async runWalk(req: WalkRequest): Promise<void> {
    const view = this.views.walk;
    if (!view) return;
    const [ref, pin] = splitStart(req.start);
    if (!ref) {
      view.setWalk(errorWalk(req, "Name a part, such as R1, or a pin, such as U7.3"));
      return;
    }
    if (!this.doc.mount || !this.doc.path) {
      view.setWalk(errorWalk(req, "Open a design first"));
      return;
    }
    view.setWalk(loadingWalk(req));
    let state;
    try {
      // A goal question rides on the same request, so its routes extend the walk they start from (agni
      // issue 1340).
      const g = req.goal;
      const [toRef, toPin] = splitStart(g?.to ?? "");
      const goal = g?.kind ? { kind: g.kind, at: g.at, to: { refDes: toRef, pin: toPin } } : undefined;
      const resp = await this.client.walkDesign({ snapshot: await this.drawn(), from: { refDes: ref, pin }, kind: req.kind, hops: req.hops, through: req.through, goal });
      if (!resp.walk) {
        view.setWalk(errorWalk(req, "The server answered with no walk"));
        return;
      }
      state = walkFromResponse(req, resp.walk);
    } catch (e) {
      view.setWalk(errorWalk(req, e instanceof Error ? e.message : String(e)));
      return;
    }
    view.setWalk(state);
    this.walkState = state;
    this.walked = req;
    this.syncLocation();
    this.views.underlay?.(walkSpecs(state));
    this.views.showPanel?.("trace");
    if (state.reason) return;
    if (this.mode === "native") await this.setMode("svg");
    // A routed goal moves the view to its route, so the part it reached is on screen (agni issue 1423).
    const onSheet = walkSheet(state);
    const target = goalSheet(state, onSheet) || onSheet;
    if (target && target !== this.currentSheet) await this.showSheet(target);
    const route = goalRevealSpecs(state);
    await this.setHighlights(route.length > 0 ? route : walkStartMarks(state));
    this.views.reveal?.();
    await this.setHighlights(walkSpecs(state));
  }

  // locateInWalk moves to a net or part of the walk on screen and lays the focus highlight over the
  // walk's shades, so locating one row of the walk keeps the rest of it lit. The host zooms to it.
  async locateInWalk(kind: string, subject: string, sheet?: string): Promise<void> {
    if (!subject) return;
    const target = kind === "component" ? await this.partSheet(subject, sheet) : sheet;
    if (target && target !== this.currentSheet) await this.showSheet(target);
    if (this.mode === "native") await this.setMode("svg");
    const focus = withFocusShape(entitySpecs(kind, subject), this.highlightStyle);
    await this.setHighlights([...walkSpecs(this.walkState), ...focus]);
    this.views.reveal?.();
  }

  // partSheet is the sheet to open for a part the Trace tab lists. The tab lists a part under a net,
  // and the net's sheet need not draw the part, so the engine says where the part is drawn (agni issue
  // 1580). The shown sheet stays when it draws the part. The net's sheet is the answer when the
  // engine has none.
  private async partSheet(ref: string, hint?: string): Promise<string | undefined> {
    try {
      const resp = await this.client.locateSubjects({
        snapshot: await this.drawn(),
        subjects: [{ kind: "component", ref, pin: "" }],
        board: this.currentSheet === "board",
      });
      const drawnOn = resp.subjects[0]?.sheetIds ?? [];
      return drawnOn.length > 0 ? sheetToOpen(drawnOn, this.currentSheet) : hint;
    } catch {
      return hint;
    }
  }

  // clearWalk drops the walk from the Trace tab and the address bar, and its highlight.
  async clearWalk(): Promise<void> {
    this.walked = { start: "", kind: "", hops: 0, through: [] };
    this.walkState = emptyWalk();
    this.views.walk?.setWalk(emptyWalk());
    this.syncLocation();
    this.views.underlay?.([]);
    await this.setHighlights([]);
  }

  // refreshCoverage fetches the interface-coverage matrix for the open design (WS9-041) and pushes
  // it to the coverage panel, a no-op when the panel is unwired. A design with no detected interface
  // pushes an empty state, and so does a fetch failure. The panel then shows its empty message rather
  // than stale coverage from the previous design.
  private async refreshCoverage(signal?: AbortSignal): Promise<void> {
    if (!this.views.coverage) return;
    if (!this.doc.mount || !this.doc.path) {
      this.views.coverage.setState(emptyCoverage());
      return;
    }
    try {
      const resp = await this.checks.getInterfaceCoverage({ snapshot: await this.checked() }, { signal });
      this.views.coverage.setState(coverageFromResponse(resp));
    } catch {
      this.views.coverage.setState(emptyCoverage());
    }
  }

  // refreshParts fetches the datasheet-params join for the open design (WS9-035) and pushes it to
  // the parts panel, a no-op when the panel is unwired. A design with no joined specs pushes an
  // empty state, and so do a serve started without --datasheets and a fetch failure. The panel then
  // shows its empty hint rather than stale parts from the previous design.
  private async refreshParts(): Promise<void> {
    if (!this.views.parts) return;
    if (!this.doc.mount || !this.doc.path) {
      this.views.parts.setState(emptyParts());
      return;
    }
    try {
      const resp = await this.checks.getComponentParams({ snapshot: await this.checked() });
      this.views.parts.setState(partsFromResponse(resp));
    } catch {
      this.views.parts.setState(emptyParts());
    }
  }

  // clearExpectations resets the expectations panel to empty and pushes it. It is called on design
  // load, because the sidecar reconcile runs with the on-demand Run (refreshExpectations). So before
  // the first Run the panel shows its neutral empty state. Reconciling against zero findings would
  // mislabel every non-pending expectation "missing".
  private clearExpectations(): void {
    this.doc.expectations = [];
    this.doc.expectationFindings = [];
    this.doc.hasSidecar = false;
    this.pushExpectations();
  }

  // refreshExpectations loads the design's expectation sidecar and reconciles it for the panel. It
  // reconciles against a FULL check run (every rule), not the checks-panel's selection, so a
  // "missing" row means the rule ran and did not fire, not that it was deselected. Runs as part of the
  // on-demand check run (runChecks); a design with no sidecar leaves the panel empty.
  private async refreshExpectations(signal?: AbortSignal): Promise<void> {
    this.doc.expectations = [];
    this.doc.expectationFindings = [];
    this.doc.hasSidecar = false;
    if (this.doc.mount && this.doc.path) {
      try {
        const exp = await this.checks.getExpectations({ snapshot: await this.checked() }, { signal });
        this.doc.hasSidecar = exp.hasSidecar;
        this.doc.expectations = exp.expectations.map((e) => ({ rule: e.rule, subjects: e.subjects, pending: e.pending, why: e.why }));
        if (this.doc.hasSidecar) {
          const resp = await this.checks.checkDesign({ snapshot: await this.checked(), rules: [] }, { signal });
          this.doc.expectationFindings = resp.findings.map((f) => ({
            rule: f.rule,
            category: "",
            profile: "",
            severity: f.severity,
            kind: f.subject?.kind ?? "",
            subject: f.subject?.ref ?? "",
            pin: f.subject?.pin ?? "",
            netId: f.subject?.netId ?? "",
            busId: f.subject?.busId ?? "",
            message: f.message,
            inconclusive: f.inconclusive ?? false,
            context: contextFromWire(f.context),
            sheets: this.doc.sheetBadges(f.sheets ?? []),
            locateReason: f.locateReason ?? 0,
          }));
        }
      } catch {
        this.doc.hasSidecar = false; // no netlist / bad path: no overlay/caption rather than erroring
      }
    }
    // A conformance fixture's assertions become the status-colored highlight overlay (the anchored
    // half), replacing the plain "all findings lit" base, plus the caption (the non-anchored
    // verdict). A real design with no sidecar keeps the findings base and hides the caption.
    if (this.doc.hasSidecar) {
      await this.setHighlights(expectationSpecs(this.reconcileExpectations(), this.doc.expectationFindings));
    }
    this.pushExpectations();
  }

  // reconcileExpectations joins the sidecar against the full-run findings, stamping each row with its
  // rule's catalog summary (WS9-020). Empty when the design has no sidecar.
  private reconcileExpectations(): ExpectationRow[] {
    return this.doc.hasSidecar
      ? reconcile(this.doc.expectations, this.doc.expectationFindings, (rule) => this.doc.rulesByName.get(rule)?.summary ?? "")
      : [];
  }

  // pushExpectations reflects the conformance caption (WS9-045), the set-equality verdict and
  // counts for a design with a sidecar, null (hidden) otherwise. It sets no highlight, because
  // refreshExpectations applies the anchored overlay once and a later focus change must not disturb
  // it.
  private pushExpectations(): void {
    this.views.expectationCaption(this.doc.hasSidecar ? expectationCaption(this.reconcileExpectations()) : null);
  }

  // setHighlights replaces the active highlight layers (the selection API). Each spec selects
  // components/nets/pins with a color/alpha; an empty array clears everything. The WebGL canvas
  // applies specs locally since it holds the packed keys, and SVG mode fetches the matching overlay
  // document and composites it above the sheet. Native mode shows the format's own golden document,
  // which the overlay cannot frame-match, so highlights are not drawn there until the next switch
  // to WebGL/SVG.
  // setLens lays the colour-by lens's layers under every other highlight (agni issue 2425). An empty
  // list turns the lens off. The lens stays across a highlight change, since it is view state.
  async setLens(specs: HighlightSpec[]): Promise<void> {
    this.lensSpecs = specs;
    this.canvas.setHighlights(this.drawnHighlights());
    await this.refreshSvgOverlay();
  }

  // drawnHighlights is what the canvas lights: the lens's layers, then the page's. The SVG overlay of a
  // board leaves the lens out, as the WebGL canvas does, since a board's net labels carry it.
  private drawnHighlights(forOverlay = false): HighlightSpec[] {
    if (!this.lensSpecs.length || (forOverlay && this.currentSheet === "board")) return this.highlights;
    return [...this.lensSpecs, ...this.highlights];
  }

  async setHighlights(specs: HighlightSpec[]): Promise<void> {
    this.highlights = specs;
    // Any change to the highlight drops the focused verdict, because every path that replaces the
    // highlight invalidates the claim the URL makes. locateVerdict re-sets it AFTER calling this,
    // so the one path that owns a proof keeps it.
    this.focusedVerdict = "";
    this.canvas.setHighlights(this.drawnHighlights());
    // Pushed HERE rather than at each of the seven call sites, because every one has to update the
    // clear control's enabled state.
    this.pushControls();
    await this.refreshSvgOverlay();
  }

  // clearHighlights turns the highlight field off entirely (agni issue 348). Toggling the focused
  // row off is NOT this, because that path restores the base layer.
  //
  // It drops the FOCUS too, so the panel does not keep a selected row beside a cleared drawing and
  // the next style change does not repaint a dismissed focus.
  async clearHighlights(): Promise<void> {
    this.selectedSubject = "";
    this.selectedNetId = "";
    this.views.findings.setFindingLocateNote("");
    this.pushFindings();
    await this.setHighlights([]);
  }

  // refreshSvgOverlay fetches the highlight overlay for the current sheet and stacks it above the
  // SVG document. With no highlights, or after a failed fetch, it clears the overlay instead. Called
  // whenever the specs change or an SVG sheet (re)renders, because the overlay is framed per sheet
  // and must be re-fetched with the base document.
  private async refreshSvgOverlay(): Promise<void> {
    if (this.mode !== "svg" || !this.currentSheet) return;
    if (this.drawnHighlights(true).length === 0) {
      this.render.setSvgOverlay("");
      return;
    }
    try {
      const resp = await this.client.highlightSheet({
        snapshot: await this.drawn(),
        sheet: this.currentSheet,
        layout: this.currentLayout,
        symbols: this.faithfulSymbols ? SymbolSource.FAITHFUL : SymbolSource.GLYPH,
        format: SheetFormat.SVG,
        specs: this.drawnHighlights(true).map(({ offBoard: _, ...spec }) => spec),
      });
      this.render.setSvgOverlay(resp.content.case === "svg" ? resp.content.value : "");
    } catch {
      this.render.setSvgOverlay("");
    }
  }

  // selectFinding focuses one finding, highlighting just its subject by kind (net, component, or
  // pin) in whichever renderer is showing. Clicking the focused finding again clears the focus and
  // returns to highlighting every current finding. sheet names an explicit sheet to show (a badge
  // click); without it, a subject absent from the current sheet navigates to the first sheet it
  // lives on (WS9-024). An explicit sheet never toggles the focus off, so clicking a second badge
  // of a focused spanning net just switches sheets.
  //
  // It returns what the focused finding is about, so the host can select it, and null when the click
  // toggled the focus off or named no finding.
  async selectFinding(subject: string, sheet?: string, netId = ""): Promise<Selection | null> {
    const toggleOff = this.selectedSubject === subject && this.selectedNetId === netId && !sheet;
    this.selectedSubject = toggleOff ? "" : subject;
    this.selectedNetId = toggleOff ? "" : netId;
    this.pushFindings();
    // Native shows the tool's own golden document (no overlay); hop to SVG to see the tint.
    if (!toggleOff && this.mode === "native") await this.setMode("svg");
    if (toggleOff) {
      this.views.findings.setFindingLocateNote("");
      await this.setHighlights(subjectsToSpecs(this.field())); // back to the field, or to nothing
      return null;
    }
    const focused = this.findFinding(subject, netId);
    if (focused) {
      await this.navigateToFindingItem(focused, sheet);
      this.views.events?.("finding.selected", { rule: focused.rule, subject });
    } else if (sheet && sheet !== this.currentSheet) {
      // Badge on a subject whose rule is not in the active findings list (WS9-024).
      await this.showSheet(sheet);
      await this.reapplyFocus(subject, netId);
    } else {
      await this.reapplyFocus(subject, netId);
    }
    return focused ? selectionFromFinding(focused) : null;
  }

  // findFinding locates the focused finding by its per-instance id when one is given, and else by
  // subject name. The id is a net id, or a bus id for a bus finding (WS7-042b), and the two
  // namespaces are disjoint. So the id picks one of two same-named nets or anonymous buses. It falls
  // back to the acknowledged findings, which the Checks panel lists under Acknowledged, and then to
  // the full-run expectation findings, since a subject can be clicked from the expectations panel
  // with its rule deselected.
  private findFinding(subject: string, id: string): FindingItem | undefined {
    const match = (f: FindingItem) => (id !== "" ? f.netId === id || f.busId === id : f.subject === subject);
    return this.findings.find(match) ?? this.acknowledged.find(match) ?? this.doc.expectationFindings.find(match);
  }

  // reapplyFocus (re)builds the focus highlight for a subject/instance on the current sheet, stamping
  // the active user style (WS9-044). Shared by selectFinding's non-toggle tail and setHighlightStyle,
  // so changing the style live-updates the currently focused subject.
  private async reapplyFocus(subject: string, netId = ""): Promise<void> {
    const focused = this.findFinding(subject, netId);
    const focusLayers = focused ? withFocusShape(findingSpec(focused), this.highlightStyle) : [];
    this.lastFocus = focusLayers;
    await this.setHighlights(focusStack(this.field(), focused ? [{ kind: focused.kind, subject: focused.subject, pin: focused.pin ?? "", netId: focused.netId ?? "" }] : [], focusLayers));
  }

  // showAllFindings says whether the drawing shows every finding of the run at once (agni issue 356).
  // Off by default, since on a sheet with a few dozen findings the field lit most of the drawing in
  // the focus colour before anything was clicked. The Sheets panel's per-sheet counts give the
  // overview, and a clicked finding is drawn either way.
  private showAllFindings = false;

  // field is the findings drawn as the run-wide field: every one when showAllFindings is on, none
  // when it is off. Every path that paints the field, or stacks a focus over it, reads it here.
  private field(): FindingItem[] {
    return this.showAllFindings ? this.findings : [];
  }

  // setShowAllFindings turns the run-wide field on or off and repaints, with a focused finding over
  // the field or the field alone. Whatever else was located is replaced, as any repaint replaces it.
  async setShowAllFindings(on: boolean): Promise<void> {
    if (this.showAllFindings === on) return;
    this.showAllFindings = on;
    if (this.selectedSubject) await this.reapplyFocus(this.selectedSubject, this.selectedNetId);
    else await this.setHighlights(subjectsToSpecs(this.field()));
  }

  // setHighlightStyle applies a user highlight style (WS9-044) to the focus marker. Subsequent
  // focuses use it, and a currently focused subject re-renders in it immediately. The presenter
  // does not persist the style (that is dock chrome); passing undefined restores the built-in look.
  setHighlightStyle(style: FocusStyle | undefined): void {
    this.highlightStyle = style;
    if (this.selectedSubject) void this.reapplyFocus(this.selectedSubject, this.selectedNetId);
  }

  // showSheet renders one sheet of the current file in the active mode and marks it active.
  // Native rendering shells out to an external tool, which can fail on a given board/sheet; if
  // it does, fall back to the always-available SVG render rather than leaving an error on screen.
  // showSheet resolves true when the sheet drew, and false when its request failed and the summary
  // says why.
  async showSheet(sheetId: string): Promise<boolean> {
    this.currentSheet = sheetId;
    this.views.drawingNote(drawingNote(this.servedDrawingNote, sheetId));
    // The query panel marks the badge pointing at the sheet on screen, so it has to hear about
    // EVERY navigation and not only the ones a result cell started. Navigating by the sheet tabs
    // would otherwise leave the mark on the sheet the reader has left.
    this.views.query?.setCurrentSheet(sheetId);
    this.saveShownView(); // remember the outgoing view before this render replaces it
    this.setBusy(true, "rendering…");
    try {
      try {
        await this.renderSheet(sheetId, formatFor(this.mode));
        this.views.summary(this.doc.summary); // clear any prior transient error
      } catch (e) {
        if (this.mode !== "native") throw e;
        await this.renderSheet(sheetId, SheetFormat.SVG);
        this.views.summary(`${this.doc.summary} · native unavailable, showing SVG`);
      }
      return true;
    } catch (e) {
      this.views.summary(`error: ${String(e)}`);
      return false;
    } finally {
      this.setBusy(false);
      this.syncLocation(); // the selected file/sheet/view is the URL, error or not
    }
  }

  // renderSheet fetches one sheet in the given format, draws it in the matching renderer, then
  // restores a remembered pan/zoom for the current (mode, file, sheet); otherwise the fresh fit
  // stands. It keys the view on the active mode, so a native-mode SVG fallback still restores the
  // native slot's view (native and SVG share the SVG host). Throws on RPC failure.
  private async renderSheet(sheetId: string, format: SheetFormat): Promise<void> {
    const symbols = this.faithfulSymbols ? SymbolSource.FAITHFUL : SymbolSource.GLYPH;
    const packedBoard = sheetId === "board" && format === SheetFormat.PACKED;
    this.canvasDrawsPacked = packedBoard;
    // A board open names each phase on the loader and logs each phase's time (agni issue 2158).
    const phases = packedBoard ? new OpenPhases() : undefined;
    const progress: BoardProgress = { label: (text) => this.setBusyPhase(text), phases };
    if (phases) {
      phases.enter("reading design");
      progress.label("reading design…");
    }
    const snapshot = await this.drawn();
    let resp: Pick<Awaited<ReturnType<DesignClient["getSheet"]>>, "content" | "boardLayers" | "boardStack">;
    let innerLater = false;
    if (packedBoard && phases) {
      // A board in WebGL comes a layer at a time (agni issues 2010 and 2016). Chunks a sheet view or
      // an earlier draw fetched are kept, so the canvas asks only for the layers it lacks.
      const kept = this.boardChunks?.snapshot === snapshot ? this.boardChunks : null;
      // The catalog is small and asked on every open. The layers come by their content key, so a
      // reload reads them from the browser's cache (agni issue 2044).
      if (!kept) {
        phases.enter("preparing board");
        progress.label("preparing board…");
        this.boardChunks = await this.boardCatalog(snapshot);
      }
      this.adoptBoardRows(this.boardChunks!.rows);
      // The inner copper comes after the first draw, so a board with full inner planes shows over a
      // slow link before its planes arrive (agni issue 2159). fetchShownLayers asks for it below.
      const split = firstFrame(this.layersToFetch(), this.boardRows);
      innerLater = split.later.length > 0;
      await this.fetchBoardLayers(split.now, this.boardChunks!.stack === undefined, progress);
      const chunks = this.boardChunks!;
      // Merging and drawing block the page. On an open slow enough that the loader shows, the label
      // paints before each starts.
      phases.enter("decoding");
      progress.label("decoding…");
      await paintIfShown(phases);
      const merged = this.mergedBoard();
      phases.enter("drawing");
      progress.label("drawing…");
      await paintIfShown(phases);
      this.canvas.showSheet(merged);
      this.render.showWebgl();
      const ms = phases.end();
      console.info(`agni drew board ${artifactUri(this.doc.mount, this.doc.path)} in ${ms} ms: ${phases.line()}`);
      resp = { content: { case: undefined }, boardLayers: chunks.rows, boardStack: chunks.stack };
    } else {
      const fromParts = sheetId !== "board" && format === SheetFormat.PACKED ? await this.packedSheetFromParts(snapshot, sheetId, this.currentLayout, symbols) : null;
      resp = fromParts ? { content: { case: "packed", value: fromParts }, boardLayers: [], boardStack: undefined } : await this.client.getSheet({ snapshot, sheet: sheetId, layout: this.currentLayout, format, symbols });
      switch (resp.content.case) {
        case "packed":
          this.canvas.showSheet(resp.content.value);
          this.render.showWebgl();
          break;
        case "svg":
          this.render.showSvg(resp.content.value);
          break;
      }
    }
    if (sheetId === "board") this.boardDrawnFor = snapshot;
    const key = this.viewKey(this.mode, sheetId);
    const saved = this.viewMemory.get(key);
    if (saved != null) this.render.setView(this.mode, saved);
    this.shownKey = key;
    this.shownMode = this.mode;
    this.pushSheets(sheetId);
    this.pushControls(); // the board flag follows the shown sheet
    if (sheetId === "board") {
      // restore the chosen view
      this.adoptBoardRows(resp.boardLayers);
      this.boardStack = resp.boardStack;
      this.render.setBoardLayers(this.boardRows, this.hiddenLayers);
      this.pushOverview(sheetId);
      // The inner copper the first draw left out comes now, and the board redraws with it, keeping
      // any view the reader has moved to meanwhile.
      if (innerLater) void this.fetchShownLayers();
      // A board opened with the side in view fetches the other side's outer copper when the page is
      // idle, so a flip or the Back preset draws without a wait (agni issue 2185).
      if (packedBoard && this.openedBySide && this.warmAhead) whenIdle(() => void this.warmOtherSide());
    } else {
      // A schematic draws every layer row, so no rule meant for the board reaches it.
      this.render.setBoardLayers([], new Set());
    }
    // Re-stack the highlight overlay for the freshly drawn sheet (showSvg cleared the old
    // one); a no-op in WebGL mode (the canvas reapplies its specs itself) or with no specs.
    await this.refreshSvgOverlay();
  }

  // saveShownView snapshots the currently displayed renderer's pan/zoom into viewMemory, so it
  // can be restored when this (mode, file, sheet) is shown again.
  private saveShownView(): void {
    if (!this.shownKey) return;
    const v = this.render.getView(this.shownMode);
    if (v != null) this.viewMemory.set(this.shownKey, v);
  }

  // setBusy toggles the loading indicator, counting nested renders (openFile -> showSheet) so
  // it only clears once the outermost finishes. An optional label names the phase being started.
  private setBusy(busy: boolean, label?: string): void {
    this.busyDepth += busy ? 1 : -1;
    this.pushBusy(label);
  }

  // soften turns one blocking span into a soft one, once its sheet is on screen and what remains is
  // work the reader need not wait for.
  private soften(): void {
    this.busyDepth--;
    this.softDepth++;
    this.pushBusy();
  }

  // pushBusy shows the strongest span open. A render blocks even while a design's load goes on soft.
  private pushBusy(label?: string): void {
    this.render.setBusy(this.busyDepth > 0 ? true : this.softDepth > 0 ? "soft" : false, label);
  }

  // setBusyPhase updates the loader's label mid-load without touching the nesting count, so a
  // long openFile can report each stage (loading -> rendering -> running checks) while the overlay
  // remains up. A no-op visually when nothing is busy.
  private setBusyPhase(label: string): void {
    this.pushBusy(label);
  }

  // setMode switches renderer and re-renders the current sheet in the new mode. Native renders
  // the tool's own faithful pages, so entering native snaps the layout to faithful (which
  // re-derives the design and renders it) when it is not already faithful.
  async setMode(mode: RenderMode): Promise<void> {
    if (mode === this.mode) return;
    this.mode = mode;
    if (mode === "native" && this.currentLayout !== "faithful" && this.doc.availableLayouts.includes("faithful")) {
      await this.setLayout("faithful"); // re-opens and pushes controls with the snapped layout
      return;
    }
    this.pushControls();
    if (this.currentSheet) await this.showSheet(this.currentSheet);
  }

  // setLayout switches the geometry layout and re-derives the design (the sheet set changes),
  // then renders. A no-op if the layout is unchanged.
  async setLayout(layout: string): Promise<void> {
    if (layout === this.currentLayout) return;
    this.currentLayout = layout;
    await this.openFile(this.doc.mount, this.doc.path);
  }

  // setSymbols switches an auto-layout's node artwork between synthetic glyphs and the design's
  // own symbols, then re-renders the current sheet. The sheet set is unchanged (same layout), so
  // this re-renders rather than re-deriving the design.
  async setSymbols(faithful: boolean): Promise<void> {
    if (faithful === this.faithfulSymbols) return;
    this.faithfulSymbols = faithful;
    this.pushControls();
    if (this.currentSheet) await this.showSheet(this.currentSheet);
    await this.refreshReport();
  }
}

// summaryLine is the design's one-line read summary. A board-only design lays nothing out, so it has
// no layout to name (agni issue 1466).
export function summaryLine(path: string, name: string, layout: string, format: string, comps: number, nets: number): string {
  const parts = [name || path];
  if (layout) parts.push(layout);
  if (format) parts.push(format);
  if (comps) parts.push(`${comps} comps`);
  if (nets) parts.push(`${nets} nets`);
  return parts.join(" · ");
}

// isStoreUnconfigured reports the one server condition the review panel must not show as an error,
// a deployment started without --store that keeps no runs. Connect maps the service's
// sentinel to FailedPrecondition, and matching on the CODE keeps this working when the message
// wording changes.
function isStoreUnconfigured(e: unknown): boolean {
  return ConnectError.from(e).code === Code.FailedPrecondition;
}




// areaSubjects turns an area's members into highlight subjects. It makes a part per ref, a pin per
// loose pin and a net per wire.
export function areaSubjects(area: Selection): { kind: string; subject: string; pin: string }[] {
  const out = (area.refs ?? []).map((ref) => ({ kind: "component", subject: ref, pin: "" }));
  for (const key of area.pins ?? []) {
    const dot = key.lastIndexOf(".");
    out.push({ kind: "pin", subject: key.slice(0, dot), pin: key.slice(dot + 1) });
  }
  for (const net of area.wires ?? []) out.push({ kind: "net", subject: net, pin: "" });
  return out;
}


// firstFrame splits the chunks a board's first draw asks for into those it draws first and those it
// fetches after (agni issue 2159). Inner copper waits: on a board with full inner planes those
// layers are most of the bytes, and the outer copper, the edge, the drills and the rest show the
// board without them.
export function firstFrame(names: readonly string[], rows: readonly BoardLayerRow[]): { now: string[]; later: string[] } {
  const inner = new Set(rows.filter((r) => r.kind === "copper" && r.side === "inner").map((r) => r.name));
  return { now: names.filter((n) => !inner.has(n)), later: names.filter((n) => inner.has(n)) };
}

// whenIdle runs f once the page is idle, or after a short wait where the browser has no idle callback.
function whenIdle(f: () => void): void {
  const w = globalThis as { requestIdleCallback?: (cb: () => void, opts?: { timeout: number }) => number };
  if (w.requestIdleCallback) w.requestIdleCallback(f, { timeout: 2000 });
  else setTimeout(f, 200);
}

// paintIfShown lets the browser paint the loader's new label before the page blocks on a merge or a
// draw, once the open has run past the loader's show delay (agni issue 2158). A quicker open shows no
// loader, so it does not wait for a frame.
function paintIfShown(phases: OpenPhases): Promise<void> {
  return phases.elapsed() < RENDER_BUSY_DELAY_MS ? Promise.resolve() : nextPaint();
}

// ackView reads a mark that acknowledges a finding as the Checks panel shows it, keyed by the
// finding's verdict id, or undefined for any other mark.
function ackView(m: Mark): { id: string; ack: AckView; finding: Finding } | undefined {
  if (m.anchor?.kind.case !== "finding" || !m.acknowledgement) return undefined;
  const state = m.reading === MarkReading.CHANGED ? "changed" : m.reading === MarkReading.MISSING ? "missing" : "acknowledged";
  const when = m.createTime ? new Date(Number(m.createTime.seconds) * 1000).toISOString().slice(0, 10) : "";
  const fin = m.anchor.kind.value;
  const finding = create(FindingSchema, { rule: fin.rule, subject: fin.subject, verdictIds: [fin.verdictId] });
  return { id: fin.verdictId, finding, ack: { name: m.name, reason: m.acknowledgement.reason, author: m.author, when, state, why: m.readingReason, audience: [...(m.visibleTo ?? [])] } };
}
