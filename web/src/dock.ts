// dock.ts is the dockable panel shell (WS9-021), built on goapplib's tsappkit-dock (agni issues 1549
// and 1542). Each Solid island mounts once at boot in a server-rendered hole, and the holes live in a
// hidden "park" container. The dock asks for a panel's hole (hostFor) whenever the panel arrives in
// the grid, a float or a drawer, and hands it back (release) when it leaves, so an island survives
// its panel being closed, reopened or moved, and C11's shell + islands split is untouched.
//
// The design's own navigation (Sheets) opens from a drawer on the left. What the engine found (Checks
// and its reference panels), what a person asked for (Review) and the comparisons (Compare) open from
// three drawers on the right, so the drawing and the board beside it keep the width (agni issues 1542,
// 2189 and 2257). Each drawer has
// a chip on its edge's rail. A reader can move a panel into another drawer, into a new one, or back
// into the grid from its ⋯ menu, and Reset layout puts them back in their drawers.
import { createDock, type Dock, type DrawerEdge, type PanelDef } from "@panyam/tsappkit-dock";
import { solidPopoutEvents } from "@panyam/tsappkit-solid";
import { PopoutDocuments } from "./popouts.js";
import { appBase } from "./router.js";
import type { DockviewApi } from "dockview-core";
import "dockview-core/dist/styles/dockview.css";

const SHEETS = { kind: "drawer", edge: "left", drawer: "sheets" } as const;
const CHECKS = { kind: "drawer", edge: "right", drawer: "checks" } as const;
const REVIEW = { kind: "drawer", edge: "right", drawer: "review" } as const;
const COMPARE = { kind: "drawer", edge: "right", drawer: "compare" } as const;

// VIEWER_PANELS is the registry that the dock is built from. Panel ids double as dockview ids and as
// the data-dock-panel key of the server-rendered hole. Every panel opens on a fresh page, in the grid
// or in its drawer. The order is the Panels menu's, and the drawers' tab order.
export const VIEWER_PANELS: readonly PanelDef[] = [
  // The canvas is the page's own drawing, built once with its listeners on its element, so it stays in
  // the page. A board for a second monitor is a sheet view, which can pop out (agni issue 2175).
  { id: "canvas", title: "Canvas", popout: false },
  // Properties describes whatever is selected (agni issue 902), so a fresh page needs it visible or a
  // click on the drawing paints nowhere. Parts tabs with it, since both answer "what is this".
  { id: "properties", title: "Properties" },
  { id: "parts", title: "Parts" },
  // The datalog query panel (WS9-036) holds the centre column's bottom strip, under the drawing it
  // asks about. Trace (agni issue 600) and Tables (agni issues 898 and 956) tab with it.
  { id: "query", title: "Query" },
  { id: "trace", title: "Trace" },
  { id: "tables", title: "Tables" },
  // The birds-eye sheet list (WS9-025), in the left drawer (agni issue 1542).
  { id: "overview", title: "Sheets", defaultPlacement: SHEETS },
  // The findings with the Run button (WS9) and the references that explain them are tabs in one right
  // drawer. The checklist verdict (WS9-052) has a right drawer of its own (agni issue 2189).
  { id: "checks", title: "Checks", defaultPlacement: CHECKS },
  { id: "review", title: "Review", defaultPlacement: REVIEW },
  { id: "rules", title: "Rules", defaultPlacement: CHECKS },
  { id: "lexicon", title: "Lexicon", defaultPlacement: CHECKS },
  { id: "coverage", title: "Coverage", defaultPlacement: CHECKS },
  // The marks on the design's series, beside the findings they sit with (agni issue 1594).
  { id: "marks", title: "Marks", defaultPlacement: CHECKS },
  // How well the schematic and the board agree (agni issues 1590 and 2003), the diff view (WS9-005)
  // and its changed-item list (WS9-006) compare the design with something else. A first visit
  // rarely does, so they share a right drawer and the grid keeps the drawing (agni issue 2257).
  { id: "agreement", title: "Agreement", defaultPlacement: COMPARE },
  { id: "diff", title: "Diff", defaultPlacement: COMPARE },
  { id: "changes", title: "Changes", defaultPlacement: COMPARE },
];

// LAYOUT_KEY is where the dock saves its layout. tsappkit-dock saves a different shape from the
// layout agni's own dock saved under "agni-work-page-dockview-layout-v3", so a new key starts every
// reader on the default once, with Sheets, Checks, Review and Compare in their drawers. Bump it when the
// default arrangement changes, since a saved layout wins over the default. v6 moves Agreement, Diff
// and Changes into the Compare drawer (agni issue 2257), and a v5 save would keep them in the grid.
export const LAYOUT_KEY = "agni-dock-v6";

// RAIL_FRACTION and QUERY_FRACTION size the boot layout, a west rail for Properties beside a centre
// column whose bottom fifth is the query panel. Fractions rather than pixels, so the rail's tab labels
// are readable on a laptop and it doesn't become a canyon on a desktop.
const RAIL_FRACTION = 0.15;
const RAIL_MIN_PX = 260;
const QUERY_FRACTION = 0.2;
const QUERY_FALLBACK_PX = 320;
// QUERY_MIN_PX is the shortest the Query panel opens. Its tab strip, query box and Run row take about
// 190px, so a fifth of a 1000px window showed no result row at all (agni issue 759). QUERY_MAX_FRACTION
// keeps the floor from taking most of a short window from the drawing.
const QUERY_MIN_PX = 320;
const QUERY_MAX_FRACTION = 0.45;

// queryHeight is the Query panel's opening height for a dock that tall: a fifth of it, but never
// less than QUERY_MIN_PX, and never more than QUERY_MAX_FRACTION of it.
export function queryHeight(dockHeight: number): number {
  if (!dockHeight) return QUERY_FALLBACK_PX;
  return Math.round(Math.min(Math.max(dockHeight * QUERY_FRACTION, QUERY_MIN_PX), dockHeight * QUERY_MAX_FRACTION));
}

// defaultLayout is the grid's boot arrangement. The drawers' panels go to their drawers after it.
//
//   west 15%     centre
//   ┌──────────┬───────────────────────────────────────┐
//   │Properties│ [Canvas]                              │
//   │ Parts    │                                       │
//   │          ├───────────────────────────────────────┤
//   │          │ [Query] Trace Tables  20% h, ≥ 320px  │
//   └──────────┴───────────────────────────────────────┘
//
// Each position is relative to the reference panel's GROUP, so the rail is built before the centre
// is split, and the query strip then divides the centre column alone.
export function defaultLayout(api: DockviewApi, whenReady: (apply: () => void) => void = (apply) => whenSized(api, apply)): void {
  api.addPanel({ id: "canvas", component: "canvas", title: "Canvas" });
  api.addPanel({ id: "properties", component: "properties", title: "Properties", position: { direction: "left", referencePanel: "canvas" } });
  api.addPanel({ id: "parts", component: "parts", title: "Parts", position: { direction: "within", referencePanel: "properties" } });
  api.addPanel({ id: "query", component: "query", title: "Query", position: { direction: "below", referencePanel: "canvas" } });
  api.addPanel({ id: "trace", component: "trace", title: "Trace", position: { direction: "within", referencePanel: "query" } });
  api.addPanel({ id: "tables", component: "tables", title: "Tables", position: { direction: "within", referencePanel: "query" } });
  // Each stack opens on its first tab, since dockview makes the last panel added the active one. This
  // runs at once rather than with the sizes, since a page that isn't in front gets no animation
  // frames, and a hidden Query tab would wait on a reader who never arrives.
  const fronts = (): void => {
    api.getPanel("query")?.api.setActive();
    api.getPanel("properties")?.api.setActive();
    api.getPanel("canvas")?.api.setActive();
  };
  fronts();
  whenReady(() => {
    api.getPanel("properties")?.api.group?.api.setSize({ width: Math.max(Math.round(api.width * RAIL_FRACTION), RAIL_MIN_PX) });
    api.getPanel("query")?.api.group?.api.setSize({ height: queryHeight(api.height) });
    fronts();
  });
}

// whenLaidOut runs apply once dockview has laid its grid out over the container. Before its first
// layout dockview reports a 100 by 100 grid, which passes a plain size check and then drops every
// group size set against it. tsappkit-dock lays the grid out before it builds the default layout
// when the container has a size, so the sizes apply at once and go into the dock's first save. A
// container with no size yet waits for one.
function whenLaidOut(container: HTMLElement, api: DockviewApi, apply: () => void, framesLeft = 60): void {
  const w = container.clientWidth;
  if ((w > 0 && Math.abs(api.width - w) <= 1 && api.height > 0) || framesLeft <= 0) {
    apply();
    return;
  }
  // A timer rather than an animation frame, since a page that isn't in front gets no frames.
  setTimeout(() => whenLaidOut(container, api, apply, framesLeft - 1), 16);
}

// whenSized runs apply once the dock has a non-zero size, or after about 30 frames if it never does
// (a hidden container, a headless host with no animation frames). Sizes take effect only once
// dockview has laid the grid out, and it measures itself from a ResizeObserver that hasn't fired by
// the end of the current task.
function whenSized(api: DockviewApi, apply: () => void, framesLeft = 30): void {
  if ((api.width > 0 && api.height > 0) || framesLeft <= 0) {
    apply();
    return;
  }
  const next = (): void => whenSized(api, apply, framesLeft - 1);
  if (typeof requestAnimationFrame === "function") requestAnimationFrame(next);
  else setTimeout(next, 16);
}

// SHEET_VIEW_PREFIX marks a sheet view's panel id (agni issue 1326). A sheet view is made at run time
// for one sheet of the open design, so it is not in VIEWER_PANELS and has no hole in the page. The
// dock resolves it while it is open, and a saved layout that names one restores without it, since
// nothing resolves it on the next page.
export const SHEET_VIEW_PREFIX = "sheetview-";

interface SheetViewEntry {
  title: string;
  element: HTMLElement;
  closed: () => void;
  position: PanelDef["position"];
}

// ViewerDock is the viewer's dock: tsappkit-dock's Dock plus the sheet views it holds.
export interface ViewerDock {
  dock: Dock;
  // addSheetView docks a sheet view. The first opens to the right of the canvas, and a later one tabs
  // with the last sheet view still open, so views gather in one group until the reader moves them.
  // closed runs when the view closes, from its tab or from its own Close.
  addSheetView(id: string, title: string, element: HTMLElement, closed: () => void): void;
  setTitle(id: string, title: string): void;
  // toggleShown brings a panel to the front, opening its drawer, or closes the drawer when the panel
  // is already in front in it. ⌘/Ctrl+G uses it.
  toggleShown(id: string): void;
  // hideDrawerOf closes the drawer a panel is in, and does nothing for a panel in the grid.
  hideDrawerOf(id: string): void;
  // reveal brings a panel to the front. A drawer would cover part of the grid, so for a panel in the
  // grid it also closes both drawers. A tour step and the Query shortcuts use it.
  reveal(id: string): boolean;
  // drawerOpen reports whether any drawer is open.
  drawerOpen(): boolean;
  // openAgreement opens the Agreement panel in its drawer, or brings it forward where it is
  // (openAgreementPanel). It never closes it (agni issue 2188).
  openAgreement(): void;
  // popouts keeps each popout window's document in step with the page (agni issue 2175).
  popouts: PopoutDocuments;
  // onPopout hears a popout window's document arrive (opened) and go, after the dock's own work,
  // for the page's keys and pointer. onMoved hears a panel whose element changed documents, for a
  // view to draw on a fresh WebGL canvas.
  onPopout: ((doc: Document, opened: boolean) => void) | null;
  onMoved: ((id: string) => void) | null;
}

// DrawerChip is what a drawer's chip shows: the drawer it opens, the edge it sits on, and the drawer's
// panels in tab order. The first panel names the chip.
export interface DrawerChip {
  drawer: string;
  edge: DrawerEdge;
  panels: string[];
  title: string;
}

// defaultChips are the chips for the drawers VIEWER_PANELS starts with, in the order the dock makes
// them: one per drawer, named by its first panel.
export function defaultChips(): DrawerChip[] {
  const out: DrawerChip[] = [];
  for (const p of VIEWER_PANELS) {
    const at = p.defaultPlacement;
    if (at?.kind !== "drawer") continue;
    const drawer = at.drawer ?? at.edge;
    const chip = out.find((c) => c.drawer === drawer);
    if (chip) chip.panels.push(p.id);
    else out.push({ drawer, edge: at.edge, panels: [p.id], title: p.title });
  }
  return out;
}

// DrawerRails are the strips down the page's left and right edges that hold the drawer chips, each
// beside the drawers it opens (agni issue 2029).
export interface DrawerRails {
  left: HTMLElement;
  right: HTMLElement;
}

// createViewerDock boots the dock, restoring the saved layout when there is one, and adds the Panels
// menu to menuHost. Each drawer gets a chip in the rail on its edge, or beside the Panels menu when
// the page has no rail there. The chips follow the dock's drawers as a reader moves panels between
// them (agni issue 2189).
export function createViewerDock(container: HTMLElement, park: HTMLElement, menuHost: HTMLElement, storage: Storage | null, rails?: DrawerRails): ViewerDock {
  const doc = container.ownerDocument;
  const sheetViews = new Map<string, SheetViewEntry>();
  const holes = new Map<string, HTMLElement>();
  const hostFor = (id: string): HTMLElement => {
    const view = sheetViews.get(id);
    if (view) return view.element;
    let hole = holes.get(id);
    if (!hole) {
      hole = doc.querySelector<HTMLElement>(`[data-dock-panel="${id}"]`) ?? doc.createElement("div");
      holes.set(id, hole);
    }
    return hole;
  };
  // showNow shows a panel just brought forward at once. dockview shows it on the next animation
  // frame, and until then a hidden field takes no focus and reads no text. The panel sits where its
  // group's last tab sat, so it is shown now.
  const showNow = (id: string): void => {
    const overlay = container.querySelector<HTMLElement>(`[data-dock-panel="${id}"]`)?.closest<HTMLElement>(".dv-render-overlay");
    if (overlay && dock.api.getPanel(id)?.api.isVisible) {
      overlay.style.visibility = "";
      overlay.style.pointerEvents = "";
    }
  };
  // fronts is the panel in front in each open drawer, by drawer id, as drawerChanged reports it.
  const fronts = new Map<string, string>();
  const inFront = (id: string): boolean => {
    const at = dock.where(id);
    return at?.kind === "drawer" && fronts.get(at.drawer) === id;
  };
  const toggleShown = (id: string): void => {
    const at = dock.where(id);
    if (at?.kind === "drawer" && inFront(id)) dock.openDrawer(at.drawer, false);
    else dock.show(id);
  };
  // chips holds each drawer's chip by drawer id, with the call that stops it taking dropped tabs.
  const chips = new Map<string, { button: HTMLButtonElement; undrop: () => void }>();
  const railFor = (edge: DrawerEdge): HTMLElement | undefined => (edge === "left" || edge === "right" ? rails?.[edge] : undefined);
  const markChips = (): void => {
    for (const [drawer, c] of chips) c.button.classList.toggle("active", fronts.has(drawer));
  };
  // showChips makes the chips match the drawers: a chip per drawer, in the drawers' order on each
  // edge. A chip keeps its element while its drawer lasts, and goes with it.
  const showChips = (want: DrawerChip[]): void => {
    for (const [drawer, c] of chips) {
      if (want.some((w) => w.drawer === drawer)) continue;
      c.undrop();
      c.button.remove();
      chips.delete(drawer);
    }
    for (const w of want) {
      let c = chips.get(w.drawer);
      if (!c) {
        const b = doc.createElement("button");
        b.type = "button";
        b.className = "mode-btn dock-drawer-btn";
        b.dataset.drawer = w.drawer;
        b.addEventListener("click", () => {
          if (dockReady) dock.openDrawer(w.drawer);
        });
        c = { button: b, undrop: () => undefined };
        chips.set(w.drawer, c);
      }
      const b = c.button;
      b.dataset.panel = w.panels[0];
      b.textContent = w.title;
      b.title = w.panels.includes("overview") ? `Show or hide ${w.title} (⌘/Ctrl+G)` : `Show or hide ${w.title}`;
      const rail = railFor(w.edge);
      b.classList.toggle("dock-rail-btn", !!rail);
      // Inserting in order moves an existing chip to its place, so the rail reads as the edge does. A
      // chip beside the Panels menu stays in front of it.
      const host = rail ?? menuHost;
      host.insertBefore(b, rail ? null : menuHost.querySelector(".dock-panels-btn"));
    }
    markChips();
  };
  const syncChips = (): void => {
    if (!dockReady) return;
    showChips(dock.drawers().map((d) => ({ drawer: d.id, edge: d.edge, panels: d.panels, title: d.title })));
    for (const [drawer, c] of chips) {
      c.undrop();
      c.undrop = dock.dropTarget(c.button, drawer);
    }
  };
  // The chips go in before the dock exists, so the header has its height when dockview lays the grid
  // out. A button added after shrank the grid, and the query strip with it.
  const popouts = new PopoutDocuments(doc);
  const solidEvents = solidPopoutEvents();
  // viewer is the ViewerDock this returns, set once it is built, so the dock's callbacks reach the
  // hooks the page sets on it.
  let viewer: ViewerDock | null = null;
  let dockReady = false;
  showChips(defaultChips());
  const dock: Dock = createDock({
    container,
    panels: VIEWER_PANELS,
    resolve: (id) => {
      const v = sheetViews.get(id);
      return v ? { id, title: v.title, position: v.position } : undefined;
    },
    defaultLayout: (api) => defaultLayout(api, (apply) => whenLaidOut(container, api, apply)),
    hostFor,
    release: (id, el) => {
      if (!sheetViews.has(id)) park.appendChild(el);
    },
    // A sheet view that leaves the dock altogether is closed, and one that only moves is not. A move
    // between drawers can change the panel a drawer's chip is named by, so the chips follow.
    moved: (id, _el, to, _from, info) => {
      const v = sheetViews.get(id);
      if (v && to === null) {
        sheetViews.delete(id);
        v.closed();
      }
      if (to !== null && info.documentChanged) viewer?.onMoved?.(id);
      syncChips();
    },
    // A panel pops out into a window at this empty page (agni issue 2175), which build.mjs writes.
    popoutUrl: `${appBase()}static/popout.html`,
    onDocument: (d, opened) => {
      solidEvents(d, opened);
      if (opened) popouts.opened(d);
      else popouts.closed(d);
      viewer?.onPopout?.(d, opened);
    },
    drawerChanged: (_edge, open, active, drawer) => {
      if (open && active) fronts.set(drawer, active);
      else fronts.delete(drawer);
      markChips();
    },
    drawersChanged: () => syncChips(),
    storage,
    key: LAYOUT_KEY,
    drawers: { left: { size: 280 }, right: { size: 0.34 } },
  });
  dockReady = true;
  syncChips();
  dock.panelsMenu(menuHost);
  viewer = {
    dock,
    toggleShown,
    hideDrawerOf: (id) => {
      const at = dock.where(id);
      if (at?.kind === "drawer") dock.openDrawer(at.drawer, false);
    },
    drawerOpen: () => fronts.size > 0,
    reveal: (id) => {
      if (!dock.show(id)) return false;
      if (dock.where(id)?.kind === "grid") for (const edge of ["left", "right"] as const) dock.toggleDrawer(edge, false);
      showNow(id);
      return true;
    },
    openAgreement: () => {
      openAgreementPanel(dock);
      showNow("agreement");
    },
    addSheetView: (id, title, element, closed) => {
      const open = [...sheetViews.keys()].filter((k) => k !== id && dock.where(k) !== null);
      const last = open[open.length - 1];
      sheetViews.set(id, {
        title,
        element,
        closed,
        position: last ? { direction: "within", referencePanel: last } : { direction: "right", referencePanel: "canvas" },
      });
      dock.show(id);
    },
    setTitle: (id, title) => {
      const v = sheetViews.get(id);
      if (v) v.title = title;
      dock.api.getPanel(id)?.api.setTitle(title);
    },
    popouts,
    onPopout: null,
    onMoved: null,
  };
  return viewer;
}

// promoted holds the docks whose comparison moved Diff and Changes out of the Compare drawer, so
// closeDiffPanel puts them back.
const promoted = new WeakSet<Dock>();

// inCompare says a panel rests in the Compare drawer.
function inCompare(dock: Dock, id: string): boolean {
  const at = dock.where(id);
  return at?.kind === "drawer" && at.drawer === COMPARE.drawer;
}

// openDiffPanel shows a comparison: the diff view, with its changed-item list in a rail to its right,
// opening either first if the reader closed it. Diff and Changes rest in the Compare drawer (agni
// issue 2257), whose scrim would cover the Tables a comparison fills, so a comparison moves them
// into the grid behind the canvas first. A Changes tabbed with Diff, where a reader sees the drawings
// or the list but never both, moves out to the rail (agni issue 1559). A Changes the reader put
// somewhere else stays there.
export function openDiffPanel(dock: Dock): void {
  if (!dock.where("changes")) dock.show("changes");
  if (inCompare(dock, "diff")) {
    const canvas = dock.api.getPanel("canvas")?.group;
    for (const id of ["diff", "changes"]) {
      if (!inCompare(dock, id)) continue;
      dock.place(id, { kind: "grid" });
      if (canvas) dock.api.getPanel(id)?.api.moveTo({ group: canvas, position: "center" });
    }
    promoted.add(dock);
  }
  dock.show("diff");
  const diff = dock.api.getPanel("diff")?.group;
  const changes = dock.api.getPanel("changes");
  if (diff && changes && changes.group === diff) {
    changes.api.moveTo({ group: diff, position: "right" });
    whenSized(dock.api, () => changes.api.group?.api.setSize({ width: RAIL_MIN_PX }));
    dock.show("diff");
  }
}

// closeDiffPanel ends a comparison by returning attention to the drawing. Diff and Changes go back
// to the Compare drawer when openDiffPanel took them out of it. Otherwise Changes goes back to a tab
// beside Diff when it sits alone in the rail openDiffPanel made, so a closed comparison leaves no
// empty rail. Both panels stay open, since each says "No comparison open" on its own.
export function closeDiffPanel(dock: Dock): void {
  if (promoted.delete(dock)) {
    for (const id of ["diff", "changes"]) if (dock.where(id)?.kind === "grid") dock.place(id, COMPARE);
    dock.show("canvas");
    return;
  }
  const diff = dock.api.getPanel("diff")?.group;
  const changes = dock.api.getPanel("changes");
  if (diff && changes && changes.group !== diff && changes.group.panels.length === 1 && dock.where("changes")?.kind === "grid") {
    changes.api.moveTo({ group: diff, position: "center" });
  }
  dock.show("canvas");
}

// openAgreementPanel opens the Agreement panel, or brings it forward where it is (agni issues 2003
// and 2188). The default layout keeps it in the Compare drawer (agni issue 2257), which opens. A
// reader who moved it behind the canvas, where it would hide the sheet its lists are about, gets it
// moved to a rail at the canvas's right, as openDiffPanel does for Changes. A panel in another
// group opens where it is. It never
// puts the panel away, since a press on the chip means "compare", and the panel's tab closes it.
export function openAgreementPanel(dock: Dock): void {
  const canvas = dock.api.getPanel("canvas")?.group;
  if (!dock.where("agreement")) dock.show("agreement");
  if (dock.where("agreement")?.kind === "drawer") {
    dock.show("agreement");
    return;
  }
  const opened = dock.api.getPanel("agreement");
  if (canvas && opened && opened.group === canvas) {
    opened.api.moveTo({ group: canvas, position: "right" });
    whenSized(dock.api, () => opened.api.group?.api.setSize({ width: Math.max(RAIL_MIN_PX, 320) }));
  }
  dock.show("agreement");
  dock.show("canvas");
}
