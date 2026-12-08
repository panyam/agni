// Board layer visibility (agni 1351). The engine lists a board's layers as BoardLayerRow, each
// carrying the selector and the packed groups that hide it, so this module knows nothing about how
// a board is drawn. It turns a set of hidden row names into what each renderer applies, and keeps
// that set per design.

import type { BoardLayerRow } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";

// LayerPreset names the one-click choices above the layer rows.
export type LayerPreset = "all" | "none" | "front" | "back";

// presetHidden is the set of rows a preset hides. The front side keeps the front layers and the
// rows that belong to both sides (edge, through copper, zones), and hides the back and the inner
// layers. The back side is its mirror.
export function presetHidden(rows: BoardLayerRow[], preset: LayerPreset): Set<string> {
  const hide = (r: BoardLayerRow): boolean => {
    switch (preset) {
      case "all":
        return false;
      case "none":
        return true;
      case "front":
        return r.side === "back" || r.side === "inner";
      case "back":
        return r.side === "front" || r.side === "inner";
    }
  };
  return new Set(rows.filter(hide).map((r) => r.name));
}

// defaultHidden is the set of rows a board opens with hidden, before a reader has chosen any: the
// rows the server marks hidden_by_default (agni issue 2016). Those are the fab rows, whose text
// covers the copper on a dense board (agni 1486), and the assembly, drill drawing and document rows
// (agni issue 2079). A reader turns them on in the layer list or with the "all" preset.
export function defaultHidden(rows: BoardLayerRow[]): Set<string> {
  return new Set(rows.filter((r) => r.hiddenByDefault).map((r) => r.name));
}

// BoardSide is the side of a board a view shows, front from above or back from below.
export type BoardSide = "front" | "back";

// openHidden is the set of rows a board opens with hidden, before a reader has chosen any (agni issue
// 2185). The view shows the side in view: its outer copper and silkscreen, and the rows of both sides
// (the edge, the through copper, the pours and the zones). The inner copper, the other side and the
// side's mask, paste and courtyard start hidden, with every row defaultHidden hides. Each hidden
// layer is fetched only when a reader shows it. everyLayer opens as defaultHidden alone, as boards
// opened before.
export function openHidden(rows: BoardLayerRow[], side: BoardSide, everyLayer = false): Set<string> {
  const hidden = defaultHidden(rows);
  if (everyLayer) return hidden;
  for (const r of rows) {
    if (r.side === "") continue;
    if (r.side !== side || (r.kind !== "copper" && r.kind !== "silk")) hidden.add(r.name);
  }
  return hidden;
}

// sideRows names a side's outer copper and silkscreen, the rows openHidden shows for that side. A
// selection on a side shows them, so a part on the hidden side draws with its footprint (agni issue
// 2185).
export function sideRows(rows: BoardLayerRow[], side: BoardSide): string[] {
  return rows.filter((r) => r.side === side && (r.kind === "copper" || r.kind === "silk")).map((r) => r.name);
}

// EVERY_LAYER_KEY keeps a reader's choice to open boards with every layer, in this browser.
export const EVERY_LAYER_KEY = "agni.boardLayers.openEvery";

// EveryLayerSetting is whether boards open with every layer rather than the side in view (agni issue
// 2185). The page's ?layers=all and a server started with every layer on turn it on for the page and
// keep the reader's own choice untouched. Every board on the page reads one setting.
export class EveryLayerSetting {
  private value: boolean;
  private readonly listeners = new Set<(on: boolean) => void>();

  constructor(
    private readonly storage: Storage | null,
    readonly forced = false,
  ) {
    this.value = storage?.getItem(EVERY_LAYER_KEY) === "1";
  }

  // on says boards open with every layer, by the reader's choice or a flag.
  get on(): boolean {
    return this.forced || this.value;
  }

  // chosen is the reader's own choice, which the layer list's checkbox shows.
  get chosen(): boolean {
    return this.value;
  }

  set(on: boolean): void {
    if (on === this.value) return;
    this.value = on;
    try {
      if (on) this.storage?.setItem(EVERY_LAYER_KEY, "1");
      else this.storage?.removeItem(EVERY_LAYER_KEY);
    } catch {
      // A full or refused store keeps the choice for this page alone.
    }
    for (const l of this.listeners) l(on);
  }

  subscribe(l: (on: boolean) => void): () => void {
    this.listeners.add(l);
    return () => this.listeners.delete(l);
  }
}

// everyLayerForced says a page flag or the server asks boards to open with every layer: the page's
// ?layers=all, or the shell's data-board-layers="all".
export function everyLayerForced(search: string, shell: string | undefined): boolean {
  return new URLSearchParams(search).get("layers") === "all" || shell === "all";
}

// soloHidden shows one row alone.
export function soloHidden(rows: BoardLayerRow[], name: string): Set<string> {
  return new Set(rows.filter((r) => r.name !== name).map((r) => r.name));
}

// singleHidden shows one row and the board's edge, for stepping through a board a layer at a time
// (agni issue 2178).
export function singleHidden(rows: BoardLayerRow[], name: string): Set<string> {
  return new Set(rows.filter((r) => r.name !== name && r.kind !== "edge").map((r) => r.name));
}

// carrySide gives each row on the side a view turned to the state of its counterpart on the side it
// turned from, so a reader who hid the front silkscreen finds the back's hidden after a flip (agni
// issue 2184). A row's counterpart has the mirrored KiCad name (F.SilkS and B.SilkS), or else is the
// one row of its kind on the other side. The side turned from, the inner rows and the rows of both
// sides keep their state.
export function carrySide(rows: BoardLayerRow[], hidden: ReadonlySet<string>, from: BoardSide, to: BoardSide): Set<string> {
  const next = new Set(hidden);
  const mirror = (name: string): string => (name.startsWith("F.") ? `B.${name.slice(2)}` : name.startsWith("B.") ? `F.${name.slice(2)}` : name);
  const onFrom = rows.filter((r) => r.side === from);
  for (const r of rows) {
    if (r.side !== to) continue;
    const same = onFrom.filter((f) => f.kind === r.kind);
    const pair = onFrom.find((f) => f.name === mirror(r.name)) ?? (same.length === 1 ? same[0] : undefined);
    if (!pair) continue;
    if (hidden.has(pair.name)) next.add(r.name);
    else next.delete(r.name);
  }
  return next;
}

// filterRows keeps the rows whose name or kind holds text, ignoring case, in stack order.
export function filterRows(rows: BoardLayerRow[], text: string): BoardLayerRow[] {
  const t = text.trim().toLowerCase();
  return t ? rows.filter((r) => r.name.toLowerCase().includes(t) || r.kind.toLowerCase().includes(t)) : rows;
}

// stepRow is the row dir steps from name to among rows, stopping at either end. A name not among them
// steps to the first row. It is null when rows is empty.
export function stepRow(rows: BoardLayerRow[], name: string | null, dir: 1 | -1): string | null {
  if (rows.length === 0) return null;
  const at = rows.findIndex((r) => r.name === name);
  if (at < 0) return rows[0].name;
  return rows[Math.min(rows.length - 1, Math.max(0, at + dir))].name;
}

// toggled flips one row.
export function toggled(hidden: ReadonlySet<string>, name: string): Set<string> {
  const next = new Set(hidden);
  if (!next.delete(name)) next.add(name);
  return next;
}

// LayerHiding is what the render port applies. css hides the SVG board's elements with
// display:none, which also takes them out of elementFromPoint, so a hidden layer picks nothing.
// groups are the packed groups the WebGL canvas skips.
export interface LayerHiding {
  css: string;
  groups: number[];
}

// layerHiding turns a hidden set into each renderer's form. scope is the selector of the element
// the board SVG is drawn in, so the rules reach no other drawing on the page.
export function layerHiding(rows: BoardLayerRow[], hidden: ReadonlySet<string>, scope: string): LayerHiding {
  const css: string[] = [];
  const groups = new Set<number>();
  for (const r of rows) {
    if (!hidden.has(r.name)) continue;
    if (r.svgSelector) css.push(`${scope} :is(${r.svgSelector}) { display: none; }`);
    for (const g of r.groups) groups.add(g);
  }
  return { css: css.join("\n"), groups: [...groups].sort((a, b) => a - b) };
}

// layersKey is the browser-storage key of a design's hidden layers, one per design as a board
// view's turn is (agni issue 1327).
export function layersKey(mount: string, path: string): string {
  return `agni-board-layers:${mount}/${path}`;
}

// parseHidden reads a stored hidden set back. Anything but a JSON array of strings is null, so a
// value from an older page or a hand edit shows every layer rather than failing.
export function parseHidden(raw: string | null): string[] | null {
  if (raw == null) return null;
  try {
    const v: unknown = JSON.parse(raw);
    if (Array.isArray(v) && v.every((x) => typeof x === "string")) return v;
  } catch {
    // fall through
  }
  return null;
}

// LayerStore keeps a design's hidden layers between visits. load returns null when the reader has
// never chosen for that design, and an empty list when they chose to show every layer.
export interface LayerStore {
  load(mount: string, path: string): string[] | null;
  save(mount: string, path: string, hidden: string[]): void;
}

// storageLayers is a LayerStore over browser storage. Storage can be absent, full or blocked, and
// then the board opens with every layer shown and a choice is kept for the page alone.
export function storageLayers(storage: () => Storage): LayerStore {
  return {
    load: (mount, path) => {
      try {
        return parseHidden(storage().getItem(layersKey(mount, path)));
      } catch {
        return null;
      }
    },
    save: (mount, path, hidden) => {
      try {
        // An empty list is stored too, since a board with no choice opens with its fab and
        // documentation rows hidden.
        storage().setItem(layersKey(mount, path), JSON.stringify(hidden));
      } catch {
        // the choice still holds on this page
      }
    },
  };
}
