import { describe, it, expect } from "vitest";
import type { BoardLayerRow } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { LAYER_COLOURS_KEY, LayerColours, groupColours, layerColouring, normalHex, parseColours } from "./layercolours.js";

const rows = [
  { name: "F.Cu", kind: "copper", side: "front", color: "#c83434", svgSelector: '[data-layer="F.Cu"], .picks-front', groups: [6, 255] },
  { name: "Through", kind: "through", side: "", color: "#c2c2c2", svgSelector: ".through", groups: [9, 10] },
  { name: "Zones", kind: "zones", side: "", color: "#c83434", svgSelector: ".zones-front", groups: [14] },
  { name: "B.SilkS", kind: "silk", side: "back", color: "#e8b2a7", svgSelector: '[data-layer="B.SilkS"]', groups: [15] },
] as unknown as BoardLayerRow[];

function memoryStorage(): Storage {
  const m = new Map<string, string>();
  return {
    getItem: (k) => m.get(k) ?? null,
    setItem: (k, v) => void m.set(k, v),
    removeItem: (k) => void m.delete(k),
    clear: () => m.clear(),
    key: (i) => [...m.keys()][i] ?? null,
    get length() {
      return m.size;
    },
  };
}

describe("layerColouring", () => {
  it("recolours a row's fills and strokes of its own colour, scoped to the drawing", () => {
    const c = layerColouring(rows, new Map([["F.Cu", "#ff8800"]]), "#svg-view");
    expect(c.css.split("\n")).toEqual([
      '#svg-view :is([data-layer="F.Cu"], .picks-front)[fill="#c83434" i], #svg-view :is([data-layer="F.Cu"], .picks-front) [fill="#c83434" i] { fill: #ff8800; }',
      '#svg-view :is([data-layer="F.Cu"], .picks-front)[stroke="#c83434" i], #svg-view :is([data-layer="F.Cu"], .picks-front) [stroke="#c83434" i] { stroke: #ff8800; }',
    ]);
    expect(c.groups).toEqual([{ groups: [6, 255], from: "#c83434", to: "#ff8800" }]);
  });

  it("adds nothing for a row left alone, set to its own colour, or gathering other layers", () => {
    const c = layerColouring(rows, new Map([["B.SilkS", "#e8b2a7"], ["Zones", "#00ff00"]]), "#svg-view");
    expect(c).toEqual({ css: "", groups: [] });
  });
});

describe("groupColours", () => {
  it("recolours only the row's groups packed in the row's colour", () => {
    // Group 9 is the via copper and 10 the drill hole, packed in another colour, so the hole stays.
    const packed: string[] = [];
    packed[6] = "#C83434";
    packed[9] = "#c2c2c2";
    packed[10] = "#ffffff";
    packed[255] = "";
    const c = layerColouring(rows, new Map([["F.Cu", "#ff8800"], ["Through", "#123456"]]), "");
    expect([...groupColours(c.groups, packed)]).toEqual([
      [6, "#ff8800"],
      [9, "#123456"],
    ]);
  });
});

describe("LayerColours", () => {
  it("keeps a colour per row across pages and puts a row back on reset", () => {
    const storage = memoryStorage();
    const a = new LayerColours(storage);
    let heard = 0;
    a.subscribe(() => heard++);
    a.set("F.Cu", "#FF8800");
    a.set("F.Cu", "#ff8800");
    expect(heard).toBe(1);
    expect(new LayerColours(storage).get("F.Cu")).toBe("#ff8800");
    a.reset("F.Cu");
    expect(heard).toBe(2);
    expect(storage.getItem(LAYER_COLOURS_KEY)).toBeNull();
    expect(new LayerColours(storage).all.size).toBe(0);
  });

  it("ignores a value that is not #rrggbb", () => {
    const a = new LayerColours(memoryStorage());
    a.set("F.Cu", "red; } body { display: none");
    expect(a.all.size).toBe(0);
    expect(normalHex(" #ABCDEF ")).toBe("#abcdef");
  });

  it("reads back only the good entries of a stored value", () => {
    expect([...parseColours('{"F.Cu":"#ff8800","B.Cu":"blue","In1.Cu":7}')]).toEqual([["F.Cu", "#ff8800"]]);
    expect(parseColours("[1,2]").size).toBe(0);
    expect(parseColours("not json").size).toBe(0);
  });
});
