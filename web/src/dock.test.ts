// @vitest-environment jsdom
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import type { DockviewApi } from "dockview-core";
import { LAYOUT_KEY, VIEWER_PANELS, closeDiffPanel, createViewerDock, defaultChips, defaultLayout, openDiffPanel, queryHeight, type ViewerDock } from "./dock.js";

// The dock is goapplib's tsappkit-dock (agni issue 1549), which tests its own restore, reconcile,
// prune, reset and Panels menu. These cover what agni gives it: the registry and where each panel
// starts, the grid's default arrangement, and the viewer's drawers, buttons and sheet views (agni
// issue 1542).

beforeAll(() => {
  // jsdom has no ResizeObserver, and dockview-core watches its container with one.
  globalThis.ResizeObserver ??= class {
    observe(): void {}
    unobserve(): void {}
    disconnect(): void {}
  } as unknown as typeof ResizeObserver;
});

describe("panel registry", () => {
  it("lists every viewer panel once, with no retired one", () => {
    const ids = VIEWER_PANELS.map((p) => p.id);
    expect(new Set(ids).size).toBe(ids.length);
    expect([...ids].sort()).toEqual(
      ["agreement", "canvas", "changes", "checks", "coverage", "diff", "lexicon", "marks", "overview", "parts", "properties", "query", "review", "rules", "tables", "trace"].sort(),
    );
    expect(ids).not.toContain("files");
    expect(ids).not.toContain("details");
  });

  it("starts Sheets in the left drawer, and the findings, Review and the comparisons each in a right drawer", () => {
    const at = (id: string) => VIEWER_PANELS.find((p) => p.id === id)?.defaultPlacement;
    expect(at("overview")).toEqual({ kind: "drawer", edge: "left", drawer: "sheets" });
    for (const id of ["checks", "rules", "lexicon", "coverage", "marks"]) expect(at(id)).toEqual({ kind: "drawer", edge: "right", drawer: "checks" });
    expect(at("review")).toEqual({ kind: "drawer", edge: "right", drawer: "review" });
    for (const id of ["agreement", "diff", "changes"]) expect(at(id)).toEqual({ kind: "drawer", edge: "right", drawer: "compare" });
    for (const id of ["canvas", "properties", "parts", "query", "trace", "tables"]) expect(at(id)).toBeUndefined();
    expect(defaultChips()).toEqual([
      { drawer: "sheets", edge: "left", panels: ["overview"], title: "Sheets" },
      { drawer: "checks", edge: "right", panels: ["checks", "rules", "lexicon", "coverage", "marks"], title: "Checks" },
      { drawer: "review", edge: "right", panels: ["review"], title: "Review" },
      { drawer: "compare", edge: "right", panels: ["agreement", "diff", "changes"], title: "Agreement" },
    ]);
  });

  it("saves under a key the old dock never used, so every reader starts on the drawers once", () => {
    expect(LAYOUT_KEY).not.toBe("agni-work-page-dockview-layout-v3");
    // A v4 save holds Checks and Review in one right drawer, and would load that way.
    expect(LAYOUT_KEY).not.toBe("agni-dock-v4");
    // A v5 save holds Agreement, Diff and Changes in the grid beside the canvas.
    expect(LAYOUT_KEY).not.toBe("agni-dock-v5");
  });
});

describe("defaultLayout", () => {
  function fakeApi() {
    const added: { id: string; direction?: string; ref?: string }[] = [];
    const sizes: Record<string, { width?: number; height?: number }> = {};
    const active: string[] = [];
    const panel = (id: string) => ({
      api: { setActive: () => active.push(id), group: { api: { setSize: (s: { width?: number; height?: number }) => (sizes[id] = s) } } },
    });
    const api = {
      width: 1400,
      height: 1000,
      addPanel: (o: { id: string; position?: { direction: string; referencePanel?: string } }) =>
        added.push({ id: o.id, direction: o.position?.direction, ref: o.position?.referencePanel }),
      getPanel: (id: string) => (added.some((a) => a.id === id) ? panel(id) : undefined),
    } as unknown as DockviewApi;
    return { api, added, sizes, active };
  }

  it("builds the west rail, then splits the centre for the query strip, with no drawer panel in the grid", () => {
    const { api, added } = fakeApi();
    defaultLayout(api);
    expect(added).toEqual([
      { id: "canvas", direction: undefined, ref: undefined },
      { id: "properties", direction: "left", ref: "canvas" },
      { id: "parts", direction: "within", ref: "properties" },
      { id: "query", direction: "below", ref: "canvas" },
      { id: "trace", direction: "within", ref: "query" },
      { id: "tables", direction: "within", ref: "query" },
    ]);
  });

  it("opens each stack on its first tab at once, and sizes the rail and the query strip once laid out", () => {
    const { api, sizes, active } = fakeApi();
    let later: (() => void) | null = null;
    defaultLayout(api, (apply) => (later = apply));
    // A page that isn't in front gets no animation frames, so the tabs can't wait on the sizing.
    expect(active).toEqual(["query", "properties", "canvas"]);
    expect(sizes).toEqual({});
    later!();
    expect(sizes.properties).toEqual({ width: 260 });
    expect(sizes.query).toEqual({ height: 320 });
  });
});

describe("queryHeight", () => {
  it("gives a tall dock its fifth, a 1000px dock the floor, and a short one the cap", () => {
    expect(queryHeight(2400)).toBe(480);
    expect(queryHeight(1000)).toBe(320);
    expect(queryHeight(500)).toBe(225);
    expect(queryHeight(0)).toBe(320);
  });
});

describe("the viewer's dock", () => {
  let made: ViewerDock | null = null;
  afterEach(() => {
    made?.dock.dispose();
    made = null;
    document.body.replaceChildren();
  });

  function boot() {
    const container = document.createElement("div");
    const park = document.createElement("div");
    const menu = document.createElement("div");
    for (const p of VIEWER_PANELS) {
      const hole = document.createElement("div");
      hole.dataset.dockPanel = p.id;
      hole.textContent = p.id;
      park.appendChild(hole);
    }
    document.body.append(container, park, menu);
    made = createViewerDock(container, park, menu, null);
    return { v: made, container, park, menu };
  }

  it("puts the server-rendered holes in the grid and the drawers, the same element each time", () => {
    const { v, park } = boot();
    const canvasHole = document.querySelector('[data-dock-panel="canvas"]');
    expect(canvasHole?.parentElement).not.toBe(park);
    expect(v.dock.where("overview")).toEqual({ kind: "drawer", edge: "left", drawer: "sheets" });
    expect(v.dock.where("checks")).toEqual({ kind: "drawer", edge: "right", drawer: "checks" });
    expect(v.dock.where("review")).toEqual({ kind: "drawer", edge: "right", drawer: "review" });
    for (const id of ["agreement", "diff", "changes"]) expect(v.dock.where(id)).toEqual({ kind: "drawer", edge: "right", drawer: "compare" });
    expect(v.dock.where("canvas")).toEqual({ kind: "grid" });
    v.dock.place("checks", { kind: "grid" });
    expect(document.querySelectorAll('[data-dock-panel="checks"]').length).toBe(1);
    expect(v.dock.where("checks")).toEqual({ kind: "grid" });
  });

  it("adds a drawer button for Sheets, Checks, Review and the comparisons beside the Panels menu, which opens and closes its drawer", () => {
    const { v, menu } = boot();
    const buttons = [...menu.querySelectorAll<HTMLButtonElement>(".dock-drawer-btn")];
    expect(buttons.map((b) => b.textContent)).toEqual(["Sheets", "Checks", "Review", "Agreement"]);
    expect(menu.querySelector(".dock-panels-btn")).not.toBeNull();
    const opened = vi.spyOn(v.dock, "openDrawer");
    buttons[0].click();
    expect(buttons[0].classList.contains("active")).toBe(true);
    buttons[0].click();
    expect(opened).toHaveBeenLastCalledWith("sheets");
    expect(buttons[0].classList.contains("active")).toBe(false);
  });

  it("puts each drawer button in the rail on its drawer's edge when the page has rails", () => {
    const container = document.createElement("div");
    const park = document.createElement("div");
    const menu = document.createElement("div");
    const left = document.createElement("div");
    const right = document.createElement("div");
    for (const p of VIEWER_PANELS) {
      const hole = document.createElement("div");
      hole.dataset.dockPanel = p.id;
      park.appendChild(hole);
    }
    document.body.append(left, container, right, park, menu);
    made = createViewerDock(container, park, menu, null, { left, right });
    const texts = (el: HTMLElement) => [...el.querySelectorAll<HTMLButtonElement>(".dock-drawer-btn")].map((b) => b.textContent);
    expect(texts(left)).toEqual(["Sheets"]);
    expect(texts(right)).toEqual(["Checks", "Review", "Agreement"]);
    expect(texts(menu)).toEqual([]);
    expect(menu.querySelector(".dock-panels-btn")).not.toBeNull();
    const checks = right.querySelector<HTMLButtonElement>('[data-panel="checks"]')!;
    checks.click();
    expect(made.dock.where("checks")).toEqual({ kind: "drawer", edge: "right", drawer: "checks" });
    expect(checks.classList.contains("active")).toBe(true);
    const review = right.querySelector<HTMLButtonElement>('[data-panel="review"]')!;
    review.click();
    expect(review.classList.contains("active"), "Review's chip opens its own drawer").toBe(true);
    expect(checks.classList.contains("active"), "and that closes the other drawer on the edge").toBe(false);
  });

  // agni issue 2189: a chip per drawer, and each drawer its own tabs.
  it("keeps a chip per drawer as panels move between drawers, into a new one, and back to the grid", () => {
    const { v, menu } = boot();
    const chips = () => [...menu.querySelectorAll<HTMLButtonElement>(".dock-drawer-btn")].map((b) => `${b.dataset.drawer}:${b.textContent}`);
    const panels = (drawer: string) => v.dock.drawers().find((d) => d.id === drawer)?.panels;
    expect(chips()).toEqual(["sheets:Sheets", "checks:Checks", "review:Review", "compare:Agreement"]);
    expect(panels("review")).toEqual(["review"]);

    v.dock.place("rules", { kind: "drawer", edge: "right", drawer: "review" });
    expect(panels("review"), "Rules tabs beside Review").toEqual(["review", "rules"]);
    expect(panels("checks")).toEqual(["checks", "lexicon", "coverage", "marks"]);
    expect(chips()).toEqual(["sheets:Sheets", "checks:Checks", "review:Review", "compare:Agreement"]);

    v.dock.place("lexicon", { kind: "drawer", edge: "right", drawer: "lexicon" });
    expect(chips(), "a new drawer gets a chip of its own").toEqual(["sheets:Sheets", "checks:Checks", "review:Review", "compare:Agreement", "lexicon:Lexicon"]);

    v.dock.place("lexicon", { kind: "grid" });
    expect(chips(), "an emptied drawer takes its chip with it").toEqual(["sheets:Sheets", "checks:Checks", "review:Review", "compare:Agreement"]);

    v.dock.place("checks", { kind: "grid" });
    expect(chips(), "a drawer's chip is named by the panel now first in it").toEqual(["sheets:Sheets", "checks:Coverage", "review:Review", "compare:Agreement"]);
    const panelsBtn = menu.querySelector(".dock-panels-btn")!;
    for (const chip of menu.querySelectorAll(".dock-drawer-btn")) expect(chip.compareDocumentPosition(panelsBtn) & Node.DOCUMENT_POSITION_FOLLOWING, "the chips stay in front of the Panels menu").toBeTruthy();
  });

  it("closes a panel's drawer for a chosen sheet, and leaves a grid panel alone", () => {
    const { v } = boot();
    v.dock.show("overview");
    const opened = vi.spyOn(v.dock, "openDrawer");
    v.hideDrawerOf("overview");
    expect(opened).toHaveBeenLastCalledWith("sheets", false);
    opened.mockClear();
    v.hideDrawerOf("canvas");
    expect(opened).not.toHaveBeenCalled();
  });

  it("reveals a grid panel with both drawers closed, and a drawer panel in its open drawer", () => {
    const { v } = boot();
    v.dock.show("checks");
    const toggled = vi.spyOn(v.dock, "toggleDrawer");
    expect(v.reveal("query")).toBe(true);
    expect(toggled.mock.calls).toEqual([
      ["left", false],
      ["right", false],
    ]);
    toggled.mockClear();
    expect(v.reveal("checks")).toBe(true);
    expect(toggled).not.toHaveBeenCalled();
    expect(v.reveal("no-such-panel")).toBe(false);
  });

  // A first page keeps Diff and Changes in the Compare drawer (agni issue 2257). The drawer's scrim
  // would cover the Tables a comparison fills, so a comparison moves them into the grid, Diff behind
  // the canvas and Changes in a rail, and closing it puts them back.
  it("moves Diff and Changes out of the Compare drawer for a comparison, and back once closed", () => {
    const { v } = boot();
    const group = (id: string) => v.dock.api.getPanel(id)?.group;
    const inDrawer = { kind: "drawer", edge: "right", drawer: "compare" };
    openDiffPanel(v.dock);
    expect(v.dock.where("diff")).toEqual({ kind: "grid" });
    expect(v.dock.where("changes")).toEqual({ kind: "grid" });
    expect(group("diff"), "Diff tabs behind the canvas").toBe(group("canvas"));
    expect(group("diff")?.activePanel?.id).toBe("diff");
    expect(group("changes")?.panels.map((p) => p.id), "Changes sits in a rail of its own").toEqual(["changes"]);
    closeDiffPanel(v.dock);
    expect(v.dock.where("diff")).toEqual(inDrawer);
    expect(v.dock.where("changes")).toEqual(inDrawer);
    expect(group("canvas")?.activePanel?.id).toBe("canvas");
  });

  // A reader who drags Diff and Changes into the grid behind the canvas, as the layout before agni
  // issue 2257 put them, gets Changes in a rail beside Diff (agni issue 1559).
  it("opens a comparison with Changes in a rail beside Diff, and tabs it back with Diff once closed", () => {
    const { v } = boot();
    const group = (id: string) => v.dock.api.getPanel(id)?.group;
    v.dock.place("diff", { kind: "grid" });
    v.dock.place("changes", { kind: "grid" });
    v.dock.api.getPanel("diff")?.api.moveTo({ group: group("canvas")!, position: "center" });
    v.dock.api.getPanel("changes")?.api.moveTo({ group: group("canvas")!, position: "center" });
    expect(group("changes"), "Changes tabs with Diff").toBe(group("diff"));
    openDiffPanel(v.dock);
    expect(group("changes")).not.toBe(group("diff"));
    expect(group("changes")?.panels.map((p) => p.id)).toEqual(["changes"]);
    expect(group("diff")?.activePanel?.id).toBe("diff");
    expect(group("changes")?.activePanel?.id).toBe("changes");
    closeDiffPanel(v.dock);
    expect(group("changes")).toBe(group("diff"));
    expect(group("canvas")?.activePanel?.id).toBe("canvas");
  });

  // A first page keeps Agreement in the Compare drawer (agni issue 2257). Its chip opens the drawer,
  // and a second press leaves it open (agni issue 2188).
  it("opens Agreement in the Compare drawer, and keeps the drawer open on a second press", () => {
    const { v } = boot();
    const compare = () => v.dock.drawers().find((d) => d.id === "compare");
    expect(compare()?.open).toBe(false);
    v.openAgreement();
    expect(compare()?.open).toBe(true);
    expect(v.dock.where("agreement")).toEqual({ kind: "drawer", edge: "right", drawer: "compare" });
    v.openAgreement();
    expect(compare()?.open, "a second press leaves the drawer open").toBe(true);
  });

  // An Agreement the reader put behind the canvas opens its lists beside the sheet they are about
  // (agni issue 2003). A second press compares again and leaves the panel open (agni issue 2188).
  it("opens Agreement in a rail beside the canvas, and keeps it there on a second press", () => {
    const { v } = boot();
    const group = (id: string) => v.dock.api.getPanel(id)?.group;
    v.dock.place("agreement", { kind: "grid" });
    v.dock.api.getPanel("agreement")?.api.moveTo({ group: group("canvas")!, position: "center" });
    v.dock.show("canvas");
    expect(group("agreement"), "Agreement tabs behind the canvas").toBe(group("canvas"));
    expect(group("canvas")?.activePanel?.id).toBe("canvas");
    v.openAgreement();
    expect(group("agreement")).not.toBe(group("canvas"));
    expect(group("agreement")?.panels.map((p) => p.id)).toEqual(["agreement"]);
    expect(group("canvas")?.activePanel?.id, "the sheet stays in front beside the lists").toBe("canvas");
    const rail = group("agreement");
    v.openAgreement();
    expect(group("agreement"), "a second press leaves the panel in its rail").toBe(rail);
    expect(v.dock.api.getPanel("agreement")?.api.isVisible).toBe(true);
    expect(group("canvas")?.activePanel?.id).toBe("canvas");
  });

  it("opens an Agreement the reader moved to a drawer in its drawer, and leaves it there", () => {
    const { v } = boot();
    v.dock.place("agreement", { kind: "drawer", edge: "right", drawer: "checks" });
    v.hideDrawerOf("agreement");
    const shown = vi.spyOn(v.dock, "show");
    v.openAgreement();
    expect(shown).toHaveBeenCalledWith("agreement");
    expect(v.dock.drawers().find((d) => d.id === "checks")?.open).toBe(true);
    v.openAgreement();
    expect(v.dock.drawers().find((d) => d.id === "checks")?.open, "a second press leaves the drawer open").toBe(true);
    expect(v.dock.where("agreement")).toEqual({ kind: "drawer", edge: "right", drawer: "checks" });
  });

  it("leaves a Changes the reader moved where they put it", () => {
    const { v } = boot();
    v.dock.place("changes", { kind: "drawer", edge: "right", drawer: "checks" });
    openDiffPanel(v.dock);
    expect(v.dock.where("changes")).toEqual({ kind: "drawer", edge: "right", drawer: "checks" });
    closeDiffPanel(v.dock);
    expect(v.dock.where("changes")).toEqual({ kind: "drawer", edge: "right", drawer: "checks" });
  });

  it("docks a sheet view beside the canvas, tabs the next one with it, and says when one closes", () => {
    const { v } = boot();
    const closed: string[] = [];
    v.addSheetView("sheetview-1", "Power", document.createElement("div"), () => closed.push("sheetview-1"));
    v.addSheetView("sheetview-2", "Board", document.createElement("div"), () => closed.push("sheetview-2"));
    expect(v.dock.where("sheetview-1")).toEqual({ kind: "grid" });
    expect(v.dock.api.getPanel("sheetview-1")?.group.id).toBe(v.dock.api.getPanel("sheetview-2")?.group.id);
    expect(v.dock.api.getPanel("sheetview-1")?.group.id).not.toBe(v.dock.api.getPanel("canvas")?.group.id);
    v.setTitle("sheetview-2", "Board, bottom");
    expect(v.dock.api.getPanel("sheetview-2")?.title).toBe("Board, bottom");
    v.dock.toggle("sheetview-1");
    expect(closed).toEqual(["sheetview-1"]);
    expect(v.dock.where("sheetview-1")).toBeNull();
  });
});
