// @vitest-environment jsdom
import { afterEach, describe, it, expect, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { NetNamesSetting, netNamesKey } from "./netlabeloverlay.js";
import { EveryLayerSetting } from "./boardlayers.js";
import { flip } from "./orient.js";
import { SheetPane, locatedOf, parseTurn, heavyDrawing, HEAVY_DRAWING_BYTES, FOLLOW_SIDE_KEY, PARK_AFTER_MS, SVG_ASK_PRIMITIVES, type Located, type SheetPaneDeps } from "./sheetpane.js";
import type { Selection } from "./selection.js";
import type { HighlightSpec } from "./highlights.js";
import type { BoardLayerRow, BoardStackView, PayloadStats } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { BoardFollowSchema } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { MeasureTool } from "./measuretool.js";
import type { Feature } from "./measurefeatures.js";

// ROWS are a board's layer rows as the engine lists them, two inner layers between the outer pair.
const ROWS = ["F.Cu", "In1.Cu", "In2.Cu", "B.Cu"].map(
  (name) => ({ name, kind: "copper", color: "#888", svgSelector: `[data-layer="${name}"]`, groups: [] }) as unknown as BoardLayerRow,
);

const SHEETS = [
  { id: "s1", name: "Root" },
  { id: "s2", name: "Power" },
  { id: "s3", name: "IO" },
  { id: "board", name: "Board" },
];

let panes = 0;

// built holds every pane a test mounts. Each one is closed after its test, so no park timer outlives
// the file and fires after jsdom has gone (agni issue 1795).
const built: SheetPane[] = [];

function mount(p: SheetPane): void {
  document.body.appendChild(p.element);
  built.push(p);
}

afterEach(() => {
  for (const p of built.splice(0)) p.dispose();
});

// layerPop opens a view's layer popup, as L over the view does (agni issue 2178), and returns it.
function layerPop(p: SheetPane): HTMLElement {
  p.openLayers({ x: 0, y: 0 });
  const open = [...document.querySelectorAll<HTMLElement>(".board-layer-popover:not([hidden])")];
  return open[open.length - 1];
}

// layerRow is the row named name in a view's layer popup, which it opens.
function layerRow(p: SheetPane, name: string): HTMLElement {
  return [...layerPop(p).querySelectorAll<HTMLElement>(".board-layer-row")].find((r) => r.querySelector(".board-layer-name")?.textContent === name)!;
}

const EVERY = new EveryLayerSetting(null, true);

function pane(drawnOn: string[], rows: BoardLayerRow[] = ROWS) {
  const calls = { render: [] as string[], overlay: [] as string[], drawnOn: [] as boolean[] };
  const deps: SheetPaneDeps = {
    sheets: () => SHEETS,
    render: async (id) => {
      calls.render.push(id);
      return { svg: `<svg width="100" height="100" data-sheet="${id}"></svg>`, boardLayers: id === "board" ? rows : [] };
    },
    overlay: async (id) => {
      calls.overlay.push(id);
      return `<svg width="100" height="100"><circle r="1"/></svg>`;
    },
    drawnOn: async (_sel, board) => {
      calls.drawnOn.push(board);
      return { sheets: drawnOn };
    },
    specs: () => [{ components: ["U1"] } as unknown as HighlightSpec],
    onPick: vi.fn(),
    onPickEmpty: vi.fn(),
    onViewChange: vi.fn(),
    onFloat: vi.fn(),
    onClose: vi.fn(),
    onOpened: vi.fn(),
    // The views open with every layer, as before agni issue 2185. The side-in-view tests clear it.
    everyLayer: EVERY,
  };
  const p = new SheetPane(`sheetview-${++panes}`, deps);
  mount(p);
  return { p, calls, deps };
}

const U1: Selection = { kind: "component", ref: "U1" };
const chips = (p: SheetPane) => [...p.element.querySelectorAll(".sheetview-chip")].map((b) => b.textContent);
const shown = (p: SheetPane) => p.element.querySelector(".sheetview-canvas svg")?.getAttribute("data-sheet");

describe("a sheet view", () => {
  it("draws the sheet it opens, names it in the dock and in its picker", async () => {
    const { p, deps } = pane([]);
    await p.open("s2");
    expect(shown(p)).toBe("s2");
    expect(p.title()).toBe("Power");
    expect((p.element.querySelector(".sheetview-sheet") as HTMLSelectElement).value).toBe("s2");
    expect(deps.onOpened).toHaveBeenCalledWith(p);
  });

  it("never parks its drawing once it is closed", async () => {
    vi.useFakeTimers();
    try {
      const { p } = pane([]);
      await p.open("s2");
      p.dispose();
      await vi.advanceTimersByTimeAsync(PARK_AFTER_MS * 2);
      expect(p.view.parked).toBe(false);
      expect(p.element.querySelector("img.svg-parked")).toBeNull();
    } finally {
      vi.useRealTimers();
    }
  });

  it("switches to the sheet that draws a selection its own does not, and lights it", async () => {
    const { p, calls } = pane(["s3"]);
    await p.open("s1");
    await p.follow(U1);
    expect(shown(p)).toBe("s3");
    expect(calls.overlay[calls.overlay.length - 1]).toBe("s3");
    expect(p.element.querySelector(".highlight-overlay svg")).not.toBeNull();
    expect(chips(p)).toEqual([]);
  });

  it("stays on a sheet that draws it, and offers the other sheets", async () => {
    const { p, calls } = pane(["s1", "s3"]);
    await p.open("s1");
    await p.follow(U1);
    expect(shown(p)).toBe("s1");
    expect(calls.render).toEqual(["s1"]);
    expect(chips(p)).toEqual(["IO"]);
  });

  it("opens an offered sheet from its chip, and then offers the sheet it left", async () => {
    const { p } = pane(["s1", "s3"]);
    await p.open("s1");
    await p.follow(U1);
    (p.element.querySelector(".sheetview-chip") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(shown(p)).toBe("s3"));
    await vi.waitFor(() => expect(chips(p)).toEqual(["Root"]));
  });

  it("asks about the board only while it shows the board", async () => {
    const { p, calls } = pane(["board"]);
    await p.open("s1");
    await p.follow(U1);
    await p.open("board");
    await p.follow(U1);
    expect(calls.drawnOn).toEqual([false, true]);
  });

  // A view showing the board keeps it when the board does not place the part (agni issue 1481).
  it("stays on the board when the board does not place the part, and says so", async () => {
    const { p, deps } = pane(["s2"]);
    const lit: HighlightSpec[][] = [];
    await p.open("board");
    const surface = p.surface;
    const set = surface.setHighlights.bind(surface);
    surface.setHighlights = (specs) => {
      lit.push(specs);
      set(specs);
    };
    await p.follow({ kind: "component", ref: "C7" });
    expect(shown(p)).toBe("board");
    expect(p.element.querySelector(".sheetview-absent")?.textContent).toBe("C7 is not on the board");
    expect(lit[lit.length - 1]).toEqual([]);
    expect(p.element.querySelector(".highlight-overlay svg")).toBeNull();
    expect(chips(p)).toEqual(["Power"]);
    expect(deps.onOpened).toHaveBeenCalledTimes(1);
  });

  it("drops the not-on-the-board note once the board places the selection", async () => {
    const { p, deps } = pane(["s2"]);
    await p.open("board");
    await p.follow({ kind: "component", ref: "C7" });
    deps.drawnOn = async () => ({ sheets: ["board"] });
    await p.follow(U1);
    expect(shown(p)).toBe("board");
    expect(p.element.querySelector(".sheetview-absent")?.textContent ?? "").toBe("");
    expect(p.element.querySelector(".highlight-overlay svg")).not.toBeNull();
  });

  // A walk's shades reach every view, under the selection (agni issue 1480).
  it("lights the page's underlay with nothing selected, and the selection over it", async () => {
    const { p, deps } = pane(["s1"]);
    const asked: HighlightSpec[][] = [];
    deps.overlay = async (_id, specs) => {
      asked.push(specs);
      return `<svg width="100" height="100"><circle r="1"/></svg>`;
    };
    const walk = { nets: ["N1"] } as unknown as HighlightSpec;
    await p.open("s1");
    await p.setUnderlay([walk]);
    expect(asked[asked.length - 1]).toEqual([walk]);
    expect(p.element.querySelector(".highlight-overlay svg")).not.toBeNull();
    await p.follow(U1);
    // The underlay and the selection come as two documents, so a reveal frames the selection alone.
    expect(asked.slice(-2)).toEqual([[walk], [{ components: ["U1"] }]]);
    expect(p.element.querySelectorAll(".highlight-overlay > svg").length).toBe(2);
    await p.setUnderlay([]);
    expect(asked[asked.length - 1]).toEqual([{ components: ["U1"] }]);
  });

  it("keeps the underlay lit on the board when the board does not place the selection", async () => {
    const { p, deps } = pane(["s2"]);
    const asked: HighlightSpec[][] = [];
    deps.overlay = async (_id, specs) => {
      asked.push(specs);
      return `<svg width="100" height="100"><circle r="1"/></svg>`;
    };
    const walk = { nets: ["N1"] } as unknown as HighlightSpec;
    await p.open("board");
    await p.setUnderlay([walk]);
    await p.follow({ kind: "component", ref: "C7" });
    expect(asked[asked.length - 1]).toEqual([walk]);
  });

  it("lights a selection where it is drawn, and never moves, when its link is off", async () => {
    const { p, calls } = pane(["s3"]);
    await p.open("s1");
    p.link = "off";
    await p.follow(U1);
    expect(shown(p)).toBe("s1");
    expect(calls.drawnOn).toEqual([]);
    expect(calls.overlay).toEqual(["s1"]);
  });

  it("lights a pick made in it without asking where else it is drawn", async () => {
    const { p, calls } = pane(["s3"]);
    await p.open("s1");
    await p.lightPick(U1);
    expect(shown(p)).toBe("s1");
    expect(calls.drawnOn).toEqual([]);
    expect(calls.overlay).toEqual(["s1"]);
  });

  it("drops an answer for a selection the reader has already replaced", async () => {
    const { p, deps } = pane([]);
    let release: (v: Located) => void = () => {};
    deps.drawnOn = () => new Promise((r) => (release = r));
    await p.open("s1");
    const first = p.follow(U1);
    const second = p.lightPick({ kind: "component", ref: "R1" });
    release({ sheets: ["s3"] });
    await Promise.all([first, second]);
    expect(shown(p)).toBe("s1");
  });

  it("offers its own board layer list on the board alone", async () => {
    const { p } = pane([]);
    await p.open("s1");
    expect(p.showsBoard()).toBe(false);
    p.openLayers({ x: 0, y: 0 });
    expect(p.layersOpen()).toBe(false);
    expect(p.element.querySelector('[data-action="layers"]')).toBeNull();
    await p.open("board");
    expect(p.showsBoard()).toBe(true);
    expect(p.layersOpen()).toBe(false);
    const pop = layerPop(p);
    expect(p.layersOpen()).toBe(true);
    expect([...pop.querySelectorAll(".board-layer-name")].map((n) => n.textContent)).toEqual(["F.Cu", "In1.Cu", "In2.Cu", "B.Cu"]);
    await p.open("s1");
    expect(p.layersOpen()).toBe(false);
  });

  // agni issue 1603: a row the stack names states its thickness, and the stack follows the rows.
  it("lists each layer's thickness and the board's stack in its layer list", async () => {
    const { p, deps } = pane([]);
    const thick = ROWS.map((r) => ({ ...r, thickness: r.name.startsWith("In") ? "thickness unknown" : "0.035 mm" }) as unknown as BoardLayerRow);
    const stack = {
      rows: [
        { name: "F.Cu", kind: "copper", layer: "F.Cu", thickness: "0.035 mm", thicknessMm: 0.035, material: "" },
        { name: "dielectric 1", kind: "dielectric", layer: "", thickness: "1.53 mm", thicknessMm: 1.53, material: "FR4" },
        { name: "B.Cu", kind: "copper", layer: "B.Cu", thickness: "0.035 mm", thicknessMm: 0.035, material: "" },
      ],
      summary: "1.6 mm, as the file states",
      disagrees: false,
    } as unknown as BoardStackView;
    deps.render = async (id) => ({ svg: `<svg width="100" height="100"></svg>`, boardLayers: id === "board" ? thick : [], boardStack: id === "board" ? stack : undefined });
    await p.open("board");
    const pop = layerPop(p);
    expect([...pop.querySelectorAll("[data-thickness]")].map((n) => n.getAttribute("data-thickness"))).toEqual(["0.035 mm", "thickness unknown", "thickness unknown", "0.035 mm"]);
    expect([...pop.querySelectorAll("[data-board-stack] tr")].map((r) => r.textContent)).toEqual(["F.Cu0.035 mm", "dielectric 11.53 mmFR4", "B.Cu0.035 mm"]);
    expect(pop.querySelector(".board-stack-summary")?.textContent).toBe("1.6 mm, as the file states");
    await p.open("s1");
    expect(pop.hidden).toBe(true);
  });

  // agni issue 1486: a board view opens with the fab rows hidden, as the canvas does, and keeps the
  // reader's choice when the board is drawn again.
  it("opens the board with its fab rows hidden until the reader chooses", async () => {
    const fab = { name: "F.Fab", kind: "fab", color: "#888", svgSelector: '[data-layer="F.Fab"]', groups: [], hiddenByDefault: true } as unknown as BoardLayerRow;
    const { p } = pane([], [...ROWS, fab]);
    await p.open("board");
    expect(p.hiddenLayersOf()).toEqual(new Set(["F.Fab"]));
    layerRow(p, "F.Fab").click();
    expect(p.hiddenLayersOf().size).toBe(0);
    await p.open("s1");
    await p.open("board");
    expect(p.hiddenLayersOf().size).toBe(0);
  });

  // agni issue 1401: a view beside the canvas hides a layer in its own drawing alone.
  // A board view's measuring tool reads the copper under its cursor, as the canvas's does (agni issue
  // 2056). It asks for the features once Measure turns on, and reads only the rows this view shows.
  it("hands its measuring tool the board's features, read through its own hidden layers", async () => {
    const set = { features: [], outline: [] };
    const features = vi.fn(async () => set);
    const { p, deps } = pane([]);
    deps.features = features;
    // The board's drawing carries its millimetre frame, which the tool needs before it turns on.
    deps.render = async (id) => ({ svg: `<svg width="100" height="100" data-sheet="${id}" data-mm-per-px="0.1" data-mm-x0="0" data-mm-y0="10"></svg>`, boardLayers: ROWS });
    const handed = vi.spyOn(MeasureTool.prototype, "setFeatures");
    await p.open("board");
    layerRow(p, "In1.Cu").click();
    expect(features).not.toHaveBeenCalled();
    p.toggleMeasure();
    expect(p.element.dataset.measuring).toBe("true");
    await vi.waitFor(() => expect(handed).toHaveBeenCalledTimes(1));
    expect(features).toHaveBeenCalledTimes(1);
    const [got, shown] = handed.mock.calls[0];
    expect(got).toBe(set);
    const at = (layer: string, kind = "track") => ({ layer, kind }) as unknown as Feature;
    expect(shown!(at("F.Cu"))).toBe(true);
    expect(shown!(at("In1.Cu"))).toBe(false);
    expect(shown!(at("F.Cu", "pour"))).toBe(true);
    handed.mockRestore();
  });

  // agni issue 2029: every board view follows the page's one Nets setting, and the names load the
  // board's features the first time they show over a board.
  it("draws net names on the copper while the page's setting is on, in every board view", async () => {
    const set = { features: [], outline: [] };
    const features = vi.fn(async () => set);
    const store = new Map<string, string>();
    const storage = { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v), removeItem: (k: string) => void store.delete(k) } as unknown as Storage;
    const netNames = new NetNamesSetting(storage, netNamesKey("/mounts/x/boards/b/view"));
    const board = async (id: string) => ({ svg: `<svg width="100" height="100" data-sheet="${id}" data-mm-per-px="0.1" data-mm-x0="0" data-mm-y0="10"></svg>`, boardLayers: ROWS });
    const { p, deps } = pane([]);
    const { p: other, deps: otherDeps } = pane([]);
    for (const d of [deps, otherDeps]) {
      d.features = features;
      d.render = board;
    }
    p.followNetNames(netNames);
    other.followNetNames(netNames);
    await p.open("board");
    await other.open("board");
    expect(p.netLabelsActive()).toBe(false);
    netNames.toggle();
    expect(netNames.on).toBe(true);
    expect(store.get("agni.netNames:/mounts/x/boards/b")).toBe("1");
    for (const v of [p, other]) expect(v.netLabelsActive()).toBe(true);
    await vi.waitFor(() => expect(features).toHaveBeenCalled());
    netNames.toggle();
    expect(p.netLabelsActive()).toBe(false);
    expect(store.has("agni.netNames:/mounts/x/boards/b")).toBe(false);
  });

  it("hides a layer in its own drawing and no other", async () => {
    const { p } = pane([]);
    const { p: other } = pane([]);
    await p.open("board");
    await other.open("board");
    const row = layerRow(p, "In1.Cu");
    row.click();
    expect(p.hiddenLayersOf()).toEqual(new Set(["In1.Cu"]));
    expect(p.element.querySelector("style")!.textContent).toBe(`[data-sheetview="${p.id}"] .sheetview-canvas :is([data-layer="In1.Cu"]) { display: none; }`);
    expect((row.querySelector("input") as HTMLInputElement).checked).toBe(false);
    expect(other.hiddenLayersOf().size).toBe(0);
    expect(other.element.querySelector("style")!.textContent).toBe("");
    // A schematic sheet in the same view takes no board rule.
    await p.open("s1");
    expect(p.element.querySelector("style")!.textContent).toBe("");
  });
});

// A large board takes seconds to draw, so a view shows its own loader over its stage while it draws.
describe("a sheet view's loader", () => {
  // held returns a pane whose renders wait until the test releases them, one per open.
  function held() {
    const made = pane([]);
    const waits: (() => void)[] = [];
    made.deps.render = (id) =>
      new Promise((resolve) => {
        waits.push(() => resolve({ svg: `<svg width="100" height="100" data-sheet="${id}"></svg>`, boardLayers: [] }));
      });
    return { ...made, release: (i: number) => waits[i]() };
  }
  const loader = (p: SheetPane) => p.element.querySelector<HTMLElement>(".sheetview-stage > .sheetview-busy");
  const tick = () => new Promise((r) => setTimeout(r, 0));

  it("covers the view's own stage while a sheet draws, and clears once it is drawn", async () => {
    const { p, release } = held();
    const opening = p.open("board");
    expect(loader(p)?.dataset.busy).toBe("on");
    expect(loader(p)?.textContent).toBe("rendering…");
    release(0);
    await opening;
    expect(shown(p)).toBe("board");
    expect(loader(p)?.dataset.busy).toBeUndefined();
  });

  it("names the phase the page says a board open is in, and starts the next draw on rendering (agni 2158)", async () => {
    const { p, deps } = pane([]);
    const labels: string[] = [];
    let release = () => {};
    deps.render = (id, _mode, phase) =>
      new Promise((resolve) => {
        phase?.("preparing board…");
        labels.push(loader(p)!.textContent!);
        phase?.("downloading board… 1.0 of 4.0 MB");
        labels.push(loader(p)!.textContent!);
        release = () => resolve({ svg: `<svg width="100" height="100" data-sheet="${id}"></svg>`, boardLayers: [] });
      });
    const opening = p.open("board");
    release();
    await opening;
    expect(labels).toEqual(["preparing board…", "downloading board… 1.0 of 4.0 MB"]);
    deps.render = (id) => new Promise((resolve) => (release = () => resolve({ svg: `<svg width="100" height="100" data-sheet="${id}"></svg>`, boardLayers: [] })));
    const next = p.open("s1");
    expect(loader(p)?.textContent).toBe("rendering…");
    release();
    await next;
  });

  it("ignores a phase from a draw the reader has left", async () => {
    const { p, deps } = pane([]);
    let late: ((label: string) => void) | undefined;
    const waits: (() => void)[] = [];
    deps.render = (id, _mode, phase) =>
      new Promise((resolve) => {
        late ??= phase;
        waits.push(() => resolve({ svg: `<svg width="100" height="100" data-sheet="${id}"></svg>`, boardLayers: [] }));
      });
    const first = p.open("board");
    const second = p.open("s1");
    late?.("downloading board… 3.0 of 4.0 MB");
    expect(loader(p)?.textContent).toBe("rendering…");
    waits[0]();
    waits[1]();
    await Promise.all([first, second]);
  });

  it("shows only after the page loader's delay, so a quick draw does not flash it", async () => {
    vi.useFakeTimers();
    try {
      const { p, release } = held();
      const opening = p.open("board");
      expect(loader(p)?.classList.contains("on")).toBe(false);
      vi.advanceTimersByTime(200);
      expect(loader(p)?.classList.contains("on")).toBe(true);
      release(0);
      await opening;
      expect(loader(p)?.classList.contains("on")).toBe(false);
    } finally {
      vi.useRealTimers();
    }
  });

  it("stays up while a later sheet draws, after an earlier one the reader left comes back", async () => {
    const { p, release } = held();
    const first = p.open("s1");
    const second = p.open("board");
    release(0);
    await first;
    expect(loader(p)?.dataset.busy).toBe("on");
    await tick();
    release(1);
    await second;
    expect(shown(p)).toBe("board");
    expect(loader(p)?.dataset.busy).toBeUndefined();
  });

  it("clears when the sheet fails to draw", async () => {
    const { p, deps } = pane([]);
    deps.render = async () => {
      throw new Error("engine gone");
    };
    await p.open("board");
    expect(loader(p)?.dataset.busy).toBeUndefined();
  });

  it("shows while the view draws again in the other renderer", async () => {
    const { p, release } = held();
    const opening = p.open("board");
    release(0);
    await opening;
    const switching = p.setRenderer("svg");
    expect(loader(p)?.dataset.busy).toBe("on");
    release(1);
    await switching;
    expect(loader(p)?.dataset.busy).toBeUndefined();
  });

  // upWhenDrawn opens a sheet whose SVG is size characters long, answered at once, and says whether
  // the loader was on screen when the drawing went in.
  async function upWhenDrawn(size: number): Promise<boolean> {
    const { p, deps } = pane([]);
    deps.render = async () => ({ svg: `<svg width="100" height="100">${" ".repeat(size)}</svg>`, boardLayers: [] });
    let up = false;
    vi.spyOn(p.surface, "showSvg").mockImplementation(() => {
      up = loader(p)?.classList.contains("on") ?? false;
    });
    await p.open("board");
    expect(loader(p)?.classList.contains("on")).toBe(false);
    return up;
  }

  it("puts the loader up before a large drawing blocks the page, though the engine answered at once", async () => {
    expect(await upWhenDrawn(HEAVY_DRAWING_BYTES + 1)).toBe(true);
  });

  it("draws a small sheet the engine answered at once with no loader", async () => {
    expect(await upWhenDrawn(100)).toBe(false);
  });

  it("sizes a WebGL drawing by its packed buffers and an SVG one by its document", () => {
    const big = new Uint8Array(HEAVY_DRAWING_BYTES + 1);
    const packed = { vertices: big, primitives: new Uint8Array(0) } as never;
    expect(heavyDrawing({ svg: "", packed, boardLayers: [] }, "webgl")).toBe(true);
    expect(heavyDrawing({ svg: "", packed, boardLayers: [] }, "svg")).toBe(false);
    expect(heavyDrawing({ svg: "x".repeat(HEAVY_DRAWING_BYTES + 1), boardLayers: [] }, "svg")).toBe(true);
  });

  it("leaves the page's own loader alone", async () => {
    const page = document.createElement("div");
    page.id = "render-busy";
    page.className = "render-busy";
    document.body.appendChild(page);
    const { p, release } = held();
    const opening = p.open("board");
    expect(page.dataset.busy).toBeUndefined();
    release(0);
    await opening;
    page.remove();
  });
});

describe("turning a sheet view", () => {
  function turned(saved: Record<string, string> = {}) {
    const store = new Map(Object.entries(saved));
    const t = pane([]);
    t.deps.turns = {
      load: (id) => parseTurn(store.get(id) ?? null),
      save: (id, turn) => void store.set(id, JSON.stringify(turn)),
    };
    return { ...t, store };
  }
  const orientOf = (p: SheetPane) => (p.element.querySelector(".sheetview-canvas > div > div") as HTMLElement).style.transform;

  it("turns and flips the drawing, and keeps the turn for the sheet", async () => {
    const { p, store } = turned();
    await p.open("board");
    (p.element.querySelector(".sheetview-rotate") as HTMLButtonElement).click();
    (p.element.querySelector(".sheetview-flip-h") as HTMLButtonElement).click();
    expect(p.turnOf().orientation).toEqual({ rot: 90, flipH: false, flipV: true });
    expect(orientOf(p)).toContain("rotate(90deg)");
    expect(parseTurn(store.get("board") ?? null)?.orientation.rot).toBe(90);
  });

  it("opens a sheet the way it was last turned", async () => {
    const { p } = turned({ board: JSON.stringify({ orientation: { rot: 270, flipH: true, flipV: false } }) });
    await p.open("board");
    expect(p.turnOf()).toEqual({ orientation: { rot: 270, flipH: true, flipV: false } });
    expect(orientOf(p)).toContain("rotate(270deg)");
  });

  it("draws the board from below after one flip, and from above again after a second", async () => {
    const { p, deps } = turned();
    deps.render = async () => ({ svg: `<svg width="100" height="100"><g class="copper-back"></g><g class="copper-front"></g><g class="labels"></g></svg>`, boardLayers: [] });
    await p.open("board");
    const groups = () => [...p.element.querySelector(".sheetview-canvas svg")!.children].map((g) => g.getAttribute("class"));
    (p.element.querySelector(".sheetview-flip-h") as HTMLButtonElement).click();
    expect([p.element.dataset.side, groups()]).toEqual(["back", ["copper-front", "copper-back", "labels"]]);
    (p.element.querySelector(".sheetview-flip-v") as HTMLButtonElement).click();
    expect([p.element.dataset.side, groups()]).toEqual(["front", ["copper-back", "copper-front", "labels"]]);
    (p.element.querySelector(".sheetview-flip-h") as HTMLButtonElement).click();
    expect([p.element.dataset.side, groups()]).toEqual(["back", ["copper-front", "copper-back", "labels"]]);
  });

  it("mirrors a schematic sheet without calling it the back", async () => {
    const { p } = turned();
    await p.open("s1");
    (p.element.querySelector(".sheetview-flip-h") as HTMLButtonElement).click();
    expect(p.element.dataset.side).toBe("front");
  });

  it("keeps a flip button pressed while its flip is on, along the screen axis after a turn", async () => {
    const { p } = turned();
    await p.open("board");
    const pressed = () => [".sheetview-flip-h", ".sheetview-flip-v"].map((c) => p.element.querySelector(c)!.getAttribute("aria-pressed"));
    expect(pressed()).toEqual(["false", "false"]);
    (p.element.querySelector(".sheetview-flip-h") as HTMLButtonElement).click();
    expect(pressed()).toEqual(["true", "false"]);
    expect(p.element.querySelector(".sheetview-flip-h")!.classList.contains("active")).toBe(true);
    (p.element.querySelector(".sheetview-rotate") as HTMLButtonElement).click();
    expect(pressed()).toEqual(["false", "true"]);
    (p.element.querySelector(".sheetview-flip-v") as HTMLButtonElement).click();
    expect(pressed()).toEqual(["false", "false"]);
    expect(p.turnOf().orientation).toEqual({ rot: 90, flipH: false, flipV: false });
  });

  it("has no Bottom button, since the flips turn the board over", async () => {
    const { p } = turned();
    await p.open("board");
    expect(p.element.querySelector('[data-action="bottom"]')).toBeNull();
  });

  it("takes the side from the flips when an older page kept a bottom field", async () => {
    const { p } = turned({ board: JSON.stringify({ orientation: { rot: 0, flipH: false, flipV: false }, bottom: true }) });
    await p.open("board");
    expect(p.element.dataset.side).toBe("front");
  });

  it("reads back only a turn it wrote", () => {
    expect(parseTurn(null)).toBeNull();
    expect(parseTurn("{not json")).toBeNull();
    expect(parseTurn(JSON.stringify({ orientation: { rot: 45, flipH: false, flipV: false } }))).toBeNull();
    expect(parseTurn(JSON.stringify({ orientation: { rot: 90, flipH: false, flipV: true }, bottom: true }))).toEqual({ orientation: { rot: 90, flipH: false, flipV: true } });
  });
});

// The cross-probe walk turns a board view by these names and reads its turn back from them
// (web/browser/cross-probe-walk.spec.ts).
describe("the names a turned view answers to", () => {
  it("names each turn control, and states its rotation and the side nearest the reader", async () => {
    const { p } = pane([]);
    await p.open("board");
    const act = (a: string) => p.element.querySelector(`[data-action="${a}"]`) as HTMLButtonElement;
    for (const a of ["rotate", "flip-h", "flip-v"]) expect(act(a), a).not.toBeNull();
    expect([p.element.dataset.rotation, p.element.dataset.side]).toEqual(["0", "front"]);
    act("rotate").click();
    act("flip-h").click();
    expect([p.element.dataset.rotation, p.element.dataset.side]).toEqual(["90", "back"]);
  });
});

// fakeGl stands in for a WebGL drawing, which jsdom cannot make, and records what the view asks of it.
interface FakeGl {
  sheet: string;
  specs: HighlightSpec[];
  strata: { rows: number; fromBelow: boolean };
  orientation: { rot: number; flipH: boolean; flipV: boolean };
  [method: string]: unknown;
}

function fakeGl() {
  const calls: string[] = [];
  const gl: FakeGl = {
    markView: "",
    onPick: null,
    onPickEmpty: null,
    onArea: null,
    onToggle: null,
    onViewChange: null,
    sheet: "",
    specs: [] as HighlightSpec[],
    strata: { rows: 0, fromBelow: false },
    orientation: { rot: 0, flipH: false, flipV: false },
    showSheet: (s: { sheetId: string }) => {
      gl.sheet = s.sheetId;
      calls.push(`draw ${s.sheetId}`);
    },
    setHighlights: (specs: HighlightSpec[]) => (gl.specs = specs),
    setHiddenGroups: () => {},
    setRecolour: () => {},
    setCaptions: () => {},
    setOrientation: (o: typeof gl.orientation) => (gl.orientation = o),
    setStrata: (rows: unknown[], fromBelow: boolean) => (gl.strata = { rows: rows.length, fromBelow }),
    showText: () => {},
    hideText: () => {},
    reveal: (pin?: { ref: string; pin: string }) => calls.push(`reveal ${pin ? `${pin.ref}.${pin.pin}` : ""}`),
    getView: () => null,
    setView: () => {},
    getCentre: () => ({ at: { x: 1, y: 2 }, scale: 3 }),
    setCentre: () => {},
    drawn: () => null,
    membersIn: () => null,
    boardMeasurer: () => null,
    onClick: null,
    dispose: () => calls.push("dispose"),
  };
  return { gl, calls };
}

// A view draws in WebGL when its reader picks it (agni issue 1368), from the packed sheet, and lights
// a selection against the keys it holds rather than fetching an overlay.
describe("a sheet view in WebGL", () => {
  function glPane(gl: FakeGl | null, drawnOn: string[] = ["board"], boardStats?: Record<string, PayloadStats>) {
    const asked: string[] = [];
    let overlays = 0;
    const deps: SheetPaneDeps = {
      sheets: () => SHEETS,
      render: async (id, mode) => {
        asked.push(`${id} ${mode}`);
        const packed = mode === "webgl" ? ({ sheetId: id } as never) : undefined;
        return { svg: `<svg width="100" height="100" data-sheet="${id}"></svg>`, packed, boardLayers: id === "board" ? ROWS : [], boardStats: id === "board" ? boardStats : undefined };
      },
      overlay: async () => {
        overlays++;
        return `<svg width="100" height="100"><circle r="1"/></svg>`;
      },
      drawnOn: async () => ({ sheets: drawnOn }),
      specs: () => [{ components: ["U1"] } as unknown as HighlightSpec],
      onPick: vi.fn(),
      onPickEmpty: vi.fn(),
      onViewChange: vi.fn(),
      onFloat: vi.fn(),
      onClose: vi.fn(),
      onOpened: vi.fn(),
      renderer: () => "webgl",
      gl: () => gl as never,
      everyLayer: EVERY,
    };
    const p = new SheetPane(`sheetview-${++panes}`, deps);
    mount(p);
    return { p, asked, overlays: () => overlays };
  }

  // agni issue 2183: the browser parses an SVG board in one task, so a large board's switch asks first.
  describe("unchecking WebGL on a board", () => {
    const stats = (primitives: number) => ({ "F.Cu": { primitives: BigInt(primitives - 10) }, "(other)": { primitives: 10n } }) as unknown as Record<string, PayloadStats>;
    const settle = () => new Promise((r) => setTimeout(r, 0));
    const uncheck = (p: SheetPane) => {
      const box = p.element.querySelector<HTMLInputElement>(".sheetview-webgl")!;
      box.checked = false;
      box.dispatchEvent(new Event("change"));
      return box;
    };

    it("asks first on a board above the limit, and keeps WebGL until the reader agrees", async () => {
      const { gl } = fakeGl();
      const { p, asked } = glPane(gl, ["board"], stats(SVG_ASK_PRIMITIVES + 1));
      await p.open("board");
      expect(p.element.dataset.boardPrimitives).toBe(String(SVG_ASK_PRIMITIVES + 1));
      const box = uncheck(p);
      await settle();
      const ask = p.element.querySelector<HTMLElement>(".sheetview-confirm-svg")!;
      expect(ask.hidden).toBe(false);
      expect(ask.dataset.confirmSvg).toBe("");
      expect(ask.textContent).toContain("150,001 shapes");
      expect(box.checked).toBe(true);
      expect(asked).toEqual(["board webgl"]);
      ask.querySelector<HTMLButtonElement>('[data-action="confirm-svg"]')!.click();
      await settle();
      expect(ask.hidden).toBe(true);
      expect(p.element.querySelector("[data-confirm-svg]")).toBeNull();
      expect(asked).toEqual(["board webgl", "board svg"]);
      expect(p.element.dataset.renderer).toBe("svg");
    });

    it("stays in WebGL when the reader keeps it", async () => {
      const { gl } = fakeGl();
      const { p, asked } = glPane(gl, ["board"], stats(SVG_ASK_PRIMITIVES + 1));
      await p.open("board");
      const box = uncheck(p);
      await settle();
      p.element.querySelector<HTMLButtonElement>('[data-action="keep-webgl"]')!.click();
      await settle();
      expect(p.element.querySelector("[data-confirm-svg]")).toBeNull();
      expect(box.checked).toBe(true);
      expect(asked).toEqual(["board webgl"]);
      expect(p.element.dataset.renderer).toBe("webgl");
    });

    it("switches a board at the limit with no question", async () => {
      const { gl } = fakeGl();
      const { p, asked } = glPane(gl, ["board"], stats(SVG_ASK_PRIMITIVES));
      await p.open("board");
      uncheck(p);
      await settle();
      expect(p.element.querySelector("[data-confirm-svg]")).toBeNull();
      expect(asked).toEqual(["board webgl", "board svg"]);
    });
  });

  it("draws the packed sheet, lights a selection itself and frames the pin", async () => {
    const { gl, calls } = fakeGl();
    const { p, asked, overlays } = glPane(gl);
    await p.open("board");
    expect(asked).toEqual(["board webgl"]);
    expect(gl.sheet).toBe("board");
    expect(p.element.dataset.renderer).toBe("webgl");
    expect(p.element.querySelector<HTMLInputElement>(".sheetview-webgl")?.checked).toBe(true);
    await p.follow({ kind: "pin", ref: "U1", pin: "3" });
    expect(gl.specs).toEqual([{ components: ["U1"] }]);
    expect(overlays()).toBe(0);
    expect(calls).toContain("reveal U1.3");
  });

  // A trace lights its route in every view beside the canvas, and a following view frames it (agni
  // issue 1551). A view whose link is off lights it where it is and doesn't move.
  it("frames an underlay it is asked to reveal while it follows, and only lights it when its link is off", async () => {
    const route = { nets: ["SDA"], components: ["R1"] } as unknown as HighlightSpec;
    const { gl, calls } = fakeGl();
    const { p } = glPane(gl);
    await p.open("board");
    await p.setUnderlay([route], true);
    expect(gl.specs).toEqual([route]);
    expect(calls.filter((c) => c.startsWith("reveal"))).toEqual(["reveal "]);

    const off = fakeGl();
    const { p: still } = glPane(off.gl);
    await still.open("board");
    still.link = "off";
    await still.setUnderlay([route], true);
    expect(off.gl.specs).toEqual([route]);
    expect(off.calls.filter((c) => c.startsWith("reveal"))).toEqual([]);

    // A walk's shades light the view and leave it where it is, as before.
    const walk = fakeGl();
    const { p: walked } = glPane(walk.gl);
    await walked.open("board");
    await walked.setUnderlay([route]);
    expect(walk.calls.filter((c) => c.startsWith("reveal"))).toEqual([]);
  });

  it("draws in SVG where the browser has no WebGL2, and says so", async () => {
    const { p, asked } = glPane(null);
    await p.open("s1");
    expect(asked).toEqual(["s1 webgl", "s1 svg"]);
    expect(p.element.dataset.renderer).toBe("svg");
    expect(p.element.querySelector<HTMLInputElement>(".sheetview-webgl")?.checked).toBe(false);
    expect(shown(p)).toBe("s1");
  });

  it("turns a board over in WebGL, back copper nearest, and frees the drawing when it leaves WebGL", async () => {
    const { gl, calls } = fakeGl();
    const { p, asked } = glPane(gl);
    await p.open("board");
    p.element.querySelector<HTMLButtonElement>('[data-action="flip-h"]')!.click();
    expect(gl.strata).toEqual({ rows: ROWS.length, fromBelow: true });
    expect(gl.orientation.flipH).toBe(true);
    await p.setRenderer("svg");
    expect(calls).toContain("dispose");
    expect(asked).toEqual(["board webgl", "board svg"]);
    expect(p.element.dataset.renderer).toBe("svg");
  });
});

// agni issue 1587: a board view turns to the side a selection is on and shows the copper it uses. The
// engine decides both (service/boardindex.go's followOf, agni issue 1635), and these check the view
// applies its answer.
// agni issue 2185: a board view opens with the side in view and fetches a hidden row's chunk only
// once it shows the row.
describe("a board view opening the side in view", () => {
  const SIDED = [
    { name: "F.Cu", kind: "copper", side: "front", color: "", svgSelector: "", groups: [6] },
    { name: "In1.Cu", kind: "copper", side: "inner", color: "", svgSelector: "", groups: [8] },
    { name: "B.Cu", kind: "copper", side: "back", color: "", svgSelector: "", groups: [7] },
    { name: "Edge", kind: "edge", side: "", color: "", svgSelector: "", groups: [5] },
  ] as unknown as BoardLayerRow[];
  const STACK = { rows: [], totalMm: 0, bodies: [], drills: [], outlineTris: [], unitsPerMm: 1e6 } as unknown as BoardStackView;

  function sidePane(follow?: { side: string; layers: string[] }) {
    const hiddenAsked: string[][] = [];
    const more: string[][] = [];
    const { gl, calls } = fakeGl();
    Object.assign(gl, { enterStack: () => (calls.push("enter"), true), leaveStack: () => calls.push("leave"), setExplode: () => {}, setStackBodies: () => {}, setStackLook: () => {} });
    const setting = new EveryLayerSetting(null, false);
    const chunksFor = (hidden: ReadonlySet<string>) => ["(other)", ...SIDED.filter((r) => !hidden.has(r.name)).map((r) => r.name)];
    const deps: SheetPaneDeps = {
      sheets: () => SHEETS,
      render: async (id, _mode, _phase, hidden) => {
        const h = hidden?.(SIDED) ?? new Set<string>();
        hiddenAsked.push([...h].sort());
        return { svg: "", packed: { sheetId: id } as never, boardLayers: SIDED, boardStack: STACK, chunks: chunksFor(h) };
      },
      boardMore: async (hidden) => {
        more.push([...hidden].sort());
        calls.push("more");
        return { packed: { sheetId: "board" } as never, chunks: chunksFor(hidden) };
      },
      overlay: async () => "",
      drawnOn: async () => ({ sheets: ["board"], follow: follow ? create(BoardFollowSchema, follow) : undefined }),
      specs: () => [],
      onPick: vi.fn(),
      onPickEmpty: vi.fn(),
      onViewChange: vi.fn(),
      onFloat: vi.fn(),
      onClose: vi.fn(),
      onOpened: vi.fn(),
      renderer: () => "webgl",
      gl: () => gl as never,
      everyLayer: setting,
    };
    const p = new SheetPane(`sheetview-${++panes}`, deps);
    mount(p);
    return { p, deps, hiddenAsked, more, calls, setting };
  }
  const settle = () => new Promise((r) => setTimeout(r, 0));
  const shownRows = (p: SheetPane) => SIDED.map((r) => r.name).filter((n) => !p.hiddenLayersOf().has(n));

  // agni issue 2263: a WebGL view's render asks for its hidden rows before it draws, so the view
  // reads its kept turn there first. A reopened view keeps the reader's rows, as an SVG one does.
  it("opens again with the rows the reader chose, when its render asks for them", async () => {
    const store = new Map<string, string>();
    const turns: SheetPaneDeps["turns"] = { load: (id) => parseTurn(store.get(id) ?? null), save: (id, turn) => void store.set(id, JSON.stringify(turn)) };
    const first = sidePane();
    first.deps.turns = turns;
    await first.p.open("board");
    layerRow(first.p, "In1.Cu").click();
    await settle();
    const chosen = [...first.p.hiddenLayersOf()].sort();
    expect(chosen).toEqual(["B.Cu"]);
    const again = sidePane();
    again.deps.turns = turns;
    await again.p.open("board");
    expect(again.hiddenAsked, "the render asks with the kept rows").toEqual([chosen]);
    expect([...again.p.hiddenLayersOf()].sort(), "and the view keeps them once drawn").toEqual(chosen);
    expect(again.p.element.dataset.hiddenLayers).toBe(chosen.join(" "));
  });

  it("asks for the front alone, and for a row's chunk once the reader shows it", async () => {
    const { p, hiddenAsked, more } = sidePane();
    await p.open("board");
    expect(hiddenAsked).toEqual([["B.Cu", "In1.Cu"]]);
    expect(shownRows(p)).toEqual(["F.Cu", "Edge"]);
    layerRow(p, "In1.Cu").click();
    await settle();
    expect(more).toEqual([["B.Cu"]]);
    // A row already drawn asks for nothing.
    layerRow(p, "In1.Cu").click();
    layerRow(p, "In1.Cu").click();
    await settle();
    expect(more).toEqual([["B.Cu"]]);
  });

  it("shows the back once it turns over, and fetches it, hiding nothing", async () => {
    const { p, more } = sidePane();
    await p.open("board");
    p.setTurn({ orientation: flip(p.turnOf().orientation, "h") });
    await settle();
    expect(shownRows(p)).toEqual(["F.Cu", "B.Cu", "Edge"]);
    expect(more).toEqual([["In1.Cu"]]);
  });

  it("shows a selected part's side, even where the reader chose the front", async () => {
    // A part whose follow names no copper layer, after the Front preset, which turning over keeps.
    const { p, more } = sidePane({ side: "back", layers: [] });
    await p.open("board");
    layerPop(p).querySelector<HTMLButtonElement>('.board-layer-preset[title^="show the front side"]')!.click();
    await p.follow({ kind: "component", ref: "C1" });
    await settle();
    expect(p.element.dataset.side).toBe("back");
    expect(shownRows(p)).toEqual(["F.Cu", "B.Cu", "Edge"]);
    expect(more[more.length - 1]).toEqual(["In1.Cu"]);
  });

  it("keeps the reader's choice to open boards with every layer from the layer list", async () => {
    const { p, setting } = sidePane();
    await p.open("board");
    const box = layerPop(p).querySelector<HTMLInputElement>('[data-action="every-layer"]')!;
    expect(box.checked).toBe(false);
    box.checked = true;
    box.dispatchEvent(new Event("change"));
    expect(setting.on).toBe(true);
    await p.open("board");
    expect(shownRows(p)).toEqual(["F.Cu", "In1.Cu", "B.Cu", "Edge"]);
  });

  it("fetches every layer before the stack view", async () => {
    const { p, more, calls } = sidePane();
    await p.open("board");
    await p.toggleStack();
    expect(more).toEqual([[]]);
    expect(calls.indexOf("more")).toBeLessThan(calls.indexOf("enter"));
  });
});

describe("a board view following a selection's side and layers", () => {
  const SIDED = [
    ["F.Cu", "copper", "front"],
    ["In1.Cu", "copper", "inner"],
    ["B.Cu", "copper", "back"],
    ["F.SilkS", "silk", "front"],
    ["B.SilkS", "silk", "back"],
  ].map(([name, kind, side]) => ({ name, kind, side, color: "", svgSelector: `[data-layer="${name}"]`, groups: [] }) as unknown as BoardLayerRow);
  const C9: Selection = { kind: "component", ref: "C9" };
  const R1: Selection = { kind: "component", ref: "R1" };
  const N1: Selection = { kind: "net", net: "N1" };
  const facts: Record<string, Located> = {
    C9: { sheets: ["s1", "board"], follow: create(BoardFollowSchema, { side: "back", layers: ["B.Cu", "B.SilkS"] }) },
    R1: { sheets: ["s1", "board"], follow: create(BoardFollowSchema, { side: "front", layers: ["F.Cu", "F.SilkS"] }) },
    N1: { sheets: ["s1", "board"], follow: create(BoardFollowSchema, { side: "", layers: ["In1.Cu"] }) },
  };
  const onBoard = async () => {
    localStorage.removeItem(FOLLOW_SIDE_KEY);
    const { p, deps } = pane([], SIDED);
    deps.drawnOn = async (sel) => facts[sel.ref ?? sel.net ?? ""];
    await p.open("board");
    return p;
  };
  const hide = (p: SheetPane, name: string) => {
    layerRow(p, name).click();
  };
  const followBox = (p: SheetPane) => p.element.querySelector('[data-action="follow-side"]') as HTMLInputElement;

  it("turns over for a bottom part and shows its copper and silkscreen, and back for a top part", async () => {
    const p = await onBoard();
    hide(p, "B.Cu");
    hide(p, "B.SilkS");
    await p.follow(C9);
    expect(p.element.dataset.side).toBe("back");
    expect(p.hiddenLayersOf().has("B.Cu")).toBe(false);
    expect(p.hiddenLayersOf().has("B.SilkS")).toBe(false);
    await p.follow(R1);
    expect(p.element.dataset.side).toBe("front");
  });

  // agni issue 2184: silkscreen hidden on the front stays hidden once the view turns to the back, and
  // a reload keeps the choice with the view's turn.
  it("carries the silkscreen choice to the side it turns to, and keeps it across a reload", async () => {
    const store = new Map<string, string>();
    const turns: SheetPaneDeps["turns"] = { load: (id) => parseTurn(store.get(id) ?? null), save: (id, turn) => void store.set(id, JSON.stringify(turn)) };
    const { p, deps } = pane([], SIDED);
    deps.turns = turns;
    await p.open("board");
    hide(p, "F.SilkS");
    (p.element.querySelector('[data-action="flip-h"]') as HTMLButtonElement).click();
    expect(p.element.dataset.side).toBe("back");
    expect(p.hiddenLayersOf().has("B.SilkS")).toBe(true);
    expect(p.hiddenLayersOf().has("B.Cu")).toBe(false);
    const { p: again, deps: reloaded } = pane([], SIDED);
    reloaded.turns = turns;
    await again.open("board");
    expect(again.element.dataset.side).toBe("back");
    expect([...again.hiddenLayersOf()].sort()).toEqual([...p.hiddenLayersOf()].sort());
  });

  // The flip carries the hidden front silkscreen to the back (agni issue 2184).
  it("shows an inner-layer net's layer and keeps the side and every other choice", async () => {
    const p = await onBoard();
    hide(p, "In1.Cu");
    hide(p, "F.SilkS");
    (p.element.querySelector('[data-action="flip-h"]') as HTMLButtonElement).click();
    await p.follow(N1);
    expect(p.element.dataset.side).toBe("back");
    expect([...p.hiddenLayersOf()].sort()).toEqual(["B.SilkS", "F.SilkS"]);
  });

  it("keeps a side the reader set by hand until the next selection", async () => {
    const p = await onBoard();
    await p.follow(C9);
    (p.element.querySelector('[data-action="flip-h"]') as HTMLButtonElement).click();
    expect(p.element.dataset.side).toBe("front");
    await p.follow(N1);
    expect(p.element.dataset.side).toBe("front");
    await p.follow(C9);
    expect(p.element.dataset.side).toBe("back");
  });

  it("changes neither side nor layers with its control off, and remembers that", async () => {
    const p = await onBoard();
    expect(followBox(p).checked).toBe(true);
    followBox(p).click();
    expect(followBox(p).checked).toBe(false);
    hide(p, "B.Cu");
    hide(p, "In1.Cu");
    await p.follow(C9);
    await p.follow(N1);
    expect(p.element.dataset.side).toBe("front");
    expect(p.hiddenLayersOf()).toEqual(new Set(["B.Cu", "In1.Cu"]));
    const { p: next } = pane([], SIDED);
    await next.open("board");
    expect(followBox(next).checked).toBe(false);
    localStorage.removeItem(FOLLOW_SIDE_KEY);
  });

  it("offers its control on the board alone", async () => {
    const p = await onBoard();
    const label = followBox(p).parentElement as HTMLElement;
    expect(label.style.display).toBe("");
    await p.open("s1");
    expect(label.style.display).toBe("none");
  });
});

describe("stepping a sheet view through the sheets that draw the selection", () => {
  const place = (p: SheetPane) => p.element.querySelector("[data-sheet-place]")?.textContent;
  const control = (p: SheetPane, action: string) => p.element.querySelector(`[data-action="${action}"]`) as HTMLButtonElement;

  it("visits each sheet that draws the selection in the design's order, and reads its place", async () => {
    const { p, deps } = pane([]);
    deps.stops = async () => ["s3", "s1"];
    await p.open("s1");
    await p.lightPick(U1);
    await vi.waitFor(() => expect(place(p)).toBe("1 of 2"));
    expect(control(p, "prev-sheet").disabled).toBe(true);
    control(p, "next-sheet").click();
    await vi.waitFor(() => expect(shown(p)).toBe("s3"));
    await vi.waitFor(() => expect(place(p)).toBe("2 of 2"));
    expect(control(p, "next-sheet").disabled).toBe(true);
    await p.stepSheet(1);
    expect(shown(p)).toBe("s3");
    await p.stepSheet(-1);
    expect(shown(p)).toBe("s1");
  });

  it("lights the selection on the sheet it steps to", async () => {
    const { p, calls } = pane(["s1", "s2"]);
    await p.open("s1");
    await p.lightPick(U1);
    await p.stepSheet(1);
    expect(shown(p)).toBe("s2");
    expect(calls.overlay[calls.overlay.length - 1]).toBe("s2");
  });

  it("steps through every schematic sheet with nothing selected, and never onto the board", async () => {
    const { p } = pane([]);
    await p.open("s2");
    expect(place(p)).toBe("2 of 3");
    await p.stepSheet(1);
    expect(shown(p)).toBe("s3");
    expect(control(p, "next-sheet").disabled).toBe(true);
    await p.stepSheet(1);
    expect(shown(p)).toBe("s3");
  });

  it("steps through the union of an area's sheets the page names", async () => {
    const { p, deps } = pane([]);
    deps.stops = async () => ["s2", "s3"];
    const area: Selection = { kind: "area", refs: ["U1", "R1"] };
    await p.open("s1");
    await p.lightPick(area);
    await vi.waitFor(() => expect(place(p)).toBe("2 sheets"));
    await p.stepSheet(1);
    expect(shown(p)).toBe("s2");
    await vi.waitFor(() => expect(place(p)).toBe("1 of 2"));
  });

  it("asks where the selection is drawn at a step when the page names no stops, and reads no place until then", async () => {
    const { p, calls } = pane(["s1", "s3"]);
    await p.open("s1");
    await p.lightPick(U1);
    expect(calls.drawnOn).toEqual([]);
    expect(place(p)).toBe("");
    expect(control(p, "next-sheet").disabled).toBe(false);
    await p.stepSheet(1);
    expect(shown(p)).toBe("s3");
    expect(calls.drawnOn).toEqual([false]);
    expect(place(p)).toBe("2 of 2");
  });

  it("hides its sheet steps on the board and takes none there", async () => {
    const { p } = pane(["s1"]);
    await p.open("board");
    expect(control(p, "next-sheet").style.display).toBe("none");
    await p.stepSheet(1);
    expect(shown(p)).toBe("board");
  });

  it("steps the page's selection trail from its Back and Forward buttons, which show only when the page keeps one", async () => {
    const bare = pane([]);
    expect(control(bare.p, "selection-back").style.display).toBe("none");
    const back = vi.fn();
    const forward = vi.fn();
    const { deps } = pane([]);
    const p = new SheetPane("sheetview-history", { ...deps, history: { back, forward } });
    mount(p);
    expect(control(p, "selection-back").style.display).toBe("");
    expect(control(p, "selection-back").disabled).toBe(true);
    p.setHistory(true, false);
    control(p, "selection-back").click();
    expect(back).toHaveBeenCalledOnce();
    expect(control(p, "selection-forward").disabled).toBe(true);
  });
});

// agni issue 1593: the board view shows its stack apart in WebGL, and leaving puts back the renderer
// and view it had.
describe("a board view's stack view", () => {
  const stack = {
    rows: [
      { name: "F.SilkS", kind: "silk", layer: "F.SilkS", thickness: "thickness unknown", material: "", color: "", topMm: 0, bottomMm: 0, thicknessDefaulted: true },
      { name: "F.Cu", kind: "copper", layer: "F.Cu", thickness: "0.035 mm", thicknessMm: 0.035, material: "", color: "#c83434", topMm: 0, bottomMm: 0.035 },
      { name: "dielectric 1", kind: "dielectric", layer: "", thickness: "thickness unknown", material: "FR4", color: "#b59a5b", topMm: 0.035, bottomMm: 0.135, thicknessDefaulted: true },
      { name: "B.Cu", kind: "copper", layer: "B.Cu", thickness: "0.035 mm", thicknessMm: 0.035, material: "", color: "#4d7fc4", topMm: 0.135, bottomMm: 0.17 },
    ],
    totalMm: 0.17,
    summary: "",
    disagrees: false,
    drills: [],
    outlineTris: [],
    unitsPerMm: 1e6,
    bodies: [
      { refDes: "U1", side: "front", outline: [0, 0, 1, 0, 1, 1], heightMm: 2, drawnHeightMm: 2 },
      { refDes: "R1", side: "back", outline: [0, 0, 1, 0, 1, 1], drawnHeightMm: 1, heightDefaulted: true },
    ],
  } as unknown as BoardStackView;

  function stackPane(withStack: boolean, gl: ReturnType<typeof fakeGl>["gl"] | null, canvases: HTMLCanvasElement[] = []) {
    const asked: string[] = [];
    const deps: SheetPaneDeps = {
      sheets: () => SHEETS,
      render: async (id, mode) => {
        asked.push(`${id} ${mode}`);
        return {
          svg: `<svg width="100" height="100" data-sheet="${id}"></svg>`,
          packed: mode === "webgl" ? ({ sheetId: id } as never) : undefined,
          boardLayers: id === "board" ? ROWS : [],
          boardStack: id === "board" && withStack ? stack : undefined,
        };
      },
      overlay: async () => "",
      drawnOn: async () => ({ sheets: ["board"] }),
      specs: () => [],
      onPick: vi.fn(),
      onPickEmpty: vi.fn(),
      onViewChange: vi.fn(),
      onFloat: vi.fn(),
      onClose: vi.fn(),
      onOpened: vi.fn(),
      renderer: () => "svg",
      gl: (_id, canvas) => (canvases.push(canvas), gl as never),
      everyLayer: EVERY,
    };
    const p = new SheetPane(`sheetview-${++panes}`, deps);
    mount(p);
    return { p, asked, deps };
  }

  const stackGl = () => {
    const { gl, calls } = fakeGl();
    let explode = -1;
    Object.assign(gl, {
      enterStack: (v: BoardStackView, rows: BoardLayerRow[]) => (calls.push(`enter ${v.rows.length} ${rows.length}`), true),
      leaveStack: () => calls.push("leave"),
      setExplode: (e: number) => (explode = e),
      setStackPreset: (p: string) => calls.push(`preset ${p}`),
      setStackBodies: (on: boolean) => calls.push(`bodies ${on}`),
      setStackLook: (look: string) => calls.push(`look ${look}`),
    });
    return { gl, calls, explode: () => explode };
  };
  const press = (p: SheetPane, sel: string) => (p.element.querySelector(sel) as HTMLButtonElement).click();
  const settle = () => new Promise((r) => setTimeout(r, 0));

  it("draws the stack in WebGL from an SVG board, and goes back to SVG when it leaves", async () => {
    const { gl, calls, explode } = stackGl();
    const { p, asked } = stackPane(true, gl);
    await p.open("board");
    expect(p.element.dataset.renderer).toBe("svg");
    await p.toggleStack();
    expect(asked).toEqual(["board svg", "board webgl"]);
    expect(calls).toContain(`enter 4 ${ROWS.length}`);
    expect(p.element.dataset.exploded).toBe("true");
    expect(explode()).toBeCloseTo(0.6, 9);
    expect((p.element.querySelector(".sheetview-stack-bar") as HTMLElement).hidden).toBe(false);
    press(p, '[data-stack-preset="front"]');
    expect(calls).toContain("preset front");
    press(p, '[data-action="explode"]');
    await settle();
    await settle();
    expect(calls).toContain("leave");
    expect(p.element.dataset.exploded).toBe("false");
    expect(asked).toEqual(["board svg", "board webgl", "board svg"]);
    expect(p.element.dataset.renderer).toBe("svg");
    expect(p.element.querySelector<HTMLInputElement>(".sheetview-webgl")?.checked).toBe(false);
  });

  // agni issue 2182: the net names are flat, so they hide over the 3D stack and come back after it in
  // whatever state the page's setting holds by then.
  it("hides the net names while the stack shows, and draws them again after it", async () => {
    const netNames = new NetNamesSetting(null, netNamesKey("/mounts/x/boards/b/view"));
    const { p, deps } = stackPane(true, stackGl().gl);
    deps.features = async () => ({ features: [], outline: [] });
    p.followNetNames(netNames);
    await p.open("board");
    const labels = p.element.querySelector<SVGSVGElement>(".net-labels")!;
    netNames.set(true);
    await vi.waitFor(() => expect(labels.style.display).toBe(""));
    await p.toggleStack();
    await vi.waitFor(() => expect(labels.style.display).toBe("none"));
    expect(labels.dataset.netLabels).toBe("0");
    expect(p.netLabelsActive()).toBe(true);
    await p.toggleStack();
    await vi.waitFor(() => expect(labels.style.display).toBe(""));

    await p.toggleStack();
    await vi.waitFor(() => expect(labels.style.display).toBe("none"));
    netNames.set(false);
    await p.toggleStack();
    await settle();
    await settle();
    expect(labels.style.display).toBe("none");
    expect(p.netLabelsActive()).toBe(false);
  });

  it("draws a second stack view on a fresh canvas, since the first one's context is lost", async () => {
    const { gl } = stackGl();
    const canvases: HTMLCanvasElement[] = [];
    const { p } = stackPane(true, gl, canvases);
    await p.open("board");
    await p.toggleStack();
    await p.toggleStack();
    await p.toggleStack();
    expect(canvases.length).toBe(2);
    expect(canvases[1]).not.toBe(canvases[0]);
    expect(canvases[0].isConnected).toBe(false);
    expect(canvases[1].isConnected).toBe(true);
    expect(canvases[1].classList.contains("sheetview-gl")).toBe(true);
  });

  it("opens the stack view in the layer look, and switches to the board look and back", async () => {
    const { gl, calls } = stackGl();
    const { p } = stackPane(true, gl);
    await p.open("board");
    await p.toggleStack();
    const pressed = () => [...p.element.querySelectorAll<HTMLButtonElement>("[data-stack-look]")].map((b) => [b.dataset.stackLook, b.getAttribute("aria-pressed")]);
    expect(pressed()).toEqual([
      ["layers", "true"],
      ["board", "false"],
    ]);
    press(p, '[data-stack-look="board"]');
    expect(calls[calls.length - 1]).toBe("look board");
    expect(pressed()).toEqual([
      ["layers", "false"],
      ["board", "true"],
    ]);
    press(p, '[data-stack-look="layers"]');
    expect(calls[calls.length - 1]).toBe("look layers");
  });

  it("shows the parts' bodies on entering, and hides them from the Parts toggle", async () => {
    const { gl, calls } = stackGl();
    const { p } = stackPane(true, gl);
    await p.open("board");
    await p.toggleStack();
    expect(calls).toContain("bodies true");
    expect(p.element.querySelector("[data-stack-bodies-note]")?.textContent).toBe(" (1 of 2 at a default 1 mm)");
    const box = p.element.querySelector<HTMLInputElement>('[data-action="stack-bodies"]')!;
    box.checked = false;
    box.dispatchEvent(new Event("change"));
    expect(calls[calls.length - 1]).toBe("bodies false");
  });

  it("disables the Stack button on a board whose file states no stack, or where WebGL2 is missing", async () => {
    const { p } = stackPane(false, stackGl().gl);
    await p.open("board");
    const button = p.element.querySelector('[data-action="explode"]') as HTMLButtonElement;
    expect(button.disabled).toBe(true);
    expect(button.title).toBe("the board's file states no layer stack");

    const { p: noGl } = stackPane(true, null);
    await noGl.open("board");
    await noGl.toggleStack();
    const b2 = noGl.element.querySelector('[data-action="explode"]') as HTMLButtonElement;
    expect(noGl.element.dataset.exploded).toBe("false");
    expect(b2.disabled).toBe(true);
    expect(b2.title).toBe("the stack view needs WebGL2, which this browser does not offer");
    expect(noGl.element.dataset.renderer).toBe("svg");
  });

  it("labels each stack row the file gives no thickness with the thickness the stack view draws it at", async () => {
    const { p } = stackPane(true, stackGl().gl);
    await p.open("board");
    const defaults = [...layerPop(p).querySelectorAll("[data-board-stack] tr")].map((r) => [
      r.querySelector(".board-stack-name")?.textContent,
      r.querySelector("[data-stack-default]")?.textContent ?? null,
    ]);
    expect(defaults).toEqual([
      ["F.SilkS", " (drawn on the surface)"],
      ["F.Cu", null],
      ["dielectric 1", " (drawn at 0.1 mm)"],
      ["B.Cu", null],
    ]);
  });
});

// agni issue 2213: an area's answer names a subject per part, and the view reads every sheet that
// draws one, so a board view does not call a two-part area absent.
describe("locatedOf", () => {
  const follow = create(BoardFollowSchema, { side: "back", layers: ["B.Cu", "B.SilkS"] });
  const resp = { subjects: [{ sheetIds: ["s1", "board"] }, { sheetIds: ["s2", "board"] }], boardFollow: follow };

  it("joins every subject's sheets, and follows the board when it was asked", () => {
    expect(locatedOf(resp, true)).toEqual({ sheets: ["s1", "board", "s2"], follow });
    expect(locatedOf(resp, false)).toEqual({ sheets: ["s1", "board", "s2"] });
  });

  it("gives no follow when the board draws none of them", () => {
    expect(locatedOf({ subjects: [{ sheetIds: ["s1"] }], boardFollow: follow }, true)).toEqual({ sheets: ["s1"] });
    expect(locatedOf({ subjects: [] }, true)).toEqual({ sheets: [] });
  });
});
