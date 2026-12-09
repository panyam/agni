// Picking on the WebGL canvas (agni issue 1332). The SVG view asks the browser what lies under a
// click. The canvas has no elements to ask, so it indexes the packed sheet's keyed primitives in a
// grid and tests each one near the click against its own shape. Both views rank what they find with
// selection.ts's bestOf, so a click names one Selection in either. The contract is on
// docsite/content/architecture/web-picking.md#picking-the-webgl-canvas.
//
// The picker samples the click and the ring around it at SVG's PROBES, so a target the SVG view's
// probes miss is missed here too. Each target reaches as far as SVG's element for it does.
//   - The probes sit PROBE_R CSS pixels out at any zoom.
//   - A schematic pin also has SVG's invisible target, PIN_PICK_R document pixels.
//   - A wire has SVG's wide companion stroke, WIRE_PICK_WIDTH document pixels.
//   - A symbol's outline has SVG's stroke width, SYMBOL_STROKE document pixels.
// A document pixel grows with the zoom, as an SVG drawing's does. The SVG frame fits the sheet's
// longer side to SHEET_MAX_PX of them.

import {
  GROUP_PIN,
  GROUP_SYMBOL,
  GROUP_WIRE,
  GROUP_BUS,
  KIND_LINE_LOOP,
  KIND_LINE_STRIP,
  KIND_POINTS,
  KIND_TRIANGLES,
  pickOnly,
  type DecodedSheet,
  type PrimitiveKey,
} from "./packed.js";
import { boundsOfVertices, type Bounds } from "./camera.js";
import { PROBES, PROBE_R, bestOf, type Selection } from "./selection.js";
import type { Members } from "./area.js";

// These mirror core/render/svg.go (sheetMaxPx, pinPickRPx, wirePickWidthPx, strokePx). Change them
// only alongside the Go constants.
export const SHEET_MAX_PX = 1600;
export const PIN_PICK_R = 6;
export const WIRE_PICK_WIDTH = 7;
export const SYMBOL_STROKE = 0.8;
// BUS_HALF_WIDTH is half the world width PackSheet gives a bus quad (core/render/pack.go,
// busWidthNm).
export const BUS_HALF_WIDTH = 150_000;

// GRID is how many cells the index lays along the sheet's longer side. A primitive spanning more
// than BIG_CELLS cells, such as a pour or a frame line, goes on a list tested on every click
// rather than into each cell.
const GRID = 256;
const BIG_CELLS = 256;
// A triangles primitive with more than CELLED_TRIANGLES triangles, such as a plane's pour, buckets its
// triangles by the same cells, so a pick tests only those near it (agni issue 2181).
const CELLED_TRIANGLES = 64;

// A Target is one keyed primitive the picker can return, with the selection it names and the slack
// its kind gets beyond its drawn shape, in world units. A filled target covers the inside of its
// outline. On a board a keyed loop is filled, as SVG fills a zone's polygon and a footprint's body
// rect, though the packer sends only the outline (a zone) or draws nothing (a pick area).
interface Target {
  primitive: number;
  sel: Selection;
  slack: number;
  bounds: Bounds;
  filled: boolean;
}

// PickCount counts the triangles a pick tests, for a test to hold a pick to the triangles near it
// (agni issue 2181).
export interface PickCount {
  triangles: number;
}

// PickIndex answers which keyed thing lies under a world point on one packed sheet.
export class PickIndex {
  private readonly targets: Target[] = [];
  private readonly cells = new Map<number, number[]>();
  private readonly big: number[] = [];
  // parts lists each part's targets, since an area holds a part only when all of them lie inside.
  private readonly parts = new Map<string, number[]>();
  // pins lists each pin's targets by "ref.pin", for padCentre to find a pin's lands.
  private readonly pins = new Map<string, number[]>();
  // triCells holds, for each primitive with more than CELLED_TRIANGLES triangles, its triangles'
  // first vertices by cell, built the first time a pick reaches it.
  private readonly triCells = new Map<number, TriCells>();
  private readonly cell: number;
  private readonly minX: number;
  private readonly minY: number;

  constructor(private readonly sheet: DecodedSheet) {
    const b = boundsOfVertices(sheet.vertices);
    const span = Math.max(1, b.maxX - b.minX, b.maxY - b.minY);
    this.cell = Math.max(1, span / GRID);
    this.minX = b.minX;
    this.minY = b.minY;
    const docPx = span / SHEET_MAX_PX;
    const board = sheet.sheetId === "board";
    for (const k of sheet.keys) {
      const p = sheet.primitives[k.primitive];
      if (!p) continue;
      const sel = selectionOf(k, board, p.kind, p.group);
      if (!sel) continue;
      const slack = board ? 0 : slackOf(p.group, p.kind, docPx);
      this.add({ primitive: k.primitive, sel, slack, bounds: this.primBounds(k.primitive), filled: board && p.kind === KIND_LINE_LOOP });
    }
  }

  // pick returns the Selection a click at world (x, y) names, or null when nothing keyed lies under
  // it or under any probe around it. perPx is the world size of one CSS pixel, which places the
  // probes. hidden holds the primitive groups the view hides, and a hidden group picks nothing, as a
  // hidden SVG layer picks nothing.
  //
  // depth gives a primitive's place in the draw order, for a view that draws out of pack order, such
  // as a board seen from below (strataDrawOrder). Without it the pack order is the draw order.
  //
  // count, when given, adds the triangles the pick tests.
  pick(x: number, y: number, perPx: number, hidden: ReadonlySet<number> = new Set(), depth?: Int32Array, count?: PickCount): Selection | null {
    return this.pickAmong([...this.near(x, y, PROBE_R * Math.SQRT2 * perPx)], x, y, perPx, hidden, depth, count);
  }

  // pinAt returns the pin pick would name at world (x, y), or null where pick names anything else or
  // nothing. It tests only pins, so the measuring tool's snap never walks a pour (agni issue 2181).
  // bestOf ranks a pin first, so a pin pick finds is the one pinAt finds.
  pinAt(x: number, y: number, perPx: number, hidden: ReadonlySet<number> = new Set(), depth?: Int32Array, count?: PickCount): Selection | null {
    const near = [...this.near(x, y, PROBE_R * Math.SQRT2 * perPx)].filter((i) => this.targets[i].sel.kind === "pin");
    return this.pickAmong(near, x, y, perPx, hidden, depth, count);
  }

  private pickAmong(near: number[], x: number, y: number, perPx: number, hidden: ReadonlySet<number>, depth: Int32Array | undefined, count: PickCount | undefined): Selection | null {
    const found: Selection[] = [];
    for (const [dx, dy] of PROBES) {
      // Screen Y runs down and world Y up, so a probe below the click is lower in the world.
      const px = x + dx * perPx, py = y - dy * perPx;
      const here: { sel: Selection; z: number }[] = [];
      for (const i of near) {
        const t = this.targets[i];
        if (hidden.has(this.sheet.primitives[t.primitive].group)) continue;
        const b = t.bounds;
        if (px < b.minX - t.slack || px > b.maxX + t.slack || py < b.minY - t.slack || py > b.maxY + t.slack) continue;
        if ((t.filled && this.inside(t.primitive, px, py)) || this.distance(t.primitive, px, py, t.slack, count) <= t.slack) here.push({ sel: t.sel, z: depth ? depth[t.primitive] : t.primitive });
      }
      // Under one probe the topmost comes first, as elementFromPoint answers. A sheet packs in
      // paint order, so a later primitive is drawn over an earlier one, and a front track beats a
      // back one and the pour under it (PackBoard).
      here.sort((a, b) => b.z - a.z);
      for (const h of here) found.push(h.sel);
    }
    // In probe order, so a tie between two of one kind goes to the nearer probe, as SVG's does.
    return bestOf(found);
  }

  // padCentre returns the world centre of the pin's land nearest world (x, y), for the measuring
  // tool's snap (agni issue 133), or null when the sheet draws no land for that pin. A land's centre
  // is the middle of its bounds, since the packer draws every land as a disk or a quad centred on its
  // pad. A pin with several lands, such as a thermal pad's, snaps to the one under the point.
  padCentre(sel: Selection, x: number, y: number, hidden: ReadonlySet<number> = new Set()): { x: number; y: number } | null {
    let best: { x: number; y: number } | null = null;
    let bestD = Infinity;
    for (const i of this.pins.get(`${sel.ref}.${sel.pin}`) ?? []) {
      const t = this.targets[i];
      if (hidden.has(this.sheet.primitives[t.primitive].group)) continue;
      const c = { x: (t.bounds.minX + t.bounds.maxX) / 2, y: (t.bounds.minY + t.bounds.maxY) / 2 };
      const d = Math.hypot(c.x - x, c.y - y);
      if (d < bestD) {
        best = c;
        bestD = d;
      }
    }
    return best;
  }

  // membersIn returns the area a Shift-drag over world rectangle r selects, by area.ts's membersIn
  // rules. A part counts when every shape keyed to it lies inside, and a pin of a part not wholly
  // inside counts on its own. A net counts when any one of its primitives lies inside, since each
  // board track and schematic wire packs as a primitive of its own. A shape counts by its bounds
  // with no stroke, as getBoundingClientRect measures an SVG element. A schematic pin also reaches
  // as far as SVG's pick circle, the element SVG keys it on. A shape in a hidden group lies
  // nowhere, as a display: none element measures as an empty rect.
  membersIn(r: Bounds, hidden: ReadonlySet<number> = new Set()): Members {
    const within = (i: number): boolean => {
      const t = this.targets[i];
      if (hidden.has(this.sheet.primitives[t.primitive].group)) return false;
      const reach = t.sel.kind === "pin" ? t.slack : 0;
      const b = t.bounds;
      return b.minX - reach >= r.minX && b.maxX + reach <= r.maxX && b.minY - reach >= r.minY && b.maxY + reach <= r.maxY;
    };
    const refs = new Set<string>();
    const pins: { ref: string; pin: string }[] = [];
    const wires = new Set<string>();
    const judged = new Set<string>();
    for (const i of this.overlapping(r)) {
      const sel = this.targets[i].sel;
      if (sel.kind === "component" && sel.ref && !judged.has(sel.ref)) {
        judged.add(sel.ref);
        if ((this.parts.get(sel.ref) ?? []).every(within)) refs.add(sel.ref);
      } else if (sel.kind === "pin" && sel.ref && sel.pin && within(i)) {
        pins.push({ ref: sel.ref, pin: sel.pin });
      } else if (sel.kind === "net" && sel.net && within(i)) {
        wires.add(sel.net);
      }
    }
    const loose = new Set(pins.filter((p) => !refs.has(p.ref)).map((p) => `${p.ref}.${p.pin}`));
    return { refs: [...refs].sort(), pins: [...loose].sort(), wires: [...wires].sort() };
  }

  private add(t: Target): void {
    const i = this.targets.length;
    this.targets.push(t);
    if (t.sel.kind === "component" && t.sel.ref) {
      const list = this.parts.get(t.sel.ref);
      if (list) list.push(i);
      else this.parts.set(t.sel.ref, [i]);
    }
    if (t.sel.kind === "pin") {
      const key = `${t.sel.ref}.${t.sel.pin}`;
      const list = this.pins.get(key);
      if (list) list.push(i);
      else this.pins.set(key, [i]);
    }
    const b = t.bounds;
    const x0 = this.cellX(b.minX - t.slack), x1 = this.cellX(b.maxX + t.slack);
    const y0 = this.cellY(b.minY - t.slack), y1 = this.cellY(b.maxY + t.slack);
    if ((x1 - x0 + 1) * (y1 - y0 + 1) > BIG_CELLS) {
      this.big.push(i);
      return;
    }
    for (let cx = x0; cx <= x1; cx++) {
      for (let cy = y0; cy <= y1; cy++) {
        const key = cx * 65536 + cy;
        const list = this.cells.get(key);
        if (list) list.push(i);
        else this.cells.set(key, [i]);
      }
    }
  }

  // near lists the targets whose cells lie within r of (x, y), each once, and every big target.
  private near(x: number, y: number, r: number): Set<number> {
    const out = new Set<number>(this.big);
    const x0 = this.cellX(x - r), x1 = this.cellX(x + r);
    const y0 = this.cellY(y - r), y1 = this.cellY(y + r);
    for (let cx = x0; cx <= x1; cx++) {
      for (let cy = y0; cy <= y1; cy++) {
        for (const i of this.cells.get(cx * 65536 + cy) ?? []) out.add(i);
      }
    }
    return out;
  }

  // overlapping lists the targets in the cells that rectangle r covers, each once, and every big
  // target.
  private overlapping(r: Bounds): Set<number> {
    const out = new Set<number>(this.big);
    const x0 = this.cellX(r.minX), x1 = this.cellX(r.maxX);
    const y0 = this.cellY(r.minY), y1 = this.cellY(r.maxY);
    for (let cx = x0; cx <= x1; cx++) {
      for (let cy = y0; cy <= y1; cy++) {
        for (const i of this.cells.get(cx * 65536 + cy) ?? []) out.add(i);
      }
    }
    return out;
  }

  // A world coordinate's cell, clamped to the grid, since a click can land past the sheet.
  private cellX(x: number): number {
    return Math.min(GRID, Math.max(0, Math.floor((x - this.minX) / this.cell)));
  }
  private cellY(y: number): number {
    return Math.min(GRID, Math.max(0, Math.floor((y - this.minY) / this.cell)));
  }

  private primBounds(i: number): Bounds {
    const p = this.sheet.primitives[i];
    const v = this.sheet.vertices;
    return boundsOfVertices(v.subarray(p.firstVertex * 2, (p.firstVertex + p.count) * 2));
  }

  // inside reports whether (x, y) lies inside a loop primitive's polygon, by the even-odd rule.
  private inside(i: number, x: number, y: number): boolean {
    const p = this.sheet.primitives[i];
    const v = this.sheet.vertices;
    let in_ = false;
    for (let j = 0, k = p.count - 1; j < p.count; k = j++) {
      const xj = v[(p.firstVertex + j) * 2], yj = v[(p.firstVertex + j) * 2 + 1];
      const xk = v[(p.firstVertex + k) * 2], yk = v[(p.firstVertex + k) * 2 + 1];
      if (yj > y !== yk > y && x < ((xk - xj) * (y - yj)) / (yk - yj) + xj) in_ = !in_;
    }
    return in_;
  }

  // distance is how far (x, y) lies from a primitive's drawn shape: 0 inside a filled one, and the
  // distance to the nearest point, segment or triangle edge otherwise.
  // slack is as far as the caller looks. A primitive whose triangles sit in cells answers Infinity when
  // none lies within slack of the point.
  private distance(i: number, x: number, y: number, slack = 0, count?: PickCount): number {
    const p = this.sheet.primitives[i];
    const v = this.sheet.vertices;
    const at = (j: number): [number, number] => [v[(p.firstVertex + j) * 2], v[(p.firstVertex + j) * 2 + 1]];
    let best = Infinity;
    switch (p.kind) {
      case KIND_POINTS:
        for (let j = 0; j < p.count; j++) {
          const [px, py] = at(j);
          best = Math.min(best, Math.hypot(x - px, y - py));
        }
        return best;
      case KIND_LINE_STRIP:
      case KIND_LINE_LOOP: {
        const n = p.kind === KIND_LINE_LOOP ? p.count : p.count - 1;
        if (p.count === 1) return Math.hypot(x - at(0)[0], y - at(0)[1]);
        for (let j = 0; j < n; j++) best = Math.min(best, segmentDistance(x, y, at(j), at((j + 1) % p.count)));
        return best;
      }
      case KIND_TRIANGLES: {
        const n = Math.floor(p.count / 3);
        if (n > CELLED_TRIANGLES) return this.celledDistance(i, x, y, slack, count);
        if (count) count.triangles += n;
        for (let j = 0; j + 2 < p.count; j += 3) {
          const a = at(j), b = at(j + 1), c = at(j + 2);
          if (inTriangle(x, y, a, b, c)) return 0;
          best = Math.min(best, segmentDistance(x, y, a, b), segmentDistance(x, y, b, c), segmentDistance(x, y, c, a));
        }
        return best;
      }
      default:
        return Infinity;
    }
  }

  // celledDistance is distance for a primitive with many triangles. It tests only the triangles in
  // the cells within slack of the point, since no other triangle can lie within slack of it.
  private celledDistance(i: number, x: number, y: number, slack: number, count?: PickCount): number {
    const tc = this.triCellsOf(i);
    const v = this.sheet.vertices;
    const base = this.sheet.primitives[i].firstVertex;
    let best = Infinity;
    const test = (j: number): boolean => {
      if (count) count.triangles++;
      const o = (base + j) * 2;
      const a: [number, number] = [v[o], v[o + 1]], b: [number, number] = [v[o + 2], v[o + 3]], c: [number, number] = [v[o + 4], v[o + 5]];
      if (inTriangle(x, y, a, b, c)) return true;
      best = Math.min(best, segmentDistance(x, y, a, b), segmentDistance(x, y, b, c), segmentDistance(x, y, c, a));
      return false;
    };
    for (const j of tc.wide) if (test(j)) return 0;
    const x0 = this.cellX(x - slack), x1 = this.cellX(x + slack);
    const y0 = this.cellY(y - slack), y1 = this.cellY(y + slack);
    for (let cx = x0; cx <= x1; cx++) {
      for (let cy = y0; cy <= y1; cy++) {
        for (const j of tc.cells.get(cx * 65536 + cy) ?? []) if (test(j)) return 0;
      }
    }
    return best;
  }

  // triCellsOf buckets a primitive's triangles by the cells their bounds cover. A triangle spanning
  // more than BIG_CELLS cells, such as a long sliver, goes on a list tested on every pick.
  private triCellsOf(i: number): TriCells {
    const have = this.triCells.get(i);
    if (have) return have;
    const p = this.sheet.primitives[i];
    const v = this.sheet.vertices;
    const tc: TriCells = { cells: new Map(), wide: [] };
    for (let j = 0; j + 2 < p.count; j += 3) {
      const o = (p.firstVertex + j) * 2;
      const x0 = this.cellX(Math.min(v[o], v[o + 2], v[o + 4])), x1 = this.cellX(Math.max(v[o], v[o + 2], v[o + 4]));
      const y0 = this.cellY(Math.min(v[o + 1], v[o + 3], v[o + 5])), y1 = this.cellY(Math.max(v[o + 1], v[o + 3], v[o + 5]));
      if ((x1 - x0 + 1) * (y1 - y0 + 1) > BIG_CELLS) {
        tc.wide.push(j);
        continue;
      }
      for (let cx = x0; cx <= x1; cx++) {
        for (let cy = y0; cy <= y1; cy++) {
          const key = cx * 65536 + cy;
          const list = tc.cells.get(key);
          if (list) list.push(j);
          else tc.cells.set(key, [j]);
        }
      }
    }
    this.triCells.set(i, tc);
    return tc;
  }
}

// TriCells is one primitive's triangles by cell, each named by its first vertex within the primitive.
interface TriCells {
  cells: Map<number, number[]>;
  wide: number[];
}

// drawnOnPacked lists the parts and nets a packed sheet draws, as svgview.ts's drawnOnSheet reads
// them off an SVG sheet. A key counts when a click on it would name a part or a net, so a board's
// silkscreen and fab outlines add nothing, as their unkeyed SVG elements add nothing.
export function drawnOnPacked(sheet: DecodedSheet): { refs: string[]; nets: string[] } {
  const board = sheet.sheetId === "board";
  const refs = new Set<string>();
  const nets = new Set<string>();
  for (const k of sheet.keys) {
    const p = sheet.primitives[k.primitive];
    if (!p) continue;
    const sel = selectionOf(k, board, p.kind, p.group);
    if (sel?.kind === "component" && sel.ref) refs.add(sel.ref);
    if (sel?.kind === "net" && sel.net) nets.add(sel.net);
  }
  return { refs: [...refs], nets: [...nets] };
}

// selectionOf reads a key as the Selection a click on it names, or null for a primitive a click
// passes through. It reads the key as selection.ts's selectionFromElement reads an SVG element.
// On a board a part picks from its pick area and from a pad with no number. Its silkscreen and fab
// outlines name it and still pass a click through, as BoardSVG's do (agni issue 1347).
function selectionOf(k: PrimitiveKey, board: boolean, kind: number, group: number): Selection | null {
  if (k.refDes !== "" && k.pin !== "") return { kind: "pin", ref: k.refDes, pin: k.pin };
  if (k.busId !== "") return { kind: "bus", busId: k.busId };
  if (k.refDes !== "") return board && kind !== KIND_TRIANGLES && !pickOnly(group) ? null : { kind: "component", ref: k.refDes };
  if (k.net !== "" || k.netId !== "") return { kind: "net", net: k.net, netId: k.netId };
  return null;
}

// slackOf is the extra reach a schematic primitive gets past its drawn shape, SVG's pick target
// for its kind, in world units.
function slackOf(group: number, kind: number, docPx: number): number {
  if (group === GROUP_PIN || kind === KIND_POINTS) return PIN_PICK_R * docPx;
  if (group === GROUP_WIRE) return (WIRE_PICK_WIDTH / 2) * docPx;
  if (group === GROUP_SYMBOL) return (SYMBOL_STROKE / 2) * docPx;
  // SVG gives a bus the wire's invisible pick stroke about its centre line, and a bus packs as a quad
  // already half a bus wide, so its slack is what the stroke reaches past the quad (agni issue 1435).
  if (group === GROUP_BUS) return Math.max(0, (WIRE_PICK_WIDTH / 2) * docPx - BUS_HALF_WIDTH);
  return 0;
}

function segmentDistance(x: number, y: number, [ax, ay]: [number, number], [bx, by]: [number, number]): number {
  const dx = bx - ax, dy = by - ay;
  const len2 = dx * dx + dy * dy;
  const t = len2 === 0 ? 0 : Math.max(0, Math.min(1, ((x - ax) * dx + (y - ay) * dy) / len2));
  return Math.hypot(x - (ax + t * dx), y - (ay + t * dy));
}

function inTriangle(x: number, y: number, [ax, ay]: [number, number], [bx, by]: [number, number], [cx, cy]: [number, number]): boolean {
  const d1 = (x - bx) * (ay - by) - (ax - bx) * (y - by);
  const d2 = (x - cx) * (by - cy) - (bx - cx) * (y - cy);
  const d3 = (x - ax) * (cy - ay) - (cx - ax) * (y - ay);
  const neg = d1 < 0 || d2 < 0 || d3 < 0;
  const pos = d1 > 0 || d2 > 0 || d3 > 0;
  return !(neg && pos);
}
