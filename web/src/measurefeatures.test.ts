import { describe, expect, it } from "vitest";
import { create, fromJson, type JsonValue } from "@bufbuild/protobuf";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { BoardFeatureSchema, BoardFeature_Kind, ViaLandSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { CopperShapeSchema, DrillSlotSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_board_pb";
import { PolylineSchema, PointSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_pb";
import { GetBoardFeaturesResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { describeFeature, edgeDistance, featureAt, featureFacts, featureGap, featureSet, featuresAt, type Feature } from "./measurefeatures.js";

// Board units are nanometres, as KiCad's are.
const n = (mm: number) => BigInt(Math.round(mm * 1e6));
const poly = (pts: [number, number][]) => create(PolylineSchema, { points: pts.map(([x, y]) => create(PointSchema, { x: n(x), y: n(y) })) });

// The board is a 50 x 20 mm outline holding a track, a quarter arc, a via, two pads and a pour.
function board() {
  return featureSet(
    create(GetBoardFeaturesResponseSchema, {
      unitsPerMm: 1e6,
      outline: [poly([[0, 0], [50, 0], [50, 20], [0, 20], [0, 0]])],
      features: [
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.TRACK, layer: "F.Cu", net: "USB_DP", ax: n(5), ay: n(5), bx: n(15), by: n(5), width: n(0.17), length: 10e6 }),
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.ARC, layer: "B.Cu", net: "N2", ax: n(31), ay: n(10), bx: n(30), by: n(11), cx: n(30), cy: n(10), width: n(0.2), radius: 1e6, length: (Math.PI / 2) * 1e6 }),
        create(BoardFeatureSchema, {
          kind: BoardFeature_Kind.VIA, layer: "Through", net: "USB_DP", ax: n(10), ay: n(5), sizeX: n(0.6), sizeY: n(0.6), drill: n(0.3), fromLayer: "F.Cu", toLayer: "B.Cu",
          lands: [create(ViaLandSchema, { layer: "F.Cu", size: n(0.6) }), create(ViaLandSchema, { layer: "B.Cu", size: n(0.5) })],
        }),
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.PAD, layer: "F.Cu", net: "GND", refDes: "U1", pin: "3", ax: n(20), ay: n(15), sizeX: n(1.0), sizeY: n(0.5), shape: "rect" }),
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.PAD, layer: "Through", net: "GND", refDes: "J1", pin: "1", ax: n(45), ay: n(15), sizeX: n(1.7), sizeY: n(1.7), shape: "circle", drill: n(1.0) }),
        create(BoardFeatureSchema, {
          kind: BoardFeature_Kind.POUR, layer: "B.Cu", net: "GND", area: 96e12,
          pour: create(CopperShapeSchema, { layer: "B.Cu", outline: poly([[34, 2], [44, 2], [44, 12], [34, 12]]), holes: [poly([[36, 4], [38, 4], [38, 6], [36, 6]])] }),
        }),
      ],
    }),
  );
}

describe("featureAt (agni issue 2027)", () => {
  const set = board();

  it("snaps to the nearest point on a track's centreline and reads its width and length", () => {
    const hit = featureAt(set, { x: 7, y: 5.05 }, 0.05)!;
    expect(hit.feature.kind).toBe("track");
    expect(hit.at).toEqual({ x: 7, y: 5 });
    expect(hit.centre).toBe(false);
    expect(describeFeature(hit.feature, "mm")).toBe("track 0.170 mm wide, 10.000 mm long · F.Cu · USB_DP");
    expect(featureFacts(hit.feature)).toMatchObject({ kind: "track", width: 0.17, length: 10 });
  });

  it("takes a via over the track it sits on, snapping to its centre", () => {
    const hit = featureAt(set, { x: 10.1, y: 5.1 }, 0.05)!;
    expect(hit.feature.kind).toBe("via");
    expect(hit.at).toEqual({ x: 10, y: 5 });
    expect(hit.centre).toBe(true);
    expect(describeFeature(hit.feature, "mm")).toBe("via drill 0.300 mm, pads F.Cu 0.600 mm, B.Cu 0.500 mm, ring 0.100 mm, F.Cu to B.Cu · Through · USB_DP");
  });

  it("reads an arc's radius and snaps onto its centreline", () => {
    const hit = featureAt(set, { x: 30.8, y: 10.8 }, 0.1)!;
    expect(hit.feature.kind).toBe("arc");
    expect(Math.hypot(hit.at.x - 30, hit.at.y - 10)).toBeCloseTo(1, 6);
    expect(describeFeature(hit.feature, "mm")).toContain("radius 1.000 mm");
  });

  it("reads a turned-or-not pad's size, and a through pad's drill and ring", () => {
    expect(describeFeature(featureAt(set, { x: 20.4, y: 15.2 }, 0)!.feature, "mm")).toBe("pad U1.3 1.000 mm × 0.500 mm rect · F.Cu · GND");
    expect(describeFeature(featureAt(set, { x: 45.5, y: 15 }, 0)!.feature, "mm")).toBe("pad J1.1 ⌀ 1.700 mm circle, drill 1.000 mm, ring 0.350 mm · Through · GND");
  });

  it("reads a pour's area inside it and nothing in its hole", () => {
    const hit = featureAt(set, { x: 40, y: 10 }, 0)!;
    expect(hit.feature.kind).toBe("pour");
    expect(hit.at).toEqual({ x: 40, y: 10 });
    expect(describeFeature(hit.feature, "mm")).toBe("pour 96.000 mm² · B.Cu · GND");
    expect(featureAt(set, { x: 37, y: 5 }, 0)).toBeNull();
  });

  // agni issue 2181: Measure's console line counts what each move tests.
  it("counts the features a move tests and the pour edges it walks", () => {
    const count = { tested: 0, pourEdges: 0, snapMs: null, readoutMs: 0, edgeSegments: 0 };
    featuresAt(set, { x: 40, y: 10 }, 0, undefined, count);
    // The pour alone holds the point in its box. Inside its outline, the test walks the outline's 4
    // edges, then the hole's 4.
    expect(count).toEqual({ tested: 1, pourEdges: 8, snapMs: null, readoutMs: 0, edgeSegments: 0 });
    featuresAt(set, { x: 1, y: 1 }, 0, undefined, count);
    expect(count).toEqual({ tested: 1, pourEdges: 8, snapMs: null, readoutMs: 0, edgeSegments: 0 });
  });

  it("takes the nearest copper over a via a few pixels off", () => {
    // 0.4 mm from the via's centre, 0.1 mm past its pad, and on the track.
    const hit = featureAt(set, { x: 10.4, y: 5 }, 0.3)!;
    expect(hit.feature.kind).toBe("track");
  });

  it("finds only what the reader shows, and nothing off the copper", () => {
    expect(featureAt(set, { x: 7, y: 5 }, 0.05, (f) => f.layer !== "F.Cu")).toBeNull();
    expect(featureAt(set, { x: 7, y: 8 }, 0.05)).toBeNull();
  });

  it("writes lengths in mils when asked", () => {
    expect(describeFeature(featureAt(set, { x: 7, y: 5 }, 0.05)!.feature, "mil")).toBe("track 6.7 mil wide, 393.7 mil long · F.Cu · USB_DP");
  });
});

describe("edgeDistance", () => {
  const set = board();
  const of = (kind: string) => set.features.find((f) => f.kind === kind)!;

  it("measures from the copper's edge to the board outline", () => {
    expect(edgeDistance(of("track"), set.outline)).toBeCloseTo(5 - 0.085, 6);
    expect(edgeDistance(of("via"), set.outline)).toBeCloseTo(5 - 0.3, 6);
    expect(edgeDistance(of("pour"), set.outline)).toBeCloseTo(2, 6);
    const j1 = set.features.find((f) => f.ref === "J1")!;
    expect(edgeDistance(j1, set.outline)).toBeCloseTo(5 - 0.85, 6);
  });

  it("measures a feature's edge distance once for the readout, and again for another outline", () => {
    const first = { segments: 0 }, again = { segments: 0 }, other = { segments: 0 };
    const text = describeFeature(of("pour"), "mm", set.outline, first);
    expect(describeFeature(of("pour"), "mil", set.outline, again)).toContain("to the board edge");
    expect(describeFeature(of("pour"), "mm", set.outline, again)).toBe(text);
    expect(describeFeature(of("pour"), "mm", set.outline.map((p) => [...p]), other)).toBe(text);
    expect(first.segments).toBeGreaterThan(0);
    expect(again.segments).toBe(0);
    expect(other.segments).toBeGreaterThan(0);
  });

  it("adds the distance to the readout, and nothing for a board with no outline", () => {
    expect(describeFeature(of("track"), "mm", set.outline)).toBe("track 0.170 mm wide, 10.000 mm long · F.Cu · USB_DP · 4.915 mm to the board edge");
    expect(edgeDistance(of("track"), [])).toBeNull();
  });
});

// agni issue 2289: a pour's distance to the board edge comes from an index over the segments, not every
// pair, and agrees with the all-pairs answer.
describe("edgeDistance on large rings", () => {
  type P = { x: number; y: number };
  // star is a closed ring of n points about (cx, cy), its radius wobbling between r - w and r + w.
  const star = (n: number, r: number, w: number, cx = 50, cy = 50, phase = 0): P[] =>
    Array.from({ length: n }, (_, i) => {
      const a = (2 * Math.PI * i) / n;
      const rr = r + w * Math.sin(7 * a + phase) * Math.cos(3 * a);
      return { x: cx + rr * Math.cos(a), y: cy + rr * Math.sin(a) };
    });
  const closed = (ring: P[]) => [...ring, ring[0]];
  const pour = (ring: P[]): Feature => ({ kind: "pour", rings: [ring] }) as unknown as Feature;
  const track = (a: P, b: P, width: number): Feature => ({ kind: "track", a, b, width }) as unknown as Feature;

  // allPairs is the answer edgeDistance gave before the index: the least distance over every pair of a
  // feature segment and an outline segment.
  function allPairs(segs: [P, P][], outline: P[][]): number {
    const cross = (a: P, b: P, c: P, d: P) => {
      const o = (p: P, q: P, r: P) => Math.sign((q.x - p.x) * (r.y - p.y) - (q.y - p.y) * (r.x - p.x));
      return o(a, b, c) * o(a, b, d) < 0 && o(c, d, a) * o(c, d, b) < 0;
    };
    const toSeg = (p: P, a: P, b: P) => {
      const dx = b.x - a.x, dy = b.y - a.y, l = dx * dx + dy * dy;
      const t = l === 0 ? 0 : Math.min(1, Math.max(0, ((p.x - a.x) * dx + (p.y - a.y) * dy) / l));
      return Math.hypot(p.x - a.x - t * dx, p.y - a.y - t * dy);
    };
    let d = Infinity;
    for (const path of outline) for (let i = 1; i < path.length; i++) {
      const c = path[i - 1], e = path[i];
      for (const [a, b] of segs) d = Math.min(d, cross(a, b, c, e) ? 0 : Math.min(toSeg(a, c, e), toSeg(b, c, e), toSeg(c, a, b), toSeg(e, a, b)));
    }
    return d;
  }
  const ringSegs = (ring: P[]): [P, P][] => ring.map((p, i) => [p, ring[(i + 1) % ring.length]]);

  // The sizes keep the all-pairs answer inside the test's time on a CI runner. The team's 114,060-point
  // ring against 453 segments is in the PR's numbers.
  it("tests under a fiftieth of every pair for a 5,000-point pour against a 1,000-segment outline", () => {
    const ring = star(5_000, 40, 3);
    const outline = [closed(star(1_000, 47, 1.5, 50, 50, 1))];
    const count = { segments: 0 };
    const d = edgeDistance(pour(ring), outline, count)!;
    expect(d).toBeCloseTo(allPairs(ringSegs(ring), outline), 9);
    expect(count.segments).toBeGreaterThan(0);
    // Every pair is 5,000,000.
    expect(count.segments).toBeLessThan(100_000);
  });

  it("agrees with every pair on shapes near, touching and crossing the outline", () => {
    let cases = 0;
    for (let k = 0; k < 40; k++) {
      const ring = star(50 + k * 7, 30 + (k % 9) * 2.2, 4, 50 + (k % 5), 50 - (k % 3), k);
      const outline = [closed(star(30 + k * 3, 48, 2, 50, 50, k / 3)), closed(star(12, 3, 1, 20 + k, 50))];
      expect(edgeDistance(pour(ring), outline)!).toBeCloseTo(allPairs(ringSegs(ring), outline), 9);
      const a = ring[k % ring.length], b = { x: 99 - k, y: 10 + k };
      expect(edgeDistance(track(a, b, 0.2), outline)!).toBeCloseTo(Math.max(0, allPairs([[a, b]], outline) - 0.1), 9);
      cases++;
    }
    expect(cases).toBe(40);
  });
});

// agni issue 2289: the gap between two features' copper goes through the segment index too, so two
// points on two large planes do not hang the page, and it agrees with the all-pairs answer.
describe("featureGap on large rings", () => {
  type P = { x: number; y: number };
  const star = (n: number, r: number, w: number, cx: number, cy: number, phase = 0): P[] =>
    Array.from({ length: n }, (_, i) => {
      const a = (2 * Math.PI * i) / n;
      const rr = r + w * Math.sin(5 * a + phase) * Math.cos(2 * a);
      return { x: cx + rr * Math.cos(a), y: cy + rr * Math.sin(a) };
    });
  const pour = (outer: P[], ...holes: P[][]): Feature => ({ kind: "pour", rings: [outer, ...holes] }) as unknown as Feature;
  const track = (a: P, b: P, width: number): Feature => ({ kind: "track", a, b, width }) as unknown as Feature;

  // allPairs is gapBetween as it was before the index, over pours and tracks: 0 where the copper
  // crosses or one holds a point of the other, else the least distance over every pair of segments.
  function allPairs(fa: Feature, fb: Feature): number {
    const cross = (a: P, b: P, c: P, d: P) => {
      const o = (p: P, q: P, r: P) => Math.sign((q.x - p.x) * (r.y - p.y) - (q.y - p.y) * (r.x - p.x));
      return o(a, b, c) * o(a, b, d) < 0 && o(c, d, a) * o(c, d, b) < 0;
    };
    const toSeg = (p: P, a: P, b: P) => {
      const dx = b.x - a.x, dy = b.y - a.y, l = dx * dx + dy * dy;
      const t = l === 0 ? 0 : Math.min(1, Math.max(0, ((p.x - a.x) * dx + (p.y - a.y) * dy) / l));
      return Math.hypot(p.x - a.x - t * dx, p.y - a.y - t * dy);
    };
    const inRing = (p: P, ring: P[]) => {
      let c = false;
      for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) {
        const a = ring[i], b = ring[j];
        if (a.y > p.y !== b.y > p.y && p.x < ((b.x - a.x) * (p.y - a.y)) / (b.y - a.y) + a.x) c = !c;
      }
      return c;
    };
    const shape = (f: Feature) => {
      if (f.kind === "track") return { segs: [[f.a, f.b]] as [P, P][], pts: [f.a, f.b], rings: [] as P[][], round: f.width / 2 };
      const segs = f.rings.flatMap((r) => r.map((p, i) => [p, r[(i + 1) % r.length]] as [P, P]));
      return { segs, pts: f.rings.flat(), rings: f.rings, round: 0 };
    };
    const A = shape(fa), B = shape(fb);
    const inside = (p: P, rings: P[][]) => rings.length > 0 && inRing(p, rings[0]) && !rings.slice(1).some((h) => inRing(p, h));
    if (B.pts.some((p) => inside(p, A.rings)) || A.pts.some((p) => inside(p, B.rings))) return 0;
    let d = Infinity;
    for (const [a, b] of A.segs) for (const [c, e] of B.segs) d = Math.min(d, cross(a, b, c, e) ? 0 : Math.min(toSeg(a, c, e), toSeg(b, c, e), toSeg(c, a, b), toSeg(e, a, b)));
    return Math.max(0, d - A.round - B.round);
  }

  it("tests under a fiftieth of every pair between two 2,000-point planes", () => {
    const a = pour(star(2_000, 20, 2, 30, 50)), b = pour(star(2_000, 20, 2, 75, 50, 1));
    const count = { segments: 0 };
    expect(featureGap(a, b, count)).toBeCloseTo(allPairs(a, b), 9);
    expect(count.segments).toBeGreaterThan(0);
    // Every pair is 4,000,000.
    expect(count.segments).toBeLessThan(80_000);
  });

  it("agrees with every pair on planes apart, crossing, nested, in a hole, and with tracks", () => {
    let cases = 0;
    for (let k = 0; k < 30; k++) {
      const a = pour(star(60 + 5 * k, 20, 3, 30, 50, k), star(20, 4, 1, 30 + (k % 4), 50));
      const shapes = [
        pour(star(40 + 3 * k, 15, 2, 55 + k, 50, k / 2)),
        pour(star(30, 2, 0.5, 30 + (k % 4), 50)),
        pour(star(30, 3, 0.5, 20, 48 + (k % 3))),
        track({ x: 5 + k, y: 50 }, { x: 60, y: 20 + k }, 0.3),
        track({ x: 30 + (k % 4), y: 50 }, { x: 31 + (k % 4), y: 51 }, 0.2),
      ];
      for (const b of shapes) {
        expect(featureGap(a, b)).toBeCloseTo(allPairs(a, b), 9);
        expect(featureGap(b, a)).toBeCloseTo(allPairs(a, b), 9);
        cases++;
      }
    }
    expect(cases).toBe(150);
  });

  it("measures a pair once, so a redraw on every pan measures nothing", () => {
    const a = pour(star(500, 20, 2, 30, 50)), b = pour(star(500, 20, 2, 75, 50, 1));
    const first = { segments: 0 }, again = { segments: 0 };
    const d = featureGap(a, b, first);
    expect(featureGap(a, b, again)).toBe(d);
    expect(featureGap(b, a, again)).toBe(d);
    expect(first.segments).toBeGreaterThan(0);
    expect(again.segments).toBe(0);
  });
});

// A slotted pad's or via's readout names the slot by its width and length, where a round hole's names
// its drill (agni issue 2084). The ring is the land's narrow side less the slot's width, both halved.
describe("a slot's readout", () => {
  const set = featureSet(
    create(GetBoardFeaturesResponseSchema, {
      unitsPerMm: 1e6,
      features: [
        create(BoardFeatureSchema, {
          kind: BoardFeature_Kind.PAD, layer: "Through", net: "GND", refDes: "J2", pin: "SH", ax: n(10), ay: n(10), sizeX: n(1.0), sizeY: n(2.05), shape: "oval",
          drill: n(0.6), drillSlot: create(DrillSlotSchema, { length: n(1.65), rotationDeg: 90 }),
        }),
        create(BoardFeatureSchema, {
          kind: BoardFeature_Kind.VIA, layer: "Through", net: "GND", ax: n(20), ay: n(10), sizeX: n(1.0), sizeY: n(1.0), drill: n(0.6), fromLayer: "F.Cu", toLayer: "B.Cu",
          drillSlot: create(DrillSlotSchema, { length: n(1.65) }),
        }),
      ],
    }),
  );

  it("names a slotted pad's slot and keeps its ring to the slot's width", () => {
    const pad = featureAt(set, { x: 10, y: 10 }, 0)!.feature;
    expect(describeFeature(pad, "mm")).toBe("pad J2.SH 1.000 mm × 2.050 mm oval, slot 0.600 mm × 1.650 mm, ring 0.200 mm · Through · GND");
    expect(featureFacts(pad)).toMatchObject({ drill: 0.6, slotLength: 1.65 });
  });

  it("names a slotted via's slot in place of its drill", () => {
    const via = featureAt(set, { x: 20, y: 10 }, 0)!.feature;
    expect(describeFeature(via, "mm")).toBe("via slot 0.600 mm × 1.650 mm, pads 1.000 mm, ring 0.200 mm, F.Cu to B.Cu · Through · GND");
  });
});

// Four 2 mm pads at (1.5, 1.5) mm, alone on a board whose one outline edge runs along x + y = 0
// (agni issue 2105). A rect, a roundrect rounded by 0.5 mm, the same square with every corner cut
// 0.5 mm along its edges, and a 2 x 1 mm oval. Each is measured to its own copper, not its rectangle.
function cornerPads(shape: "rect" | "roundrect" | "chamfered" | "oval") {
  const at = 1.5;
  const cut = shape === "chamfered" ? poly([[0.5, 1], [1, 0.5], [2, 0.5], [2.5, 1], [2.5, 2], [2, 2.5], [1, 2.5], [0.5, 2]]).points : [];
  return featureSet(
    create(GetBoardFeaturesResponseSchema, {
      unitsPerMm: 1e6,
      outline: [poly([[-10, 10], [10, -10]])],
      features: [
        create(BoardFeatureSchema, {
          kind: BoardFeature_Kind.PAD, layer: "F.Cu", refDes: "U1", pin: "1", ax: n(at), ay: n(at), sizeX: n(2), sizeY: n(shape === "oval" ? 1 : 2),
          shape: shape === "chamfered" ? "rect" : shape, cornerRadius: shape === "roundrect" ? n(0.5) : 0n, outline: cut,
        }),
      ],
    }),
  );
}

describe("a pad's corners (agni issue 2105)", () => {
  // A point 0.05 mm out from the square's top-right corner on both axes.
  const p = { x: 2.55, y: 2.55 };
  it("measures a point off a corner to the pad's own edge", () => {
    expect(featureAt(cornerPads("rect"), p, 1)!.distance).toBeCloseTo(Math.hypot(0.05, 0.05), 6);
    expect(featureAt(cornerPads("roundrect"), p, 1)!.distance).toBeCloseTo(Math.hypot(0.55, 0.55) - 0.5, 6);
    expect(featureAt(cornerPads("chamfered"), p, 1)!.distance).toBeCloseTo((2.55 + 2.55 - 4.5) / Math.SQRT2, 6);
    // The oval's narrow side runs 0.5 mm each way from its centre, so its round end starts 0.5 mm in.
    expect(featureAt(cornerPads("oval"), { x: 2.5, y: 2 }, 1)!.distance).toBeCloseTo(Math.hypot(0.5, 0.5) - 0.5, 6);
  });

  it("reads a point inside the pad's rectangle but off its copper as outside", () => {
    expect(featureAt(cornerPads("rect"), { x: 2.45, y: 2.45 }, 0)?.distance).toBe(0);
    expect(featureAt(cornerPads("roundrect"), { x: 2.45, y: 2.45 }, 0)).toBeNull();
    expect(featureAt(cornerPads("chamfered"), { x: 2.45, y: 2.45 }, 0)).toBeNull();
  });

  it("measures the board edge from the pad's own corner", () => {
    const edge = (shape: "rect" | "roundrect" | "chamfered") => {
      const set = cornerPads(shape);
      return edgeDistance(set.features[0], set.outline)!;
    };
    expect(edge("rect")).toBeCloseTo(1 / Math.SQRT2, 6);
    expect(edge("roundrect")).toBeCloseTo(2 / Math.SQRT2 - 0.5, 6);
    expect(edge("chamfered")).toBeCloseTo(1.5 / Math.SQRT2, 6);
  });
});

// The Go gap code reads the same table (internal/geomath/gap_test.go), so the page's Measure and
// Properties agree with board.part_distance (agni issues 2176, 2177).
describe("featureGap against the shared table", () => {
  const path = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "internal", "geomath", "testdata", "featuregap.json");
  const table = JSON.parse(readFileSync(path, "utf8")) as { unitsPerMm: number; cases: { name: string; a: JsonValue; b: JsonValue; gap: number }[] };

  it("holds the cases", () => {
    expect(table.cases.length).toBeGreaterThanOrEqual(9);
  });

  for (const c of table.cases) {
    it(c.name, () => {
      const set = featureSet(create(GetBoardFeaturesResponseSchema, { unitsPerMm: table.unitsPerMm, features: [fromJson(BoardFeatureSchema, c.a), fromJson(BoardFeatureSchema, c.b)] }));
      expect(set.features).toHaveLength(2);
      const [a, b] = set.features;
      expect(featureGap(a, b)).toBeCloseTo(c.gap, 6);
      expect(featureGap(b, a)).toBeCloseTo(c.gap, 6);
    });
  }
});

describe("features under one point (agni issue 2176)", () => {
  const set = board();

  it("lists a via and the track under it, the via first", () => {
    const hits = featuresAt(set, { x: 10.1, y: 5.05 }, 0.05);
    expect(hits.map((h) => h.feature.kind)).toEqual(["via", "track"]);
    expect(featureAt(set, { x: 10.1, y: 5.05 }, 0.05)?.feature.kind).toBe("via");
  });

  it("never takes a point on a courtyard, and reads one's lines", () => {
    const yard = featureSet(
      create(GetBoardFeaturesResponseSchema, {
        unitsPerMm: 1e6,
        features: [create(BoardFeatureSchema, { kind: BoardFeature_Kind.COURTYARD, layer: "F.CrtYd", refDes: "U1", paths: [poly([[0, 0], [4, 0], [4, 2], [0, 2], [0, 0]])] })],
      }),
    );
    expect(yard.features[0].kind).toBe("courtyard");
    expect(yard.features[0].paths[0]).toHaveLength(5);
    expect(yard.features[0].box).toEqual({ minX: 0, minY: 0, maxX: 4, maxY: 2 });
    expect(featuresAt(yard, { x: 0, y: 1 }, 0.5)).toEqual([]);
    expect(describeFeature(yard.features[0], "mm")).toBe("courtyard U1 · F.CrtYd");
  });
});
