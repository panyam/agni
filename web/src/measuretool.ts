// MeasureTool is the board measuring tool's overlay on one surface (agni issue 133). It shows where
// the cursor is in millimetres, takes a click as a point, and draws the line between two points with
// their distance. measure.ts holds the model, and each renderer gives the tool a BoardMeasurer, so
// the overlay is the same in WebGL and SVG.
//
// The overlay sits in the surface's stage, over whichever renderer draws, and takes no pointer
// events except on its unit button. The surface hands it clicks before they pick, and asks it to
// redraw when the view moves.

import { MoveStats, type MoveCount } from "./measurestats.js";
import { Measurement, formatPoint, formatSpan, type BoardMeasurer, type LengthUnit, type MeasurePoint } from "./measure.js";
import { describeFeature, featureFacts, featureGap, featuresAt, type Feature, type FeatureHit, type FeatureSet } from "./measurefeatures.js";

// SNAP_PX is how near, in screen pixels, the cursor must come to a feature's copper to read it.
const SNAP_PX = 6;

const SVG_NS = "http://www.w3.org/2000/svg";

export class MeasureTool {
  private on = false;
  // moveStats and moveCount sum what each cursor move costs, for the console line (agni issue 2181).
  private readonly moveStats = new MoveStats();
  private moveCount: MoveCount | undefined;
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
  // hits are the features under the cursor, nearest first, and pick the one a click takes. Tab moves
  // pick through them, so a via on a pour or a pad on a track can be measured either way (agni issue
  // 2176). placed is the list the last click took its point from, while the cursor stays over it, so
  // Tab can change that point too.
  private hits: FeatureHit[] = [];
  private pick = 0;
  private placed: FeatureHit[] | null = null;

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
      if (!this.on) return;
      const t0 = performance.now();
      this.moveCount = { tested: 0, pourEdges: 0, snapMs: null, readoutMs: 0, edgeSegments: 0 };
      this.showCursor(this.pointAt(e.clientX, e.clientY));
      // Every MOVES_PER_LINE moves, the console gets what the readout cost, numbers alone (agni issue
      // 2181).
      if (this.features) {
        const line = this.moveStats.record(performance.now() - t0, this.moveCount, this.features.features.length);
        if (line) console.info(line);
      }
    });
    // Every view's tool hears the document's keys, so only the one under the cursor keeps features
    // for Tab to switch between.
    stage.addEventListener("mouseleave", () => {
      this.setHits([]);
      this.placed = null;
    });
    doc.addEventListener("keydown", (e) => {
      if (e.key === "Alt") this.alt = true;
      if (this.on && e.key === "Escape") this.setActive(false);
      if (this.on && e.key === "Tab" && !e.altKey && !e.metaKey && !e.ctrlKey && this.hits.length > 1) {
        e.preventDefault();
        this.nextPick(e.shiftKey ? -1 : 1);
      }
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
    this.placed = p?.feature ? this.hits : null;
    this.redraw();
    return true;
  }

  // nextPick moves the pick to the next feature under the cursor, or the one before with step -1. When
  // the cursor still sits where the last click set its point, that point moves to the new pick.
  private nextPick(step: number): void {
    const n = this.hits.length;
    this.pick = (((this.pick + step) % n) + n) % n;
    const hit = this.hits[this.pick];
    this.showFeature(hit.feature);
    if (this.placed === this.hits) {
      this.measurement.replaceLast(this.pointOf(hit));
      this.redraw();
    }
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
    const fa = pts[0]?.feature;
    const fb = pts[1]?.feature;
    const gap = span && fa && fb ? featureGap(fa, fb) : null;
    this.result.textContent = span ? formatSpan(span, this.unit, this.measurement.centres(), gap) : pts.length === 1 ? `from ${formatPoint(pts[0], this.unit)}` : "click a point";
    this.result.dataset.measureGap = gap === null ? "" : String(gap);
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
      this.setHits([]);
      this.showFeature(null);
      return this.alt ? free : m.at(clientX, clientY);
    }
    this.setHits(featuresAt(this.features, free.at, this.snapMm(m, free.at), this.shown, this.moveCount));
    const hit = this.hits[this.pick];
    // The console line times the readout apart from the features' tests (agni issue 2289).
    const t0 = performance.now();
    this.showFeature(hit?.feature ?? null);
    if (this.moveCount) this.moveCount.readoutMs = performance.now() - t0;
    if (!hit) {
      // No feature holds the point, so the view snaps it to a pad on its own. The console line times
      // this apart from the features' tests (agni issue 2181).
      const t0 = performance.now();
      const at = m.at(clientX, clientY);
      if (this.moveCount) this.moveCount.snapMs = performance.now() - t0;
      return at;
    }
    return this.pointOf(hit);
  }

  // setHits takes the features under the cursor. The pick stays on its feature while the same ones are
  // under it, and goes back to the nearest when they change.
  private setHits(hits: FeatureHit[]): void {
    const same = hits.length === this.hits.length && hits.every((h, i) => h.feature === this.hits[i].feature);
    if (same) {
      // The cursor moved over the same features, so a track's snapped point follows it.
      for (let i = 0; i < hits.length; i++) this.hits[i].at = hits[i].at;
      return;
    }
    this.hits = hits;
    this.pick = 0;
    this.root.dataset.measureChoices = String(hits.length);
  }

  private pointOf(hit: FeatureHit): MeasurePoint {
    const f = hit.feature;
    return { at: hit.at, pad: f.kind === "pad" ? `${f.ref}.${f.pin}` : null, centre: hit.centre, feature: f };
  }

  // snapMm is SNAP_PX in board millimetres at the view's zoom about p.
  private snapMm(m: BoardMeasurer, p: { x: number; y: number }): number {
    const a = m.client(p);
    const b = m.client({ x: p.x + 1, y: p.y });
    const pxPerMm = a && b ? Math.hypot(b.x - a.x, b.y - a.y) : 0;
    return pxPerMm > 0 ? SNAP_PX / pxPerMm : 0;
  }

  private showFeature(f: Feature | null): void {
    const n = this.hits.length;
    const others = n > 1 ? `  (${this.pick + 1} of ${n}: ${this.hits.map((h) => h.feature.kind).join(", ")}; Tab to switch)` : "";
    const edge = this.moveCount ? { segments: 0 } : undefined;
    this.feature.textContent = f ? describeFeature(f, this.unit, this.features?.outline ?? [], edge) + others : "";
    if (this.moveCount && edge) this.moveCount.edgeSegments += edge.segments;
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
