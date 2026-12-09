// The measuring tool's reading of the copper under the cursor (agni issue 2027). The viewer asks for a
// board's features once, when Measure turns on (GetBoardFeatures), and everything here runs in the
// page as the cursor moves. A point snaps to a pad's or a via's centre, or to the nearest point on a
// track's or an arc's centreline. A pour has no centre, so a point on one stays where it is. The
// readout gives a track's width and length, an arc's radius, a pad's size and drill, a via's drill,
// pads, annular ring and span, a slot's width and length in place of a drill (agni issue 2084), a pour's area, and each feature's distance from its copper edge to
// the board outline.
//
// Everything is in the board's millimetres, as the measuring tool reads them (measure.ts).

import type { MoveCount } from "./measurestats.js";
import type { GetBoardFeaturesResponse } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { BoardFeature_Kind, type BoardFeature } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { formatLength, type BoardPoint, type LengthUnit } from "./measure.js";

export type FeatureKind = "track" | "arc" | "pad" | "via" | "pour" | "courtyard";

// Feature is one copper feature in millimetres.
export interface Feature {
  kind: FeatureKind;
  layer: string;
  net: string;
  ref: string;
  pin: string;
  // a is a track's or an arc's start, and a pad's or a via's centre. b is the end, and c an arc's centre.
  a: BoardPoint;
  b: BoardPoint;
  c: BoardPoint;
  width: number;
  radius: number;
  length: number;
  sizeX: number;
  sizeY: number;
  rotationDeg: number;
  shape: string;
  // cornerRadius is a roundrect pad's corner radius, 0 for square corners (agni issue 2105).
  cornerRadius: number;
  // outline is a chamfered pad's land on the board, empty when its shape and size describe it.
  outline: BoardPoint[];
  drill: number;
  // slotLength is a slotted hole's length end to end, and 0 for a round hole. drill keeps its width.
  slotLength: number;
  lands: { layer: string; size: number }[];
  from: string;
  to: string;
  area: number;
  // rings are a pour's outline, then its holes.
  rings: BoardPoint[][];
  // paths are a courtyard's lines, a closed one ending on its first point (agni issue 2177).
  paths: BoardPoint[][];
  box: { minX: number; minY: number; maxX: number; maxY: number };
}

// FeatureSet is a board's features and its outline, in millimetres.
export interface FeatureSet {
  features: Feature[];
  outline: BoardPoint[][];
}

// featureOnShow says a feature sits on a board row the reader shows, for a measuring tool to read only
// the copper on show. A pour also needs the Pours row, which hides every pour at once.
export function featureOnShow(f: Feature, rowShown: (row: string) => boolean): boolean {
  return rowShown(f.layer) && (f.kind !== "pour" || rowShown("Pours"));
}

const KINDS: Record<number, FeatureKind> = {
  [BoardFeature_Kind.TRACK]: "track",
  [BoardFeature_Kind.ARC]: "arc",
  [BoardFeature_Kind.PAD]: "pad",
  [BoardFeature_Kind.VIA]: "via",
  [BoardFeature_Kind.POUR]: "pour",
  [BoardFeature_Kind.COURTYARD]: "courtyard",
};

// featureSet turns a GetBoardFeatures answer into millimetres.
export function featureSet(resp: Pick<GetBoardFeaturesResponse, "features" | "outline" | "unitsPerMm">): FeatureSet {
  const per = resp.unitsPerMm || 1;
  const pt = (x: bigint | number, y: bigint | number): BoardPoint => ({ x: Number(x) / per, y: Number(y) / per });
  const features: Feature[] = [];
  for (const f of resp.features) {
    const kind = KINDS[f.kind];
    if (!kind) continue;
    features.push(withBox({
      kind,
      layer: f.layer,
      net: f.net,
      ref: f.refDes,
      pin: f.pin,
      a: pt(f.ax, f.ay),
      b: pt(f.bx, f.by),
      c: pt(f.cx, f.cy),
      width: Number(f.width) / per,
      radius: f.radius / per,
      length: f.length / per,
      sizeX: Number(f.sizeX) / per,
      sizeY: Number(f.sizeY) / per,
      rotationDeg: f.rotationDeg,
      shape: f.shape,
      cornerRadius: Number(f.cornerRadius) / per,
      outline: f.outline.map((q) => pt(q.x, q.y)),
      drill: Number(f.drill) / per,
      slotLength: Number(f.drillSlot?.length ?? 0) / per,
      lands: f.lands.map((l) => ({ layer: l.layer, size: Number(l.size) / per })),
      from: f.fromLayer,
      to: f.toLayer,
      area: f.area / (per * per),
      rings: ringsOf(f, pt),
      paths: f.paths.map((l) => l.points.map((q) => pt(q.x, q.y))),
      box: { minX: 0, minY: 0, maxX: 0, maxY: 0 },
    }));
  }
  return { features, outline: resp.outline.map((l) => l.points.map((p: { x: bigint; y: bigint }) => pt(p.x, p.y))) };
}

function ringsOf(f: BoardFeature, pt: (x: bigint | number, y: bigint | number) => BoardPoint): BoardPoint[][] {
  if (!f.pour?.outline) return [];
  return [f.pour.outline, ...f.pour.holes].map((r) => r.points.map((p) => pt(p.x, p.y)));
}

// withBox works out a feature's bounding box, grown by half its width or its pad's reach.
function withBox(f: Feature): Feature {
  const pts: BoardPoint[] =
    f.kind === "courtyard" ? f.paths.flat() : f.kind === "pour" ? (f.rings[0] ?? []) : f.kind === "arc" ? [f.a, f.b, { x: f.c.x - f.radius, y: f.c.y - f.radius }, { x: f.c.x + f.radius, y: f.c.y + f.radius }] : f.kind === "track" ? [f.a, f.b] : [f.a];
  const reach = f.kind === "track" || f.kind === "arc" ? f.width / 2 : f.kind === "pour" || f.kind === "courtyard" ? 0 : Math.hypot(f.sizeX, f.sizeY) / 2;
  const xs = pts.map((p) => p.x);
  const ys = pts.map((p) => p.y);
  f.box = { minX: Math.min(...xs) - reach, minY: Math.min(...ys) - reach, maxX: Math.max(...xs) + reach, maxY: Math.max(...ys) + reach };
  return f;
}

// FeatureHit is the feature under a point: where the point snaps to, whether that is a centre, and
// how far the point lay from the feature's copper, 0 inside it.
export interface FeatureHit {
  feature: Feature;
  at: BoardPoint;
  centre: boolean;
  distance: number;
}

// featureAt finds the feature under p, within tol millimetres of its copper, among the features shown
// says the reader shows. The nearest copper wins. Where the cursor is on two at once, a pad or a via
// wins over the track under it, and a track or an arc over the pour it crosses, as a reader aims at
// the smaller thing.
export function featureAt(set: FeatureSet, p: BoardPoint, tol: number, shown: (f: Feature) => boolean = () => true): FeatureHit | null {
  return featuresAt(set, p, tol, shown)[0] ?? null;
}

// featuresAt lists every copper feature under p in featureAt's order, so a reader can pick another
// where a via sits on a pour or a pad on a track (agni issue 2176). A courtyard is no copper, so it
// never takes a point.
// count, when given, adds the features the call hit-tests and the pour edges their tests walk, for
// Measure's console line (agni issue 2181).
export function featuresAt(set: FeatureSet, p: BoardPoint, tol: number, shown: (f: Feature) => boolean = () => true, count?: MoveCount): FeatureHit[] {
  const hits: { hit: FeatureHit; rank: number }[] = [];
  for (const f of set.features) {
    if (f.kind === "courtyard") continue;
    if (p.x < f.box.minX - tol || p.x > f.box.maxX + tol || p.y < f.box.minY - tol || p.y > f.box.maxY + tol) continue;
    if (!shown(f)) continue;
    if (count) count.tested++;
    const hit = hitOf(f, p, count);
    if (!hit || hit.distance > tol) continue;
    // The nearest first, and at one distance pads and vias, then tracks and arcs, then pours.
    hits.push({ hit, rank: hit.distance * 10 + (f.kind === "pad" || f.kind === "via" ? 0 : f.kind === "pour" ? 2 : 1) * 1e-9 });
  }
  return hits.sort((a, b) => a.rank - b.rank).map((h) => h.hit);
}

function hitOf(f: Feature, p: BoardPoint, count?: MoveCount): FeatureHit | null {
  switch (f.kind) {
    case "track": {
      const q = nearestOnSegment(p, f.a, f.b);
      return { feature: f, at: q, centre: false, distance: Math.max(0, dist(p, q) - f.width / 2) };
    }
    case "arc": {
      const q = nearestOnArc(p, f);
      return { feature: f, at: q, centre: false, distance: Math.max(0, dist(p, q) - f.width / 2) };
    }
    case "via":
      return { feature: f, at: f.a, centre: true, distance: Math.max(0, dist(p, f.a) - f.sizeX / 2) };
    case "pad":
      return { feature: f, at: f.a, centre: true, distance: padDistance(f, p) };
    case "pour":
      return pointInRings(p, f.rings, count) ? { feature: f, at: p, centre: false, distance: 0 } : null;
    case "courtyard":
      return null;
  }
}

// describeFeature is the readout's line for a feature, in the unit asked for, with its copper edge's
// distance to the board outline when the board has one.
//
// The edge distance is measured once per feature and outline, since it does not depend on the cursor
// (agni issue 2289). count, when given, adds the board-edge segments a measure tests.
export function describeFeature(f: Feature, unit: LengthUnit, outline: BoardPoint[][] = [], count?: { segments: number }): string {
  const L = (mm: number) => formatLength(mm, unit);
  const where = [f.layer, f.net].filter(Boolean).join(" · ");
  let what: string;
  switch (f.kind) {
    case "track":
      what = `track ${L(f.width)} wide, ${L(f.length)} long`;
      break;
    case "arc":
      what = `arc ${L(f.width)} wide, radius ${L(f.radius)}, ${L(f.length)} long`;
      break;
    case "pad": {
      const size = f.shape === "circle" ? `⌀ ${L(f.sizeX)}` : `${L(f.sizeX)} × ${L(f.sizeY)}`;
      const drill = f.drill > 0 ? `, ${holeText(f, L)}, ring ${L((Math.min(f.sizeX, f.sizeY) - f.drill) / 2)}` : "";
      what = `pad ${f.ref}.${f.pin} ${size} ${f.shape}${drill}`;
      break;
    }
    case "via": {
      const lands = f.lands.map((l) => `${l.layer} ${L(l.size)}`).join(", ");
      const ring = f.lands.length ? Math.min(...f.lands.map((l) => l.size)) : f.sizeX;
      const span = f.from && f.to ? `, ${f.from} to ${f.to}` : "";
      what = `via ${holeText(f, L)}, pads ${lands || L(f.sizeX)}, ring ${L((ring - f.drill) / 2)}${span}`;
      break;
    }
    case "pour":
      what = `pour ${unit === "mil" ? `${(f.area * (1000 / 25.4) ** 2).toFixed(0)} mil²` : `${f.area.toFixed(3)} mm²`}`;
      break;
    case "courtyard":
      what = `courtyard ${f.ref}`;
      break;
  }
  const edge = outline.length ? edgeDistanceOnce(f, outline, count) : null;
  return [what, where, edge === null ? "" : `${L(edge)} to the board edge`].filter(Boolean).join(" · ");
}

// holeText names a pad's or a via's hole: "drill" and its diameter, or "slot" and its width by its
// length. A ring reads off the width either way, the narrow side the drill bit cuts.
function holeText(f: Feature, L: (mm: number) => string): string {
  return f.slotLength > 0 ? `slot ${L(f.drill)} × ${L(f.slotLength)}` : `drill ${L(f.drill)}`;
}

// FeatureFacts is a feature's numbers in millimetres, as the readout writes them in
// data-measure-feature for a spec or an exercise to read.
export function featureFacts(f: Feature): Record<string, string | number> {
  const facts: Record<string, string | number> = { kind: f.kind, layer: f.layer, net: f.net };
  if (f.kind === "track" || f.kind === "arc") Object.assign(facts, { width: f.width, length: f.length });
  if (f.kind === "arc") facts.radius = f.radius;
  if (f.kind === "pad") Object.assign(facts, { ref: f.ref, pin: f.pin, sizeX: f.sizeX, sizeY: f.sizeY, drill: f.drill });
  if (f.kind === "via") Object.assign(facts, { drill: f.drill, from: f.from, to: f.to, lands: f.lands.length });
  if ((f.kind === "pad" || f.kind === "via") && f.slotLength > 0) facts.slotLength = f.slotLength;
  if (f.kind === "pour") facts.area = f.area;
  if (f.kind === "courtyard") facts.ref = f.ref;
  return facts;
}

// edgeDistance is the distance from a feature's copper edge to the nearest board outline segment,
// or null for a board with no outline. It reads the outline through an index of its segments, kept
// per outline, so a pour's ring of thousands of points tests only the segments near it (agni issue
// 2289).
//
// count, when given, adds the segment pairs the call tests.
export function edgeDistance(f: Feature, outline: BoardPoint[][], count?: { segments: number }): number | null {
  const edge = outlineIndex(outline);
  if (!edge) return null;
  const segs: Seg[] = [];
  const path = (pts: BoardPoint[], closedRing: boolean) => {
    if (pts.length === 1) segs.push([pts[0], pts[0]]);
    for (let i = 1; i < pts.length; i++) segs.push([pts[i - 1], pts[i]]);
    if (closedRing && pts.length > 2) segs.push([pts[pts.length - 1], pts[0]]);
  };
  let round = 0;
  switch (f.kind) {
    case "track":
      path([f.a, f.b], false);
      round = f.width / 2;
      break;
    case "arc":
      // The arc as short chords, close enough for a clearance read to the micrometre on any board arc.
      path(arcPoints(f, ARC_CHORDS), false);
      round = f.width / 2;
      break;
    case "via":
      path([f.a], false);
      round = f.sizeX / 2;
      break;
    case "pad": {
      // A pad is its core, grown by its rounding: a chamfered outline grown by none, or a rectangle
      // shrunk by the radius on every side and grown back round.
      const pc = padCore(f);
      path(pc.core, true);
      round = pc.round;
      break;
    }
    case "pour":
      path(f.rings[0] ?? [], true);
      break;
    case "courtyard":
      for (const p of f.paths) path(p, false);
      break;
  }
  if (segs.length === 0) return Infinity;
  return Math.max(0, gapToIndex(segs, edge, count) - round);
}

const edgeDistances = new WeakMap<Feature, { outline: BoardPoint[][]; d: number | null }>();

// edgeDistanceOnce is edgeDistance, kept per feature for the outline it was measured against.
function edgeDistanceOnce(f: Feature, outline: BoardPoint[][], count?: { segments: number }): number | null {
  const kept = edgeDistances.get(f);
  if (kept && kept.outline === outline) return kept.d;
  const d = edgeDistance(f, outline, count);
  edgeDistances.set(f, { outline, d });
  return d;
}

type Seg = [BoardPoint, BoardPoint];

// SegIndex buckets segments by the grid cells their boxes cover, for the segments near a box and the
// nearest segment to a point.
class SegIndex {
  private readonly cells = new Map<number, number[]>();
  private readonly cell: number;
  private readonly minX: number;
  private readonly minY: number;
  private readonly maxX: number;
  private readonly maxY: number;
  private readonly nx: number;
  private readonly ny: number;
  private seen: Uint32Array;
  private stamp = 0;

  constructor(readonly segs: Seg[]) {
    let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    for (const [a, b] of segs) {
      minX = Math.min(minX, a.x, b.x);
      minY = Math.min(minY, a.y, b.y);
      maxX = Math.max(maxX, a.x, b.x);
      maxY = Math.max(maxY, a.y, b.y);
    }
    const span = Math.max(maxX - minX, maxY - minY, 1e-9);
    // About one segment a cell along a ring's length.
    this.cell = span / Math.max(1, Math.ceil(Math.sqrt(segs.length) * 2));
    this.minX = minX;
    this.minY = minY;
    this.maxX = maxX;
    this.maxY = maxY;
    this.nx = Math.floor((maxX - minX) / this.cell) + 1;
    this.ny = Math.floor((maxY - minY) / this.cell) + 1;
    this.seen = new Uint32Array(segs.length);
    segs.forEach(([a, b], i) => {
      for (let cx = this.cx(Math.min(a.x, b.x)); cx <= this.cx(Math.max(a.x, b.x)); cx++)
        for (let cy = this.cy(Math.min(a.y, b.y)); cy <= this.cy(Math.max(a.y, b.y)); cy++) {
          const k = cx * 1_000_003 + cy;
          const list = this.cells.get(k);
          if (list) list.push(i);
          else this.cells.set(k, [i]);
        }
    });
  }

  private cx(x: number): number {
    return Math.min(this.nx - 1, Math.max(0, Math.floor((x - this.minX) / this.cell)));
  }
  private cy(y: number): number {
    return Math.min(this.ny - 1, Math.max(0, Math.floor((y - this.minY) / this.cell)));
  }

  // eachIn calls f once for each segment in the cells x0..x1, y0..y1, and stops when f returns true.
  private eachIn(x0: number, x1: number, y0: number, y1: number, f: (i: number) => boolean | void): boolean {
    for (let cx = x0; cx <= x1; cx++)
      for (let cy = y0; cy <= y1; cy++)
        for (const i of this.cells.get(cx * 1_000_003 + cy) ?? []) {
          if (this.seen[i] === this.stamp) continue;
          this.seen[i] = this.stamp;
          if (f(i)) return true;
        }
    return false;
  }

  private nextStamp(): void {
    if (++this.stamp === 0xffffffff) {
      this.seen.fill(0);
      this.stamp = 1;
    }
  }

  // crosses says a segment of the index properly crosses a to b.
  crosses(a: BoardPoint, b: BoardPoint, count?: { segments: number }): boolean {
    this.nextStamp();
    return this.eachIn(this.cx(Math.min(a.x, b.x)), this.cx(Math.max(a.x, b.x)), this.cy(Math.min(a.y, b.y)), this.cy(Math.max(a.y, b.y)), (i) => {
      if (count) count.segments++;
      const [c, d] = this.segs[i];
      return segmentsCross(a, b, c, d);
    });
  }

  // nearest is the distance from p to the nearest segment, or limit when no segment lies nearer than
  // limit. It searches rings of cells outward from p's cell and stops once no cell left can hold a
  // segment nearer than both.
  nearest(p: BoardPoint, limit = Infinity, count?: { segments: number }): number {
    // No segment lies nearer than the index's own box.
    if (Math.hypot(Math.max(this.minX - p.x, 0, p.x - this.maxX), Math.max(this.minY - p.y, 0, p.y - this.maxY)) >= limit) return limit;
    this.nextStamp();
    const x = this.cx(p.x), y = this.cy(p.y);
    let best = limit;
    const test = (i: number) => {
      if (count) count.segments++;
      const [c, d] = this.segs[i];
      best = Math.min(best, dist(p, nearestOnSegment(p, c, d)));
    };
    const reach = Math.max(this.nx, this.ny);
    for (let r = 0; r <= reach; r++) {
      if (r === 0) this.eachIn(x, x, y, y, test);
      else {
        this.eachIn(x - r, x + r, y - r, y - r, test);
        this.eachIn(x - r, x + r, y + r, y + r, test);
        this.eachIn(x - r, x - r, y - r + 1, y + r - 1, test);
        this.eachIn(x + r, x + r, y - r + 1, y + r - 1, test);
      }
      // Every cell not yet searched lies at least r cells from p's cell, so at least r cells' width
      // from p, wherever p lies in or beyond its cell.
      if (best <= r * this.cell) break;
    }
    return best;
  }
}

// gapToIndex is the least distance between any of segs and any segment of the index, 0 where two
// cross. For two segments that do not cross, it is the least distance from an end of one to the
// other, so it takes every end of segs against the index, and every end of the index against segs.
//
// Each search stops at the least distance found so far, so a sample of ends goes first to find a
// near one early.
function gapToIndex(segs: Seg[], edge: SegIndex, count?: { segments: number }): number {
  for (const [a, b] of segs) if (a !== b && edge.crosses(a, b, count)) return 0;
  const own = new SegIndex(segs);
  let d = Infinity;
  const step = (n: number) => Math.max(1, Math.floor(n / 32));
  for (let i = 0; i < segs.length; i += step(segs.length)) d = edge.nearest(segs[i][0], d, count);
  for (let i = 0; i < edge.segs.length; i += step(edge.segs.length)) d = own.nearest(edge.segs[i][0], d, count);
  // A ring's neighbouring segments share an end, so each point is searched once.
  for (const p of ends(segs)) d = edge.nearest(p, d, count);
  for (const p of ends(edge.segs)) d = own.nearest(p, d, count);
  return d;
}

function ends(segs: Seg[]): Set<BoardPoint> {
  const out = new Set<BoardPoint>();
  for (const [a, b] of segs) out.add(a).add(b);
  return out;
}

const outlineIndexes = new WeakMap<BoardPoint[][], SegIndex | null>();

// outlineIndex is the index of a board outline's segments, built once per outline, or null for an
// outline with none.
function outlineIndex(outline: BoardPoint[][]): SegIndex | null {
  if (outlineIndexes.has(outline)) return outlineIndexes.get(outline)!;
  const segs: Seg[] = [];
  for (const path of outline) for (let i = 1; i < path.length; i++) segs.push([path[i - 1], path[i]]);
  const idx = segs.length ? new SegIndex(segs) : null;
  outlineIndexes.set(outline, idx);
  return idx;
}

// Outline is a feature as a gap reads it: lines, the regions they enclose, and a rounding. The feature
// is every point within round of its lines or inside one of its regions. A track is its centreline
// with half its width as the rounding, a via a point with its radius, a pad its core polygon and its
// corner rounding, a pour its rings, and a courtyard its lines (agni issues 2176, 2177).
//
// internal/geomath/gap.go builds the same outlines in Go for board.part_distance, and
// testdata/featuregap.json holds cases both sides must agree on.
export interface Outline {
  // paths are polylines. A closed ring repeats its first point last, and a path of one point is a dot.
  paths: BoardPoint[][];
  // regions are areas, each its outer ring and then its holes.
  regions: BoardPoint[][][];
  round: number;
}

// ARC_CHORDS is how many chords an arc becomes, as edgeDistance cuts one.
const ARC_CHORDS = 32;

export function outlineOf(f: Feature): Outline {
  switch (f.kind) {
    case "track":
      return { paths: [[f.a, f.b]], regions: [], round: f.width / 2 };
    case "arc":
      return { paths: [arcPoints(f, ARC_CHORDS)], regions: [], round: f.width / 2 };
    case "via":
      return { paths: [[f.a]], regions: [], round: f.sizeX / 2 };
    case "pad": {
      const { core, round } = padCore(f);
      return { paths: [closed(core)], regions: [[core]], round };
    }
    case "pour":
      return { paths: f.rings.map(closed), regions: [f.rings], round: 0 };
    case "courtyard":
      return courtyardOutline(f.paths);
  }
}

// courtyardOutline is a courtyard's lines, with a region for each closed ring among them. A courtyard
// drawn as loose lines encloses the convex hull of its points instead.
function courtyardOutline(paths: BoardPoint[][]): Outline {
  const o: Outline = { paths: paths.filter((p) => p.length > 0), regions: [], round: 0 };
  for (const p of o.paths) if (p.length > 3 && samePoint(p[0], p[p.length - 1])) o.regions.push([p.slice(0, -1)]);
  if (o.regions.length === 0) {
    const h = hull(o.paths.flat());
    if (h.length >= 3) o.regions.push([h]);
  }
  return o;
}

// mergeOutlines joins outlines into one, as a part's courtyard drawn on two layers.
export function mergeOutlines(os: Outline[]): Outline {
  return { paths: os.flatMap((o) => o.paths), regions: os.flatMap((o) => o.regions), round: Math.max(0, ...os.map((o) => o.round)) };
}

// gapBetween is the distance between two outlines' edges, and 0 where they touch or overlap. It
// reads both through segment indexes, as edgeDistance does, so two planes of 100k points each
// measure in well under a second (agni issue 2289).
//
// count, when given, adds the segment pairs the call tests.
export function gapBetween(a: Outline, b: Outline, count?: { segments: number }): number {
  const sa = pathSegs(a.paths), sb = pathSegs(b.paths);
  if (sa.length === 0 || sb.length === 0) return Infinity;
  if (holds(a, sb, count) || holds(b, sa, count)) return 0;
  return Math.max(0, gapToIndex(sa, new SegIndex(sb), count) - a.round - b.round);
}

const featureGaps = new WeakMap<Feature, WeakMap<Feature, number>>();

// featureGap is the edge-to-edge clearance between two features' copper, or their courtyards'
// lines, in millimetres. It is kept per pair, since the measuring tool asks again on every redraw,
// and a pan redraws on every frame.
export function featureGap(a: Feature, b: Feature, count?: { segments: number }): number {
  const kept = featureGaps.get(a)?.get(b) ?? featureGaps.get(b)?.get(a);
  if (kept !== undefined) return kept;
  const d = gapBetween(outlineOf(a), outlineOf(b), count);
  if (!featureGaps.has(a)) featureGaps.set(a, new WeakMap());
  featureGaps.get(a)!.set(b, d);
  return d;
}

function pathSegs(paths: BoardPoint[][]): Seg[] {
  const segs: Seg[] = [];
  for (const path of paths) eachSeg(path, (p, q) => segs.push([p, q]));
  return segs;
}

// holds says one of b's segments lies at least partly inside one of a's regions. A path of b that
// crosses no ring of a region lies wholly inside it or wholly outside, so its first point says which.
// Where it does cross, part of it lies inside.
function holds(a: Outline, sb: Seg[], count?: { segments: number }): boolean {
  return a.regions.some((reg) => {
    const edge = new SegIndex(reg.flatMap((ring) => ring.map((p, i): Seg => [p, ring[(i + 1) % ring.length]])));
    return sb.some(([p, q], i) => (i === 0 || sb[i - 1][1] !== p ? pointInRings(p, reg) : false) || (p !== q && edge.crosses(p, q, count)));
  });
}

function eachSeg(path: BoardPoint[], f: (p: BoardPoint, q: BoardPoint) => void): void {
  if (path.length === 1) f(path[0], path[0]);
  for (let i = 1; i < path.length; i++) f(path[i - 1], path[i]);
}

function samePoint(a: BoardPoint, b: BoardPoint): boolean {
  return a.x === b.x && a.y === b.y;
}

function closed(ring: BoardPoint[]): BoardPoint[] {
  return ring.length < 2 || samePoint(ring[0], ring[ring.length - 1]) ? ring : [...ring, ring[0]];
}

// hull is the convex hull of pts, counter-clockwise, by the monotone chain.
export function hull(pts: BoardPoint[]): BoardPoint[] {
  if (pts.length < 3) return [];
  const p = [...pts].sort((a, b) => a.x - b.x || a.y - b.y);
  const cross = (o: BoardPoint, a: BoardPoint, b: BoardPoint) => (a.x - o.x) * (b.y - o.y) - (a.y - o.y) * (b.x - o.x);
  const h: BoardPoint[] = [];
  for (const q of p) {
    while (h.length >= 2 && cross(h[h.length - 2], h[h.length - 1], q) <= 0) h.pop();
    h.push(q);
  }
  const lower = h.length + 1;
  for (let i = p.length - 2; i >= 0; i--) {
    while (h.length >= lower && cross(h[h.length - 2], h[h.length - 1], p[i]) <= 0) h.pop();
    h.push(p[i]);
  }
  h.pop();
  return h;
}

function dist(a: BoardPoint, b: BoardPoint): number {
  return Math.hypot(a.x - b.x, a.y - b.y);
}

function nearestOnSegment(p: BoardPoint, a: BoardPoint, b: BoardPoint): BoardPoint {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const len2 = dx * dx + dy * dy;
  const t = len2 === 0 ? 0 : Math.min(1, Math.max(0, ((p.x - a.x) * dx + (p.y - a.y) * dy) / len2));
  return { x: a.x + t * dx, y: a.y + t * dy };
}

function segmentDistance(a: BoardPoint, b: BoardPoint, c: BoardPoint, d: BoardPoint): number {
  if (segmentsCross(a, b, c, d)) return 0;
  return Math.min(dist(a, nearestOnSegment(a, c, d)), dist(b, nearestOnSegment(b, c, d)), dist(c, nearestOnSegment(c, a, b)), dist(d, nearestOnSegment(d, a, b)));
}

function segmentsCross(a: BoardPoint, b: BoardPoint, c: BoardPoint, d: BoardPoint): boolean {
  const o = (p: BoardPoint, q: BoardPoint, r: BoardPoint) => Math.sign((q.x - p.x) * (r.y - p.y) - (q.y - p.y) * (r.x - p.x));
  return o(a, b, c) * o(a, b, d) < 0 && o(c, d, a) * o(c, d, b) < 0;
}

// arcAngles is an arc's start angle and its sweep, the shorter way from a to b about its centre.
function arcAngles(f: Feature): { start: number; sweep: number } {
  const start = Math.atan2(f.a.y - f.c.y, f.a.x - f.c.x);
  let sweep = Math.atan2(f.b.y - f.c.y, f.b.x - f.c.x) - start;
  while (sweep > Math.PI) sweep -= 2 * Math.PI;
  while (sweep < -Math.PI) sweep += 2 * Math.PI;
  return { start, sweep };
}

function arcPoints(f: Feature, n: number): BoardPoint[] {
  const { start, sweep } = arcAngles(f);
  return Array.from({ length: n + 1 }, (_, i) => {
    const t = start + (sweep * i) / n;
    return { x: f.c.x + f.radius * Math.cos(t), y: f.c.y + f.radius * Math.sin(t) };
  });
}

function nearestOnArc(p: BoardPoint, f: Feature): BoardPoint {
  const { start, sweep } = arcAngles(f);
  let t = Math.atan2(p.y - f.c.y, p.x - f.c.x) - start;
  while (t * Math.sign(sweep || 1) < 0) t += Math.sign(sweep || 1) * 2 * Math.PI;
  if (Math.abs(t) > Math.abs(sweep)) return dist(p, f.a) < dist(p, f.b) ? f.a : f.b;
  const at = start + t;
  return { x: f.c.x + f.radius * Math.cos(at), y: f.c.y + f.radius * Math.sin(at) };
}

// padRound is how far a pad's corners round: half a circle's or an oval's narrow side, a roundrect's
// corner radius, and 0 for square or chamfered corners (agni issue 2105).
function padRound(f: Feature): number {
  if (f.outline.length > 2) return 0;
  if (f.shape === "circle") return f.sizeX / 2;
  if (f.shape === "oval") return Math.min(f.sizeX, f.sizeY) / 2;
  return Math.min(f.cornerRadius, Math.min(f.sizeX, f.sizeY) / 2);
}

// padCore is a pad as a polygon and a rounding: the pad is every point within round of the polygon.
// A chamfered pad is its outline with no rounding. Any other pad is its rectangle shrunk by its
// rounding on every side, turned to its angle on the board.
function padCore(f: Feature): { core: BoardPoint[]; round: number } {
  if (f.outline.length > 2) return { core: f.outline, round: 0 };
  const round = padRound(f);
  const r = (f.rotationDeg * Math.PI) / 180;
  const hx = f.sizeX / 2 - round;
  const hy = f.sizeY / 2 - round;
  const core = [
    [-hx, -hy],
    [hx, -hy],
    [hx, hy],
    [-hx, hy],
  ].map(([x, y]) => ({ x: f.a.x + x * Math.cos(r) - y * Math.sin(r), y: f.a.y + x * Math.sin(r) + y * Math.cos(r) }));
  return { core, round };
}

// padDistance is how far p lies outside a pad, 0 inside it.
function padDistance(f: Feature, p: BoardPoint): number {
  const { core, round } = padCore(f);
  if (pointInRings(p, [core])) return 0;
  let d = Infinity;
  for (let i = 0; i < core.length; i++) d = Math.min(d, dist(p, nearestOnSegment(p, core[i], core[(i + 1) % core.length])));
  return Math.max(0, d - round);
}

// pointInRings says p lies inside the first ring and outside every later one, by the even-odd rule.
function pointInRings(p: BoardPoint, rings: BoardPoint[][], count?: MoveCount): boolean {
  const inside = (ring: BoardPoint[]) => {
    if (count) count.pourEdges += ring.length;
    let c = false;
    for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) {
      const a = ring[i];
      const b = ring[j];
      if (a.y > p.y !== b.y > p.y && p.x < ((b.x - a.x) * (p.y - a.y)) / (b.y - a.y) + a.x) c = !c;
    }
    return c;
  };
  return rings.length > 0 && inside(rings[0]) && !rings.slice(1).some(inside);
}
