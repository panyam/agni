import { describe, expect, it } from "vitest";
import { create } from "@bufbuild/protobuf";
import { BoardDrillSpanSchema, BoardStackViewSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { BARREL_SIDES, HOLE_FLOATS, SLAB_ALPHA, barrelPoint, barrelSides, boundaryEdges, stackGeometry } from "./stackgl.js";
import { layoutStack } from "./stacklayout.js";
import { PRESETS, StackCamera } from "./stackcamera.js";
import { hitBarrel } from "./stackpick.js";
import { jetsonRows } from "./teststack.js";

// The blind-via fixture's three spans (core/render/testdata/blind-via.kicad_pcb), on Jetson's stack,
// each with the depths the engine serves for it (render.BoardStack, agni issue 1635), and a fourth
// span to a layer the stack lacks, which the engine leaves without depths.
function view() {
  const row = (layer: string) => jetsonRows().find((r) => r.layer === layer)!;
  const span = (from: string, to: string, x: number, d: number, net: string) =>
    create(BoardDrillSpanSchema, { layerFrom: from, layerTo: to, xy: [x, -3e6], diameter: [d], net: [net], topMm: row(from).topMm, bottomMm: row(to).bottomMm });
  return create(BoardStackViewSchema, {
    unitsPerMm: 1e6,
    outlineTris: [0, 0, 20e6, 0, 20e6, 10e6],
    drills: [
      span("F.Cu", "B.Cu", 4e6, 0.3e6, "THRU"),
      span("F.Cu", "In1.Cu", 8e6, 0.2e6, "BLIND"),
      span("In1.Cu", "In2.Cu", 12e6, 0.2e6, "BURIED"),
      create(BoardDrillSpanSchema, { layerFrom: "F.Cu", layerTo: "Nowhere", xy: [16e6, -3e6], diameter: [0.2e6], net: ["LOST"] }),
    ],
  });
}

describe("the stack's barrels and slabs", () => {
  const rows = jetsonRows();
  rows.forEach((r) => (r.color = r.kind === "dielectric" ? "#b59a5b" : r.kind === "mask" ? "#2f7d3b" : "#c83434"));
  const layout = layoutStack(rows);
  const g = stackGeometry(view(), layout, 1e6, -5e6);
  const hole = (net: string) => {
    const i = g.nets.indexOf(net);
    const row = Array.from(g.holes.slice(i * HOLE_FLOATS, (i + 1) * HOLE_FLOATS));
    return { x: row[0], y: row[1], r: row[2], top: row[3], bottom: row[4] };
  };
  const plane = (layer: string) => layout.planes.find((p) => p.layer === layer)!;

  it("stands each barrel at its span's served depths, and draws none for a span with no depths", () => {
    expect(g.nets).not.toContain("LOST");
    const blind = hole("BLIND");
    expect(blind.top).toBeCloseTo(plane("F.Cu").top, 6);
    expect(blind.bottom).toBeCloseTo(plane("In1.Cu").bottom, 6);
    expect(blind.bottom).toBeLessThan(plane("In2.Cu").top);
    const buried = hole("BURIED");
    expect(buried.top).toBeCloseTo(plane("In1.Cu").top, 6);
    expect(buried.bottom).toBeCloseTo(plane("In2.Cu").bottom, 6);
    const thru = hole("THRU");
    expect(thru.top).toBeCloseTo(plane("F.Cu").top, 6);
    expect(thru.bottom).toBeCloseTo(plane("B.Cu").bottom, 6);
  });

  it("places each hole rebased to the packed sheet's origin, at its radius", () => {
    expect(g.nets).toEqual(["THRU", "BLIND", "BURIED"]);
    expect(hole("BLIND")).toMatchObject({ x: 7e6, y: 2e6, r: 0.1e6 });
  });

  it("draws every barrel from one cylinder whose sides run from the top end to the bottom end", () => {
    const sides = barrelSides();
    expect(sides.length / 3).toBe(BARREL_SIDES * 6);
    const ends = new Set<number>();
    for (let i = 0; i < sides.length; i += 3) {
      expect(Math.hypot(sides[i], sides[i + 1])).toBeCloseTo(1, 6);
      ends.add(sides[i + 2]);
    }
    expect([...ends].sort()).toEqual([0, 1]);
  });

  it("fills one slab face for each dielectric and mask, in the row's colour", () => {
    const slabs = layout.planes.filter((p) => SLAB_ALPHA[p.kind] !== undefined);
    expect(slabs).toHaveLength(14);
    expect(g.faces).toHaveLength(14);
    expect(g.faces.every((f) => f.count === 3)).toBe(true);
    expect(g.faces.map((f) => f.color)).toEqual(slabs.map((p) => p.color));
  });
});

// The board look's edge wall runs round the outline and round each hole cut in it, from the top face
// to the bottom one (agni issue 1607). A 4 by 4 square with a 2 by 2 hole in its middle has eight
// edges, made of eight triangles that join the two squares.
describe("the board's edge wall", () => {
  const ring = (a: number, b: number) => [
    [a, a],
    [b, a],
    [b, b],
    [a, b],
  ];
  const outer = ring(0, 4);
  const inner = ring(1, 3);
  const tris: number[] = [];
  for (let i = 0; i < 4; i++) {
    const [o0, o1, n0, n1] = [outer[i], outer[(i + 1) % 4], inner[i], inner[(i + 1) % 4]];
    tris.push(...o0, ...o1, ...n1, ...o0, ...n1, ...n0);
  }

  it("finds the outline's and the hole's edges and no edge between two triangles", () => {
    const edges = boundaryEdges(tris);
    expect(edges.length).toBe(8);
    const onBoundary = (x: number, y: number) => x === 0 || x === 4 || y === 0 || y === 4 || x === 1 || x === 3 || y === 1 || y === 3;
    for (const [ax, ay, bx, by] of edges) expect(onBoundary((ax + bx) / 2, (ay + by) / 2) && (ax === bx || ay === by)).toBe(true);
  });

  it("stands a wall of two triangles on each edge, from depth 0 to the stack's total", () => {
    const rows = jetsonRows();
    const layout = layoutStack(rows);
    const g = stackGeometry(create(BoardStackViewSchema, { unitsPerMm: 1, outlineTris: tris }), layout, 0, 0);
    expect(g.boardWall.count).toBe(8 * 6);
    const depths = new Set<number>();
    for (let v = g.boardWall.first; v < g.boardWall.first + g.boardWall.count; v++) depths.add(g.slabs[3 * v + 2]);
    expect([...depths].sort((a, b) => a - b)).toEqual([0, layout.totalMm].sort((a, b) => a - b).map((d) => Math.fround(d)));
  });
});

// A click on a barrel of the blind-via fixture picks its net (agni issue 1607). The barrels stand at
// their spans' depths at the board's true scale, a nanometre a world unit, as x and y are.
describe("picking the blind-via fixture's barrels", () => {
  const layout = layoutStack(jetsonRows());
  const g = stackGeometry(view(), layout, 1e6, -5e6);
  const perMm = 1e6;
  const barrels = g.nets.map((net, i) => {
    const h = g.holes.slice(i * HOLE_FLOATS, (i + 1) * HOLE_FLOATS);
    return { x: h[0], y: h[1], r: h[2], zTop: -h[3] * perMm, zBottom: -h[4] * perMm, net };
  });
  const cam = new StackCamera({ x: 8e6, y: 2e6, z: 0 }, 12e6);
  cam.setViewport(1000, 800);
  cam.setPose(PRESETS.front);
  cam.fit();
  cam.zoomAt(500, 400, 40);

  it("picks each barrel's own net at its middle, seen from the front", () => {
    for (const b of barrels) {
      const at = cam.project({ x: b.x, y: b.y, z: (b.zTop + b.zBottom) / 2 });
      expect(hitBarrel(cam, barrels, at.x, at.y)?.net).toBe(b.net);
    }
  });

  it("misses below a blind via's barrel, where it ends", () => {
    const blind = barrels.find((b) => b.net === "BLIND")!;
    const below = cam.project({ x: blind.x, y: blind.y, z: blind.zBottom - (blind.zTop - blind.zBottom) });
    expect(hitBarrel(cam, [blind], below.x, below.y)).toBeNull();
  });
});

// A slotted hole's barrel is a stadium prism, its width across and its length along its axis (agni
// issue 2084). The span's slot fields give the length and the angle on the board. A round hole beside
// it keeps a cylinder.
describe("a slot's barrel", () => {
  const rows = jetsonRows();
  const layout = layoutStack(rows);
  const row = (layer: string) => rows.find((r) => r.layer === layer)!;
  const v = create(BoardStackViewSchema, {
    unitsPerMm: 1e6,
    drills: [
      create(BoardDrillSpanSchema, {
        layerFrom: "F.Cu", layerTo: "B.Cu", xy: [10e6, 10e6, 20e6, 10e6], diameter: [0.6e6, 0.3e6], net: ["SLOT", "ROUND"],
        slotLength: [1.65e6, 0], slotDeg: [90, 0], topMm: row("F.Cu").topMm, bottomMm: row("B.Cu").bottomMm,
      }),
    ],
  });
  const g = stackGeometry(v, layout, 0, 0);
  const rowOf = (i: number) => g.holes.slice(i * HOLE_FLOATS, (i + 1) * HOLE_FLOATS);
  const outline = (i: number) => {
    const sides = barrelSides();
    const pts: { x: number; y: number }[] = [];
    for (let k = 0; k < sides.length; k += 3) pts.push(barrelPoint(sides[k], sides[k + 1], rowOf(i)));
    return pts;
  };

  it("carries the slot's half length beyond its width and its angle in the hole's row", () => {
    const slot = rowOf(0);
    expect(slot[5]).toBeCloseTo((1.65e6 - 0.6e6) / 2, 0);
    expect(slot[6]).toBeCloseTo(Math.PI / 2, 6);
    expect(rowOf(1)[5]).toBe(0);
  });

  it("stands a slot's barrel as a stadium along its axis, and a round hole's as a cylinder", () => {
    const pts = outline(0);
    const along = pts.map((p) => Math.abs(p.y - 10e6));
    const across = pts.map((p) => Math.abs(p.x - 10e6));
    // The slot stands upright, so it reaches near half its length along y and half its width along x.
    expect(Math.max(...along)).toBeGreaterThan(0.75e6);
    expect(Math.max(...along)).toBeLessThanOrEqual(0.825e6 + 1);
    expect(Math.max(...across)).toBeLessThanOrEqual(0.3e6 + 1);
    // Every point lies on the stadium's edge, within the polygon's sag of its round ends.
    const half = (1.65e6 - 0.6e6) / 2;
    for (const p of pts) {
      const dy = Math.max(0, Math.abs(p.y - 10e6) - half);
      const d = Math.hypot(p.x - 10e6, dy);
      expect(d).toBeLessThanOrEqual(0.3e6 + 1);
      expect(d).toBeGreaterThanOrEqual(0.3e6 * Math.cos(Math.PI / BARREL_SIDES) - 1);
    }
    for (const p of outline(1)) expect(Math.hypot(p.x - 20e6, p.y - 10e6)).toBeCloseTo(0.15e6, 0);
  });
});

// A click on a slot's barrel near its end picks the slot's net, where a cylinder of its width would
// miss (agni issue 2084). The slot is 0.6 by 1.65 mm and runs along x, seen from the front.
describe("picking a slot's barrel", () => {
  const layout = layoutStack(jetsonRows());
  const row = (layer: string) => jetsonRows().find((r) => r.layer === layer)!;
  const v = create(BoardStackViewSchema, {
    unitsPerMm: 1e6,
    drills: [
      create(BoardDrillSpanSchema, {
        layerFrom: "F.Cu", layerTo: "B.Cu", xy: [8e6, 2e6], diameter: [0.6e6], net: ["SLOT"], slotLength: [1.65e6], slotDeg: [0],
        topMm: row("F.Cu").topMm, bottomMm: row("B.Cu").bottomMm,
      }),
    ],
  });
  const g = stackGeometry(v, layout, 0, 0);
  const h = g.holes.slice(0, HOLE_FLOATS);
  const barrel = { x: h[0], y: h[1], r: h[2], zTop: -h[3] * 1e6, zBottom: -h[4] * 1e6, half: h[5], angle: h[6], net: "SLOT" };
  const cam = new StackCamera({ x: 8e6, y: 2e6, z: 0 }, 12e6);
  cam.setViewport(1000, 800);
  cam.setPose(PRESETS.front);
  cam.fit();
  cam.zoomAt(500, 400, 40);
  const mid = (barrel.zTop + barrel.zBottom) / 2;

  it("picks 0.6 mm along the slot's axis and misses past its end", () => {
    const along = cam.project({ x: 8.6e6, y: 2e6, z: mid });
    expect(hitBarrel(cam, [barrel], along.x, along.y)?.net).toBe("SLOT");
    const past = cam.project({ x: 9.1e6, y: 2e6, z: mid });
    expect(hitBarrel(cam, [barrel], past.x, past.y)).toBeNull();
  });
});
