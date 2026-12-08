// Net names on the copper (agni issue 2029). Say a reader zooms into a dense board and wants to know
// which net a track carries without clicking it. placeNetLabels works out which names fit at the
// current zoom and where they go, from the board's copper features (measurefeatures.ts), in screen
// pixels. netlabeloverlay.ts draws them.
//
// A track or an arc carries its name along its centreline, turned so it never reads upside down. A pad
// or a via carries it at its centre. A pour carries a few names, spaced well apart, at points inside its
// copper. A name drops when its feature is too small to hold it at this zoom, or when it would overlap
// a name already placed. Tracks place first, then pads, vias and pours, and the larger feature first in
// each kind, so names appear as the reader zooms in.

import type { BoardPoint } from "./measure.js";
import type { Feature, FeatureKind } from "./measurefeatures.js";

// Affine maps a board point in millimetres to a screen point: x' = a·x + c·y + e, y' = b·x + d·y + f.
// The board views turn, flip and scale the board, and all three are affine.
export interface Affine {
  a: number;
  b: number;
  c: number;
  d: number;
  e: number;
  f: number;
}

// affineFrom reads the map a renderer applies from where it sends three points, or null when it sends
// any of them nowhere.
export function affineFrom(map: (p: BoardPoint) => { x: number; y: number } | null): Affine | null {
  const o = map({ x: 0, y: 0 });
  const px = map({ x: 1, y: 0 });
  const py = map({ x: 0, y: 1 });
  if (!o || !px || !py) return null;
  return { a: px.x - o.x, b: px.y - o.y, c: py.x - o.x, d: py.y - o.y, e: o.x, f: o.y };
}

function apply(m: Affine, p: BoardPoint): { x: number; y: number } {
  return { x: m.a * p.x + m.c * p.y + m.e, y: m.b * p.x + m.d * p.y + m.f };
}

function invert(m: Affine): Affine | null {
  const det = m.a * m.d - m.b * m.c;
  if (!det) return null;
  const a = m.d / det;
  const b = -m.b / det;
  const c = -m.c / det;
  const d = m.a / det;
  return { a, b, c, d, e: -(a * m.e + c * m.f), f: -(b * m.e + d * m.f) };
}

// NameRun is one piece of a drawn name in one style. kind is 0 for plain text, 1 for an overbar, 2 for
// a subscript and 3 for a superscript, as textoverlay.ts's appendRuns draws them.
export interface NameRun {
  text: string;
  kind: number;
}

// NetLabel is one name to draw: centred on (x, y) in screen pixels, turned by angle degrees clockwise,
// size pixels tall and about width pixels wide. net is the full name, text the name drawn, and runs
// the same text split by its markup.
export interface NetLabel {
  net: string;
  text: string;
  runs: NameRun[];
  kind: FeatureKind;
  x: number;
  y: number;
  angle: number;
  size: number;
  width: number;
}

export interface PlaceOptions {
  // minPx is the smallest text drawn, and maxPx the largest.
  minPx: number;
  maxPx: number;
  // pourSpacingPx is how far apart a pour's names sit, and pourPx their size.
  pourSpacingPx: number;
  pourPx: number;
  // sameNetPx is how near two names of one net may sit, centre to centre, beyond their own width.
  sameNetPx: number;
  // maxLabels caps how many names one view draws.
  maxLabels: number;
}

export const PLACE_DEFAULTS: PlaceOptions = { minPx: 7, maxPx: 16, pourSpacingPx: 280, pourPx: 12, sameNetPx: 140, maxLabels: 800 };

// CHAR_EM is a name's width per character, in ems of the sans-serif the overlay draws in.
const CHAR_EM = 0.62;

// shortNetName is the name the copper carries: a hierarchical net's last segment, as KiCad's board
// editor draws it, so /USB Hub/USBC4_D+ reads USBC4_D+.
export function shortNetName(net: string): string {
  const trimmed = net.endsWith("/") ? net.slice(0, -1) : net;
  const at = trimmed.lastIndexOf("/");
  const last = at >= 0 ? trimmed.slice(at + 1) : trimmed;
  return last || net;
}

// KICAD_ESCAPES are the brace escapes KiCad writes for a character a name cannot hold.
const KICAD_ESCAPES: Record<string, string> = {
  slash: "/", backslash: "\\", dblquote: '"', quote: "'", lt: "<", gt: ">", bar: "|", comma: ",", colon: ":", space: " ", dollar: "$", tab: " ",
};

const MARKERS: Record<string, number> = { "~": 1, _: 2, "^": 3 };

// nameRuns splits a net's name by KiCad's markup, as core/render's markupRuns does for a label: ~{X}
// for an overbar, _{X} for a subscript, ^{X} for a superscript, and the brace escapes such as
// {slash}. So Jetson's USBC3_RX_{2}+ draws its 2 as a subscript. A marker with no closing brace reads
// as written, and a marked run's inner markup reads as its text.
export function nameRuns(name: string): NameRun[] {
  if (!name.includes("{")) return [{ text: name, kind: 0 }];
  const runs: NameRun[] = [];
  let plain = "";
  const flush = (): void => {
    if (plain) runs.push({ text: plain, kind: 0 });
    plain = "";
  };
  for (let i = 0; i < name.length; ) {
    if (name[i] === "{") {
      const end = name.indexOf("}", i);
      const ch = end > i ? KICAD_ESCAPES[name.slice(i + 1, end)] : undefined;
      if (ch !== undefined) {
        plain += ch;
        i = end + 1;
        continue;
      }
    }
    const kind = MARKERS[name[i]];
    if (kind && name[i + 1] === "{") {
      const end = closingBrace(name, i + 2);
      if (end >= 0) {
        flush();
        runs.push({ text: nameRuns(name.slice(i + 2, end)).map((r) => r.text).join(""), kind });
        i = end + 1;
        continue;
      }
    }
    plain += name[i];
    i++;
  }
  flush();
  return runs;
}

// closingBrace is the index of the brace that closes one opened just before from, or -1.
function closingBrace(s: string, from: number): number {
  let depth = 1;
  for (let i = from; i < s.length; i++) {
    if (s[i] === "{") depth++;
    else if (s[i] === "}" && --depth === 0) return i;
  }
  return -1;
}

// readable turns an angle in degrees into (-90, 90], so text never reads upside down.
export function readable(deg: number): number {
  let a = ((deg % 360) + 360) % 360;
  if (a > 180) a -= 360;
  if (a > 90) a -= 180;
  else if (a <= -90) a += 180;
  return a;
}

interface Candidate extends NetLabel {
  rank: number;
}

const KIND_RANK: Record<FeatureKind, number> = { track: 0, arc: 0, pad: 1, via: 2, pour: 3, courtyard: 4 };

// placeNetLabels picks the names that fit on the features shown, in a view width × height pixels whose
// map from the board is toScreen.
export function placeNetLabels(
  features: readonly Feature[],
  shown: (f: Feature) => boolean,
  toScreen: Affine,
  view: { width: number; height: number },
  options: Partial<PlaceOptions> = {},
): NetLabel[] {
  const o = { ...PLACE_DEFAULTS, ...options };
  const back = invert(toScreen);
  if (!back || view.width <= 0 || view.height <= 0) return [];
  const scale = Math.sqrt(Math.abs(toScreen.a * toScreen.d - toScreen.b * toScreen.c));
  const corners = [
    apply(back, { x: 0, y: 0 }),
    apply(back, { x: view.width, y: 0 }),
    apply(back, { x: 0, y: view.height }),
    apply(back, { x: view.width, y: view.height }),
  ];
  const vbox = {
    minX: Math.min(...corners.map((p) => p.x)),
    maxX: Math.max(...corners.map((p) => p.x)),
    minY: Math.min(...corners.map((p) => p.y)),
    maxY: Math.max(...corners.map((p) => p.y)),
  };
  const onScreen = (p: { x: number; y: number }): boolean => onView(p, view);
  const textWidth = (text: string, size: number): number => text.length * CHAR_EM * size;
  const screenAngle = (dx: number, dy: number): number => {
    const v = { x: toScreen.a * dx + toScreen.c * dy, y: toScreen.b * dx + toScreen.d * dy };
    return readable((Math.atan2(v.y, v.x) * 180) / Math.PI);
  };

  const out: Candidate[] = [];
  for (const f of features) {
    if (!f.net) continue;
    const b = f.box;
    if (b.maxX < vbox.minX || b.minX > vbox.maxX || b.maxY < vbox.minY || b.minY > vbox.maxY) continue;
    if (!shown(f)) continue;
    const runs = nameRuns(shortNetName(f.net));
    const text = runs.map((r) => r.text).join("");
    const base = { net: f.net, text, runs, kind: f.kind };
    if (f.kind === "track") {
      const seg = clip(apply(toScreen, f.a), apply(toScreen, f.b), view.width, view.height);
      if (!seg) continue;
      const size = Math.min(f.width * scale * 0.75, o.maxPx);
      if (size < o.minPx) continue;
      const width = textWidth(text, size);
      const len = Math.hypot(seg[1].x - seg[0].x, seg[1].y - seg[0].y);
      if (width + size > len) continue;
      out.push({ ...base, x: (seg[0].x + seg[1].x) / 2, y: (seg[0].y + seg[1].y) / 2, angle: screenAngle(f.b.x - f.a.x, f.b.y - f.a.y), size, width, rank: f.width });
    } else if (f.kind === "arc") {
      const mid = arcMiddle(f);
      const at = apply(toScreen, mid.at);
      if (!onScreen(at)) continue;
      const size = Math.min(f.width * scale * 0.75, o.maxPx);
      if (size < o.minPx) continue;
      const width = textWidth(text, size);
      if (width + size > f.length * scale * 0.8) continue;
      out.push({ ...base, x: at.x, y: at.y, angle: screenAngle(mid.tangent.x, mid.tangent.y), size, width, rank: f.width });
    } else if (f.kind === "pad") {
      const at = apply(toScreen, f.a);
      if (!onScreen(at)) continue;
      const long = Math.max(f.sizeX, f.sizeY);
      const short = Math.min(f.sizeX, f.sizeY);
      const size = Math.min(short * scale * 0.55, o.maxPx);
      if (size < o.minPx) continue;
      const width = textWidth(text, size);
      if (width > long * scale * 0.9) continue;
      const turn = ((f.rotationDeg + (f.sizeY > f.sizeX ? 90 : 0)) * Math.PI) / 180;
      out.push({ ...base, x: at.x, y: at.y, angle: screenAngle(Math.cos(turn), Math.sin(turn)), size, width, rank: short });
    } else if (f.kind === "via") {
      const at = apply(toScreen, f.a);
      if (!onScreen(at)) continue;
      const land = Math.max(f.sizeX, ...f.lands.map((l) => l.size));
      const size = Math.min(land * scale * 0.28, o.maxPx);
      if (size < o.minPx) continue;
      const width = textWidth(text, size);
      if (width > land * scale * 0.8) continue;
      out.push({ ...base, x: at.x, y: at.y, angle: 0, size, width, rank: land });
    } else if (f.kind === "pour") {
      placePour(f, base, toScreen, back, scale, vbox, view, o, textWidth, out);
    }
  }
  out.sort((p, q) => KIND_RANK[p.kind] - KIND_RANK[q.kind] || q.rank - p.rank);
  return pickClear(out, o);
}

// placePour puts a pour's names on a grid fixed to the board, so they keep their places as the view
// pans, at each grid point where the whole name lies on the pour's copper.
function placePour(
  f: Feature,
  base: { net: string; text: string; runs: NameRun[]; kind: FeatureKind },
  toScreen: Affine,
  back: Affine,
  scale: number,
  vbox: { minX: number; maxX: number; minY: number; maxY: number },
  view: { width: number; height: number },
  o: PlaceOptions,
  textWidth: (text: string, size: number) => number,
  out: Candidate[],
): void {
  if (f.rings.length === 0 || scale <= 0) return;
  const size = o.pourPx;
  const width = textWidth(base.text, size);
  const step = o.pourSpacingPx / scale;
  const x0 = Math.max(f.box.minX, vbox.minX);
  const x1 = Math.min(f.box.maxX, vbox.maxX);
  const y0 = Math.max(f.box.minY, vbox.minY);
  const y1 = Math.min(f.box.maxY, vbox.maxY);
  if (x1 - x0 < width / scale || y1 - y0 < size / scale) return;
  for (let gx = Math.ceil(x0 / step) * step; gx <= x1; gx += step) {
    for (let gy = Math.ceil(y0 / step) * step; gy <= y1; gy += step) {
      const at = apply(toScreen, { x: gx, y: gy });
      if (!onView(at, view)) continue;
      const hw = width / 2 + 2;
      const hh = size / 2 + 2;
      const probes = [
        { x: at.x, y: at.y },
        { x: at.x - hw, y: at.y - hh },
        { x: at.x + hw, y: at.y - hh },
        { x: at.x - hw, y: at.y + hh },
        { x: at.x + hw, y: at.y + hh },
      ];
      if (!probes.every((p) => inRings(f.rings, apply(back, p)))) continue;
      out.push({ ...base, x: at.x, y: at.y, angle: 0, size, width, rank: f.area });
    }
  }
}

function onView(p: { x: number; y: number }, view: { width: number; height: number }): boolean {
  return p.x >= 0 && p.y >= 0 && p.x <= view.width && p.y <= view.height;
}

// inRings says whether p lies on a pour: inside its outline, rings[0], and outside each hole.
export function inRings(rings: BoardPoint[][], p: BoardPoint): boolean {
  let inside = false;
  for (const ring of rings) {
    for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) {
      const a = ring[i];
      const b = ring[j];
      if (a.y > p.y !== b.y > p.y && p.x < ((b.x - a.x) * (p.y - a.y)) / (b.y - a.y) + a.x) inside = !inside;
    }
  }
  return inside;
}

// arcMiddle is the point halfway along an arc and the arc's direction there. An arc runs from a to b
// about c, and its length says which way round.
function arcMiddle(f: Feature): { at: BoardPoint; tangent: BoardPoint } {
  const ta = Math.atan2(f.a.y - f.c.y, f.a.x - f.c.x);
  const tb = Math.atan2(f.b.y - f.c.y, f.b.x - f.c.x);
  let ccw = tb - ta;
  while (ccw <= 0) ccw += 2 * Math.PI;
  const cw = ccw - 2 * Math.PI;
  const sweep = Math.abs(Math.abs(ccw) * f.radius - f.length) <= Math.abs(Math.abs(cw) * f.radius - f.length) ? ccw : cw;
  const t = ta + sweep / 2;
  return { at: { x: f.c.x + f.radius * Math.cos(t), y: f.c.y + f.radius * Math.sin(t) }, tangent: { x: -Math.sin(t), y: Math.cos(t) } };
}

// clip cuts the segment p–q to the view's rectangle, or returns null when none of it lies inside.
function clip(p: { x: number; y: number }, q: { x: number; y: number }, w: number, h: number): [{ x: number; y: number }, { x: number; y: number }] | null {
  let t0 = 0;
  let t1 = 1;
  const dx = q.x - p.x;
  const dy = q.y - p.y;
  for (const [pk, qk] of [
    [-dx, p.x],
    [dx, w - p.x],
    [-dy, p.y],
    [dy, h - p.y],
  ]) {
    if (pk === 0) {
      if (qk < 0) return null;
      continue;
    }
    const r = qk / pk;
    if (pk < 0) t0 = Math.max(t0, r);
    else t1 = Math.min(t1, r);
    if (t0 > t1) return null;
  }
  return [
    { x: p.x + t0 * dx, y: p.y + t0 * dy },
    { x: p.x + t1 * dx, y: p.y + t1 * dy },
  ];
}

// CELL is the side of the grid that finds a placed name's neighbours, in pixels.
const CELL = 64;

// pickClear keeps each candidate, in order, whose box overlaps no kept name's box and that sits no
// nearer than sameNetPx past its own width to a kept name of the same net.
function pickClear(candidates: Candidate[], o: PlaceOptions): NetLabel[] {
  const kept: NetLabel[] = [];
  const grid = new Map<string, NetLabel[]>();
  const byNet = new Map<string, NetLabel[]>();
  for (const c of candidates) {
    if (kept.length >= o.maxLabels) break;
    const box = corners(c);
    const xs = box.map((p) => p.x);
    const ys = box.map((p) => p.y);
    const gx0 = Math.floor(Math.min(...xs) / CELL);
    const gx1 = Math.floor(Math.max(...xs) / CELL);
    const gy0 = Math.floor(Math.min(...ys) / CELL);
    const gy1 = Math.floor(Math.max(...ys) / CELL);
    let clear = true;
    const near = (byNet.get(c.net) ?? []).some((k) => Math.hypot(k.x - c.x, k.y - c.y) < Math.max(k.width, c.width) / 2 + o.sameNetPx);
    if (near) continue;
    for (let gx = gx0; clear && gx <= gx1; gx++) {
      for (let gy = gy0; clear && gy <= gy1; gy++) {
        for (const k of grid.get(`${gx},${gy}`) ?? []) {
          if (overlaps(box, corners(k))) {
            clear = false;
            break;
          }
        }
      }
    }
    if (!clear) continue;
    const label: NetLabel = { net: c.net, text: c.text, runs: c.runs, kind: c.kind, x: c.x, y: c.y, angle: c.angle, size: c.size, width: c.width };
    kept.push(label);
    for (let gx = gx0; gx <= gx1; gx++) {
      for (let gy = gy0; gy <= gy1; gy++) {
        const key = `${gx},${gy}`;
        const cell = grid.get(key);
        if (cell) cell.push(label);
        else grid.set(key, [label]);
      }
    }
    const mine = byNet.get(c.net);
    if (mine) mine.push(label);
    else byNet.set(c.net, [label]);
  }
  return kept;
}

// corners is a name's box, a little larger than its text, turned by its angle.
export function corners(l: NetLabel): { x: number; y: number }[] {
  const hw = l.width / 2 + 2;
  const hh = l.size / 2 + 1;
  const t = (l.angle * Math.PI) / 180;
  const cos = Math.cos(t);
  const sin = Math.sin(t);
  return [
    [-hw, -hh],
    [hw, -hh],
    [hw, hh],
    [-hw, hh],
  ].map(([x, y]) => ({ x: l.x + x * cos - y * sin, y: l.y + x * sin + y * cos }));
}

// overlaps says whether two convex boxes overlap, by the separating axis test.
export function overlaps(p: { x: number; y: number }[], q: { x: number; y: number }[]): boolean {
  for (const poly of [p, q]) {
    for (let i = 0; i < poly.length; i++) {
      const a = poly[i];
      const b = poly[(i + 1) % poly.length];
      const nx = b.y - a.y;
      const ny = a.x - b.x;
      let pMin = Infinity;
      let pMax = -Infinity;
      for (const v of p) {
        const d = v.x * nx + v.y * ny;
        pMin = Math.min(pMin, d);
        pMax = Math.max(pMax, d);
      }
      let qMin = Infinity;
      let qMax = -Infinity;
      for (const v of q) {
        const d = v.x * nx + v.y * ny;
        qMin = Math.min(qMin, d);
        qMax = Math.max(qMax, d);
      }
      if (pMax < qMin || qMax < pMin) return false;
    }
  }
  return true;
}
