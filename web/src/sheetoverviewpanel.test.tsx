// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { sheetOverviewPanelIsland } from "./sheetoverviewpanel.jsx";
import type { OverviewState, SheetTile } from "./sheetoverview.js";
import { createSignal } from "solid-js";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { ArtifactSchema, ArtifactType } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import type { FilesControl } from "./designslots.jsx";

function mkTile(t: Pick<SheetTile, "id" | "name" | "count" | "unresolved"> & Partial<SheetTile>): SheetTile {
  return { parentId: "", local: 0, ...t };
}

function mountPanel() {
  const onSelect = vi.fn();
  const el = document.createElement("div");
  document.body.appendChild(el);
  const { island, view } = sheetOverviewPanelIsland(el, null, { onSelect });
  island.activate();
  return { el, view, onSelect };
}

function state(over: Partial<OverviewState>): OverviewState {
  return {
    tiles: [
      mkTile({ id: "s1", name: "Root", count: 3, unresolved: 0 }),
      mkTile({ id: "s2", name: "Power", count: 0, unresolved: 0 }),
    ],
    activeId: "s1",
    ruleCount: 2,
    ranCount: 2,
    ...over,
  };
}

beforeEach(() => document.body.replaceChildren());

describe("sheetOverviewPanelIsland", () => {
  it("renders a tile per sheet with a firing badge, nothing on a clean sheet, marking the shown sheet", () => {
    const { el, view } = mountPanel();
    view.setState(state({}));
    const tiles = [...el.querySelectorAll(".sheet-tile")];
    expect(tiles.map((t) => t.querySelector(".sheet-tile-name")?.textContent)).toEqual(["Root", "Power"]);
    expect(tiles[0].querySelector(".sheet-tile-count.firing")?.textContent).toBe("3");
    expect(tiles[1].querySelector(".sheet-tile-count")).toBeNull();
    expect(tiles[0].classList.contains("active")).toBe(true);
    expect(tiles[1].classList.contains("active")).toBe(false);
  });

  it("shows a dash instead of a misleading 0 when no rules are selected", () => {
    const { el, view } = mountPanel();
    view.setState(state({ ruleCount: 0 }));
    expect(el.querySelectorAll(".sheet-tile-count.norules").length).toBe(2);
    expect(el.querySelectorAll(".sheet-tile-count:not(.norules)").length).toBe(0);
  });

  // agni issue 1132: before Run checks every sheet badged a green 0, a clean claim over rules that never ran.
  it("draws no count before any selected rule has run", () => {
    const { el, view } = mountPanel();
    view.setState(state({ ranCount: 0 }));
    expect(el.querySelectorAll(".sheet-tile").length).toBe(2);
    expect(el.querySelectorAll(".sheet-tile-count").length).toBe(0);
  });

  it("emits the sheet id on tile click and hints when no design is open", () => {
    const { el, view, onSelect } = mountPanel();
    expect(el.textContent).toContain("No design open");
    view.setState(state({}));
    (el.querySelectorAll(".sheet-tile")[1] as HTMLButtonElement).click();
    expect(onSelect).toHaveBeenCalledWith("s2");
  });
});

// agni issue 350: the tile used to badge an inconclusive result red beside the defects, and a sheet
// whose findings were all undecided badged a green 0.
describe("sheet tiles and inconclusive results", () => {
  it("counts them beside the defects rather than in them", () => {
    const { el, view } = mountPanel();
    view.setState(state({ tiles: [mkTile({ id: "s1", name: "Root", count: 2, unresolved: 3 })] }));
    const tile = el.querySelector(".sheet-tile")!;
    expect(tile.querySelector(".sheet-tile-count.firing")?.textContent).toBe("2");
    expect(tile.querySelector(".sheet-tile-count.unresolved")?.textContent).toBe("3?");
  });

  it("does not call a sheet clean when its only findings are undecided", () => {
    const { el, view } = mountPanel();
    view.setState(state({ tiles: [mkTile({ id: "s1", name: "Root", count: 0, unresolved: 4 })] }));
    const tile = el.querySelector(".sheet-tile")!;
    expect(tile.querySelector(".sheet-tile-count.firing")).toBeNull();
    expect([...tile.querySelectorAll(".sheet-tile-count")].map((b) => b.textContent)).toEqual(["4?"]);
  });
});

// agni issue 1141: a hierarchical design nests in the dock as it does in the file tree.
describe("a hierarchical design in the Sheets dock", () => {
  const tiles = [
    mkTile({ id: "/", name: "Root", count: 0, unresolved: 0 }),
    mkTile({ id: "/Power", name: "Power", parentId: "/", count: 0, unresolved: 0 }),
    mkTile({ id: "/Power/1", name: "Power/1", parentId: "/Power", count: 2, unresolved: 0 }),
    mkTile({ id: "/IO", name: "IO", parentId: "/", count: 0, unresolved: 0 }),
    mkTile({ id: "/IO/1", name: "IO/1", parentId: "/IO", count: 0, unresolved: 0 }),
  ];
  const names = (el: HTMLElement) => [...el.querySelectorAll(".sheet-tile-name")].map((n) => n.textContent);
  const depthOf = (el: HTMLElement, name: string) => {
    let d = 0;
    let at = [...el.querySelectorAll(".sheet-tile-name")].find((n) => n.textContent === name)!.closest("ul");
    while (at && at !== el.firstElementChild) {
      d++;
      at = at.parentElement!.closest("ul");
    }
    return d;
  };

  it("nests each sheet under its parent and opens the sheet a nested tile names", () => {
    const { el, view, onSelect } = mountPanel();
    view.setState(state({ tiles, activeId: "/" }));
    expect(names(el)).toEqual(["Root", "Power", "Power/1", "IO", "IO/1"]);
    expect(["Root", "Power", "Power/1"].map((n) => depthOf(el, n))).toEqual([0, 1, 2]);
    [...el.querySelectorAll<HTMLButtonElement>(".sheet-tile")].find((b) => b.textContent?.startsWith("IO/1"))!.click();
    expect(onSelect).toHaveBeenCalledWith("/IO/1");
  });

  it("folds a parent's sheets away and back", () => {
    const { el, view } = mountPanel();
    view.setState(state({ tiles, activeId: "/" }));
    const power = [...el.querySelectorAll(".sheet-tile-row")].find((r) => r.textContent?.includes("Power") && !r.textContent.includes("Power/1"))!;
    power.querySelector<HTMLButtonElement>("button.sheet-tile-twist")!.click();
    expect(names(el)).toEqual(["Root", "Power", "IO", "IO/1"]);
    power.querySelector<HTMLButtonElement>("button.sheet-tile-twist")!.click();
    expect(names(el)).toContain("Power/1");
  });

  it("shows a sheet's full id on hover where its label differs, and keeps a flat design free of fold arrows", () => {
    const { el, view } = mountPanel();
    view.setState(state({ tiles, activeId: "/" }));
    const io1 = [...el.querySelectorAll<HTMLButtonElement>(".sheet-tile")].find((b) => b.textContent?.startsWith("IO/1"))!;
    expect(io1.title).toBe("/IO/1");
    view.setState(state({}));
    expect(el.querySelectorAll(".sheet-tile-twist")).toHaveLength(0);
  });
});

// agni issue 1142: the pills say what they count.
describe("what the count pills mean", () => {
  it("says on the red pill how many defects are drawn on the sheet alone", () => {
    const { el, view } = mountPanel();
    view.setState(state({ tiles: [mkTile({ id: "s1", name: "1", count: 5, unresolved: 0, local: 2 })] }));
    expect(el.querySelector(".sheet-tile-count.firing")!.getAttribute("title")).toBe("5 defects on this sheet, 2 drawn here alone and 3 also on other sheets");
  });

  it("explains both pills in a legend once a run has counted, and not before", () => {
    const { el, view } = mountPanel();
    view.setState(state({ ranCount: 0 }));
    expect(el.querySelector(".sheet-tiles-legend")).toBeNull();
    view.setState(state({}));
    const legend = el.querySelector(".sheet-tiles-legend")!.textContent!;
    expect(legend).toContain("defects");
    expect(legend).toContain("inconclusive");
    expect(legend).toContain("counts on each");
  });
});

// A sheet opens in a view of its own only when the reader asks (agni issue 1326).
describe("opening a sheet beside the canvas", () => {
  it("offers each tile's sheet in a new view when the page can open one", () => {
    const onSelect = vi.fn();
    const onOpenBeside = vi.fn();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const { island, view } = sheetOverviewPanelIsland(el, null, { onSelect, onOpenBeside });
    island.activate();
    view.setState(state({}));
    const beside = [...el.querySelectorAll(".sheet-tile-beside")] as HTMLButtonElement[];
    expect(beside.length).toBe(2);
    beside[1].click();
    expect(onOpenBeside).toHaveBeenCalledWith("s2");
    expect(onSelect).not.toHaveBeenCalled();
  });

  it("offers nothing when the page cannot open a view", () => {
    const { el, view } = mountPanel();
    view.setState(state({}));
    expect(el.querySelectorAll(".sheet-tile-beside").length).toBe(0);
  });
});

// agni 1351: the Board tile lists the board's layers while the board is shown.
describe("the Board tile's layers", () => {
  const rows = [
    { name: "F.Cu", kind: "copper", side: "front", color: "#c83434", svgSelector: "", groups: [] },
    { name: "In1.Cu", kind: "copper", side: "inner", color: "#8a6d3b", svgSelector: "", groups: [] },
  ] as unknown as OverviewState["boardLayers"];
  function mountLayers() {
    const layers = { onToggle: vi.fn(), onSolo: vi.fn(), onPreset: vi.fn() };
    const el = document.createElement("div");
    document.body.appendChild(el);
    const { island, view } = sheetOverviewPanelIsland(el, null, { onSelect: vi.fn(), layers });
    island.activate();
    const tiles = [mkTile({ id: "s1", name: "Root", count: 0, unresolved: 0 }), mkTile({ id: "board", name: "Board", count: 0, unresolved: 0 })];
    return { el, view, layers, tiles };
  }

  it("shows a checkbox per layer under the Board tile, unchecked when hidden", () => {
    const { el, view, tiles } = mountLayers();
    view.setState(state({ tiles, activeId: "board", boardLayers: rows, hiddenLayers: ["In1.Cu"] }));
    const boxes = [...el.querySelectorAll<HTMLInputElement>(".board-layer-row input")];
    expect([...el.querySelectorAll(".board-layer-name")].map((n) => n.textContent)).toEqual(["F.Cu", "In1.Cu"]);
    expect(boxes.map((b) => b.checked)).toEqual([true, false]);
  });

  // agni issue 1603
  it("states each layer's thickness and lists the stack, saying when the layers miss the stated total", () => {
    const { el, view, tiles } = mountLayers();
    const thick = [{ ...rows![0], thickness: "0.035 mm" }, { ...rows![1], thickness: "" }] as unknown as OverviewState["boardLayers"];
    const boardStack = {
      rows: [{ name: "F.Cu", kind: "copper", layer: "F.Cu", thickness: "0.035 mm", material: "" }],
      summary: "the layers sum to 0.035 mm, and the file states a board thickness of 1.6 mm",
      disagrees: true,
    } as unknown as OverviewState["boardStack"];
    view.setState(state({ tiles, activeId: "board", boardLayers: thick, boardStack, hiddenLayers: [] }));
    expect([...el.querySelectorAll("[data-thickness]")].map((n) => n.textContent)).toEqual(["0.035 mm"]);
    const summary = el.querySelector(".board-stack-summary") as HTMLElement;
    expect(summary.dataset.disagrees).toBe("true");
    expect(summary.textContent).toContain("the file states a board thickness of 1.6 mm");
  });

  // agni issue 2038
  it("states each layer's size from the catalog's counts, and nothing for a row with no chunk", () => {
    const { el, view, tiles } = mountLayers();
    const boardStats = {
      "F.Cu": { bytes: BigInt(3 * 1024 * 1024 + 400 * 1024), vertices: BigInt(120000), primitives: BigInt(9000), labels: BigInt(12) },
    } as unknown as OverviewState["boardStats"];
    view.setState(state({ tiles, activeId: "board", boardLayers: rows, boardStats, hiddenLayers: [] }));
    const sizes = [...el.querySelectorAll<HTMLElement>("[data-bytes]")];
    expect(sizes.map((n) => `${n.closest(".board-layer-row")?.querySelector(".board-layer-name")?.textContent} ${n.textContent} ${n.dataset.bytes}`)).toEqual([
      `F.Cu 3.4 MB ${3 * 1024 * 1024 + 400 * 1024}`,
    ]);
    expect(sizes[0].title).toBe("120000 vertices, 9000 primitives, 12 labels");
  });

  // agni issue 2030
  it("marks each value the stackup table beside the board supplied, shows each dielectric's er, and says unknown for a missing thickness", () => {
    const { el, view, tiles } = mountLayers();
    const boardStack = {
      rows: [
        { name: "F.SilkS", kind: "silk", layer: "F.SilkS", thickness: "0.01 mm", thicknessMm: 0.01, material: "", supplied: ["thickness"] },
        { name: "dielectric 1", kind: "dielectric", layer: "", thickness: "thickness unknown", material: "PR2116", epsilonR: 4.1, supplied: [] },
        { name: "dielectric 3", kind: "dielectric", layer: "", thickness: "0.2 mm", thicknessMm: 0.2, material: "PR2116", epsilonR: 4.1, supplied: ["material", "epsilon_r"] },
      ],
      summary: "",
      disagrees: false,
    } as unknown as OverviewState["boardStack"];
    view.setState(state({ tiles, activeId: "board", boardLayers: rows, boardStack, hiddenLayers: [] }));
    const marks = [...el.querySelectorAll<HTMLElement>("[data-stack-supplied]")].map((m) => `${m.closest("tr")?.querySelector(".board-stack-name")?.textContent} ${m.dataset.stackSupplied}`);
    expect(marks).toEqual(["F.SilkS thickness", "dielectric 3 material", "dielectric 3 epsilon_r"]);
    expect([...el.querySelectorAll<HTMLElement>("[data-stack-er]")].map((n) => n.dataset.stackEr)).toEqual(["", "4.1", "4.1"]);
    expect(el.querySelector(".board-stack-supplied-note")?.textContent).toContain("stackup table beside the board");
    // A thickness the file and the table both leave out reads "unknown" in its column, short enough
    // for a narrow drawer.
    expect([...el.querySelectorAll(".board-stack-thickness")].map((n) => n.firstChild?.textContent)).toEqual(["0.01 mm", "unknown", "0.2 mm"]);
  });

  it("lists no layers while a schematic sheet is shown", () => {
    const { el, view, tiles } = mountLayers();
    view.setState(state({ tiles, activeId: "s1", boardLayers: rows, hiddenLayers: [] }));
    expect(el.querySelector(".board-layers")).toBeNull();
  });

  it("toggles on a click, shows one alone on a double-click, and applies a preset", () => {
    const { el, view, layers, tiles } = mountLayers();
    view.setState(state({ tiles, activeId: "board", boardLayers: rows, hiddenLayers: [] }));
    el.querySelectorAll<HTMLInputElement>(".board-layer-row input")[1].click();
    expect(layers.onToggle).toHaveBeenCalledWith("In1.Cu");
    expect(layers.onSolo).not.toHaveBeenCalled();
    // The second click of a double-click shows the row alone, even on a row drawn again between the
    // two clicks.
    view.setState(state({ tiles, activeId: "board", boardLayers: rows, hiddenLayers: ["In1.Cu"] }));
    el.querySelectorAll(".board-layer-row")[0].dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 2 }));
    expect(layers.onSolo).toHaveBeenCalledWith("F.Cu");
    expect(layers.onToggle).toHaveBeenCalledTimes(1);
    // A key press on the checkbox arrives as a click with detail 0, and toggles.
    el.querySelectorAll(".board-layer-row")[1].dispatchEvent(new MouseEvent("click", { bubbles: true, detail: 0 }));
    expect(layers.onToggle).toHaveBeenLastCalledWith("In1.Cu");
    expect(layers.onSolo).toHaveBeenCalledTimes(1);
    const back = [...el.querySelectorAll<HTMLButtonElement>(".board-layer-preset")].find((b) => b.textContent === "Back");
    back!.click();
    expect(layers.onPreset).toHaveBeenCalledWith("back");
  });
});

// agni issue 2219: a stored design shows its netlist, schematic and board as slots in place of the
// board strip, and a refused upload says why in the panel.
describe("a stored design's slots in the Sheets panel", () => {
  const board = { attached: "", onPick: () => undefined, onClear: () => undefined };
  const held = [create(ArtifactSchema, { name: "designs/g/artifacts/schematic", type: ArtifactType.SCHEMATIC, entry: "g.kicad_sch" })];
  const mountWith = (files: FilesControl | undefined) => {
    const el = document.createElement("div");
    document.body.appendChild(el);
    const [control] = createSignal(files);
    const { island, view } = sheetOverviewPanelIsland(el, null, { onSelect: vi.fn(), board, files: control });
    island.activate();
    view.setState(state({}));
    return el;
  };

  it("shows the board strip when the page has no stored design", () => {
    const el = mountWith(undefined);
    expect(el.querySelector(".sheet-board-pick")).not.toBeNull();
    expect(el.querySelector('[data-testid="sheet-slots"]')).toBeNull();
  });

  it("shows a slot each, with what the design holds, and sends a pick to its slot", async () => {
    const sent: [string, string[]][] = [];
    const el = mountWith({
      artifacts: async () => held,
      upload: async (kind, files) => {
        sent.push([kind, Object.keys(files)]);
        return { failed: false, words: "" };
      },
    });
    expect(el.querySelector(".sheet-board-pick")).toBeNull();
    await vi.waitFor(() => expect(el.querySelector('[data-testid="slot-schematic"]')?.getAttribute("data-held")).toBe("schematic"));
    expect(el.querySelector('[data-testid="slot-board"]')?.textContent).toContain("none yet");
    const input = el.querySelector('[data-testid="slot-board-pick-files"]') as HTMLInputElement;
    Object.defineProperty(input, "files", { value: [new File(["(kicad_pcb)"], "g.kicad_pcb")] });
    input.dispatchEvent(new Event("change"));
    await vi.waitFor(() => expect(sent).toEqual([["board", ["g.kicad_pcb"]]]));
  });

  it("shows the server's refusal under the slots", async () => {
    const el = mountWith({
      artifacts: async () => held,
      upload: async () => {
        throw new ConnectError("artifact board's files read as a schematic, from g.kicad_sch, not a board", Code.InvalidArgument);
      },
    });
    const input = el.querySelector('[data-testid="slot-board-pick-files"]') as HTMLInputElement;
    Object.defineProperty(input, "files", { value: [new File(["x"], "g.kicad_sch")] });
    input.dispatchEvent(new Event("change"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="sheet-slots-status"]')?.textContent).toBe("artifact board's files read as a schematic, from g.kicad_sch, not a board"));
  });
});
