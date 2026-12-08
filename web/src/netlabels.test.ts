import { describe, expect, it } from "vitest";
import type { BoardPoint } from "./measure.js";
import type { Feature } from "./measurefeatures.js";
import { affineFrom, corners, inRings, nameRuns, overlaps, placeNetLabels, readable, shortNetName, type Affine } from "./netlabels.js";

const P = (x: number, y: number): BoardPoint => ({ x, y });

function feature(f: Partial<Feature> & Pick<Feature, "kind" | "net">): Feature {
  const base: Feature = {
    layer: "F.Cu",
    ref: "",
    pin: "",
    a: P(0, 0),
    b: P(0, 0),
    c: P(0, 0),
    width: 0,
    radius: 0,
    length: 0,
    sizeX: 0,
    sizeY: 0,
    rotationDeg: 0,
    shape: "",
    cornerRadius: 0,
    outline: [],
    drill: 0,
    slotLength: 0,
    lands: [],
    from: "",
    to: "",
    area: 0,
    rings: [],
    paths: [],
    box: { minX: 0, minY: 0, maxX: 0, maxY: 0 },
    ...f,
  };
  const pts = base.kind === "pour" ? base.rings[0] : base.kind === "track" ? [base.a, base.b] : base.kind === "arc" ? [P(base.c.x - base.radius, base.c.y - base.radius), P(base.c.x + base.radius, base.c.y + base.radius)] : [base.a];
  const reach = Math.max(base.width, base.sizeX, base.sizeY, ...base.lands.map((l) => l.size));
  base.box = {
    minX: Math.min(...pts.map((p) => p.x)) - reach,
    maxX: Math.max(...pts.map((p) => p.x)) + reach,
    minY: Math.min(...pts.map((p) => p.y)) - reach,
    maxY: Math.max(...pts.map((p) => p.y)) + reach,
  };
  return base;
}

// zoom maps the board at s pixels per millimetre, y down as a screen runs, with the board's origin at
// the view's top-left.
const zoom = (s: number): Affine => ({ a: s, b: 0, c: 0, d: s, e: 0, f: 0 });
const view = { width: 800, height: 600 };
const all = () => true;

describe("shortNetName", () => {
  it("keeps a hierarchical net's last segment", () => {
    expect(shortNetName("/USB Hub/USBC4_D+")).toBe("USBC4_D+");
    expect(shortNetName("GND")).toBe("GND");
    expect(shortNetName("/Power/")).toBe("Power");
    expect(shortNetName("/")).toBe("/");
  });
});

describe("nameRuns", () => {
  it("splits a name by KiCad's markup", () => {
    expect(nameRuns("GND")).toEqual([{ text: "GND", kind: 0 }]);
    expect(nameRuns("USBC3_RX_{2}+")).toEqual([
      { text: "USBC3_RX", kind: 0 },
      { text: "2", kind: 2 },
      { text: "+", kind: 0 },
    ]);
    expect(nameRuns("~{RESET}")).toEqual([{ text: "RESET", kind: 1 }]);
    expect(nameRuns("V^{+}")).toEqual([
      { text: "V", kind: 0 },
      { text: "+", kind: 3 },
    ]);
    expect(nameRuns("A{slash}B")).toEqual([{ text: "A/B", kind: 0 }]);
    expect(nameRuns("X_{open")).toEqual([{ text: "X_{open", kind: 0 }]);
  });

  it("draws a marked name's text without its markers", () => {
    const t = feature({ kind: "track", net: "/USB/USBC3_RX_{2}+", a: P(0, 5), b: P(30, 5), width: 0.5 });
    const [l] = placeNetLabels([t], all, zoom(40), { width: 1600, height: 400 });
    expect(l.text).toBe("USBC3_RX2+");
    expect(l.runs.map((r) => r.kind)).toEqual([0, 2, 0]);
  });
});

describe("readable", () => {
  it("turns any angle into (-90, 90]", () => {
    expect(readable(0)).toBe(0);
    expect(readable(90)).toBe(90);
    expect(readable(180)).toBe(0);
    expect(readable(-90)).toBe(90);
    expect(readable(135)).toBe(-45);
    expect(readable(-135)).toBe(45);
    expect(readable(270)).toBe(90);
  });
});

describe("placeNetLabels", () => {
  const track = feature({ kind: "track", net: "/USB Hub/USBC4_D+", a: P(10, 10), b: P(40, 10), width: 0.3 });

  it("names a track once the zoom makes it wide and long enough", () => {
    expect(placeNetLabels([track], all, zoom(10), view)).toEqual([]);
    const [l] = placeNetLabels([track], all, zoom(40), { width: 2000, height: 1000 });
    expect(l).toMatchObject({ text: "USBC4_D+", net: "/USB Hub/USBC4_D+", kind: "track", angle: 0, y: 400 });
    expect(l.x).toBeCloseTo(1000);
    expect(l.size).toBeCloseTo(9);
  });

  it("drops a name that would run past its track", () => {
    const short = feature({ kind: "track", net: "A_VERY_LONG_NET_NAME", a: P(10, 10), b: P(11, 10), width: 0.3 });
    expect(placeNetLabels([short], all, zoom(40), view)).toEqual([]);
  });

  it("names the part of a long track on screen", () => {
    const long = feature({ kind: "track", net: "CLK", a: P(-100, 5), b: P(100, 5), width: 0.5 });
    const [l] = placeNetLabels([long], all, zoom(40), view);
    expect(l.x).toBeCloseTo(400);
    expect(l.y).toBeCloseTo(200);
  });

  it("turns a track's name along it and never upside down", () => {
    const up = feature({ kind: "track", net: "SDA", a: P(5, 15), b: P(15, 5), width: 0.5 });
    const down = feature({ kind: "track", net: "SDA", a: P(15, 5), b: P(5, 15), width: 0.5 });
    const [u] = placeNetLabels([up], all, zoom(30), view);
    const [d] = placeNetLabels([down], all, zoom(30), view);
    expect(u.angle).toBeCloseTo(-45);
    expect(d.angle).toBeCloseTo(-45);
  });

  it("reads a flipped board's names the right way round", () => {
    const flipped: Affine = { a: -30, b: 0, c: 0, d: 30, e: 800, f: 0 };
    const [l] = placeNetLabels([feature({ kind: "track", net: "SCL", a: P(5, 10), b: P(20, 10), width: 0.5 })], all, flipped, view);
    expect(l.angle).toBeCloseTo(0);
    expect(l.x).toBeCloseTo(800 - 12.5 * 30);
  });

  it("drops the second of two names that overlap", () => {
    const a = feature({ kind: "track", net: "NET_A", a: P(5, 10), b: P(25, 10), width: 0.5 });
    const b = feature({ kind: "track", net: "NET_B", a: P(5, 10.2), b: P(25, 10.2), width: 0.4 });
    const labels = placeNetLabels([a, b], all, zoom(30), view);
    expect(labels.map((l) => l.text)).toEqual(["NET_A"]);
  });

  it("keeps two names of one net apart", () => {
    const a = feature({ kind: "track", net: "GND", a: P(1, 5), b: P(8, 5), width: 0.5 });
    const b = feature({ kind: "track", net: "GND", a: P(1, 8), b: P(8, 8), width: 0.5 });
    const c = feature({ kind: "track", net: "GND", a: P(1, 18), b: P(8, 18), width: 0.5 });
    expect(placeNetLabels([a, b, c], all, zoom(30), view).map((l) => l.y)).toEqual([150, 540]);
  });

  it("names nothing on a row the reader hides", () => {
    expect(placeNetLabels([track], (f) => f.layer !== "F.Cu", zoom(40), { width: 2000, height: 1000 })).toEqual([]);
  });

  it("names a pad along its long side, and a via at its centre", () => {
    const pad = feature({ kind: "pad", net: "VBUS", a: P(10, 10), sizeX: 0.8, sizeY: 2.4 });
    const via = feature({ kind: "via", net: "VBUS", a: P(5, 5), sizeX: 0.6, lands: [{ layer: "F.Cu", size: 0.6 }] });
    const [p] = placeNetLabels([pad], all, zoom(40), view);
    expect(p).toMatchObject({ kind: "pad", x: 400, y: 400 });
    expect(Math.abs(p.angle)).toBeCloseTo(90);
    expect(placeNetLabels([via], all, zoom(40), view)).toEqual([]);
    expect(placeNetLabels([via], all, zoom(120), view)[0]).toMatchObject({ kind: "via", x: 600, y: 600, angle: 0 });
  });

  it("puts a pour's names on its copper and never in a hole", () => {
    const pour = feature({
      kind: "pour",
      net: "GND",
      area: 400,
      rings: [
        [P(0, 0), P(40, 0), P(40, 30), P(0, 30)],
        [P(5, 5), P(35, 5), P(35, 25), P(5, 25)],
      ],
    });
    const labels = placeNetLabels([pour], all, zoom(20), view, { pourSpacingPx: 40, sameNetPx: 0 });
    expect(labels.length).toBeGreaterThan(0);
    for (const l of labels) {
      const p = P(l.x / 20, l.y / 20);
      expect(inRings(pour.rings, p), `${p.x},${p.y}`).toBe(true);
    }
  });

  it("places an arc's name at its middle, along it", () => {
    // A quarter circle of radius 10 about (20, 20), from (30, 20) to (20, 30).
    const arc = feature({ kind: "arc", net: "RF", a: P(30, 20), b: P(20, 30), c: P(20, 20), radius: 10, length: (Math.PI * 10) / 2, width: 0.5 });
    const [l] = placeNetLabels([arc], all, zoom(20), view);
    expect(l.x).toBeCloseTo((20 + 10 * Math.SQRT1_2) * 20);
    expect(l.y).toBeCloseTo((20 + 10 * Math.SQRT1_2) * 20);
    expect(l.angle).toBeCloseTo(-45);
  });
});

describe("geometry helpers", () => {
  it("reads an affine map from three points", () => {
    const m = affineFrom((p) => ({ x: 5 - 2 * p.x, y: 7 + 3 * p.y }));
    expect(m).toEqual({ a: -2, b: 0, c: 0, d: 3, e: 5, f: 7 });
  });

  it("tells turned boxes apart", () => {
    const a = corners({ net: "", text: "", runs: [], kind: "track", x: 0, y: 0, angle: 45, size: 4, width: 40 });
    const b = corners({ net: "", text: "", runs: [], kind: "track", x: 0, y: 20, angle: 45, size: 4, width: 40 });
    const c = corners({ net: "", text: "", runs: [], kind: "track", x: 20, y: 0, angle: 0, size: 4, width: 40 });
    expect(overlaps(a, b)).toBe(false);
    expect(overlaps(a, c)).toBe(true);
  });
});
