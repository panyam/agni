// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { BoardFeatureSchema, BoardFeature_Kind } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { CopperShapeSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_board_pb";
import { PolylineSchema, PointSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_pb";
import { GetBoardFeaturesResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import type { BoardMeasurer } from "./measure.js";
import { featureSet } from "./measurefeatures.js";
import { MeasureTool } from "./measuretool.js";
import { MOVES_PER_LINE } from "./measurestats.js";

// The view draws 100 px to the millimetre with the board's origin at the stage's corner, Y down.
const measurer: BoardMeasurer = {
  at: (x, y) => ({ at: { x: x / 100, y: -y / 100 }, pad: null }),
  client: (p) => ({ x: p.x * 100, y: -p.y * 100 }),
};
const px = (x: number, y: number) => [x * 100, -y * 100] as const;

const n = (mm: number) => BigInt(Math.round(mm * 1e6));
const ring = (pts: [number, number][]) => create(PolylineSchema, { points: pts.map(([x, y]) => create(PointSchema, { x: n(x), y: n(y) })) });

// J1's two pads at 2.54 mm pitch, and a via on a pour.
function features() {
  return featureSet(
    create(GetBoardFeaturesResponseSchema, {
      unitsPerMm: 1e6,
      features: [
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.PAD, layer: "Through", refDes: "J1", pin: "1", ax: n(10), ay: n(10), sizeX: n(1.7), sizeY: n(1.7), shape: "rect", drill: n(1) }),
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.PAD, layer: "Through", refDes: "J1", pin: "2", ax: n(10), ay: n(7.46), sizeX: n(1.7), sizeY: n(1.7), shape: "circle", drill: n(1) }),
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.VIA, layer: "Through", net: "GND", ax: n(30), ay: n(5), sizeX: n(0.6), sizeY: n(0.6), drill: n(0.3) }),
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.POUR, layer: "B.Cu", net: "GND", area: 100e12, pour: create(CopperShapeSchema, { outline: ring([[25, 0], [35, 0], [35, 10], [25, 10]]) }) }),
        create(BoardFeatureSchema, { kind: BoardFeature_Kind.PAD, layer: "F.Cu", refDes: "U1", pin: "1", ax: n(40), ay: n(5), sizeX: n(1), sizeY: n(1), shape: "rect" }),
      ],
    }),
  );
}

const stages: HTMLElement[] = [];
afterEach(() => {
  for (const s of stages.splice(0)) {
    s.dispatchEvent(new MouseEvent("mouseleave"));
    s.remove();
  }
});

function tool(): { tool: MeasureTool; stage: HTMLElement; text: () => string } {
  const stage = document.createElement("div");
  document.body.appendChild(stage);
  stages.push(stage);
  const t = new MeasureTool(stage, () => measurer);
  t.setFeatures(features());
  t.setActive(true);
  return { tool: t, stage, text: () => stage.querySelector("[data-measure]")!.textContent ?? "" };
}

const move = (stage: HTMLElement, x: number, y: number) => stage.dispatchEvent(new MouseEvent("mousemove", { clientX: x, clientY: y }));
const tab = (shiftKey = false) => document.dispatchEvent(new KeyboardEvent("keydown", { key: "Tab", shiftKey, cancelable: true }));

describe("MeasureTool between two features (agni issue 2176)", () => {
  it("gives two pads' pitch, the gap between their copper edges and the angle", () => {
    const { tool: t, text } = tool();
    t.click(...px(10.2, 10.3));
    t.click(...px(10.1, 7.4));
    expect(text()).toContain("2.540 mm centre to centre  gap 0.840 mm  270.0°");
  });

  it("gives no gap when an end is a free point", () => {
    const { tool: t, text } = tool();
    t.click(...px(10.2, 10.3));
    t.click(...px(20, 20));
    expect(text()).not.toContain("gap");
    expect(text()).toContain("°");
  });

  it("lists a via and the pour under it, and Tab moves the point just set to the pour", () => {
    const { tool: t, stage, text } = tool();
    move(stage, ...px(30.05, 5.05));
    expect(stage.querySelector<HTMLElement>("[data-measure]")!.dataset.measureChoices).toBe("2");
    expect(text()).toContain("(1 of 2: via, pour; Tab to switch)");
    move(stage, ...px(40, 5.2));
    t.click(...px(40, 5.2));
    move(stage, ...px(30.05, 5.05));
    t.click(...px(30.05, 5.05));
    // The via's edge sits 0.3 mm from its centre at x 30, so 9.2 mm from the pad's near edge at 39.5.
    expect(text()).toContain("gap 9.200 mm");
    tab();
    expect(text()).toContain("(2 of 2: via, pour; Tab to switch)");
    // The pour's edge at x 35 lies 4.5 mm from the pad's.
    expect(text()).toContain("gap 4.500 mm");
    tab(true);
    expect(text()).toContain("gap 9.200 mm");
  });

  it("leaves Tab alone over a single feature, and once the cursor leaves the view", () => {
    const { stage } = tool();
    const pressed = () => {
      const e = new KeyboardEvent("keydown", { key: "Tab", cancelable: true });
      document.dispatchEvent(e);
      return e.defaultPrevented;
    };
    move(stage, ...px(40, 5.2));
    expect(pressed()).toBe(false);
    move(stage, ...px(30.05, 5.05));
    expect(pressed()).toBe(true);
    stage.dispatchEvent(new MouseEvent("mouseleave"));
    expect(pressed()).toBe(false);
  });
});

// agni issue 2181: a reader on a board we cannot see sends the console's line, numbers alone.
describe("MeasureTool's console line", () => {
  it("logs what the readout cost once a run of moves ends, and nothing while Measure is off", () => {
    const info = vi.spyOn(console, "info").mockImplementation(() => {});
    try {
      const { tool: t, stage } = tool();
      for (let i = 0; i < MOVES_PER_LINE; i++) move(stage, ...px(30, 5));
      expect(info).toHaveBeenCalledTimes(1);
      // The via and the pour hold the point in their boxes, and the pour's test walks its 4 edges.
      expect(info.mock.calls[0][0]).toMatch(/^agni measure: 120 moves, handler median [\d.]+ ms, p95 [\d.]+ ms, worst [\d.]+ ms; of 5 features, 2 tested per move at p95 \(most 2\); pour edges walked per move median 4, p95 4 \(most 4\); the view's snap ran on 0 moves; the readout took median [\d.]+ ms, p95 [\d.]+ ms, worst [\d.]+ ms, and tested \d+ board-edge segments per move at p95 \(most \d+\)$/);
      t.setActive(false);
      for (let i = 0; i < MOVES_PER_LINE; i++) move(stage, ...px(30, 5));
      expect(info).toHaveBeenCalledTimes(1);
    } finally {
      info.mockRestore();
    }
  });
});
