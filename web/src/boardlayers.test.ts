import { describe, it, expect } from "vitest";
import { EVERY_LAYER_KEY, EveryLayerSetting, carrySide, defaultHidden, filterRows, singleHidden, stepRow, everyLayerForced, layerHiding, openHidden, sideRows, layersKey, parseHidden, presetHidden, soloHidden, storageLayers, toggled } from "./boardlayers.js";
import type { BoardLayerRow } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";

const rows = [
  { name: "F.Cu", kind: "copper", side: "front", color: "", svgSelector: '[data-layer="F.Cu"], .picks-front', groups: [6] },
  { name: "In1.Cu", kind: "copper", side: "inner", color: "", svgSelector: '[data-layer="In1.Cu"]', groups: [13, 14] },
  { name: "B.Cu", kind: "copper", side: "back", color: "", svgSelector: '[data-layer="B.Cu"]', groups: [7] },
  { name: "Zones", kind: "zones", side: "", color: "", svgSelector: ".zones-front, .zones-inner", groups: [14] },
  { name: "B.SilkS", kind: "silk", side: "back", color: "", svgSelector: '[data-layer="B.SilkS"]', groups: [15] },
] as unknown as BoardLayerRow[];

const sorted = (s: Set<string>) => [...s].sort();

describe("board layer presets", () => {
  it("hides the other side and the inner layers, and keeps the rows of both sides", () => {
    expect(sorted(presetHidden(rows, "front"))).toEqual(["B.Cu", "B.SilkS", "In1.Cu"]);
    expect(sorted(presetHidden(rows, "back"))).toEqual(["F.Cu", "In1.Cu"]);
    expect(sorted(presetHidden(rows, "all"))).toEqual([]);
    expect(presetHidden(rows, "none").size).toBe(rows.length);
  });

  it("shows one row alone and flips one row", () => {
    expect(sorted(soloHidden(rows, "In1.Cu"))).toEqual(["B.Cu", "B.SilkS", "F.Cu", "Zones"]);
    expect(sorted(toggled(new Set(["B.Cu"]), "B.Cu"))).toEqual([]);
    expect(sorted(toggled(new Set(["B.Cu"]), "F.Cu"))).toEqual(["B.Cu", "F.Cu"]);
  });
});

// A board opens with the rows the server marks hidden_by_default hidden, today its fab rows, since
// their text covers a dense board (agni issues 1486 and 2016).
describe("defaultHidden", () => {
  it("hides the rows the server marks and nothing else", () => {
    const withFab = [
      ...rows,
      { name: "F.Fab", kind: "fab", side: "front", color: "", svgSelector: '[data-layer="F.Fab"]', groups: [16], hiddenByDefault: true },
      { name: "B.Fab", kind: "fab", side: "back", color: "", svgSelector: '[data-layer="B.Fab"]', groups: [17], hiddenByDefault: true },
      { name: "F.CrtYd", kind: "courtyard", side: "front", color: "", svgSelector: '[data-layer="F.CrtYd"]', groups: [18] },
    ] as unknown as BoardLayerRow[];
    expect(sorted(defaultHidden(withFab))).toEqual(["B.Fab", "F.Fab"]);
    expect(defaultHidden(rows).size).toBe(0);
  });

  it("follows the server's mark rather than the row's kind", () => {
    const unmarked = [{ name: "F.Fab", kind: "fab", side: "front", color: "", svgSelector: "", groups: [16] }] as unknown as BoardLayerRow[];
    expect(defaultHidden(unmarked).size).toBe(0);
  });
});

describe("layerHiding", () => {
  it("writes one display:none rule per hidden row, scoped to the board host", () => {
    const h = layerHiding(rows, new Set(["F.Cu", "Zones"]), "#svg-view");
    expect(h.css.split("\n")).toEqual(['#svg-view :is([data-layer="F.Cu"], .picks-front) { display: none; }', "#svg-view :is(.zones-front, .zones-inner) { display: none; }"]);
    expect(h.groups).toEqual([6, 14]);
  });

  it("hides nothing for an empty set", () => {
    expect(layerHiding(rows, new Set(), "#svg-view")).toEqual({ css: "", groups: [] });
  });
});

describe("the kept choice", () => {
  it("reads back only an array of names", () => {
    expect(parseHidden('["In1.Cu"]')).toEqual(["In1.Cu"]);
    expect(parseHidden(null)).toBeNull();
    expect(parseHidden("{")).toBeNull();
    expect(parseHidden('"front"')).toBeNull();
    expect(parseHidden("[1]")).toBeNull();
  });

  it("keeps a design's set under its own key and survives storage that throws", () => {
    const mem = new Map<string, string>();
    const storage = { getItem: (k: string) => mem.get(k) ?? null, setItem: (k: string, v: string) => void mem.set(k, v), removeItem: (k: string) => void mem.delete(k) } as unknown as Storage;
    const store = storageLayers(() => storage);
    store.save("m", "b.kicad_pcb", ["In1.Cu"]);
    expect(mem.get(layersKey("m", "b.kicad_pcb"))).toBe('["In1.Cu"]');
    expect(store.load("m", "b.kicad_pcb")).toEqual(["In1.Cu"]);
    expect(store.load("m", "other.kicad_pcb")).toBeNull();
    // Showing every layer is a choice too, kept apart from never having chosen (agni issue 1486).
    store.save("m", "b.kicad_pcb", []);
    expect(mem.get(layersKey("m", "b.kicad_pcb"))).toBe("[]");
    expect(store.load("m", "b.kicad_pcb")).toEqual([]);

    const broken = storageLayers(() => {
      throw new Error("blocked");
    });
    expect(broken.load("m", "b")).toBeNull();
    expect(() => broken.save("m", "b", ["F.Cu"])).not.toThrow();
  });
});

// agni issue 2185: a board opens with the side in view, and every layer only on a reader's choice or a
// flag.
describe("openHidden", () => {
  const board = [
    ...rows,
    { name: "F.SilkS", kind: "silk", side: "front", color: "", svgSelector: "", groups: [19] },
    { name: "F.Mask", kind: "mask", side: "front", color: "", svgSelector: "", groups: [20] },
    { name: "F.Paste", kind: "paste", side: "front", color: "", svgSelector: "", groups: [21] },
    { name: "F.CrtYd", kind: "courtyard", side: "front", color: "", svgSelector: "", groups: [18] },
    { name: "Edge", kind: "edge", side: "", color: "", svgSelector: ".edge", groups: [5] },
    { name: "Through", kind: "through", side: "", color: "", svgSelector: ".through", groups: [3] },
    { name: "F.Fab", kind: "fab", side: "front", color: "", svgSelector: "", groups: [16], hiddenByDefault: true },
  ] as unknown as BoardLayerRow[];
  const shown = (hidden: Set<string>) => board.map((r) => r.name).filter((n) => !hidden.has(n)).sort();

  it("shows the front's copper and silkscreen and the rows of both sides", () => {
    expect(shown(openHidden(board, "front"))).toEqual(["Edge", "F.Cu", "F.SilkS", "Through", "Zones"]);
  });

  it("shows the back's from below", () => {
    expect(shown(openHidden(board, "back"))).toEqual(["B.Cu", "B.SilkS", "Edge", "Through", "Zones"]);
  });

  it("names a side's copper and silkscreen as the rows a selection on that side shows", () => {
    expect(sideRows(board, "back")).toEqual(["B.Cu", "B.SilkS"]);
    expect(sideRows(board, "front")).toEqual(["F.Cu", "F.SilkS"]);
  });

  it("opens as defaultHidden with every layer", () => {
    expect(sorted(openHidden(board, "front", true))).toEqual(sorted(defaultHidden(board)));
  });
});

describe("EveryLayerSetting", () => {
  const store = () => {
    const m = new Map<string, string>();
    return { m, s: { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v), removeItem: (k: string) => void m.delete(k) } as unknown as Storage };
  };

  it("keeps the reader's choice and tells its listeners", () => {
    const { m, s } = store();
    const setting = new EveryLayerSetting(s);
    const heard: boolean[] = [];
    setting.subscribe((on) => heard.push(on));
    expect(setting.on).toBe(false);
    setting.set(true);
    expect(m.get(EVERY_LAYER_KEY)).toBe("1");
    expect(new EveryLayerSetting(s).on).toBe(true);
    setting.set(false);
    expect(m.has(EVERY_LAYER_KEY)).toBe(false);
    expect(heard).toEqual([true, false]);
  });

  it("is on under a flag and leaves the reader's choice alone", () => {
    const { m, s } = store();
    const forced = new EveryLayerSetting(s, true);
    expect(forced.on).toBe(true);
    expect(forced.chosen).toBe(false);
    expect(m.size).toBe(0);
  });

  it("reads the page's ?layers=all and the server's flag", () => {
    expect(everyLayerForced("?layers=all", undefined)).toBe(true);
    expect(everyLayerForced("?sheet=board", "all")).toBe(true);
    expect(everyLayerForced("?sheet=board&layers=side", "")).toBe(false);
  });
});

// The layer list's keys (agni issues 2178 and 2184).
const board = [
  { name: "F.SilkS", kind: "silk", side: "front" },
  { name: "F.Mask", kind: "mask", side: "front" },
  { name: "F.Cu", kind: "copper", side: "front" },
  { name: "In1.Cu", kind: "copper", side: "inner" },
  { name: "B.Cu", kind: "copper", side: "back" },
  { name: "B.Mask", kind: "mask", side: "back" },
  { name: "B.SilkS", kind: "silk", side: "back" },
  { name: "Edge", kind: "edge", side: "" },
  { name: "Through", kind: "through", side: "" },
] as unknown as BoardLayerRow[];

describe("singleHidden", () => {
  it("shows one row and the board edge", () => {
    const hidden = singleHidden(board, "In1.Cu");
    expect(board.filter((r) => !hidden.has(r.name)).map((r) => r.name)).toEqual(["In1.Cu", "Edge"]);
  });
});

describe("carrySide", () => {
  it("gives each row on the side turned to its counterpart's state", () => {
    const hidden = new Set(["F.SilkS", "F.Mask", "B.Cu", "B.SilkS", "In1.Cu"]);
    expect(sorted(carrySide(board, hidden, "front", "back"))).toEqual(["B.Mask", "B.SilkS", "F.Mask", "F.SilkS", "In1.Cu"]);
  });

  it("leaves the side turned from, the inner rows and the rows of both sides alone", () => {
    const hidden = new Set(["B.Cu", "B.Mask", "B.SilkS", "Edge", "In1.Cu"]);
    expect(sorted(carrySide(board, hidden, "front", "back"))).toEqual(["Edge", "In1.Cu"]);
  });

  it("pairs rows by kind when their names do not mirror", () => {
    const ipc = [
      { name: "SILK_TOP", kind: "silk", side: "front" },
      { name: "SILK_BOTTOM", kind: "silk", side: "back" },
    ] as unknown as BoardLayerRow[];
    expect(sorted(carrySide(ipc, new Set(["SILK_TOP"]), "front", "back"))).toEqual(["SILK_BOTTOM", "SILK_TOP"]);
  });
});

describe("filterRows and stepRow", () => {
  it("keeps the rows whose name or kind holds the text, in stack order", () => {
    expect(filterRows(board, "silk").map((r) => r.name)).toEqual(["F.SilkS", "B.SilkS"]);
    expect(filterRows(board, "cu").map((r) => r.name)).toEqual(["F.Cu", "In1.Cu", "B.Cu"]);
    expect(filterRows(board, "").length).toBe(board.length);
  });

  it("steps through the rows and stops at either end", () => {
    const cu = filterRows(board, "copper");
    expect(stepRow(cu, "F.Cu", 1)).toBe("In1.Cu");
    expect(stepRow(cu, "B.Cu", 1)).toBe("B.Cu");
    expect(stepRow(cu, "F.Cu", -1)).toBe("F.Cu");
    expect(stepRow(cu, "F.SilkS", 1)).toBe("F.Cu");
    expect(stepRow([], "F.Cu", 1)).toBeNull();
  });
});
