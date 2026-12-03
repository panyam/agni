// The measuring tool's reading of the copper under the cursor (agni issue 2027). The viewer asks for a
// board's features once, when Measure turns on (GetBoardFeatures), and everything here runs in the
// page as the cursor moves. A point snaps to a pad's or a via's centre, or to the nearest point on a
// track's or an arc's centreline. A pour has no centre, so a point on one stays where it is. The
// readout gives a track's width and length, an arc's radius, a pad's size and drill, a via's drill,
// pads, annular ring and span, a slot's width and length in place of a drill (agni issue 2084), a pour's area, and each feature's distance from its copper edge to
// the board outline.
//
// Everything is in the board's millimetres, as the measuring tool reads them (measure.ts).

import type { GetBoardFeaturesResponse } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { BoardFeature_Kind, type BoardFeature } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { formatLength, type BoardPoint, type LengthUnit } from "./measure.js";

export type FeatureKind = "track" | "arc" | "pad" | "via" | "pour";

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
    f.kind === "pour" ? (f.rings[0] ?? []) : f.kind === "arc" ? [f.a, f.b, { x: f.c.x - f.radius, y: f.c.y - f.radius }, { x: f.c.x + f.radius, y: f.c.y + f.radius }] : f.kind === "track" ? [f.a, f.b] : [f.a];
  const reach = f.kind === "track" || f.kind === "arc" ? f.width / 2 : f.kind === "pour" ? 0 : Math.hypot(f.sizeX, f.sizeY) / 2;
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
  let best: FeatureHit | null = null;
  let bestRank = Infinity;
  for (const f of set.features) {
    if (p.x < f.box.minX - tol || p.x > f.box.maxX + tol || p.y < f.box.minY - tol || p.y > f.box.maxY + tol) continue;
    if (!shown(f)) continue;
    const hit = hitOf(f, p);
    if (!hit || hit.distance > tol) continue;
    // The nearest first, and at one distance pads and vias, then tracks and arcs, then pours.
    const rank = hit.distance * 10 + (f.kind === "pad" || f.kind === "via" ? 0 : f.kind === "pour" ? 2 : 1) * 1e-9;
    if (rank < bestRank) {
      best = hit;
      bestRank = rank;
    }
  }
  return best;
}

function hitOf(f: Feature, p: BoardPoint): FeatureHit | null {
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
      return pointInRings(p, f.rings) ? { feature: f, at: p, centre: false, distance: 0 } : null;
  }
}

// describeFeature is the readout's line for a feature, in the unit asked for, with its copper edge's
// distance to the board outline when the board has one.
export function describeFeature(f: Feature, unit: LengthUnit, outline: BoardPoint[][] = []): string {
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
  }
  const edge = outline.length ? edgeDistance(f, outline) : null;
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
  return facts;
}

// edgeDistance is the distance from a feature's copper edge to the nearest board outline segment,
// or null for a board with no outline.
export function edgeDistance(f: Feature, outline: BoardPoint[][]): number | null {
  const segs: [BoardPoint, BoardPoint][] = [];
  for (const path of outline) for (let i = 1; i < path.length; i++) segs.push([path[i - 1], path[i]]);
  if (segs.length === 0) return null;
  const toOutline = (a: BoardPoint, b: BoardPoint) => Math.min(...segs.map(([c, d]) => segmentDistance(a, b, c, d)));
  switch (f.kind) {
    case "track":
      return Math.max(0, toOutline(f.a, f.b) - f.width / 2);
    case "arc": {
      // The arc as short chords, close enough for a clearance read to the micrometre on any board arc.
      const pts = arcPoints(f, 32);
      let d = Infinity;
      for (let i = 1; i < pts.length; i++) d = Math.min(d, toOutline(pts[i - 1], pts[i]));
      return Math.max(0, d - f.width / 2);
    }
    case "via":
      return Math.max(0, toOutline(f.a, f.a) - f.sizeX / 2);
    case "pad": {
      // A pad is its core, grown by its rounding: a chamfered outline grown by none, or a rectangle
      // shrunk by the radius on every side and grown back round.
      const { core, round } = padCore(f);
      let d = Infinity;
      for (let i = 0; i < core.length; i++) d = Math.min(d, toOutline(core[i], core[(i + 1) % core.length]));
      return Math.max(0, d - round);
    }
    case "pour": {
      const ring = f.rings[0] ?? [];
      let d = Infinity;
      for (let i = 0; i < ring.length; i++) d = Math.min(d, toOutline(ring[i], ring[(i + 1) % ring.length]));
      return d;
    }
  }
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
function pointInRings(p: BoardPoint, rings: BoardPoint[][]): boolean {
  const inside = (ring: BoardPoint[]) => {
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
