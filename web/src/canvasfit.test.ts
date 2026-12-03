// @vitest-environment jsdom
import { describe, it, expect, beforeEach, afterEach, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { CanvasComponent } from "./canvas.js";
import { boundsOfShown } from "./camera.js";
import { PackedSheetSchema, type PackedSheet } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { KIND_LINE_STRIP } from "./packed.js";
import { fakeGl } from "./fakegl.js";

// A board's documentation row, such as Allegro's drawing sheet, can draw far off the board (agni
// issue 2093). A fit frames the rows the reader shows, so a shown row is in view and a hidden one
// does not shrink the board.

const BOARD = 13; // a board layer's group
const DOC = 20; // a documentation row's group

// board is a sheet of two lines: the board's, from (0,0) to (1000,1000), and the drawing sheet's,
// from (100000,100000) to (101000,101000).
function board(): PackedSheet {
  const v = new ArrayBuffer(32);
  new Int32Array(v).set([0, 0, 1000, 1000, 100000, 100000, 101000, 101000]);
  const p = new DataView(new ArrayBuffer(24));
  [BOARD, DOC].forEach((group, i) => {
    p.setUint8(i * 12, KIND_LINE_STRIP);
    p.setUint8(i * 12 + 1, group);
    p.setUint32(i * 12 + 4, i * 2, true);
    p.setUint32(i * 12 + 8, 2, true);
  });
  const colors = Array.from({ length: 32 }, () => "#000000");
  return create(PackedSheetSchema, { sheetId: "board", vertices: new Uint8Array(v), primitives: new Uint8Array(p.buffer), groupColors: colors, backgroundColor: "#ffffff" });
}

// boardOnly is board() before its documentation row was fetched: the board's line alone.
function boardOnly(): PackedSheet {
  const v = new ArrayBuffer(16);
  new Int32Array(v).set([0, 0, 1000, 1000]);
  const p = new DataView(new ArrayBuffer(12));
  p.setUint8(0, KIND_LINE_STRIP);
  p.setUint8(1, BOARD);
  p.setUint32(4, 0, true);
  p.setUint32(8, 2, true);
  const colors = Array.from({ length: 32 }, () => "#000000");
  return create(PackedSheetSchema, { sheetId: "board", vertices: new Uint8Array(v), primitives: new Uint8Array(p.buffer), groupColors: colors, backgroundColor: "#ffffff" });
}

function mount(): CanvasComponent {
  const f = fakeGl();
  const canvas = document.createElement("canvas");
  canvas.getContext = (() => f.gl) as unknown as HTMLCanvasElement["getContext"];
  document.body.appendChild(canvas);
  const c = new CanvasComponent("c", canvas);
  c.textHost = document.createElement("div");
  c.readout = null;
  c.activate();
  return c;
}

describe("boundsOfShown", () => {
  const vertices = Int32Array.from([0, 0, 1000, 1000, 100000, 100000, 101000, 101000]);
  const primitives = [
    { group: BOARD, firstVertex: 0, count: 2 },
    { group: DOC, firstVertex: 2, count: 2 },
  ];
  it("bounds the shown groups' vertices alone", () => {
    expect(boundsOfShown(vertices, primitives, new Set([DOC]))).toEqual({ minX: 0, minY: 0, maxX: 1000, maxY: 1000 });
    expect(boundsOfShown(vertices, primitives, new Set())).toEqual({ minX: 0, minY: 0, maxX: 101000, maxY: 101000 });
    expect(boundsOfShown(vertices, primitives, new Set([BOARD]))).toEqual({ minX: 100000, minY: 100000, maxX: 101000, maxY: 101000 });
  });
  it("bounds every vertex when every group is hidden", () => {
    expect(boundsOfShown(vertices, primitives, new Set([BOARD, DOC]))).toEqual({ minX: 0, minY: 0, maxX: 101000, maxY: 101000 });
  });
});

describe("a board's fit", () => {
  beforeEach(() => {
    vi.stubGlobal("requestAnimationFrame", () => 1);
    vi.stubGlobal("cancelAnimationFrame", () => {});
  });
  afterEach(() => vi.unstubAllGlobals());

  it("frames the board with the documentation row hidden, and the row too once it is shown", () => {
    const c = mount();
    c.setHiddenGroups([DOC]);
    c.showSheet(board());
    expect(c.getView()).toMatchObject({ centerX: 500, centerY: 500 });
    const tight = c.getView()!.worldPerPixel;
    c.setHiddenGroups([]);
    expect(c.getView()).toMatchObject({ centerX: 50500, centerY: 50500 });
    expect(c.getView()!.worldPerPixel).toBeGreaterThan(50 * tight);
    c.setHiddenGroups([DOC]);
    expect(c.getView()).toMatchObject({ centerX: 500, centerY: 500, worldPerPixel: tight });
  });

  it("leaves a view the reader moved where it is", () => {
    const c = mount();
    c.setHiddenGroups([DOC]);
    c.showSheet(board());
    const moved = { centerX: 123, centerY: 456, worldPerPixel: 7 };
    c.setView(moved);
    c.setHiddenGroups([]);
    expect(c.getView()).toEqual(moved);
  });

  // Showing a row the canvas never fetched redraws the board with it (agni issue 2105). An untouched
  // view refits to frame it, and a moved view stays where the reader left it.
  it("refits an untouched view when a fetched row is drawn in, and keeps a moved one", () => {
    const c = mount();
    c.setHiddenGroups([]);
    c.showSheet(boardOnly());
    expect(c.getView()).toMatchObject({ centerX: 500, centerY: 500 });
    c.showSheet(board(), { keepStack: true });
    expect(c.getView()).toMatchObject({ centerX: 50500, centerY: 50500 });

    const m = mount();
    m.setHiddenGroups([]);
    m.showSheet(boardOnly());
    const moved = { centerX: 123, centerY: 456, worldPerPixel: 7 };
    m.setView(moved);
    m.showSheet(board(), { keepStack: true });
    expect(m.getView()).toEqual(moved);
    m.setHiddenGroups([DOC]);
    expect(m.getView()).toEqual(moved);
  });
});
