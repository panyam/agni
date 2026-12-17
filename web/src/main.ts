// Entry point for the viewer page (/mounts/<mount>/<path>/view). The page is server-rendered by
// goapplib/templar. This boots the dockview shell first, then the tsappkit lifecycle. AppRoot builds
// the canvas, the panel islands and the ViewerPresenter that feeds them, and the LifecycleController
// initializes each island. The page has no file tree (WS9-049).

import { BaseComponent, EventBus, KeyboardShortcutManager, LifecycleController, type LCMComponent } from "@panyam/tsappkit";
import { CanvasComponent } from "./canvas.js";
import { type CompareTarget, comparePickerIsland } from "./comparepicker.js";
import { seriesNavIsland } from "./seriesnav.js";
import { controlBarIsland } from "./controlbar.js";
import { stepBarIsland } from "./stepbar.js";
import { canvasToasts } from "./canvastoast.js";
import { agreementIslands, type AgreementBarState } from "./agreementbar.js";
import { notCompared, readAgreement, type AgreementEntry } from "./agreement.js";
import { SelectionHistory } from "./selectionhistory.js";
import { sheetStep, stepLabel } from "./sheetstep.js";
import { sheetTabsIsland } from "./sheettabs.js";
import { findingsPanelIsland, signedInFrom } from "./findingspanel.js";
import { rulesPanelIsland } from "./rulespanel.js";
import { diffPanelIsland } from "./diffpanel.js";
import { diffChangesPanelIsland } from "./diffchangespanel.js";
import { sheetOverviewPanelIsland } from "./sheetoverviewpanel.js";
import { queryPanelIsland } from "./querypanel.js";
import { coveragePanelIsland } from "./coveragepanel.js";
import { tracePanelIsland } from "./tracepanel.js";
import { DEFAULT_WALK_HOPS } from "./walk.js";
import { tracePicks, TRACE_HOPS } from "./tracepick.js";
import { tablesPanelIsland } from "./tablespanel.js";
import { TablesPresenter, lengthPatterns, measuredLengths, type LengthsOptions, type TablesSourceKey } from "./tables.js";
import { reviewPanelIsland } from "./reviewpanel.js";
import { conventionBarIsland } from "./conventionbar.js";
import { lexiconPanelIsland } from "./lexiconpanel.js";
import { marksPanelIsland } from "./markspanel.js";
import { markNoteView } from "./marklink.js";
import { LexiconPresenter } from "./lexicon.js";
import { packPanelIsland } from "./packpanel.js";
import { lensControlIsland } from "./lenspanel.js";
import { LensPresenter } from "./lens.js";
import { PackPresenter } from "./pack.js";
import { projectBarIsland } from "./projectbar.js";
import { partsPanelIsland } from "./partspanel.js";
import { type ReviewTourHost, startReviewTour } from "./reviewtour.js";
import { viewerEmitter } from "./viewerevents.js";
import { ViewerPresenter, type RenderView, type SavedFile } from "./viewer.js";
import { DiffPresenter, type DiffRenderView, type DiffSideView } from "./diffpresenter.js";
import { SheetSurface } from "./sheetsurface.js";
import type { HighlightSpec } from "./highlights.js";
import type { PackedSheet } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { type Members, areaSelection, emptyMembers, membersIn, membersOf, size, toggle } from "./area.js";
import { FindBox } from "./findbox.js";
import { findEntries, litCount, membersOfMatches } from "./findindex.js";
import { namesOf } from "./markscsv.js";
import type { Inventory } from "./properties.js";
import { compareButton } from "./compare.js";
import { designListing, loadedKey, onStaticHost, pageEngine, showEngineNote, startPageEngine, warmPageEngine, withEngineParams } from "./engineboot.js";
import { fetchMeshes } from "./stackmeshes.js";
import { designViewClient, checksClient, marksClient, lexiconClient, propertyClient, diffClient, queryClient, reviewClient, workspaceClient,
  projectClient, tableClient, snapshots, ruleSetClient, ruleSetEdgeClassClient, ruleSetGroupKindClient, ruleSetAssertClient, packDraftClient, operationsClient,
} from "./api.js";
import { artifactUri } from "@agni/web-shared/uri.js";
import type { WasmEngine } from "./wasm/client.js";
import { BROWSER_MOUNT } from "./wasm/drop.js";
import { browserDropStore, dropOf } from "./drops.js";
import { wasLoaded } from "./loaded.js";
import { ENGINE_STARTING, designLoadDeps, startLoadEngine } from "./designload.js";
import { LoadFlow, loadingLabel } from "./loadflow.js";
import { admit } from "./admit.js";
import { createViewerDock, openDiffPanel, closeDiffPanel } from "./dock.js";
import { SheetViews } from "./sheetviews.js";
import { glDrawing, locatedOf, parseTurn, turnKey, type Located, type SheetPane } from "./sheetpane.js";
import { LayerPopover } from "./layerpopover.js";
import { chooseSheet } from "./sheetfollow.js";
import { SheetFormat } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { CaptionState } from "./cellcaption.js";
import { highlightMenu, loadCaptionMode, loadHighlightStyle, loadShowAll } from "./highlightstyle.js";
import { BOARD_PARAM, appBase, currentLocation, hasFile, locationToUrl, pageDesign, pageFlattens, withBoard, withFlatten, type ViewerLocation } from "./router.js";
import { storedFilesControl, takeAddNote, type FilesControl } from "./designslots.js";
import { designAddIsland } from "./designaddmenu.js";
import { designOpenIsland } from "./designopenmenu.js";
import { createSignal } from "solid-js";
import { pickBoard } from "./boardpicker.js";
import { overlayPath, showDeclared } from "./declareboard.js";
import { FileKind } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import { EveryLayerSetting, everyLayerForced, layerHiding, storageLayers } from "./boardlayers.js";
import { LayerColours } from "./layercolours.js";
import { installDarkDrawings, themeButton } from "./theme.js";
import { liveStyle } from "./popouts.js";
import { LocateReason } from "./query.js";
import { delayedBusy } from "./busy.js";
import { expectationCaptionStrip } from "./expectcaption.js";
import { undrawnStrip } from "./undrawn.js";
import { staleLinkStrip } from "./stalelink.js";
import { hierarchyStrip } from "./hierarchy.js";
import { drawingStrip } from "./drawingnote.js";
import { labelFor, pinOf, selectionFromCell, type Selection } from "./selection.js";
import { propertiesPanelIsland } from "./propertiespanel.js";
import { PropertiesPresenter, areaSubjects, followSubjects, subjectOf } from "./propertiespresenter.js";
import { embedOrigins, listenForHosts } from "./embed.js";
import { pageApi, type ViewerPageAPI } from "./pageapi.js";
import { resolveTarget } from "./comparedesigns.js";
import { pageDispatcher } from "./pageservice.js";
import { CANVAS_VIEW, ViewerRoomTab } from "./viewerroom.js";
import { ViewerRoomService } from "@panyam/agni-client/gen/agni/v1/webapi/viewerroom_pb";
import { createClient } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { verdictItem } from "./document.js";
import { defaultRenderMode } from "./rendercaps.js";
import { baseName, noteOpen } from "@agni/web-shared/recents.js";
import { brandName } from "./brand.js";
import { writeReadout } from "./readout.js";
import { featureOnShow } from "./measurefeatures.js";
import { NetNamesSetting, netNamesKey } from "./netlabeloverlay.js";

// restoring is true while a URL is being replayed into the presenter (initial load or back/forward).
// The presenter's location callback still fires then, and must not push a history entry for it.
// Module-level because both the presenter callback and the restore driver below read it.
let restoring = false;

// roomTab is this tab's place in its design's relay room under --viewer-rooms (agni issue 1154),
// moved by syncUrl when the page opens another design. Undefined on every other server.
let roomTab: ViewerRoomTab | undefined;

// isTextEntry reports whether an event's target is somewhere the reader is typing, so a page-level
// key binding can decline it. The query box and the review notes both take free text, and Escape
// inside them belongs to the field.
function isTextEntry(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  if (!el || !el.tagName) return false;
  const tag = el.tagName.toLowerCase();
  return tag === "input" || tag === "textarea" || tag === "select" || el.isContentEditable === true;
}

// syncUrl reflects the open design's location into the address bar. It always sets the tab title,
// and pushes history only when the URL changed and no restore is running, so navigation builds a
// back stack and a refresh or back/forward replay does not.
function syncUrl(loc: ViewerLocation): void {
  document.title = hasFile(loc) ? `${loc.path || loc.mount} — ${brandName()}` : `${brandName()} viewer`;
  void roomTab?.follow(loc);
  if (restoring) return;
  const url = withEngineParams(locationToUrl(loc));
  if (url !== window.location.pathname + window.location.search) window.history.pushState(null, "", url);
}

class AppRoot extends BaseComponent {
  // presenter is exposed so the boot code can drive a deep-link restore once the islands are
  // initialized. performLocalInit creates it.
  presenter: ViewerPresenter | null = null;
  // tourHost is what a guided tour needs of the page beyond its DOM, for `?tour=` at boot.
  tourHost: ReviewTourHost | null = null;
  // sheetViews are the views open beside the canvas, which the page contract opens and closes (agni
  // issue 1370). performLocalInit creates them.
  sheetViews: SheetViews | null = null;
  // locateOnCanvas is the page contract's LocateEntity (agni issue 2587). It opens a sheet that draws
  // the entity when the one on show doesn't, lights it, and frames it, keeping a reader's zoom on
  // something already in view. It resolves to nothing, and rejects for an entity no sheet draws.
  locateOnCanvas: ((kind: string, subject: string, pin: string, sheet?: string) => Promise<void>) | null = null;

  override performLocalInit(): LCMComponent[] {
    const children: LCMComponent[] = [];
    const emit = viewerEmitter(this._eventBus);

    const canvasEl = document.getElementById("view");
    const pickerEl = document.getElementById("compare-picker");
    const compareTreeEl = document.getElementById("compare-tree");
    const svgEl = document.getElementById("svg-view");
    const controlsEl = document.getElementById("controls");
    const findingsEl = document.getElementById("findings");
    const rulesEl = document.getElementById("rules");
    const compareEl = document.getElementById("compare");
    const diffBarEl = document.getElementById("diff-bar");
    const diffSvgA = document.getElementById("diff-svg-a");
    const diffSvgB = document.getElementById("diff-svg-b");
    const diffPhA = document.getElementById("diff-ph-a");
    const diffPhB = document.getElementById("diff-ph-b");
    const diffChangesEl = document.getElementById("diff-changes");
    const sheetOverviewEl = document.getElementById("sheet-overview");
    const queryEl = document.getElementById("query-panel");
    const coverageEl = document.getElementById("coverage-panel");
    const traceEl = document.getElementById("trace-panel");
    const tablesEl = document.getElementById("tables-panel");
    const reviewEl = document.getElementById("review-panel");
    const conventionEl = document.getElementById("convention-bar");
    const projectEl = document.getElementById("project-bar");
    const partsEl = document.getElementById("parts-panel");
    const propertiesEl = document.getElementById("properties-panel");
    const lexiconEl = document.getElementById("lexicon-panel");
    const marksEl = document.getElementById("marks-panel");
    const packEl = document.getElementById("pack-panel");
    const sheetTabsEl = document.getElementById("sheet-tabs");
    if (!canvasEl || !pickerEl || !compareTreeEl || !svgEl || !controlsEl || !findingsEl || !rulesEl || !sheetTabsEl)
      return children;
    if (!compareEl || !diffBarEl || !diffSvgA || !diffSvgB || !diffPhA || !diffPhB || !diffChangesEl)
      return children;
    if (!sheetOverviewEl || !queryEl || !coverageEl || !partsEl || !reviewEl || !conventionEl) return children;
    if (!traceEl || !tablesEl) return children;
    if (!projectEl || !propertiesEl) return children;

    const busyEl = document.getElementById("render-busy");
    // One app-level loader overlay drives both the viewer and the diff (they never run at once);
    // the shared delayedBusy keeps a single show-timer for it (WS7-043/044).
    const setBusyOverlay = delayedBusy(busyEl);
    // WS9-045 added the conformance expectation verdict strip. It is a plain-DOM sink like the busy
    // overlay, and it is hidden on any design without a sidecar.
    const setExpectCaption = expectationCaptionStrip(document.getElementById("expect-caption"));
    const setUndrawnNote = undrawnStrip(document.getElementById("undrawn-note"));
    const setStaleLinkNote = staleLinkStrip(document.getElementById("stale-link-note"));
    // Reading every block is a fresh page under ?flatten=1, since the page's snapshots are all
    // ingested one way (agni issue 1102).
    const setHierarchyNote = hierarchyStrip(
      document.getElementById("hierarchy-note"),
      pageFlattens(window.location.search) ? undefined : () => window.location.assign(withFlatten(window.location.pathname + window.location.search)),
    );
    const setDrawingNote = drawingStrip(document.getElementById("drawing-note"));
    // The canvas keeps the board when the board does not place a part picked in a sheet view (agni
    // issue 1481), and this strip says so until the next selection or sheet.
    const setBoardAbsentNote = drawingStrip(document.getElementById("board-absent-note"));
    // The design's back-annotation replaced some drawn designators, and this strip names them in the
    // CLI's wording (agni issue 154).
    const setBackAnnotatedNote = drawingStrip(document.getElementById("back-annotated-note"));
    // A link to a mark that this revision cannot show says why, and offers where it was made (agni
    // issue 1614).
    const setMarkNote = markNoteView(document.getElementById("mark-note"));
    // The hierarchy and back-annotation notes state a fact about the design once, so each shows as a
    // toast the reader can close, per design and tab (agni issue 2608).
    canvasToasts(
      document.querySelector<HTMLElement>(".canvas-toasts"),
      document.getElementById("toast-notes") as HTMLButtonElement | null,
      window.location.pathname,
      typeof sessionStorage === "undefined" ? null : sessionStorage,
    );
    const readoutEl = document.getElementById("readout");
    // Clicking the drawing selects what is under the cursor and asks the query engine about it. The
    // wiring is deferred to the end of this method because it needs the query panel, which is built
    // below; see the assignment after the panels.
    const canvas = new CanvasComponent("canvas", canvasEl, this._eventBus);
    let boardLayerStyle = document.getElementById("board-layer-style") as HTMLStyleElement | null;
    if (!boardLayerStyle) {
      boardLayerStyle = liveStyle();
      boardLayerStyle.id = "board-layer-style";
    }
    // netNames says whether the design's boards draw net names on their copper (agni issue 2029). The
    // canvas and every board view beside it follow it.
    const netNames = new NetNamesSetting(storage() ?? null, netNamesKey(location.pathname));
    // everyLayer says boards open with every layer rather than the side in view (agni issue 2185):
    // the reader's choice, the page's ?layers=all, or a server started with every layer on.
    const everyLayer = new EveryLayerSetting(storage() ?? null, everyLayerForced(location.search, document.querySelector<HTMLElement>(".app")?.dataset.boardLayers));
    // layerColours is the reader's own layer colours, one for every board on the page (agni issue 2179).
    const layerColours = new LayerColours(storage() ?? null);
    // The canvas draws through a SheetSurface, as every sheet view does (agni issue 1368). Its WebGL
    // drawing is the lifecycle's CanvasComponent on #view, and its SVG drawing the #svg-view host over it.
    const surface = new SheetSurface({
      svgHost: svgEl,
      gl: () => canvas,
      layerScope: "#svg-view",
      layerStyle: boardLayerStyle,
      markView: CANVAS_VIEW,
      readout: readoutEl,
    });
    surface.setLayerColours(layerColours.all);
    layerColours.subscribe(() => surface.setLayerColours(layerColours.all));
    // captions is the open design's MPN lookup and the reader's caption mode, which the canvas and
    // every sheet view mark Cell captions by (agni issues 2581, 2584).
    const captions = new CaptionState();
    captions.set({ mode: loadCaptionMode(window.localStorage) });
    captions.subscribe(() => surface.setCaptions(captions.mpnOf, captions.mode));
    // RenderView reveals whichever renderer drew the sheet. The SVG host overlays the canvas, so
    // showWebgl leaves it hidden and showSvg fills and shows it.
    const renderView: RenderView = {
      showWebgl: () => {
        surface.mode = "webgl";
        if (readoutEl) readoutEl.style.display = ""; // canvas owns the readout in WebGL mode
      },
      showSvg: (markup) => {
        surface.mode = "svg";
        surface.showSvg(markup);
      },
      setSvgOverlay: (markup) => surface.setSvgOverlay(markup),
      setBusy: setBusyOverlay,
      // WebGL views live on the canvas; SVG and Native both use the SVG host.
      getView: (mode) => surface.getView(mode === "webgl" ? "webgl" : "svg"),
      setView: (mode, view) => surface.setView(mode === "webgl" ? "webgl" : "svg", view),
      // Board layer visibility (agni 1351) writes one style rule per hidden row over the SVG host,
      // and hides the rows' packed groups on the WebGL canvas.
      setBoardLayers: (rows, hidden) => surface.setBoardLayers(rows, hidden),
    };
    // The presenter hands its packed sheets and highlight to the surface.
    const canvasPort = {
      showSheet: (sheet: PackedSheet, opts?: { keepStack?: boolean }) => void surface.showPacked(sheet, opts),
      setHighlights: (specs: HighlightSpec[]) => surface.setHighlights(specs),
    };
    // The visual diff (WS9-005) is two sides that mirror each other's pan and zoom. Each draws through
    // a SheetSurface, in SVG or, when the canvas draws in WebGL, in WebGL (agni issue 1335). A side's
    // WebGL drawing is built on first use and freed when the comparison closes. setView and setCentre
    // fire no onViewChange, so the mirroring cannot loop. SVG sides mirror by their aligned frames,
    // and WebGL sides by the point at the middle in the design's own coordinates, which lines the two
    // revisions up though each sheet is packed about its own origin. Each side pairs its drawing with
    // a placeholder for "no sheet on this side" and render errors. reveal (WS9-006) centers on the
    // side's highlight and the mirror moves the sibling, so both panes show the focused item.
    const diffSurface = (side: "a" | "b", svgEl: HTMLElement): SheetSurface => {
      let gl: CanvasComponent | null = null;
      const canvasEl = document.getElementById(`diff-gl-${side}`) as HTMLCanvasElement | null;
      const textEl = document.getElementById(`diff-text-${side}`);
      const style = liveStyle();
      return new SheetSurface({
        svgHost: svgEl,
        gl: (create) => {
          if (!gl && create && canvasEl && textEl) gl = glDrawing(`diff-${side}`, canvasEl, textEl);
          return gl;
        },
        dropGl: () => {
          gl?.dispose();
          gl = null;
        },
        layerScope: `#diff-svg-${side}`,
        layerStyle: style,
        markView: `diff-${side}`,
        readout: null,
      });
    };
    const diffA = diffSurface("a", diffSvgA);
    const diffB = diffSurface("b", diffSvgB);
    const mirror = (from: SheetSurface, to: SheetSurface) => {
      if (from.drawnBy === "svg") {
        to.svg.setView(from.svg.getView());
        return;
      }
      const c = from.getCentre();
      if (c) to.setCentre(c.at, c.scale);
    };
    diffA.onViewChange = () => mirror(diffA, diffB);
    diffB.onViewChange = () => mirror(diffB, diffA);
    const diffSide = (surface: SheetSurface, other: SheetSurface, ph: HTMLElement): DiffSideView => ({
      showSvg: (markup) => {
        ph.classList.remove("on");
        surface.setMode("svg");
        surface.showSvg(markup);
      },
      setOverlay: (markup) => surface.svg.setOverlay(markup),
      setOverlays: (markups) => surface.svg.setOverlays(markups),
      showPlaceholder: (text) => {
        ph.textContent = text;
        ph.classList.add("on");
      },
      reveal: () => {
        if (surface.drawnBy === "webgl") {
          surface.reveal(); // the drawing's view change mirrors the sibling
          return;
        }
        const v = surface.svg.revealOverlay();
        if (v) other.svg.setView(v);
      },
      showPacked: (sheet) => {
        ph.classList.remove("on");
        surface.setMode("webgl");
        if (!surface.showPacked(sheet)) {
          ph.textContent = "this browser has no WebGL2, so the comparison cannot draw here";
          ph.classList.add("on");
        }
      },
      setHighlights: (specs) => surface.setHighlights(specs),
      setGhost: (sheet, specs) => surface.setGhost(sheet, specs),
    });
    const diffSidesEl = document.getElementById("diff-sides");
    const diffLabelA = document.getElementById("diff-label-a");
    const diffView: DiffRenderView = {
      a: diffSide(diffA, diffB, diffPhA),
      b: diffSide(diffB, diffA, diffPhB),
      setBusy: (busy) => setBusyOverlay(busy, busy ? "comparing…" : undefined),
      // Overlay mode (WS9-007) hides the b pane, so the a pane flexes to full width and hosts the
      // union. Arrangement is view chrome, so it lives here and not in the presenter.
      setOverlayMode: (on) => {
        diffSidesEl?.classList.toggle("overlay", on);
        if (diffLabelA) diffLabelA.textContent = on ? "A ∪ B — union" : "A — old";
      },
    };
    const diffPanel = diffPanelIsland(diffBarEl, this._eventBus, {
      onPair: (i) => void diffPresenter.selectPair(i),
      onMode: (m) => void diffPresenter.setMode(m),
      onClose: () => {
        diffPresenter.close();
        // Each side's WebGL drawing holds a GPU copy of its sheet, so a closed comparison frees it.
        diffA.setMode("svg");
        diffB.setMode("svg");
        if (viewerDock) closeDiffPanel(viewerDock.dock);
      },
    });
    // The changes panel (WS9-006) renders from the same DiffState push; clicking an item
    // focuses it (emphasis + locate) through the presenter.
    const diffChanges = diffChangesPanelIsland(diffChangesEl, this._eventBus, {
      onSelect: (id, pair) => void diffPresenter.selectItem(id, pair),
    });
    const diffPresenter = new DiffPresenter(diffClient(), designViewClient(), diffView, (s) => {
      diffPanel.view.setState(s);
      diffChanges.view.setState(s);
      tablesPresenter.setCompareOpen(s.active && s.error === "");
    }, snapshots(), () => presenter.overlayConfig(), () => (presenter.renderMode() === "webgl" ? "webgl" : "svg"));

    // The Tables panel shows an answer as Tabulate's tables and saves them as csv through Encode
    // (agni issues 898 and 956). The page already holds each answer. The presenters holding them
    // supply them, and a comparison's answer comes from the open pair, asked again with the panel's
    // diff options.
    const tables = tablesPanelIsland(tablesEl, this._eventBus, {
      onSource: (key, opts) => void tablesPresenter.show(key, opts),
      onLengths: (lengths) => void tablesPresenter.measureLengths(lengths),
      onSelect: (i) => tablesPresenter.select(i),
      onSort: (col) => void tablesPresenter.sortBy(col),
      onSave: () => void tablesPresenter.saveActive(),
      // A table cell finds its subject as a sheet view's pick does: on a sheet that draws it, selected so
      // board views follow, and framed (agni issue 1539). A verdicts row finds its verdict.
      onLocate: (kind, subject, pin) => {
        viewerDock?.dock.show("canvas");
        if (kind === "verdict") {
          void locateVerdictOnCanvas(subject);
          return;
        }
        const sel = kind === "pin" ? (pin ? { kind: "pin" as const, ref: subject, pin } : null) : selectionFromCell(kind, subject);
        if (!sel) return;
        void followOnCanvas(sel).then(() => propertiesPresenter.selectEntity(sel));
      },
    });
    const sideLabel = (r: { path: string }) => r.path.split("/").filter(Boolean).pop() ?? r.path;
    // lengthsAnswer measures the nets the Lengths source names, or the selected net when it names
    // none (agni issue 2028).
    const lengthsAnswer = async (lengths: LengthsOptions) => {
      let asked = lengths;
      if (lengthPatterns(asked.nets).length === 0) {
        const focus = propertiesPresenter.currentFocus();
        const net = focus.level === "entity" && focus.sel.kind === "net" ? focus.sel.net : "";
        if (!net) return { label: "Lengths", stem: "", reason: "Name the nets to measure, such as *USBC*_D*, or select a net." };
        asked = { ...asked, nets: net };
      }
      const resp = await designViewClient().measureNetLengths({
        snapshot: await presenter.drawing().snapshot,
        nets: lengthPatterns(asked.nets),
        reference: asked.reference.trim(),
        addPartners: asked.partners ?? false,
      });
      if (!resp.hasBoard) return { label: "Lengths", stem: "", reason: "This design has no board, so no net has a routed length.", lengths: asked };
      const notes = resp.unmatched.map((p) => `${p} names no net.`);
      notes.push(...resp.unpaired.map((n) => `${n} has no differential partner.`));
      if (resp.referenceMissing) notes.push(`${asked.reference.trim()} is not one of the measured nets, so no row has a skew.`);
      return {
        answer: { case: "lengths" as const, value: resp },
        label: `Lengths of ${resp.rows.length} net(s)`,
        stem: `${presenter.designStem()}-lengths`,
        note: notes.join(" "),
        lengths: measuredLengths(asked, resp.rows),
      };
    };
    const tablesPresenter = new TablesPresenter(
      tableClient(),
      tables.view,
      {
        answer: async (source: TablesSourceKey, opts, lengths) => {
          if (source === "lengths") return lengthsAnswer(lengths);
          if (source === "checks") {
            const answer = presenter.checksAnswer();
            return { answer, label: "Checks", stem: presenter.designStem(), reason: "Run the checks first. The tables are the run on screen." };
          }
          const pair = diffPresenter.sides();
          if (!pair) return { label: "Comparison", stem: "", reason: "Open a comparison with Compare first." };
          const stem = `${sideLabel(pair.a).replace(/\.[^.]+$/, "")}-vs-${sideLabel(pair.b).replace(/\.[^.]+$/, "")}`;
          if (source === "compare") {
            const resp = await diffClient().diffDesigns({
              aSnapshot: await snapshots().of(artifactUri(pair.a.mount, pair.a.path), presenter.overlayConfig()),
              bSnapshot: await snapshots().of(artifactUri(pair.b.mount, pair.b.path), presenter.overlayConfig()),
              nearRenames: opts.nearRenames ? {} : undefined,
              includeEqual: opts.equal,
            });
            return { answer: { case: "diff", value: resp }, label: `${sideLabel(pair.a)} to ${sideLabel(pair.b)}`, stem };
          }
          const side = source === "compare-a" ? pair.a : pair.b;
          const run = await checksClient().checkDesign({ snapshot: await snapshots().of(artifactUri(side.mount, side.path), presenter.overlayConfig()), rules: [] });
          return { answer: { case: "check", value: run }, label: `Checks on ${sideLabel(side)}`, stem: sideLabel(side).replace(/\.[^.]+$/, "") };
        },
      },
      saveFile,
    );

    // Compare chrome (WS9-049 phase 3). The button opens a picker, and the picker reports a design to
    // compare against. openFile is the open design, side A of any comparison the user starts.
    let openFile: { mount: string; path: string } | null = null;
    // The pick callback means "compare against this", not "set side B". A link naming a design to
    // compare against (?against=, agni issue 1126) starts the same comparison through compareWith.
    const compareWith = (target: CompareTarget, opts?: { nearRenames?: boolean }): void => {
      if (!openFile) return;
      if (opts?.nearRenames) tablesPresenter.setNearRenames(true);
      if (viewerDock) openDiffPanel(viewerDock.dock);
      const a = openFile;
      void resolveTarget(target)
        .then((b) => (b ? diffPresenter.open(a, b) : undefined))
        .catch((e: unknown) => console.warn("agni: no design to compare against", e));
    };
    // A stored design in a series names its project, series and revision in the crumb, with a button
    // that compares it against its predecessor, and the picker offers its related designs first (agni
    // issue 2436).
    const storedHere = pageDesign(window.location.pathname, window.location.search);
    const comparePick = comparePickerIsland(pickerEl, compareTreeEl, this._eventBus, compareWith, document.getElementById("compare-designs"), storedHere?.name);
    const compare = compareButton(compareEl, () => comparePick.picker.open(openFile));
    const seriesNavEl = document.getElementById("series-nav");
    // The predecessor is the older design, so it goes on side A, and the open design on side B.
    const compareFromPredecessor = (pred: CompareTarget): void => {
      if (!openFile) return;
      if (viewerDock) openDiffPanel(viewerDock.dock);
      void diffPresenter.open(pred, openFile);
    };
    const seriesNav = storedHere && seriesNavEl ? seriesNavIsland(seriesNavEl, this._eventBus, storedHere.name, storedHere.ruleSets, compareFromPredecessor) : null;
    // WS9-049 added the visited-sheet tab strip, and it is the only SheetsView in sheetNavs.
    // Selecting a tab emits the same showSheet intent as the sheet overview.
    const sheetTabs = sheetTabsIsland(sheetTabsEl, this._eventBus, {
      onSelect: (id) => void presenter.showSheet(id),
    });
    // The step bar steps back and forward through what was selected (agni issue 1588), and through
    // the sheets that draw the selection (agni issue 1589). Its handlers are defined further down.
    const stepsEl = document.getElementById("steps");
    const stepBar = stepsEl
      ? stepBarIsland(stepsEl, {
          onBack: () => stepHistory(-1),
          onForward: () => stepHistory(1),
          onPrev: () => void stepSheet(-1),
          onNext: () => void stepSheet(1),
        })
      : null;
    // The agreement control says how well the schematic and the board agree (agni issue 1590). The
    // engine compares them on the jobs lane, which check runs share, so it asks only when the reader
    // presses the chip or Compare, or a board view draws beside the schematic. A board view asks once
    // per design, and a press asks again (agni issue 2188). agreementFor names the design the answer
    // is about.
    let agreementState: AgreementBarState = { agreement: null, busy: false, open: false };
    let agreementFor = "";
    const showAgreement = (patch: Partial<AgreementBarState>): void => {
      agreementState = { ...agreementState, ...patch };
      agreementBar?.view.setState(agreementState);
    };
    const refreshAgreement = async (again = false): Promise<void> => {
      const design = stepsDesign;
      if (agreementState.busy || (!again && agreementState.agreement && agreementFor === design)) return;
      showAgreement({ busy: true });
      try {
        const resp = await diffClient().diffDesigns({ viewsSnapshot: await presenter.drawing().snapshot });
        if (design !== stepsDesign) return;
        agreementFor = design;
        showAgreement({ agreement: readAgreement(resp), busy: false });
      } catch (err) {
        if (design !== stepsDesign) return;
        showAgreement({ agreement: notCompared(String(err)), busy: false });
      }
    };
    // A click selects the entry in the view that draws it. A schematic entry moves the canvas as a
    // step back does. A board entry lights in a board view, and one opens when none is.
    const pickAgreement = async (e: AgreementEntry): Promise<void> => {
      const onCanvas = e.view === "schematic" || presenter.currentSheetId() === "board";
      if (!onCanvas && !sheetViews.list().some((p) => p.sheet === "board")) await sheetViews.open("board");
      propertiesPresenter.selectEntity(e.sel);
      if (onCanvas) void followOnCanvas(e.sel);
    };
    // The chip opens the Agreement dock panel beside the canvas (agni issue 2003) and compares. It
    // never closes the panel, which the panel's tab does (agni issue 2188). A page with no dock shows
    // nothing more than the chip.
    const agreementEl = document.getElementById("agreement");
    const agreementBar = agreementEl
      ? agreementIslands(agreementEl, document.getElementById("agreement-panel"), {
          onCompare: () => {
            viewerDock?.openAgreement();
            showAgreement({ open: true });
            void refreshAgreement(true);
          },
          onPick: (e) => void pickAgreement(e),
        })
      : null;
    // The control bar holds the render-mode buttons and the layout selector. It is a Solid island.
    // It renders from the ControlsState the presenter pushes, and it emits mode/layout intents back
    // up.
    const controls = controlBarIsland(controlsEl, this._eventBus, {
      onMode: (mode) => void presenter.setMode(mode),
      onClearHighlights: () => void presenter.clearHighlights(),
    });
    // Find, the colour-by lens and the keys button share the bar's middle slot, which wraps inside
    // itself, so the step controls keep their places (agni issues 2001, 2608). Measure and Nets are the
    // keys M and N, and the keys button lists every key (agni issue 2184).
    const tools = document.createElement("div");
    tools.className = "canvas-tools";
    controlsEl.after(tools);
    // The page says when the canvas draws a board Measure can read, for the board keys and the walks.
    surface.measure.onSheet = (available) => {
      document.body.dataset.boardOnCanvas = String(available);
    };
    surface.netLabels.load = () => presenter.boardFeatures();
    surface.netLabels.setFeatures(null, (f) => featureOnShow(f, (row) => presenter.boardRowShown(row)));
    netNames.subscribe((on) => {
      document.body.dataset.netNames = String(on);
      surface.netLabels.setActive(on);
    });
    surface.measure.onChange = (on) => {
      canvasEl.dataset.measuring = String(on);
      // The board's features come once Measure turns on, so a reader who never measures never fetches
      // them (agni issue 2027). The tool reads only the copper of the rows on show.
      if (!on) return;
      void presenter
        .boardFeatures()
        .then((set) => surface.measure.setFeatures(set, (f) => featureOnShow(f, (row) => presenter.boardRowShown(row))))
        .catch((e) => console.warn("agni: the board's features did not load", e));
    };
    // The find box sits under the canvas's bar and finds a part, net or pin by name as the reader types (agni
    // issue 2035). / puts the cursor in it from anywhere on the page. Going to one match does what a
    // table cell's locate does: it opens a sheet that draws the match, lights it and frames it. A
    // pattern's matches light together on the sheet on show, as an area does, since they may share
    // no sheet.
    const findBox = new FindBox({
      // A search reads the engine's pin names, which Properties asks for once per open (agni issue 2319).
      opened: () => propertiesPresenter.askServed(),
      choose: (m) => {
        viewerDock?.dock.show("canvas");
        void followOnCanvas(m.sel).then(() => propertiesPresenter.selectEntity(m.sel));
      },
      // A pattern lights its matches on the sheet on show (agni issue 2052). When that sheet draws
      // none, the canvas opens the first sheet that does, and the board stays the board. The box then
      // says how many matches lie on other sheets, which the canvas's sheet steps go through.
      chooseAll: async (ms) => {
        const sel = areaSelection(membersOfMatches(ms), (ref) => propertiesPresenter.pinNets(ref));
        viewerDock?.dock.show("canvas");
        const subjects = ms.map((m) => subjectOf(m.sel)).filter((s): s is NonNullable<typeof s> => s !== null);
        const current = presenter.currentSheetId();
        const drawnOn = await designViewClient()
          .locateSubjects({ snapshot: await presenter.drawing().snapshot, subjects, board: current === "board" })
          .then((resp) => resp.subjects.map((s) => s.sheetIds))
          .catch(() => null);
        if (drawnOn && litCount(current, drawnOn).here === 0) {
          const { open } = chooseSheet(current, [...new Set(drawnOn.flat())]);
          if (open) await presenter.showSheet(open);
        }
        await presenter.locateArea(sel);
        frameLocated(sel);
        propertiesPresenter.selectEntity(sel);
        return drawnOn && litCount(presenter.currentSheetId(), drawnOn);
      },
    });
    tools.append(findBox.element);
    // The colour-by lens (agni issue 2425) colours nets by one key's value under every other
    // highlight, and on a board adds the value to each net's name.
    const lensEl = document.createElement("div");
    tools.append(lensEl);
    const lens = lensControlIsland(lensEl, this._eventBus, { onChoose: (key) => void lensPresenter.choose(key) });
    const lensPresenter = new LensPresenter(lens.view, {
      snapshot: () => presenter.checkedSnapshot(),
      listLensKeys: (snapshot) => propertyClient().listLensKeys({ snapshot }),
      listKeyValues: (snapshot, key) => propertyClient().listKeyValues({ snapshot, key }),
      draw: (specs) => void presenter.setLens(specs),
      values: (byNet) => surface.netLabels.setLens(byNet),
      storage: () => (typeof localStorage === "undefined" ? null : localStorage),
    });
    // The page's keys, and the list of them that ? or the keys button shows (agni issues 2178 and
    // 2184). The board keys act on the board under the pointer: a board view's, or the canvas's.
    const keys = new KeyboardShortcutManager({ helpTitle: "Keyboard shortcuts" });
    const keysButton = document.createElement("button");
    keysButton.type = "button";
    keysButton.className = "mode-btn canvas-keys";
    keysButton.dataset.action = "keys";
    keysButton.textContent = "?";
    keysButton.title = "list the keyboard shortcuts (?)";
    keysButton.setAttribute("aria-label", "keyboard shortcuts");
    keysButton.addEventListener("click", () => keys.toggleHelp());
    tools.append(keysButton);
    // pointer is where the pointer last moved, in the page or in a popout window (agni issue 2175), with
    // the document it moved in.
    let pointer = { x: window.innerWidth / 2, y: window.innerHeight / 2, doc: document };
    const trackPointer = (doc: Document): (() => void) => {
      const on = (e: PointerEvent) => (pointer = { x: e.clientX, y: e.clientY, doc });
      doc.addEventListener("pointermove", on, { capture: true, passive: true });
      return () => doc.removeEventListener("pointermove", on, { capture: true });
    };
    trackPointer(document);
    // boardUnderPointer is the board view under the pointer when it shows a board, the canvas when the
    // pointer is anywhere else in the page and the canvas shows a board, and null otherwise. A popout
    // window holds no canvas.
    const boardUnderPointer = (): SheetPane | "canvas" | null => {
      const pane = sheetViews.holding(pointer.doc.elementFromPoint(pointer.x, pointer.y));
      if (pane) return pane.showsBoard() ? pane : null;
      return pointer.doc === document && surface.measure.available() ? "canvas" : null;
    };
    // A popout window's pointer and keys count for the board keys (agni issue 2243).
    if (viewerDock) {
      const untrack = new Map<Document, () => void>();
      viewerDock.onPopout = (doc, opened) => {
        if (opened) {
          const stopPointer = trackPointer(doc);
          const stopKeys = keys.listenTo(doc);
          untrack.set(doc, () => {
            stopPointer();
            stopKeys();
          });
        } else {
          untrack.get(doc)?.();
          untrack.delete(doc);
          if (pointer.doc === doc) pointer = { ...pointer, doc: document };
        }
      };
    }
    let canvasLayers: LayerPopover | null = null;
    keys.register([
      { key: "/", category: "Find", description: "Find a part, net or pin by name", handler: () => findBox.focus() },
      { key: "mod+f", category: "Find", description: "Find by name in the Query panel", listOnly: true, handler: () => {} },
      { key: "mod+shift+f", category: "Find", description: "Put the cursor in the query box", listOnly: true, handler: () => {} },
      {
        key: "l",
        category: "Board",
        description: "Show the layers of the board under the pointer",
        contextFilter: () => boardUnderPointer() !== null,
        handler: () => {
          const board = boardUnderPointer();
          if (board === "canvas") (canvasLayers ??= new LayerPopover(presenter.boardLayerHost())).show(pointer);
          else board?.openLayers(pointer);
        },
      },
      {
        key: "m",
        category: "Board",
        description: "Measure on the board under the pointer: click two points, or two pads",
        contextFilter: () => boardUnderPointer() !== null,
        handler: () => {
          const board = boardUnderPointer();
          if (board === "canvas") surface.measure.toggle();
          else board?.toggleMeasure();
        },
      },
      {
        key: "b",
        category: "Selection",
        description: "Mark the selected part, pin or net with a note",
        handler: () => {
          viewerDock?.reveal("properties");
          properties.view.startMark?.();
        },
      },
      { key: "n", category: "Board", description: "Draw net names on the copper of every board", handler: () => netNames.toggle() },
      { key: "Tab", category: "Board", description: "While measuring, take the next feature under the cursor", listOnly: true, handler: () => {} },
      { key: "Escape", category: "Board", description: "Stop measuring, or clear the highlight", listOnly: true, handler: () => {} },
      { key: "ArrowDown", category: "Layer list", description: "Move to the next layer, or show it alone in single-layer mode", listOnly: true, handler: () => {} },
      { key: "ArrowUp", category: "Layer list", description: "Move to the previous layer", listOnly: true, handler: () => {} },
      { key: " ", category: "Layer list", description: "Show or hide the layer", listOnly: true, handler: () => {} },
      { key: "Enter", category: "Layer list", description: "Show the layer alone, or show the layers again", listOnly: true, handler: () => {} },
      { key: "[", category: "Selection", description: "Step back to the previous selection", listOnly: true, handler: () => {} },
      { key: "]", category: "Selection", description: "Step forward to the next selection", listOnly: true, handler: () => {} },
      { key: ",", category: "Selection", description: "Open the previous sheet that draws the selection", listOnly: true, handler: () => {} },
      { key: ".", category: "Selection", description: "Open the next sheet that draws the selection", listOnly: true, handler: () => {} },
      { key: "mod+g", category: "Page", description: "Show or hide the Sheets drawer", listOnly: true, handler: () => {} },
    ]);
    // Escape clears the highlight. It lives here and not in pagegestures, which routes only the
    // datasheet workbench's keys and never sees this canvas (agni issue 348). An open picker owns
    // Escape, and so does a text field the reader is typing in. An open drawer owns it too, and the
    // dock closes the drawer. This listens in the capture phase so it sees the drawer still open.
    document.addEventListener(
      "keydown",
      (e) => {
        if (e.key !== "Escape") return;
        // While measuring, Escape stops the measuring tool and leaves the highlight (agni issue 133).
        if (surface.measure.active) return;
        if (comparePick.picker.isOpen()) return;
        if (isTextEntry(e.target)) return;
        if (viewerDock?.drawerOpen()) return;
        void presenter.clearHighlights();
        propertiesPresenter.selectDesign();
      },
      true,
    );
    // The merged checks panel lists rule findings for the loaded design (grouped/sorted client-side)
    // and hosts the on-demand Run button; clicking a finding highlights its subject (net/ref_des),
    // pressing Run evaluates the current rule selection (WS9).
    const findings = findingsPanelIsland(findingsEl, this._eventBus, {
      // A finding names its subject, so clicking one selects it too and Properties follows.
      onSelect: (subject, sheet, netId) =>
        void presenter.selectFinding(subject, sheet, netId).then((sel) => {
          if (!sel) return;
          propertiesPresenter.selectEntity(sel);
          revealOnCanvas(sel);
        }),
      // A context entity is not a finding, so it locates through locateEntity, as a query result
      // cell does. selectFinding looks up by finding subject and would find nothing (agni issue
      // 349).
      onLocateContext: (kind, subject, pin) => {
        const sel = kind === "pin" ? (pin ? { kind: "pin" as const, ref: subject, pin } : null) : selectionFromCell(kind, subject);
        if (sel) void followOnCanvas(sel);
        else void presenter.locateEntity(kind, subject, undefined, LocateReason.UNSPECIFIED, pin);
      },
      onRun: () => void presenter.runChecks(),
      onCancel: () => presenter.cancelChecks(),
      // A verdict is addressed by its derived id, not by subject, because a passing verdict has no
      // finding for selectFinding to look up and two rules can hold verdicts about one subject.
      onSelectVerdict: (id) => void locateVerdictOnCanvas(id),
      onSave: (format) =>
        void (format === "csv" ? presenter.saveChecksCSV((a, s, n) => tablesPresenter.saveAnswer(a, s, n)) : presenter.saveReport(format)),
      onAcknowledge: (f, reason, visibleTo) => void presenter.acknowledge(f, reason, visibleTo),
      signedIn: signedInFrom(document.querySelector<HTMLElement>(".app")?.dataset),
      onUnacknowledge: (name) => void presenter.unacknowledge(name),
    });
    // The rules panel is the catalog of what the engine can assert. Ticking rules sets the active
    // ruleset, and the presenter re-runs the checks over it.
    const rules = rulesPanelIsland(rulesEl, this._eventBus, {
      onSelectionChange: (names) => void presenter.setRuleSelection(names),
    });
    // The sheet overview (WS9-025) shows per-sheet violation tiles, and clicking one shows that
    // sheet.
    const [storedFiles, setStoredFiles] = createSignal<FilesControl | undefined>();
    const stored = pageDesign(window.location.pathname, window.location.search);
    if (stored) void storedFilesControl(stored.name, stored.ruleSets).then(setStoredFiles, () => undefined);
    // An add from the top bar's Files menu reloads the page on the design's new version, and the notice
    // says what it added (agni issue 2569).
    const addNote = stored ? takeAddNote(stored.name) : "";
    if (addNote) showEngineNote(addNote);
    const designAddEl = document.getElementById("design-add");
    const designAdd = designAddEl ? designAddIsland(designAddEl, this._eventBus, storedFiles, showEngineNote) : null;
    // The Open menu opens another stored design's viewer page, or the Load page for local files.
    const designOpenEl = document.getElementById("design-open");
    const designOpen = designOpenEl ? designOpenIsland(designOpenEl, this._eventBus, stored?.name ?? "") : null;
    const sheetOverview = sheetOverviewPanelIsland(sheetOverviewEl, this._eventBus, {
      // Choosing a sheet closes the Sheets drawer, so the sheet chosen is in view (agni issue 1542).
      onSelect: (sheetId) => {
        viewerDock?.hideDrawerOf("overview");
        void presenter.showSheet(sheetId);
      },
      onOpenBeside: (sheetId) => {
        viewerDock?.hideDrawerOf("overview");
        void sheetViews.open(sheetId);
      },
      // The Board tile's layer rows (agni 1351).
      layers: {
        onToggle: (name) => presenter.toggleBoardLayer(name),
        onSolo: (name) => presenter.soloBoardLayer(name),
        onPreset: (preset) => presenter.presetBoardLayers(preset),
        everyLayer,
        colours: layerColours,
      },
      // A stored design shows its own netlist, schematic and board as slots in place of the board
      // strip, once the server says it keeps files (agni issue 2219).
      files: storedFiles,
      // A board the design does not declare is attached by opening the page again with ?board=
      // (agni issue 1367), so every snapshot the page ingests reads it and a link keeps it.
      board: {
        attached: new URLSearchParams(window.location.search).get(BOARD_PARAM) ?? "",
        onPick: async () => {
          const here = currentLocation();
          const dir = here.path.includes("/") ? here.path.slice(0, here.path.lastIndexOf("/")) : "";
          const start = `mount://${here.mount}${dir ? `/${dir}` : ""}`;
          const uri = await pickBoard(document, start, async (u) => {
            const resp = await workspaceClient().listDir({ uri: u, markBoards: true, opens: [FileKind.DESIGN] });
            return resp.entries.map((e) => ({ name: e.name, uri: e.uri, isDir: e.isDir, boardUri: e.boardUri }));
          });
          if (uri) window.location.assign(withBoard(window.location.pathname + window.location.search, uri.replace(/^mount:\/\//, "")));
        },
        onClear: () => window.location.assign(withBoard(window.location.pathname + window.location.search, "")),
        // Saving asks the server for the descriptor's text. A drop's is written into the drop store,
        // and the page opens again reading it; a served design's is shown for the reader to commit.
        onSave: async () => {
          const here = currentLocation();
          const board = new URLSearchParams(window.location.search).get(BOARD_PARAM) ?? "";
          let d;
          try {
            d = await workspaceClient().declareCompanion({ designUri: `mount://${here.mount}/${here.path}`, companionUri: `mount://${board}` });
          } catch (e) {
            showEngineNote(`Could not declare the board: ${e instanceof Error ? e.message : String(e)}`);
            return;
          }
          const key = overlayPath(d.descriptorUri, BROWSER_MOUNT);
          const id = dropOf(here.path);
          if (key && id) {
            if (d.changed) await drops.put(id, { [key]: new TextEncoder().encode(d.designYaml) });
            window.location.assign(withBoard(window.location.pathname + window.location.search, ""));
            return;
          }
          await showDeclared(document, d);
        },
      },
    });
    // The datalog query panel (WS9-036) runs an ad-hoc query. The presenter evaluates
    // it over the open design and pushes results back through query.view.
    const query = queryPanelIsland(queryEl, this._eventBus, {
      onRun: (text, bindings, limit, tab) => void presenter.runQuery(text, bindings, limit, tab),
      onExplain: (tab) => void presenter.explainQuery(tab),
      onSaveCSV: (tab) => void presenter.saveQueryCSV((a, s, n) => tablesPresenter.saveAnswer(a, s, n), tab),
      // A tab coming forward shows what it last located, so the drawing matches the answer in front.
      // One that located nothing releases what the tab before it had located.
      onActivate: (_tab, located, previous) => {
        if (located) void presenter.locateEntity(located.kind, located.subject, located.sheet, located.reason, located.pin ?? "");
        else if (previous) void presenter.releaseFocus();
      },
      onClose: (tab) => presenter.forgetQueryTab(tab),
      onRunSet: (set, tabs) => void presenter.runQuerySet(set, tabs),
      describe: (path) => presenter.describeRelation(path),
      // A set file from disk is parsed by the engine, which checks it as `agni query --set` does, so
      // the browser holds no YAML parser of its own (C22).
      onSetFile: (name, text) =>
        void queryClient()
          .parseQuerySet({ text })
          .then((r) => {
            if (r.set) query.view.openSet(r.set.title ? r.set : { ...r.set, title: name });
          })
          .catch((e: unknown) => query.view.setLocateNote(`${name}: ${e instanceof Error ? e.message : String(e)}`)),
      onLocate: (kind, subject, sheet, reason, pin, add) => {
        // A located cell is also selected, so Properties follows the walk through an answer. A pin
        // arrives as its component and designator, the other cells name themselves.
        const sel = kind === "pin" ? (pin ? { kind: "pin" as const, ref: subject, pin } : null) : selectionFromCell(kind, subject);
        // Shift adds the cell to the selection, as a Shift-click on the drawing does, so two parts
        // found by name can be measured apart (agni issue 2177).
        if (add && sel && surface.onToggle) {
          surface.onToggle(sel);
          return;
        }
        void presenter.locateEntity(kind, subject, sheet, reason, pin ?? "").then(() => {
          revealOnCanvas(sel);
          emit("cell.located", { kind, subject });
        });
        if (sel) propertiesPresenter.selectEntity(sel);
      },
      // onInspect opens the check results for the selected entity through the EXISTING finding focus
      // (agni issue 259). Nothing re-evaluates, since selectFinding focuses a subject within the
      // results already computed. The identity argument mirrors selectionFromFinding, since the two
      // have to agree on which instance of a repeated net name is meant.
      onInspect: (sel) =>
        void presenter.selectFinding(
          sel.kind === "bus" ? (sel.busId ?? "") : sel.kind === "net" ? (sel.net ?? "") : (sel.ref ?? ""),
          undefined,
          sel.kind === "bus" ? (sel.busId ?? "") : (sel.netId ?? ""),
        ),
    });
    // Properties describes whatever is selected (agni issue 902). A click on the drawing selects and
    // highlights, and leaves the query panel alone, since a stray click used to overwrite whatever the
    // reader had typed there. Asking about the selection is one of the panel's Ask rows, each opening a
    // served question in a query tab of its own and bringing the query panel forward.
    const properties = propertiesPanelIsland(propertiesEl, this._eventBus, {
      onFocus: (focus) => {
        // A sheet reference names a sheet the selection is drawn on, which may not be the one on screen.
        if (focus.level === "sheet" && focus.sheetId !== propertiesPresenter.activeSheetId()) void presenter.showSheet(focus.sheetId);
        propertiesPresenter.select(focus);
        if (focus.level === "entity") locateSelection(focus.sel);
      },
      onAsk: (sel, question) => {
        query.view.askAbout(sel, question);
        viewerDock?.reveal("query");
      },
      // A verdict in the selection's checks shows its proof, as a verdict row in the checks panel does.
      onVerdict: (id) => void presenter.locateVerdict(id),
      // A claim's source opens its assignment in the Pack panel (agni issue 2424).
      onAssignment: (name) => {
        void packPresenter.focusAssignment(name);
        viewerDock?.reveal("lexicon");
      },
      // A part names only its ref-des, so the trace field then lists that part's pins to pick from.
      onTrace: (end, sel) => {
        // The tab comes forward first. Focusing the field opens its list, and a hidden field takes
        // no focus.
        viewerDock?.reveal("trace");
        trace.view.setEnd(end, sel.kind === "pin" ? `${sel.ref}.${sel.pin}` : `${sel.ref ?? ""}.`);
      },
      // A walk starts on the selected part or pin, at its first hop (agni issue 1341).
      onWalk: (kind, sel) => {
        viewerDock?.dock.show("trace");
        const start = sel.kind === "pin" ? `${sel.ref}.${sel.pin}` : (sel.ref ?? "");
        void presenter.runWalk({ start, kind, hops: DEFAULT_WALK_HOPS, through: [] });
      },
      // Lengths measures the selected net and its differential partner in the Tables panel (agni
      // issue 2061).
      onLengths: (net) => {
        viewerDock?.reveal("tables");
        void tablesPresenter.measurePair(net);
      },
      // A mark keeps a note on the selection, and the Marks panel comes forward to show it kept (agni
      // issue 1594).
      onMark: (sel, note) => void presenter.markSelection(sel, note).then(() => viewerDock?.reveal("marks")),
    });
    // Command-F (Ctrl-F off a Mac) opens Find by name in the Query panel, so a part is found by its
    // name rather than by reading the sheet (agni issue 1472). Another text field keeps the key, so
    // the browser's own find still works there. In the Find by name box it selects the text again.
    // With no Query panel docked, or no search served yet, the browser's find runs as before.
    document.addEventListener("keydown", (e) => {
      if (e.key.toLowerCase() !== "f" || e.altKey || e.shiftKey || !(e.metaKey || e.ctrlKey)) return;
      if (isTextEntry(e.target) && !(e.target as HTMLElement).classList.contains("query-term")) return;
      if (!viewerDock?.reveal("query")) return;
      if (query.view.findByName()) e.preventDefault();
    });
    // ⌘/Ctrl+Shift+F focuses the query box, and ⌘/Ctrl+G shows or hides the Sheets drawer (agni issue
    // 1542). Another text field keeps both keys.
    document.addEventListener("keydown", (e) => {
      if (!viewerDock || e.altKey || !(e.metaKey || e.ctrlKey)) return;
      const key = e.key.toLowerCase();
      if (key === "f" && e.shiftKey) {
        if (isTextEntry(e.target) && !(e.target as HTMLElement).classList.contains("query-text")) return;
        e.preventDefault();
        viewerDock.reveal("query");
        query.view.focusQuery();
      } else if (key === "g" && !e.shiftKey) {
        if (isTextEntry(e.target)) return;
        e.preventDefault();
        viewerDock.toggleShown("overview");
      }
    });
    // The engine says where a selected part or net is drawn (LocateSubjects, agni issue 1325). It
    // adds the board only while the board is on screen, since this worker has read the board then, and
    // asking on a schematic would read a large board for one panel row (agni issue 943).
    // markInventory is the last inventory Properties read, which a marks import matches its rows
    // against (agni issue 2174).
    let markInventory: Inventory | null = null;
    const propertiesPresenter = new PropertiesPresenter(properties.view, {
      getSummary: async (uri, readMask) => designViewClient().getSummary({ snapshot: await snapshots().of(uri, presenter.overlayConfig()), readMask: { paths: readMask } }),
      drawn: () => surface.drawn(),
      drawnOn: async (uri, sel) => {
        const subject = subjectOf(sel);
        if (!subject) return [];
        const resp = await designViewClient().locateSubjects({
          snapshot: await snapshots().of(uri, presenter.overlayConfig()),
          subjects: [subject],
          board: propertiesPresenter.activeSheetId() === "board",
        });
        return resp.subjects[0]?.sheetIds ?? [];
      },
      ask: async (uri, query) => {
        const resp = await queryClient().runQuery({ snapshot: await snapshots().of(uri, presenter.overlayConfig()), query, omitLocations: true });
        return resp.rows.map((r) => r.cells);
      },
      // The selected rules are asked about the selection alone (agni issue 897), on the design as the
      // Load page read it. The answer comes from the engine's kept results or a run over that subject.
      check: async (subject) => {
        const r = await presenter.checkSelection(subject);
        if (!r) return null;
        return { verdicts: (r.resp.verdicts ?? []).map(verdictItem), notAsked: r.notAsked };
      },
      checkKey: () => presenter.checkKey(),
      // Each selected net's, part's or pin's claims come from PropertyService (agni issue 2424).
      explain: async (uri, subject) =>
        propertyClient().explainEntity({ snapshot: await snapshots().of(uri, presenter.overlayConfig()), subject: { kind: subject.kind, ref: subject.ref, pin: subject.pin } }),
      // An area of parts reads how far apart they sit from the features the measuring tool reads, in
      // the page (agni issue 2177). A design with no board gives none.
      boardFeatures: () => presenter.designBoardFeatures().catch(() => null),
      boardParts: () => presenter.designBoardParts(),
      // The trace pickers list the parts and pins Properties has already read.
      onInventory: (inv) => {
        markInventory = inv;
        trace.view.setPicks(tracePicks(inv));
        // A Cell caption that names a library cell rather than its part's MPN is marked (agni 2581).
        captions.set({ mpnOf: inv ? (ref) => inv.components.get(ref)?.mpn : null });
        findBox.setEntries(inv ? findEntries(inv) : []);
        // A newly read design has a board of its own, so the names forget the old one's features.
        surface.netLabels.setFeatures(null, (f) => featureOnShow(f, (row) => presenter.boardRowShown(row)));
      },
      // Under --viewer-rooms the tab lets agents in, and it tells them what the reader selected.
      onSelect: (focus) => {
        const from = pickedIn;
        pickedIn = "";
        // The trail records each selection, but neither a step along it nor a clear (agni issue 1588).
        const sel = focus.level === "entity" ? focus.sel : null;
        if (sel && !replaying) selections.push(sel);
        selected = sel;
        void refreshStops();
        setBoardAbsentNote(null);
        // An agent hears which view the reader picked in (agni issue 1370), so it can tell a pick on
        // the board view from one on the schematic.
        roomTab?.select(focus, from || CANVAS_VIEW);
        // Every sheet view hears the selection (agni issue 1326). The view it was picked in lights it
        // where it is, and the others follow it as their link says.
        void sheetViews.follow(focus.level === "entity" ? focus.sel : null, from);
        // A part on the side the canvas's board hides shows with that side (agni issue 2185).
        if (sel && presenter.currentSheetId() === "board") void showSideOnCanvas(sel);
      },
    });
    const locateSelection = (sel: Selection) =>
      sel.kind === "area"
        ? void presenter.locateArea(sel)
        : void presenter.locateEntity(sel.kind, sel.ref ?? sel.net ?? sel.busId ?? "", undefined, undefined, sel.pin);
    // Sheet views (agni issue 1326) draw sheets of the open design beside the canvas, each with its own
    // sheet and camera. One opens only when the reader asks, from a tile in the Sheets panel.
    // pickedIn names the view a pick came from, for the selection hook above.
    let pickedIn = "";
    // drawnOnFor says where a selection is drawn, and with board set how a board view follows it, the
    // side and layers the engine names (agni issues 1587 and 1635).
    const drawnOnFor = async (sel: Selection, board: boolean): Promise<Located> => {
      const subjects = followSubjects(sel);
      if (subjects.length === 0) return { sheets: [] };
      return locatedOf(await designViewClient().locateSubjects({ snapshot: await presenter.drawing().snapshot, subjects, board }), board);
    };
    // showSideOnCanvas finds the side of a selection the canvas's board hides and shows it (agni issue
    // 2185). A part's side comes off the drawing where it can: an SVG board draws every layer and
    // hides rows with CSS, its pick areas sitting under .picks-front or .picks-back, and a WebGL board
    // holds the keys of the chunks it fetched. The engine is asked only where neither says, since on
    // the browser engine a located board reads the whole board file.
    const showSideOnCanvas = async (sel: Selection) => {
      const ref = sel.kind === "component" || sel.kind === "pin" ? sel.ref : undefined;
      if (surface.drawnBy === "svg" && ref) {
        const sel1 = (side: string) => svgEl.querySelector(`.picks-${side} [data-ref="${CSS.escape(ref)}"]`);
        const side = sel1("front") ? "front" : sel1("back") ? "back" : "";
        if (side) return presenter.showSelectionSide(side, []);
      }
      const drawn = surface.drawnBy === "webgl" ? surface.drawn() : null;
      if (drawn && (ref ? drawn.refs.includes(ref) : sel.net !== undefined && drawn.nets.includes(sel.net))) return;
      try {
        const got = await drawnOnFor(sel, true);
        if (selected === sel && got.follow) presenter.showSelectionSide(got.follow.side, got.follow.layers);
      } catch (e) {
        console.warn("agni: could not find the selection's side", e);
      }
    };
    // followOnCanvas moves the canvas to a pick made in a sheet view, by the rule a view follows, and
    // centres on it. A pick on the canvas itself does not move the canvas.
    const followOnCanvas = async (sel: Selection): Promise<void> => {
      const current = presenter.currentSheetId();
      const { open, absent } = chooseSheet(current, (await drawnOnFor(sel, current === "board")).sheets);
      if (absent) {
        await presenter.releaseFocus();
        setBoardAbsentNote(`${labelFor(sel)} is not on the board`);
        return;
      }
      if (open) await presenter.showSheet(open);
      if (sel.kind === "area") await presenter.locateArea(sel);
      else await presenter.locateEntity(sel.kind, sel.ref ?? sel.net ?? sel.busId ?? "", undefined, undefined, sel.pin);
      frameLocated(sel);
    };
    // frameLocated zooms the canvas to what the last locate lit and nothing under it, so a field of
    // findings does not widen the frame. A pin frames the part that draws it.
    const frameLocated = (sel: Selection, keep = false) => {
      const focus = presenter.locatedFocus();
      surface.reveal(pinOf(sel), focus.length > 0 ? focus : undefined, keep);
    };
    // A named sheet opens as asked. With none, the sheet on show stays when it draws the entity, and
    // else the first that does opens. When the engine can't say where the entity is drawn, it lights
    // on the sheet on show, as before (agni issue 2587).
    this.locateOnCanvas = async (kind, subject, pin, sheet) => {
      const sel = kind === "pin" ? selectionFromCell("pin", pin, subject) : selectionFromCell(kind, subject);
      if (!sel) throw new Error(`a ${kind} named ${JSON.stringify(subject)} is not something the drawing can locate`);
      if (sheet) {
        if (sheet !== presenter.currentSheetId()) await presenter.showSheet(sheet);
      } else {
        const current = presenter.currentSheetId();
        const sheets = await drawnOnFor(sel, current === "board")
          .then((l) => l.sheets)
          .catch(() => null);
        if (sheets && sheets.length === 0) throw new Error(`${labelFor(sel)} is drawn on no sheet of the open design`);
        if (sheets && !sheets.includes(current)) await presenter.showSheet(sheets[0]);
      }
      await presenter.locateEntity(kind, subject, undefined, undefined, pin);
      frameLocated(sel, true);
    };
    // selections is the trail of what the reader selected (agni issue 1588). selected is the current
    // selection, and replaying is set while a step selects one again, so the step records nothing.
    const selections = new SelectionHistory();
    let selected: Selection | null = null;
    let replaying = false;
    // canvasSheets is the design's sheet order and the sheet on the canvas, as the sheet channel last
    // said. stepsDesign names the design the trail belongs to.
    let canvasSheets: { order: string[]; current: string } = { order: [], current: "" };
    let stepsDesign = "";
    // stepHistory selects the previous or next selection on the trail again. Every sheet view takes it
    // as a selection made elsewhere and moves as its link says, and the canvas follows it.
    const stepHistory = (dir: 1 | -1): void => {
      const sel = dir < 0 ? selections.back() : selections.forward();
      if (!sel) return;
      replaying = true;
      try {
        propertiesPresenter.selectEntity(sel);
      } finally {
        replaying = false;
      }
      void followOnCanvas(sel);
    };
    // stopsOf lists the sheets that draw a selection, apart from the board. An area asks about each
    // part, pin and net in it, and steps through every sheet that draws one (agni issue 1589).
    const stopsOf = async (sel: Selection): Promise<string[]> => {
      const subjects = (sel.kind === "area" ? areaSubjects(sel) : [subjectOf(sel)]).filter((s): s is NonNullable<typeof s> => s !== null);
      if (subjects.length === 0) return [];
      const resp = await designViewClient().locateSubjects({ snapshot: await presenter.drawing().snapshot, subjects, board: false });
      return [...new Set(resp.subjects.flatMap((s) => s.sheetIds))];
    };
    // canvasStops holds the last answer for the canvas's sheet steps, so its place reads at once.
    let canvasStops: { sel: Selection | null; sheets: string[] } = { sel: null, sheets: [] };
    const refreshStops = async (): Promise<void> => {
      const sel = selected;
      showSteps();
      if (!sel) return;
      const sheets = await stopsOf(sel).catch(() => [] as string[]);
      if (selected !== sel) return;
      canvasStops = { sel, sheets };
      showSteps();
    };
    // showSteps enables each step control that goes somewhere, reads the canvas's place among the
    // sheets, and tells the sheet views how far the trail goes.
    const showSteps = (): void => {
      const known = !selected || canvasStops.sel === selected;
      const step = sheetStep(canvasSheets.order, known && selected ? canvasStops.sheets : [], canvasSheets.current);
      stepBar?.view.setState({
        canBack: selections.canBack(),
        canForward: selections.canForward(),
        canPrev: known && step.prev !== undefined,
        canNext: known && step.next !== undefined,
        place: known ? stepLabel(step) : "",
      });
      sheetViews.setHistory(selections.canBack(), selections.canForward());
    };
    // stepSheet opens the canvas's previous or next sheet that draws the selection, and centres on it.
    // With nothing selected it opens the previous or next sheet.
    const stepSheet = async (dir: 1 | -1): Promise<void> => {
      const sel = selected;
      if (sel && canvasStops.sel !== sel) return;
      const step = sheetStep(canvasSheets.order, sel ? canvasStops.sheets : [], canvasSheets.current);
      const to = dir > 0 ? step.next : step.prev;
      if (!to) return;
      await presenter.showSheet(to);
      if (sel && selected === sel) {
        if (sel.kind === "area") await presenter.locateArea(sel);
        else await presenter.locateEntity(sel.kind, sel.ref ?? sel.net ?? sel.busId ?? "", undefined, undefined, sel.pin);
        frameLocated(sel);
      }
      showSteps();
    };
    // The step keys (agni issues 1588 and 1589). [ and ] step the selection trail, and , and . step
    // the sheets of the view the reader last pressed in, the canvas until they press in a sheet view.
    // A text field keeps every key, and a key held with a modifier is the browser's.
    let steppedView: SheetPane | undefined;
    document.addEventListener(
      "pointerdown",
      (e) => {
        const t = e.target as Element | null;
        const pane = sheetViews.holding(t);
        if (pane) steppedView = pane;
        else if (t?.closest?.('[data-dock-panel="canvas"]')) steppedView = undefined;
      },
      true,
    );
    document.addEventListener("keydown", (e) => {
      if (e.metaKey || e.ctrlKey || e.altKey || isTextEntry(e.target)) return;
      const dir = e.key === "[" || e.key === "," ? -1 : e.key === "]" || e.key === "." ? 1 : 0;
      if (dir === 0) return;
      e.preventDefault();
      if (e.key === "[" || e.key === "]") return stepHistory(dir);
      const view = steppedView && sheetViews.get(steppedView.id) ? steppedView : undefined;
      if (view) void view.stepSheet(dir);
      else void stepSheet(dir);
    });
    // revealOnCanvas brings the canvas forward and frames a subject a panel located (agni issue 1539).
    // The panel already opened its sheet and lit it.
    const revealOnCanvas = (sel: Selection | null) => {
      if (!sel) return;
      viewerDock?.dock.show("canvas");
      frameLocated(sel);
    };
    // locateVerdictOnCanvas lights a verdict's proof, selects its first subject so board views follow,
    // and frames the proof (agni issue 1539).
    const locateVerdictOnCanvas = async (id: string): Promise<void> => {
      if (!(await presenter.locateVerdict(id))) return;
      const sel = presenter.verdictSelection(id);
      if (!sel) return;
      propertiesPresenter.selectEntity(sel);
      revealOnCanvas(sel);
    };
    // One probe of the GPU serves the canvas's first renderer and a board view's (agni 1329, 1536).
    const gpuMode = defaultRenderMode();
    const sheetViews = (this.sheetViews = new SheetViews(
      {
        add: (id, title, element, closed) => viewerDock?.addSheetView(id, title, element, closed),
        setTitle: (id, title) => viewerDock?.setTitle(id, title),
        float: (id) => void viewerDock?.dock.place(id, { kind: "float" }),
        close: (id) => {
          if (viewerDock?.dock.where(id)) viewerDock.dock.toggle(id);
        },
      },
      {
        sheets: () => presenter.sheetRefs().map((s) => ({ id: s.id, name: s.name })),
        render: async (sheetId, mode, phase, hidden) => {
          if (sheetId === "board") void refreshAgreement();
          const d = presenter.drawing();
          // A WebGL board view draws from the canvas's chunks (agni issue 2016), the shown rows' alone
          // (agni issue 2185).
          if (sheetId === "board" && mode === "webgl") {
            const b = await presenter.boardForView(phase, hidden);
            return { svg: "", packed: b.packed, chunks: b.chunks, boardLayers: b.boardLayers, boardStack: b.boardStack, boardStats: b.boardStats };
          }
          const format = mode === "webgl" ? SheetFormat.PACKED : SheetFormat.SVG;
          // Unless ?parts=0, a packed sheet comes from its part (agni issues 2240 and 2320).
          const fromParts = sheetId !== "board" && format === SheetFormat.PACKED ? await presenter.packedSheetFromParts(await d.snapshot, sheetId, d.layout, d.symbols) : null;
          if (fromParts) return { svg: "", packed: fromParts, boardLayers: [], boardStack: undefined };
          const resp = await designViewClient().getSheet({ snapshot: await d.snapshot, sheet: sheetId, layout: d.layout, symbols: d.symbols, format });
          if (sheetId === "board") await presenter.boardDrawn();
          return {
            svg: resp.content.case === "svg" ? resp.content.value : "",
            packed: resp.content.case === "packed" ? resp.content.value : undefined,
            boardLayers: resp.boardLayers,
            boardStack: resp.boardStack,
          };
        },
        boardMore: async (hidden) => {
          const b = await presenter.boardForView(undefined, () => hidden);
          return { packed: b.packed, chunks: b.chunks };
        },
        everyLayer,
        layerColours,
        captions,
        // A view opens in the canvas's renderer. The native tool's pages carry no picks, so a view
        // opened beside a native canvas draws in SVG.
        renderer: () => (presenter.renderMode() === "webgl" ? "webgl" : "svg"),
        // Beside an SVG canvas, a board view opens in WebGL on a hardware GPU, since WebGL pans a board
        // about three times faster (agni issues 1329, 1536). A software GPU keeps SVG.
        boardRenderer: () => gpuMode,
        overlay: async (sheetId, specs) => {
          const d = presenter.drawing();
          const resp = await designViewClient().highlightSheet({ snapshot: await d.snapshot, sheet: sheetId, layout: d.layout, symbols: d.symbols, format: SheetFormat.SVG, specs });
          return resp.content.case === "svg" ? resp.content.value : "";
        },
        drawnOn: drawnOnFor,
        // The board look's part models, fitted to the Quality control's budget (agni issue 1652).
        meshes: async (maxTriangles) => {
          const snapshot = await presenter.drawing().snapshot;
          return fetchMeshes((pageToken) => designViewClient().getBoardMeshes({ snapshot, maxTriangles: BigInt(maxTriangles), pageToken }));
        },
        // The view's measuring tool reads the same copper as the canvas's, by one geometry key, whatever
        // the canvas shows (agni issue 2056).
        features: () => presenter.designBoardFeatures(),
        netNames,
        stops: (sel) => stopsOf(sel),
        history: { back: () => stepHistory(-1), forward: () => stepHistory(1) },
        // A sheet's turn is kept per design and sheet in this browser (agni issue 1327), so a board
        // view opened again comes back the way the bench has it. Storage can be absent or full, and
        // then the view opens upright.
        turns: {
          load: (sheetId) => {
            try {
              return parseTurn(window.localStorage.getItem(turnKey(presenter.doc.mount, presenter.doc.path, sheetId)));
            } catch {
              return null;
            }
          },
          save: (sheetId, turn) => {
            try {
              window.localStorage.setItem(turnKey(presenter.doc.mount, presenter.doc.path, sheetId), JSON.stringify(turn));
            } catch {
              // a view that cannot keep its turn still turns
            }
          },
        },
        specs: (sel) =>
          sel.kind === "area" ? [] : presenter.focusSpecs(sel.kind, sel.kind === "net" ? (sel.net ?? "") : sel.kind === "bus" ? (sel.busId ?? "") : (sel.ref ?? ""), sel.pin),
      },
      {
        onPick: (pane, sel) => {
          pickedIn = pane.id;
          propertiesPresenter.select({ level: "entity", sel, sheetId: pane.sheet });
          void followOnCanvas(sel);
          viewerDock?.dock.show("properties");
        },
        onPickEmpty: (pane) => {
          pickedIn = pane.id;
          propertiesPresenter.select({ level: "sheet", sheetId: pane.sheet });
        },
      },
    ));
    // A view that moved into or out of a popout window draws again on a fresh WebGL canvas (agni issue
    // 2175).
    if (viewerDock) viewerDock.onMoved = (id) => void sheetViews.get(id)?.documentChanged();
    // An area is selected by Shift-dragging over the drawing or Shift-clicking entities in and out of
    // it (agni issue 904). It is a Selection like any other from here on, so Properties describes it,
    // the drawing lights its members and its Ask rows bind the whole set.
    const selectArea = (members: Members) => {
      if (size(members) === 0) {
        propertiesPresenter.selectSheet();
        void presenter.clearHighlights();
        return;
      }
      const sel = areaSelection(members, (ref) => propertiesPresenter.pinNets(ref));
      locateSelection(sel);
      propertiesPresenter.selectEntity(sel);
      viewerDock?.dock.show("properties");
      emit("area.selected", { components: members.refs.length });
    };
    // A tour's Show me on the area step selects the middle of the view, since a Shift-drag is not
    // something a click can make.
    this.tourHost = {
      show: (panel) => void viewerDock?.reveal(panel),
      selectArea: () => {
        const v = surface.element(canvasEl).getBoundingClientRect();
        const r = { left: v.left + v.width / 4, top: v.top + v.height / 4, right: v.right - v.width / 4, bottom: v.bottom - v.height / 4 };
        const m = surface.membersIn(r);
        if (m) selectArea(m);
      },
    };
    // The surface picks in either renderer into the same handlers, so a click selects one thing in
    // either mode (agni issue 1332).
    surface.onArea = selectArea;
    surface.onToggle = (picked: Selection) => {
      const f = propertiesPresenter.currentFocus();
      // Shift-clicking starts from the area on show, or from the one entity selected, so Shift-clicking
      // a second part makes an area of the two.
      const base = f.level !== "entity" ? emptyMembers() : f.sel.kind === "area" ? membersOf(f.sel) : toggle(emptyMembers(), f.sel);
      selectArea(toggle(base, picked));
    };
    surface.onPick = (sel: Selection) => {
      locateSelection(sel);
      propertiesPresenter.selectEntity(sel);
      viewerDock?.dock.show("properties");
    };
    // A click on empty paper names the sheet being looked at.
    surface.onPickEmpty = () => {
      propertiesPresenter.selectSheet();
      viewerDock?.dock.show("properties");
    };

    // In the interface-coverage panel (WS9-041), clicking a signal locates its net through the same
    // path the query panel uses.
    const coverage = coveragePanelIsland(coverageEl, this._eventBus, {
      onLocate: (net) => void presenter.locateEntity("net", net),
    });
    // In the trace panel (agni issue 600) the reader names two pins, and the presenter walks between them
    // and lights the route through the same highlight stack a query cell and a verdict use.
    // The walk kinds a part offers come from the engine once per page, so the panel keeps no list of
    // its own (agni issue 1341). A host that cannot answer offers no walk.
    void designViewClient()
      .listWalkKinds({})
      .then((r) => properties.view.setWalkKinds?.(r.kinds.map((k) => ({ name: k.name, title: k.title, summary: k.summary }))))
      .catch(() => {});
    const trace = tracePanelIsland(traceEl, this._eventBus, {
      // The panel's default radius goes up as 0, so a trace link names hops only when the reader
      // changed it, as before agni issue 1541.
      onTrace: (from, to, hops) => void presenter.runTrace(from, to, hops === TRACE_HOPS ? 0 : hops),
      onReach: (from, hops) => void presenter.reachFrom(from, hops).then((r) => trace.view.setReach(r)),
      // The walk outwards from one part shows above the two-pin trace (agni issue 1341).
      walk: {
        onWalk: (r) => void presenter.runWalk(r),
        // A located row is also selected, as a query cell is, so a board view beside the canvas
        // centres on the part or lights the net (agni issue 1480).
        onLocate: (kind, name, sheet) => {
          void presenter.locateInWalk(kind, name, sheet || undefined);
          const sel = selectionFromCell(kind, name);
          if (sel) propertiesPresenter.selectEntity(sel);
        },
        onClear: () => void presenter.clearWalk(),
      },
    });
    // In the datasheet-params panel (WS9-035), clicking a component locates it on the canvas through
    // the same component-highlight path a finding uses.
    const parts = partsPanelIsland(partsEl, this._eventBus, {
      onLocate: (refDes) => void presenter.locateEntity("component", refDes),
    }, { staticHost: onStaticHost, datasheetsUrl: partsEl.dataset.datasheetsUrl ?? "" });
    // In the naming-vocabulary bar (WS9-128), choosing a convention re-runs everything under it, since
    // a request convention replaces the server's rather than adding to it.
    const conventionBar = conventionBarIsland(conventionEl, this._eventBus, {
      onSelect: (ref) => void presenter.setConvention(ref),
    }, { staticHost: onStaticHost });
    // The Lexicon panel (agni issue 1267) edits a draft of the convention and asks the engine about it.
    // A row of its comparison selects what it names, as a query cell does.
    // The Marks panel (agni issue 1594) lists the marks on the design's series. A click on one selects
    // its part, pin or net and frames it, as a finding click does.
    const marksPanel = marksPanelIsland(marksEl as HTMLElement, this._eventBus, {
      onSelect: (row) => {
        propertiesPresenter.selectEntity(row.sel);
        void followOnCanvas(row.sel);
      },
      onDelete: (name) => void presenter.deleteMark(name),
      onResolve: (name, resolved) => void presenter.setMarkResolved(name, resolved),
      // A list's CSV goes to the visitor's machine as a download, and an imported file becomes a list
      // of its own (agni issue 2174).
      onList: (list) => presenter.showMarkList(list),
      onImport: (file) => void file.text().then((text) => presenter.importMarks(file.name, text)),
      onExport: () => saveFile(presenter.marksCsv()),
      onRename: (to) => void presenter.renameMarkList(to),
      onDeleteList: () => void presenter.deleteMarkList(),
    });
    const lexicon = lexiconPanelIsland(lexiconEl as HTMLElement, this._eventBus, {
      onAdd: (vocabulary, kind, value) => void lexiconPresenter.add(vocabulary, kind, value),
      onRemove: (row) => void lexiconPresenter.remove(row),
      onOff: (vocabulary, off) => void lexiconPresenter.switchOff(vocabulary, off),
      onInfer: (on) => void lexiconPresenter.infer(on),
      onRename: (name) => void lexiconPresenter.rename(name),
      onTry: () => void lexiconPresenter.tryDraft(),
      onSave: () => void lexiconPresenter.save(),
      onApply: () => void lexiconPresenter.apply(),
      onLocate: (kind, subject) => {
        void presenter.locateEntity(kind, subject);
        const sel = selectionFromCell(kind, subject);
        if (sel) propertiesPresenter.selectEntity(sel);
      },
    });
    // The Pack panel (agni issue 2423) reads a pack part by part and edits a draft of it. A row of its
    // comparison selects what it names, as the vocabularies' does.
    const pack = packPanelIsland(packEl as HTMLElement, this._eventBus, {
      onOpen: (name) => void packPresenter.open(name),
      onRanks: (name, overrides, yieldsTo) => packPresenter.setRanks(name, overrides, yieldsTo),
      onAddAssignment: (name, pattern, sets) => packPresenter.addAssignment(name, pattern, sets),
      onAddKey: (name, type, values) => packPresenter.addKey(name, type, values),
      onRemove: (kind, name) => packPresenter.remove(kind, name),
      onTryHere: () => void packPresenter.tryHere(),
      onTryEverywhere: () => void packPresenter.tryEverywhere(),
      onCommit: () => void packPresenter.commit(),
      onSave: () => void packPresenter.save(),
      onDiscard: () => packPresenter.discard(),
      onLocate: (kind, subject) => {
        void presenter.locateEntity(kind, subject);
        const sel = selectionFromCell(kind, subject);
        if (sel) propertiesPresenter.selectEntity(sel);
      },
    });
    const packPresenter = new PackPresenter(
      { property: propertyClient(), lexicon: lexiconClient(), ruleSet: ruleSetClient(), ruleSetEdgeClass: ruleSetEdgeClassClient(), ruleSetGroupKind: ruleSetGroupKindClient(), ruleSetAssert: ruleSetAssertClient(), drafts: packDraftClient(), operations: operationsClient() },
      pack.view,
      {
        snapshot: () => presenter.checkedSnapshot(),
        convention: async () => {
          const snapshot = await presenter.checkedSnapshot();
          return snapshot ? ((await lexiconClient().getEffectiveLexicon({ snapshot })).convention ?? null) : null;
        },
        download: saveFile,
        storage: () => (typeof localStorage === "undefined" ? null : localStorage),
        committed: () => lexiconPresenter.reload(),
      },
    );
    const lexiconPresenter = new LexiconPresenter(lexiconClient(), lexicon.view, {
      snapshot: () => presenter.checkedSnapshot(),
      download: saveFile,
      apply: async (convention) => {
        await presenter.applyConvention(convention);
        const pair = diffPresenter.sides();
        if (pair) await diffPresenter.open(pair.a, pair.b); // a comparison open now reads under it too
      },
    });
    // The project bar (agni issue 175) shows a failure to resolve the design's project, and nothing
    // else (agni issue 2573).
    const projectBar = projectBarIsland(projectEl, this._eventBus);
    // The review panel (WS9-052) shows the project's checklist verdict over the stored runs. A
    // finding under an item opens the sheet it is drawn on, as a Checks finding does (agni issue 1132).
    const review = reviewPanelIsland(reviewEl, this._eventBus, {
      onSelectRun: (name) => presenter.showReview(name),
      onSelectChecklist: (ref) => presenter.setChecklist(ref),
      onCreate: () => void presenter.createReview(),
      onCancel: () => presenter.cancelReview(),
      onLocate: (f) => {
        void presenter.locateReviewFinding(f);
        const sel = selectionFromCell(f.kind, f.subject);
        if (sel) propertiesPresenter.selectEntity(sel);
      },
      // A finding of an inline-query item opens onto how it holds (agni issue 1166).
      onExplain: (item, index) => void presenter.explainReviewFinding(item, index),
      onLocateValue: (v, sheet) => {
        void presenter.locateReviewValue(v, sheet);
        const sel = selectionFromCell(v.kind, v.text, v.ref);
        if (sel) propertiesPresenter.selectEntity(sel);
      },
      // This saves the checklist page. `agni review --format html` calls the same rpc (agni issue
      // 1030).
      onSave: () => void presenter.saveReviewReport(),
    }, { staticHost: onStaticHost });
    // The relation catalog (WS9-037) is static per build and design-independent, so fetch it once
    // at startup and push it to the panel's picker; a failure just leaves the picker empty (the
    // panel falls back to the syntax hint).
    void queryClient()
      .listRelations({})
      .then((r) => {
        query.view.setRelations(r.relations);
        query.view.setExamples(r.examples); // WS14-002: starter queries beside the relation picker
        query.view.setEntityQueries(r.entityQueries); // the questions about a selection
        propertiesPresenter.setQuestions(r.entityQueries);
        // The find-by-name template (agni issue 338). A server that sends none leaves the panel
        // with no search mode, since the template names relations only the server defines.
        const sq = r.searchQuery;
        query.view.setSearch(sq ? { query: sq.query, teaches: sq.teaches, bind: sq.bind, pattern: sq.pattern } : null);
      })
      .catch(() => {});
    // The presenter fans sheet state to every surface in sheetNavs, here only the top tab strip
    // (the file tree left this page in WS9-049). The Sheets overview panel takes its own `overview`
    // channel.
    const presenter = new ViewerPresenter(
      designViewClient(),
      checksClient(),
      canvasPort,
      renderView,
      {
        sheetNavs: [
          sheetTabs.view,
          { setState: (st) => propertiesPresenter.setSheets(st) },
          // Another design starts a fresh selection trail (agni issue 1588), and every sheet the canvas
          // opens moves its place among the sheets.
          {
            setState: (st) => {
              const design = `${st.mount}/${st.path}`;
              canvasSheets = { order: st.sheets.map((s) => s.id), current: st.activeId };
              const newDesign = design !== stepsDesign;
              if (newDesign) {
                stepsDesign = design;
                selections.reset();
                showAgreement({ agreement: null, busy: false });
              }
              // A design with no board tier lists no board sheet, so there is nothing to compare, and
              // the button says so rather than offering a comparison that cannot run (agni issue 1989).
              const noBoard = st.sheets.length > 0 && !st.sheets.some((sh) => sh.id === "board");
              if (noBoard !== !!agreementState.noBoard) showAgreement({ noBoard });
              // An Agreement panel left open across designs offers Compare for the next one, and
              // compares nothing on its own (agni issue 2188).
              showSteps();
            },
          },
        ],
        summary: (text) => propertiesPresenter.setSummary(text),
        controls: controls.view,
        marks: marksPanel.view,
        findings: {
          setState: (st) => {
            findings.view.setState(st);
            propertiesPresenter.setFindings(st);
          },
          setFindingLocateNote: (note) => findings.view.setFindingLocateNote(note),
        },
        expectationCaption: setExpectCaption,
        undrawnNote: setUndrawnNote,
        staleLinkNote: setStaleLinkNote,
        hierarchyNote: setHierarchyNote,
        backAnnotatedNote: setBackAnnotatedNote,
        markNote: setMarkNote,
        openMark: (row) => {
          propertiesPresenter.selectEntity(row.sel);
          void followOnCanvas(row.sel);
        },
        drawingNote: (note) => {
          setDrawingNote(note);
          setBoardAbsentNote(null);
        },
        rules: rules.view,
        report: (report) => propertiesPresenter.setReport(report),
        // A saved report goes to the visitor's machine as a download, and its rows link back to this
        // viewer under the page's own base (agni issue 127).
        download: saveFile,
        linkBase: new URL(appBase(), location.href).href,
        // Every location report also feeds the Compare chrome, since the open design is side A of any
        // comparison and Compare is disabled until one is open.
        location: (loc) => {
          if (hasFile(loc)) {
            openFile = { mount: loc.mount, path: loc.path };
            compare.setEnabled(true);
            // The landing page's Recent list is written HERE rather than at the click that opened
            // the design, so a deep link and a back/forward restore count as openings too.
            noteOpen({ kind: "design", mount: loc.mount, path: loc.path, label: baseName(loc.path) });
          }
          syncUrl(loc);
        },
        compare: compareWith,
        showPanel: (panel) => void viewerDock?.reveal(panel),
        overview: sheetOverview.view,
        query: query.view,
        coverage: coverage.view,
        trace: trace.view,
        walk: trace.view,
        underlay: (specs, reveal) => void sheetViews.setUnderlay(specs, reveal),
        closeSheetViews: () => sheetViews.reset(),
        reveal: () => surface.reveal(),
        review: review.view,
        conventionBar: conventionBar.view,
        vocabulary: {
          changed: () => {
            lexiconPresenter.reload();
            void lensPresenter.reload();
            void packPresenter.reload();
            propertiesPresenter.reloadInventory();
          },
        },
        projectBar: projectBar.view,
        events: emit,
        parts: {
          setState: (st) => {
            parts.view.setState(st);
            propertiesPresenter.setDatasheet(st);
          },
        },
      },
      queryClient(),
      reviewClient(),
      workspaceClient(),
      projectClient(),
    );
    // An address with no ?mode= opens in WebGL on a hardware GPU, and in SVG otherwise (agni 1329).
    presenter.useDefaultMode(gpuMode);
    presenter.useMarks(marksClient());
    // An import matches pins by their functional names too, which Properties asks the engine for.
    presenter.useMarkNames(async () => {
      await propertiesPresenter.askServed();
      return markInventory ? namesOf(markInventory) : null;
    });
    // A design's hidden board layers are kept in this browser (agni 1351), as a board view's turn is.
    presenter.layerStore = storageLayers(() => window.localStorage);
    presenter.everyLayer = everyLayer;
    presenter.layerColours = layerColours;
    presenter.warmAhead = pageEngine() !== "wasm";
    this.presenter = presenter;

    // WS9-044 added the highlight-style dropdown. Apply any saved style at boot, then update the
    // presenter (and persist) whenever the user edits color / opacity / width. It is top-bar
    // chrome, so it lives here, not in an island.
    // The theme button cycles light, dark and the system's (agni issue 2179), and the drawings follow.
    installDarkDrawings();
    const themeEl = document.getElementById("theme-toggle");
    if (themeEl instanceof HTMLButtonElement) themeButton(themeEl);
    const highlightMenuEl = document.getElementById("highlight-menu");
    if (highlightMenuEl) {
      const saved = loadHighlightStyle(window.localStorage);
      if (saved) presenter.setHighlightStyle(saved);
      // Whether a run lights every finding at once is the reader's choice, off by default (agni 356).
      if (loadShowAll(window.localStorage)) void presenter.setShowAllFindings(true);
      highlightMenu(
        highlightMenuEl,
        window.localStorage,
        (style) => presenter.setHighlightStyle(style),
        (on) => void presenter.setShowAllFindings(on),
        (mode) => captions.set({ mode }),
      );
    }

    children.push(
      canvas,
      comparePick.island,
      ...(comparePick.designs ? [comparePick.designs] : []),
      ...(seriesNav ? [seriesNav] : []),
      ...(designAdd ? [designAdd] : []),
      ...(designOpen ? [designOpen] : []),
      sheetTabs.island,
      controls.island,
      ...(stepBar ? [stepBar.island] : []),
      ...(agreementBar ? agreementBar.islands : []),
      findings.island,
      rules.island,
      diffPanel.island,
      diffChanges.island,
      sheetOverview.island,
      query.island,
      coverage.island,
      trace.island,
      tables.island,
      review.island,
      conventionBar.island,
      lexicon.island,
      marksPanel.island,
      pack.island,
      lens.island,
      projectBar.island,
      parts.island,
      properties.island,
    );
    return children;
  }
}

// saveFile hands a file the presenter wrote to the browser as a download (agni issue 127). It goes
// through an object URL rather than a data: URL, because a report on a large board runs to megabytes.
function saveFile(file: SavedFile): void {
  const url = URL.createObjectURL(new Blob([file.content as BlobPart], { type: file.contentType }));
  const a = document.createElement("a");
  a.href = url;
  a.download = file.filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  // Revoked on the next turn, since a click starts the download asynchronously in some browsers.
  setTimeout(() => URL.revokeObjectURL(url), 0);
}

// Boot the dock shell before the island lifecycle. The dock adopts the server-rendered holes
// into its panels first, so islands initialize inside laid-out (measurable) panels.
// Islands in a closed panel still mount, and their hole is parked and hidden.
const dockEl = document.getElementById("dock");
const parkEl = document.getElementById("panel-park");
const menuEl = document.getElementById("panels-menu");
// viewerDock is kept so a panel can be brought forward, a comparison can open the Diff panel
// (WS9-005), and the shortcuts can open the drawers (agni issue 1542).
const railLeft = document.getElementById("dock-rail-left");
const railRight = document.getElementById("dock-rail-right");
const viewerDock =
  dockEl && parkEl && menuEl ? createViewerDock(dockEl, parkEl, menuEl, storage() ?? null, railLeft && railRight ? { left: railLeft, right: railRight } : undefined) : null;

// drops are the files dropped into this browser, which the Load page kept (agni issue 1072).
const drops = browserDropStore();

function storage(): Storage | undefined {
  try {
    return window.localStorage;
  } catch {
    return undefined;
  }
}

// admitted asks admit.ts whether this page opens its design, and starts the page's engine when it
// does. A design this browser has not read is read here first, on the engine the viewer goes on to
// use, so a cold visit starts the engine once (agni issue 2080). A dropped design, and a read that
// fails, go to the Load page, which takes drops and says why a read failed. It resolves null when
// the page has gone there. The engine's workers start first, so they load while admit asks the
// server for the design's file listing (agni issue 2088).
async function admitted(): Promise<{ engine: WasmEngine | undefined } | null> {
  warmPageEngine();
  const a = await admit({
    pathname: window.location.pathname,
    search: window.location.search,
    dropMountPrefix: `${appBase()}mounts/${BROWSER_MOUNT}/`,
    stamp: async (mount, path) => (await designListing(mount, path, drops))?.stamp ?? "",
    loaded: (mount, path, stamp) => wasLoaded(storage(), loadedKey(mount, path), stamp),
  });
  if (a.open) {
    if (a.replaceWith) window.history.replaceState(null, "", a.replaceWith);
    // The page's loader names the engine's start while its workers load agni.wasm (agni issue 2158).
    const busy = delayedBusy(document.getElementById("render-busy"));
    if (pageEngine() === "wasm") busy(true, ENGINE_STARTING);
    try {
      return { engine: await startPageEngine() };
    } finally {
      busy(false);
    }
  }
  const here = currentLocation();
  const read = hasFile(here) && here.mount !== BROWSER_MOUNT ? await readHere(here.mount, here.path) : null;
  if (read) return read;
  window.location.replace(withEngineParams(a.goTo));
  return null;
}

// readHere reads mount/path as the Load page would, with its steps in the page's loader. It resolves
// the engine it read on, or null when the engine did not start or the read failed.
async function readHere(mount: string, path: string): Promise<{ engine: WasmEngine | undefined } | null> {
  const busy = delayedBusy(document.getElementById("render-busy"));
  let flow: LoadFlow | undefined;
  // The engine goes on fetching files after the read, for the jobs worker, and each fetch updates the
  // flow's steps. Past the read the viewer owns the loader, so the flow stops showing them.
  let reading = true;
  try {
    const onFetched = (p: string, bytes: number) => {
      if (reading) flow?.fetched(p, bytes);
    };
    const { engine, seeded } = await startLoadEngine(mount, path, { onFetched, onPhase: (label) => busy(true, label) });
    flow = new LoadFlow(designLoadDeps({ mount, path, drops, seeded, storage: storage(), open: () => {} }), {
      steps: (steps) => {
        if (reading) busy(true, loadingLabel(steps));
      },
      failed: () => {},
    });
    busy(true, loadingLabel(flow.steps()));
    return (await flow.run()) ? { engine } : null;
  } catch (e) {
    console.info(`agni: the viewer could not read ${mount}/${path} itself, so the Load page reads it: ${e instanceof Error ? e.message : String(e)}`);
    return null;
  } finally {
    reading = false;
    busy(false);
  }
}

// addDrop gives the engine a dropped design's files, which only this browser holds, once per drop.
const added = new Set<string>();
async function addDrop(engine: WasmEngine | undefined, path: string): Promise<void> {
  const id = dropOf(path);
  if (!engine || !id || added.has(id)) return;
  const files = await drops.files(id);
  if (!Object.keys(files).length) {
    showEngineNote("This browser no longer keeps the files of this dropped design: drop them again.");
    return;
  }
  await engine.add(BROWSER_MOUNT, files);
  added.add(id);
}

const bus = new EventBus();
const controller = new LifecycleController(bus);
void admitted()
  .then(async (admittedWith) => {
    if (!admittedWith) return null;
    const { engine } = admittedWith;
    const root = new AppRoot("app", document.body, bus);
    await controller.initializeFromRoot(root);
    return { root, engine };
  })
  .then(async (booted) => {
    const presenter = booted?.root.presenter;
    if (!booted || !presenter) return;
    // applyUrl opens whatever the current URL addresses. The restoring flag keeps this replay from
    // pushing a duplicate history entry (see syncUrl); it runs once at boot (deep-link refresh) and
    // again on every popstate (browser back/forward).
    const applyUrl = async (): Promise<void> => {
      const loc = currentLocation();
      // A folder location cannot reach this page. The server routes a folder URL to the browse page
      // and only a /view URL here (WS9-049 phase 2), and syncUrl only pushes file locations.
      if (!hasFile(loc)) return; // not a design URL, so leave the empty shell as-is
      if (loc.mount === BROWSER_MOUNT) await addDrop(booted.engine, loc.path);
      restoring = true;
      try {
        await presenter.restore(loc);
      } finally {
        restoring = false;
      }
    };
    window.addEventListener("popstate", () => void applyUrl());
    await applyUrl();
    // The live page contract (agni issues 1150, 1152). A parent page at an allowed origin drives the
    // viewer through it over postMessage. The page starts listening once the URL's design is open,
    // so a host's first request never races the restore. At that point the page also announces
    // itself to its parent.
    const page: ViewerPageAPI = pageApi(presenter, booted.root.sheetViews ?? undefined, booted.root.locateOnCanvas ?? undefined);
    const dispatch = pageDispatcher(page);
    const shell = document.querySelector<HTMLElement>(".app")?.dataset;
    listenForHosts(window, dispatch, embedOrigins(shell?.embedOrigins));
    // Under --viewer-rooms the tab also joins its design's room, where an agent reaches the same page
    // through a dispatcher of its own (agni issue 1154). That one also shows an agent's answers and
    // proposals, which only a room can report back on (agni issue 1907). The server answers ViewerRoomService whichever engine the page
    // runs, so it is asked directly rather than through the engine's transport.
    if (shell?.viewerRooms === "on") {
      const client = createClient(ViewerRoomService, createConnectTransport({ baseUrl: new URL(appBase(), window.location.href).href }));
      roomTab = new ViewerRoomTab({ client, dispatcher: (answers) => pageDispatcher(page, answers), host: document.getElementById("agents-switch") });
      void roomTab.follow(page.location());
    }
    // ?devpage exposes the contract to the console for trying it by hand. Nothing in the app reads it.
    const params = new URLSearchParams(window.location.search);
    if (params.has("devpage")) (globalThis as { __agniViewerPage?: ViewerPageAPI }).__agniViewerPage = page;
    // ?tour=review starts the review tour once the design is open. ?tourpace=host shows each step only
    // when a driver releases it, through the handle left on the page (reviewtour.ts).
    if (params.get("tour") === "review" && booted.root.tourHost) {
      const handle = startReviewTour(bus, booted.root.tourHost, params.get("tourpace") === "host" ? "host" : "self");
      (globalThis as { __agniTour?: unknown }).__agniTour = handle;
    }
  })
  .catch((err) => {
    console.error(err);
    const readout = document.getElementById("readout");
    if (readout) writeReadout(readout, `error: ${String(err)}`);
  });
