// The board measuring tool's model (agni issue 133). A reader turns Measure on, and the board view
// shows where the cursor is in millimetres. A click sets a point, a second click sets another, and
// the view shows the distance between them. A click on a pad sets the pad's centre, so a reading
// between two pads is exact rather than as good as the reader's aim.
//
// Positions are in the board's own frame, Y up, as the file places them. Each renderer maps a
// client point to that frame its own way. WebGL goes through its camera and the packed sheet's
// units_per_mm, and SVG through the drawing's screen matrix and the data-mm-* attributes BoardSVG
// writes on its root. Both implement BoardMeasurer, and everything here is the same for both.

import type { Feature } from "./measurefeatures.js";

// BoardPoint is a position on the board in millimetres, Y up.
export interface BoardPoint {
  x: number;
  y: number;
}

// MeasurePoint is a point the reader set or is hovering over. pad names the pad it snapped to, as
// "U1.3", and is null for a free point. centre says it snapped to a pad's or a via's centre, so a
// span between two such points reads centre to centre (agni issue 2027). feature is the copper the
// point landed on, so a span between two features reads the gap between their edges too (agni issue
// 2176).
export interface MeasurePoint {
  at: BoardPoint;
  pad: string | null;
  centre?: boolean;
  feature?: Feature;
}

// BoardMeasurer is what a renderer gives the tool. at maps a client point to the board, snapping to
// the centre of a pad under it unless snap is false, and returns null off the drawing. client maps a
// board point back to client coordinates, for drawing the line, and returns null when the view
// cannot place it.
export interface BoardMeasurer {
  at(clientX: number, clientY: number, snap?: boolean): MeasurePoint | null;
  client(p: BoardPoint): { x: number; y: number } | null;
}

export type LengthUnit = "mm" | "mil";

// MIL_PER_MM converts millimetres to mils, thousandths of an inch.
export const MIL_PER_MM = 1000 / 25.4;

// formatLength writes a length in the unit asked for, to 0.001 mm or 0.1 mil.
export function formatLength(mm: number, unit: LengthUnit): string {
  if (unit === "mil") return `${(mm * MIL_PER_MM).toFixed(1)} mil`;
  return `${mm.toFixed(3)} mm`;
}

function formatNumber(mm: number, unit: LengthUnit): string {
  return unit === "mil" ? (mm * MIL_PER_MM).toFixed(1) : mm.toFixed(3);
}

// formatPoint writes a board position, with the pad it snapped to when there is one.
export function formatPoint(p: MeasurePoint, unit: LengthUnit): string {
  const at = `x ${formatNumber(p.at.x, unit)}  y ${formatNumber(p.at.y, unit)} ${unit}`;
  return p.pad ? `${p.pad}  ${at}` : at;
}

// Span is the step from one point to another. angleDeg is its direction, counterclockwise from the
// board's +x axis, from 0 up to 360 (agni issue 2176).
export interface Span {
  dx: number;
  dy: number;
  d: number;
  angleDeg: number;
}

export function spanOf(a: BoardPoint, b: BoardPoint): Span {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const deg = (Math.atan2(dy, dx) * 180) / Math.PI;
  return { dx, dy, d: Math.hypot(dx, dy), angleDeg: dx === 0 && dy === 0 ? 0 : (deg + 360) % 360 };
}

// formatSpan writes a span as its distance, its angle and its two steps. centres says both ends
// snapped to centres, and the span says so. gap is the clearance between the two ends' copper edges,
// written beside it when both ends landed on copper.
export function formatSpan(s: Span, unit: LengthUnit, centres = false, gap: number | null = null): string {
  const edge = gap === null ? "" : `  gap ${formatLength(gap, unit)}`;
  return `${formatLength(s.d, unit)}${centres ? " centre to centre" : ""}${edge}  ${s.angleDeg.toFixed(1)}°  (Δx ${formatNumber(s.dx, unit)}, Δy ${formatNumber(s.dy, unit)})`;
}

// Measurement holds the points the reader set. A click sets the first point, the next sets the
// second, and a third click starts a new measurement at its point.
export class Measurement {
  private pts: MeasurePoint[] = [];

  get points(): readonly MeasurePoint[] {
    return this.pts;
  }

  click(p: MeasurePoint): void {
    this.pts = this.pts.length === 1 ? [this.pts[0], p] : [p];
  }

  clear(): void {
    this.pts = [];
  }

  // span is the measured step, once both points are set.
  span(): Span | null {
    return this.pts.length === 2 ? spanOf(this.pts[0].at, this.pts[1].at) : null;
  }

  // centres says both points snapped to centres.
  centres(): boolean {
    return this.pts.length === 2 && this.pts.every((p) => p.centre === true);
  }

  // replaceLast swaps the last point set for another reading of the same click, as when the reader
  // picks a different feature under it (agni issue 2176).
  replaceLast(p: MeasurePoint): void {
    if (this.pts.length > 0) this.pts = [...this.pts.slice(0, -1), p];
  }
}

// mmOfWorld maps a packed sheet's world point to the board. World coordinates are sheet-local, so
// the origin comes back on first.
export function mmOfWorld(world: { x: number; y: number }, originX: number, originY: number, unitsPerMm: number): BoardPoint {
  return { x: (world.x + originX) / unitsPerMm, y: (world.y + originY) / unitsPerMm };
}

export function worldOfMm(p: BoardPoint, originX: number, originY: number, unitsPerMm: number): { x: number; y: number } {
  return { x: p.x * unitsPerMm - originX, y: p.y * unitsPerMm - originY };
}

// SvgBoardFrame is the map BoardSVG states on its root: a point (px, py) of the drawing lies at
// x0 + px * perPx and y0 - py * perPx millimetres.
export interface SvgBoardFrame {
  perPx: number;
  x0: number;
  y0: number;
}

// svgBoardFrame reads the map off a BoardSVG root, or returns null for a drawing that states none,
// such as a schematic or a tool's own SVG.
export function svgBoardFrame(root: Element): SvgBoardFrame | null {
  const num = (name: string): number => Number.parseFloat(root.getAttribute(name) ?? "");
  const f = { perPx: num("data-mm-per-px"), x0: num("data-mm-x0"), y0: num("data-mm-y0") };
  return Number.isFinite(f.perPx) && f.perPx > 0 && Number.isFinite(f.x0) && Number.isFinite(f.y0) ? f : null;
}

export function mmOfSvg(px: number, py: number, f: SvgBoardFrame): BoardPoint {
  return { x: f.x0 + px * f.perPx, y: f.y0 - py * f.perPx };
}

export function svgOfMm(p: BoardPoint, f: SvgBoardFrame): { x: number; y: number } {
  return { x: (p.x - f.x0) / f.perPx, y: (f.y0 - p.y) / f.perPx };
}
