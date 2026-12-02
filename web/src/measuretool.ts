// MeasureTool is the board measuring tool's overlay on one surface (agni issue 133). It shows where
// the cursor is in millimetres, takes a click as a point, and draws the line between two points with
// their distance. measure.ts holds the model, and each renderer gives the tool a BoardMeasurer, so
// the overlay is the same in WebGL and SVG.
//
// The overlay sits in the surface's stage, over whichever renderer draws, and takes no pointer
// events except on its unit button. The surface hands it clicks before they pick, and asks it to
// redraw when the view moves.

import { Measurement, formatPoint, formatSpan, type BoardMeasurer, type LengthUnit, type MeasurePoint } from "./measure.js";
import { describeFeature, featureAt, featureFacts, type Feature, type FeatureSet } from "./measurefeatures.js";

// SNAP_PX is how near, in screen pixels, the cursor must come to a feature's copper to read it.
const SNAP_PX = 6;

const SVG_NS = "http://www.w3.org/2000/svg";

export class MeasureTool {
  private on = false;
  private unit: LengthUnit = "mm";
  private readonly measurement = new Measurement();
  private readonly root: HTMLDivElement;
  private readonly lines: SVGSVGElement;
  private readonly cursor: HTMLSpanElement;
  private readonly result: HTMLSpanElement;
  private readonly feature: HTMLSpanElement;
  private readonly unitButton: HTMLButtonElement;
  // features are the board's copper features for reading the one under the cursor (agni issue
  // 2027), and shown says which the reader shows. Both are null until the viewer hands them over.
  private features: FeatureSet | null = null;
  private shown: (f: Feature) => boolean = () => true;
  // alt is whether Alt is held, so a click places a free point (agni issue 2027).
  private alt = false;

  // onChange fires when the tool turns on or off, so a toggle button can show its state.
  onChange: ((on: boolean) => void) | null = null;
  // onSheet fires when the surface draws a sheet, with whether the tool can measure it, so a button
  // shows only over a board.
  onSheet: ((available: boolean) => void) | null = null;

  // stage is the element the renderers draw in, positioned, and measurer the current board's map, or
  // null when the surface draws no board.
  constructor(
    private readonly stage: HTMLElement,
    private readonly measurer: () => BoardMeasurer | null,
  ) {
    const doc = stage.ownerDocument;
    this.root = doc.createElement("div");
    this.root.className = "measure-overlay";
    this.root.dataset.measure = "";
    this.root.hidden = true;
    this.lines = doc.createElementNS(SVG_NS, "svg") as SVGSVGElement;
    this.lines.classList.add("measure-lines");
    const chip = doc.createElement("div");
    chip.className = "measure-readout";
    this.cursor = doc.createElement("span");
    this.cursor.dataset.measureCursor = "";
    this.result = doc.createElement("span");
    this.result.dataset.measureSpan = "";
    this.feature = doc.createElement("span");
    this.feature.className = "measure-feature";
    this.feature.dataset.measureFeature = "";
    this.unitButton = doc.createElement("button");
    this.unitButton.type = "button";
    this.unitButton.dataset.action = "measure-unit";
    this.unitButton.title = "switch between millimetres and mils";
    this.unitButton.addEventListener("click", () => this.setUnit(this.unit === "mm" ? "mil" : "mm"));
    // The unit button comes first, so it stays put while the cursor's text changes width under it.
    chip.append(this.unitButton, this.cursor, this.feature, this.result);
    this.root.append(this.lines, chip);
    stage.appendChild(this.root);
    stage.addEventListener("mousemove", (e) => {
      this.alt = e.altKey;
      if (this.on) this.showCursor(this.pointAt(e.clientX, e.clientY));
    });
    doc.addEventListener("keydown", (e) => {
      if (e.key === "Alt") this.alt = true;
      if (this.on && e.key === "Escape") this.setActive(false);
    });
    doc.addEventListener("keyup", (e) => {
      if (e.key === "Alt") this.alt = false;
    });
    this.setUnit("mm");
  }

  get active(): boolean {
    return this.on;
  }

  // available says whether the surface draws a board the tool can measure.
  available(): boolean {
    return this.measurer() !== null;
  }

  setActive(on: boolean): void {
    if (on && !this.available()) on = false;
    if (on === this.on) return;
    this.on = on;
    this.measurement.clear();
    this.root.hidden = !on;
    this.stage.classList.toggle("measuring", on);
    this.showCursor(null);
    this.redraw();
    this.onChange?.(on);
  }

  toggle(): void {
    this.setActive(!this.on);
  }

  // setFeatures hands the tool a board's features, or null to read none, and says which the reader
  // shows, so a hidden layer's copper reads nothing.
  setFeatures(set: FeatureSet | null, shown: (f: Feature) => boolean = () => true): void {
    this.features = set;
    this.shown = shown;
    this.root.dataset.measureFeatures = String(set?.features.length ?? 0);
  }

  // click takes a click as a point while the tool is on, and returns whether it took it. A click off
  // the board is taken too, so measuring never selects anything.
  click(clientX: number, clientY: number): boolean {
    if (!this.on) return false;
    const p = this.pointAt(clientX, clientY);
    if (p) this.measurement.click(p);
    this.redraw();
    return true;
  }

  // sheetChanged clears the points when the surface draws another sheet, and turns the tool off when
  // the new sheet is no board.
  sheetChanged(): void {
    this.measurement.clear();
    const available = this.available();
    if (this.on && !available) this.setActive(false);
    else this.redraw();
    this.onSheet?.(available);
  }

  // redraw places the line and the points where the view now draws them, and writes the result.
  redraw(): void {
    const pts = this.measurement.points;
    this.root.dataset.measurePoints = String(pts.length);
    const span = this.measurement.span();
    this.result.textContent = span ? formatSpan(span, this.unit, this.measurement.centres()) : pts.length === 1 ? `from ${formatPoint(pts[0], this.unit)}` : "click a point";
    this.lines.replaceChildren();
    const m = this.on ? this.measurer() : null;
    if (!m || pts.length === 0) return;
    const r = this.stage.getBoundingClientRect();
    const at = pts.map((p) => m.client(p.at)).map((c) => (c ? { x: c.x - r.left, y: c.y - r.top } : null));
    if (at[0] && at[1]) this.lines.append(this.el("line", { x1: at[0].x, y1: at[0].y, x2: at[1].x, y2: at[1].y }));
    for (const c of at) if (c) this.lines.append(this.el("circle", { cx: c.x, cy: c.y, r: 4 }));
  }

  private setUnit(unit: LengthUnit): void {
    this.unit = unit;
    this.unitButton.textContent = unit;
    this.redraw();
  }

  // pointAt is the point the cursor sets: snapped to the feature under it, a pad's or a via's centre or
  // the nearest point on a track's centreline, or where it is with Alt held. It also writes the
  // feature's reading in the readout.
  private pointAt(clientX: number, clientY: number): MeasurePoint | null {
    const m = this.measurer();
    if (!m) return null;
    const free = m.at(clientX, clientY, false);
    if (!free || this.alt || !this.features) {
      this.showFeature(null);
      return this.alt ? free : m.at(clientX, clientY);
    }
    const hit = featureAt(this.features, free.at, this.snapMm(m, free.at), this.shown);
    this.showFeature(hit?.feature ?? null);
    if (!hit) return m.at(clientX, clientY);
    const f = hit.feature;
    return { at: hit.at, pad: f.kind === "pad" ? `${f.ref}.${f.pin}` : null, centre: hit.centre };
  }

  // snapMm is SNAP_PX in board millimetres at the view's zoom about p.
  private snapMm(m: BoardMeasurer, p: { x: number; y: number }): number {
    const a = m.client(p);
    const b = m.client({ x: p.x + 1, y: p.y });
    const pxPerMm = a && b ? Math.hypot(b.x - a.x, b.y - a.y) : 0;
    return pxPerMm > 0 ? SNAP_PX / pxPerMm : 0;
  }

  private showFeature(f: Feature | null): void {
    this.feature.textContent = f ? describeFeature(f, this.unit, this.features?.outline ?? []) : "";
    if (f) this.feature.dataset.measureFeature = JSON.stringify(featureFacts(f));
    else this.feature.dataset.measureFeature = "";
  }

  private showCursor(p: MeasurePoint | null): void {
    this.cursor.textContent = p ? formatPoint(p, this.unit) : "";
  }

  private el(tag: string, attrs: Record<string, number>): SVGElement {
    const e = this.stage.ownerDocument.createElementNS(SVG_NS, tag) as SVGElement;
    for (const [k, v] of Object.entries(attrs)) e.setAttribute(k, String(v));
    return e;
  }
}
