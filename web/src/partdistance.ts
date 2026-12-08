// How far apart the parts a reader selected sit on the board (agni issue 2177). Properties shows it
// for an area of two or more parts. It reads the features the measuring tool reads (GetBoardFeatures),
// so it runs in the page, and a reading agrees with two Measure clicks by construction.
//
// board.part_distance (stdlib/relations/partdistance.go) gives the same numbers to a query, and
// internal/geomath/testdata/featuregap.json holds cases the two gap codes must agree on.

import type { BoardPoint } from "./measure.js";
import { gapBetween, mergeOutlines, outlineOf, type FeatureSet, type Outline } from "./measurefeatures.js";

// Part is one part's pads and courtyard as the board's features give them. centre is the middle of the
// box around its pads' centres, a point a reader can find with two Measure clicks.
export interface Part {
  ref: string;
  centre: BoardPoint;
  pads: Outline[];
  courtyard: Outline | null;
}

// PartGap is how far one part sits from another, in millimetres. courtyard is null unless both parts
// have one.
export interface PartGap {
  from: string;
  to: string;
  centre: number;
  copper: number;
  courtyard: number | null;
}

// partsOf gathers the named parts' pads and courtyards from a board's features. A part with no pad on
// the board is left out.
export function partsOf(set: FeatureSet, refs: readonly string[]): Map<string, Part> {
  const want = new Set(refs);
  const pads = new Map<string, { outlines: Outline[]; lo: BoardPoint; hi: BoardPoint }>();
  const yards = new Map<string, Outline[]>();
  for (const f of set.features) {
    if (!want.has(f.ref)) continue;
    if (f.kind === "pad") {
      const p = pads.get(f.ref) ?? { outlines: [], lo: { ...f.a }, hi: { ...f.a } };
      p.outlines.push(outlineOf(f));
      p.lo = { x: Math.min(p.lo.x, f.a.x), y: Math.min(p.lo.y, f.a.y) };
      p.hi = { x: Math.max(p.hi.x, f.a.x), y: Math.max(p.hi.y, f.a.y) };
      pads.set(f.ref, p);
    } else if (f.kind === "courtyard") {
      yards.set(f.ref, [...(yards.get(f.ref) ?? []), outlineOf(f)]);
    }
  }
  const out = new Map<string, Part>();
  for (const ref of refs) {
    const p = pads.get(ref);
    if (!p) continue;
    const y = yards.get(ref);
    out.set(ref, { ref, centre: { x: (p.lo.x + p.hi.x) / 2, y: (p.lo.y + p.hi.y) / 2 }, pads: p.outlines, courtyard: y ? mergeOutlines(y) : null });
  }
  return out;
}

// apart measures part b from part a.
export function apart(a: Part, b: Part): PartGap {
  let copper = Infinity;
  for (const pa of a.pads) for (const pb of b.pads) copper = Math.min(copper, gapBetween(pa, pb));
  return {
    from: a.ref,
    to: b.ref,
    centre: Math.hypot(a.centre.x - b.centre.x, a.centre.y - b.centre.y),
    copper,
    courtyard: a.courtyard && b.courtyard ? gapBetween(a.courtyard, b.courtyard) : null,
  };
}

// MAX_PAIRED is how many selected parts Properties measures pair by pair. Six parts make 15 pairs.
export const MAX_PAIRED = 6;

// partGaps measures each pair of the selected parts the board places, in the order refs lists them.
// With fewer than two placed, or more than MAX_PAIRED, it gives nothing.
export function partGaps(set: FeatureSet, refs: readonly string[]): PartGap[] {
  const parts = partsOf(set, refs);
  const placed = refs.filter((r) => parts.has(r)).map((r) => parts.get(r)!);
  if (placed.length < 2 || placed.length > MAX_PAIRED) return [];
  const out: PartGap[] = [];
  for (let i = 0; i < placed.length; i++) for (let j = i + 1; j < placed.length; j++) out.push(apart(placed[i], placed[j]));
  return out;
}
