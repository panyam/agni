// SheetSurface is the drawing of one sheet in one view, in either renderer (agni issue 1368). The
// canvas has one and so does every sheet view, so one code path draws, highlights, turns, picks and
// frames every view. It holds an SvgView, and a WebGL drawing (CanvasComponent) when it draws in
// WebGL. A caller fetches the sheet in the format the surface's mode wants and hands it over.
//
// The SVG host sits over the WebGL canvas. In WebGL the host hides and the canvas draws, with its
// own text layer. In SVG the host shows and the canvas keeps whatever it last drew underneath.
import { SvgView, drawnOnSheet, type SvgViewState } from "./svgview.js";
import type { CanvasComponent } from "./canvas.js";
import { markSvgCaptions, type CaptionMode } from "./cellcaption.js";
import type { CameraView } from "./camera.js";
import type { HighlightSpec } from "./highlights.js";
import { UPRIGHT, type Orientation, type Point } from "./orient.js";
import { orderStrata, type StrataRow } from "./boardstrata.js";
import { layerHiding } from "./boardlayers.js";
import { layerColouring, type Recolour } from "./layercolours.js";
import { currentTheme, darkDrawingCss } from "./theme.js";

// darkParkCss draws a parked drawing as DarkStyle would, built once.
let darkPark: string | null = null;
function darkParkCss(): string {
  return (darkPark ??= darkDrawingCss("", ""));
}
import { membersIn, type Members } from "./area.js";
import type { Selection } from "./selection.js";
import type { PackedSheet, BoardLayerRow } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { SHEET_DRAWN } from "./drawmark.js";
import { DrawProfile, pageEnv } from "./drawprofile.js";
import { timingMode } from "./api.js";
import { MeasureTool } from "./measuretool.js";
import { NetLabelOverlay } from "./netlabeloverlay.js";
import { SmartText } from "./boardtext.js";
import type { BoardMeasurer } from "./measure.js";
import { writeReadout } from "./readout.js";

// SurfaceMode is the renderer a surface draws in. Native draws the tool's own SVG into the SVG host,
// so a surface sees it as "svg".
export type SurfaceMode = "webgl" | "svg";

// SurfaceParts are the elements and the WebGL drawing a surface works over. The canvas passes the
// page's own elements and its lifecycle's CanvasComponent. A sheet view makes its own and builds its
// WebGL drawing only when the reader turns WebGL on, since each one holds a GPU copy of the sheet.
export interface SurfaceParts {
  svgHost: HTMLElement;
  // gl returns the WebGL drawing. With create set it builds one on first use, and without it it
  // returns only one already built. It returns null where WebGL2 is missing.
  gl: (create: boolean) => CanvasComponent | null;
  // dropGl frees the WebGL drawing when the surface leaves WebGL. The canvas keeps its own and passes
  // nothing.
  dropGl?: () => void;
  // layerScope scopes the CSS that hides board layers to this surface's SVG drawing, and layerStyle
  // holds that CSS.
  layerScope: string;
  layerStyle: HTMLStyleElement;
  // markView names this surface in the SHEET_DRAWN mark's detail.
  markView: string;
  // readout reports what the surface drew, or null for a surface with no readout.
  readout: HTMLElement | null;
}

export class SheetSurface {
  readonly svg: SvgView;
  // mode is the renderer the next sheet draws in, and drawnBy the one that drew the sheet on screen.
  mode: SurfaceMode = "svg";
  drawnBy: SurfaceMode = "svg";
  private orientation: Orientation = UPRIGHT;
  private strata: StrataRow[] = [];
  private fromBelow = false;
  private hiddenGroups: number[] = [];
  private highlights: HighlightSpec[] = [];
  // parkCss hides the board's hidden layers inside a parked image, where the scoped page rules never
  // reach.
  private parkCss = "";
  // revealFrom is the first SVG overlay document a reveal frames.
  private revealFrom = 0;

  onPick: ((sel: Selection) => void) | null = null;
  onPickEmpty: (() => void) | null = null;
  onArea: ((m: Members) => void) | null = null;
  onToggle: ((sel: Selection) => void) | null = null;
  onViewChange: (() => void) | null = null;

  // measure is the board measuring tool over this surface (agni issue 133). It takes clicks before
  // they pick while it is on, and redraws when the view moves.
  readonly measure: MeasureTool;
  // netLabels draws net names on the board's copper over this surface (agni issue 2029).
  readonly netLabels: NetLabelOverlay;
  // smartText keeps the board's Smart text placed, and shows a value or a note near the cursor (agni
  // issue 2251).
  readonly smartText: SmartText;

  // profile times pan and zoom on this surface when the page's address carries ?timing, and logs an
  // "agni draw" line per burst (drawprofile.ts, agni issue 1331). It is null otherwise.
  readonly profile: DrawProfile | null;

  constructor(private readonly parts: SurfaceParts) {
    // The SVG host hides in WebGL, so the size is read off whichever element draws.
    const drawing = (): HTMLElement => (this.drawnBy === "webgl" ? (parts.gl(false)?.rootElement ?? parts.svgHost) : parts.svgHost);
    this.profile = timingMode() ? new DrawProfile(parts.markView, () => pageEnv(drawing())) : null;
    this.svg = new SvgView(parts.svgHost);
    this.svg.onPick = (sel) => this.onPick?.(sel);
    this.svg.onPickEmpty = () => this.onPickEmpty?.();
    this.svg.onToggle = (sel) => this.onToggle?.(sel);
    this.svg.onViewChange = () => this.viewChanged();
    this.svg.onClick = (x, y) => this.measure.click(x, y);
    this.measure = new MeasureTool(parts.svgHost.parentElement ?? parts.svgHost, () => this.boardMeasurer());
    this.netLabels = new NetLabelOverlay(parts.svgHost.parentElement ?? parts.svgHost, () => this.boardMeasurer());
    this.smartText = new SmartText(parts.svgHost.parentElement ?? parts.svgHost);
    this.svg.onArea = (r) => {
      this.svg.wake();
      const doc = parts.svgHost.querySelector("svg");
      if (doc) this.onArea?.(membersIn(doc, r));
    };
  }

  // webgl is the WebGL drawing, wired to this surface's handlers, or null where WebGL2 is missing.
  private webgl(): CanvasComponent | null {
    const gl = this.parts.gl(true);
    if (!gl) return null;
    gl.markView = this.parts.markView;
    gl.onPick = (sel) => this.onPick?.(sel);
    gl.onPickEmpty = () => this.onPickEmpty?.();
    gl.onArea = (m) => this.onArea?.(m);
    gl.onToggle = (sel) => this.onToggle?.(sel);
    gl.onViewChange = () => this.viewChanged();
    gl.onClick = (x, y) => this.measure.click(x, y);
    const p = this.profile;
    gl.profile = p ? { sheet: (scene) => p.sheet("webgl", scene), rendered: (d, t, c) => p.rendered(d, t, c) } : null;
    return gl;
  }

  private viewChanged(): void {
    this.profile?.input();
    this.measure.redraw();
    this.netLabels.redraw();
    this.smartText.viewChanged();
    this.onViewChange?.();
  }

  // boardMeasurer is the drawn board's map for the measuring tool, from whichever renderer drew it,
  // or null when the surface draws no board.
  boardMeasurer(): BoardMeasurer | null {
    return this.drawnBy === "webgl" ? (this.parts.gl(false)?.boardMeasurer() ?? null) : this.svg.boardMeasurer();
  }

  // parkWhenIdle lets the SVG drawing show as an image while nobody is using it (agni issue 1482),
  // so an idle board beside the canvas adds nothing to the canvas's pan. Only a sheet view asks.
  parkWhenIdle(idleMs: number): void {
    // A parked image draws in the theme the page had when it parked.
    this.svg.parkWhenIdle(() => (currentTheme() === "dark" ? `${darkParkCss()}\n${this.parkCss}` : this.parkCss), idleMs);
  }

  // setMode picks the renderer for the next sheet. Leaving WebGL frees a sheet view's GPU copy.
  setMode(mode: SurfaceMode): void {
    if (mode === this.mode) return;
    this.mode = mode;
    if (mode === "svg") this.parts.dropGl?.();
  }

  // setCaptions marks the Cell captions that differ from their part's MPN, in whichever renderer draws
  // the sheet, and again on every sheet drawn after (agni issues 2581, 2584). mpnOf is null until
  // the design's parts are read.
  setCaptions(mpnOf: ((refDes: string) => string | undefined) | null, mode: CaptionMode): void {
    this.captions = { mpnOf, mode };
    if (this.drawnBy === "webgl") this.parts.gl(false)?.setCaptions(mpnOf, mode);
    else markSvgCaptions(this.parts.svgHost, mpnOf, mode);
  }
  private captions: { mpnOf: ((refDes: string) => string | undefined) | null; mode: CaptionMode } = { mpnOf: null, mode: "export" };

  // showPacked draws a packed sheet in WebGL. It returns false where WebGL2 is missing, and then the
  // caller draws the sheet as SVG instead. keepStack keeps a stack view open across the redraw, for
  // the same board drawn again with more of its layers (agni issue 2016).
  showPacked(sheet: PackedSheet, opts: { keepStack?: boolean } = {}): boolean {
    const gl = this.webgl();
    if (!gl) return false;
    this.drawnBy = "webgl";
    gl.setHiddenGroups(this.hiddenGroups);
    gl.setRecolour(this.recolour);
    gl.setHighlights(this.highlights);
    gl.setOrientation(this.orientation);
    gl.setCaptions(this.captions.mpnOf, this.captions.mode);
    gl.showSheet(sheet, opts);
    gl.setStrata(this.strata, this.fromBelow);
    this.svg.hide();
    gl.showText();
    this.measure.sheetChanged();
    this.netLabels.redraw();
    this.smartText.viewChanged();
    return true;
  }

  // showSvg draws an SVG document, the sheet as the engine drew it or the native tool's page.
  showSvg(markup: string): void {
    this.drawnBy = "svg";
    this.parts.gl(false)?.hideText();
    // Show before setSvg so fit() measures a laid-out (non-zero) host.
    this.svg.show();
    const built = performance.now();
    this.svg.setSvg(markup);
    markSvgCaptions(this.parts.svgHost, this.captions.mpnOf, this.captions.mode);
    this.applyTurn();
    this.measure.sheetChanged();
    this.netLabels.redraw();
    this.smartText.viewChanged();
    this.profile?.sheet("svg", { elements: this.svg.stats().elements, buildMs: performance.now() - built });
    const view = this.parts.markView;
    requestAnimationFrame(() => requestAnimationFrame(() => performance.mark(SHEET_DRAWN, { detail: { mode: "svg", view } })));
    if (this.parts.readout) {
      writeReadout(this.parts.readout, `SVG — ${this.svg.stats().elements} elements`);
      this.parts.readout.style.display = "";
    }
  }

  // setHighlights lights specs in WebGL, which matches them against the packed keys it holds. The
  // SVG drawing lights through setSvgOverlay, since only the engine can join specs to its document.
  setHighlights(specs: HighlightSpec[]): void {
    this.highlights = specs;
    // A WebGL drawing records what it was asked to light in every mode (data-highlight), which a
    // browser spec reads for an SVG sheet too.
    this.parts.gl(false)?.setHighlights(specs);
  }

  setSvgOverlay(markup: string): void {
    this.svg.setOverlay(markup);
    this.revealFrom = 0;
  }

  // setSvgOverlays stacks an underlay's overlay and a selection's, so reveal frames the selection
  // alone (agni issue 1480).
  setSvgOverlays(under: string, over: string): void {
    this.svg.setOverlays([under, over]);
    this.revealFrom = 1;
  }

  // setGhost draws another sheet's matches for specs over the WebGL drawing, as the visual diff's
  // union draws the old revision's removed parts over the new one (agni issue 1335). null clears it.
  setGhost(sheet: PackedSheet | null, specs: HighlightSpec[]): void {
    this.parts.gl(false)?.setGhost(sheet, specs);
  }

  // reveal frames the highlight on the drawing on screen. A pin frames the unit that draws it.
  //
  // only names the specs to frame when more is lit than the selection, such as a walk under it. WebGL
  // lights them alone for the reveal and lights everything again in the same turn, so no frame draws
  // the difference.
  //
  // keep leaves the view alone when what is lit is already in view and the reader is zoomed in at
  // least as far as the reveal would go (agni issue 2587).
  reveal(pin?: { ref: string; pin: string }, only?: HighlightSpec[], keep = false): void {
    if (this.drawnBy === "webgl") {
      const gl = this.parts.gl(false);
      if (!gl) return;
      if (only) gl.setHighlights(only);
      gl.reveal(pin, keep);
      if (only) gl.setHighlights(this.highlights);
    } else {
      // A reader looks at a view that moved for them, and a spec measures it, so it wakes.
      this.svg.wake();
      this.svg.revealOverlay(pin, this.revealFrom, keep);
    }
  }

  // getView and setView snapshot and restore the pan and zoom of one renderer. The value is opaque
  // to a caller, which keeps it per renderer and sheet.
  getView(mode: SurfaceMode): unknown {
    return mode === "webgl" ? (this.parts.gl(false)?.getView() ?? null) : this.svg.getView();
  }

  setView(mode: SurfaceMode, view: unknown): void {
    if (mode === "webgl") this.parts.gl(false)?.setView(view as CameraView);
    else this.svg.setView(view as SvgViewState);
  }

  // getCentre and setCentre exchange the point at the middle of the drawing on screen and its zoom,
  // in that renderer's own coordinates. Locked views exchange them, so only views drawn by one
  // renderer lock together (sheetfollow.ts, lockedPeers).
  getCentre(): { at: Point; scale: number } | null {
    return this.drawnBy === "webgl" ? (this.parts.gl(false)?.getCentre() ?? null) : this.svg.getCentre();
  }

  setCentre(at: Point, scale: number): void {
    if (this.drawnBy === "webgl") this.parts.gl(false)?.setCentre(at, scale);
    else this.svg.setCentre(at, scale);
  }

  // setTurn turns the drawing and says which side of a board faces the reader. rows are the board's
  // layer rows, which order its strata in WebGL. A schematic passes none.
  setTurn(orientation: Orientation, fromBelow: boolean, rows: StrataRow[]): void {
    this.orientation = orientation;
    this.fromBelow = fromBelow;
    this.strata = rows;
    this.applyTurn();
  }

  private applyTurn(): void {
    if (this.drawnBy === "webgl") {
      const gl = this.parts.gl(false);
      gl?.setOrientation(this.orientation);
      gl?.setStrata(this.strata, this.fromBelow);
      return;
    }
    this.svg.touch();
    const doc = this.parts.svgHost.querySelector("svg");
    if (doc) orderStrata(doc, this.fromBelow);
    this.svg.setOrientation(this.orientation);
  }

  // setBoardLayers hides a board's hidden layer rows in both renderers, by CSS scoped to this
  // surface's SVG drawing and by packed group in WebGL (agni issues 1351, 1401).
  setBoardLayers(rows: BoardLayerRow[], hidden: ReadonlySet<string>): void {
    this.layerRows = rows;
    this.hiddenRows = hidden;
    const h = layerHiding(rows, hidden, this.parts.layerScope);
    const c = layerColouring(rows, this.colours, this.parts.layerScope);
    this.svg.touch();
    this.parts.layerStyle.textContent = [c.css, h.css].filter(Boolean).join("\n");
    this.parkCss = [layerColouring(rows, this.colours, "").css, layerHiding(rows, hidden, "").css].filter(Boolean).join("\n");
    this.hiddenGroups = h.groups;
    this.recolour = c.groups;
    const gl = this.parts.gl(false);
    gl?.setHiddenGroups(h.groups);
    gl?.setRecolour(c.groups);
    this.netLabels.redraw();
    this.smartText.viewChanged();
  }
  private layerRows: BoardLayerRow[] = [];
  private hiddenRows: ReadonlySet<string> = new Set();

  // setLayerColours draws the board's rows in the reader's colours (agni issue 2179), over the rows
  // and hidden set setBoardLayers last took.
  setLayerColours(colours: ReadonlyMap<string, string>): void {
    this.colours = colours;
    this.setBoardLayers(this.layerRows, this.hiddenRows);
  }
  private colours: ReadonlyMap<string, string> = new Map();
  private recolour: Recolour[] = [];

  // drawn lists the parts and nets the drawing on screen draws, or null before one is drawn.
  drawn(): { refs: string[]; nets: string[] } | null {
    return this.drawnBy === "webgl" ? (this.parts.gl(false)?.drawn() ?? null) : drawnOnSheet(this.parts.svgHost);
  }

  // membersIn returns what a client rectangle holds on the drawing on screen.
  membersIn(r: { left: number; top: number; right: number; bottom: number }): Members | null {
    if (this.drawnBy === "webgl") return this.parts.gl(false)?.membersIn(r) ?? null;
    this.svg.wake();
    const doc = this.parts.svgHost.querySelector("svg");
    return doc ? membersIn(doc, r as ClientRect) : null;
  }

  // element is the element the drawing on screen draws into, for a host measuring it.
  element(canvas: HTMLElement): HTMLElement {
    return this.drawnBy === "webgl" ? canvas : this.parts.svgHost;
  }
}
