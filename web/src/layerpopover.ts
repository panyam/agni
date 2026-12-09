// The layer popup (agni issues 2178 and 2184). L over a board opens its layer rows beside the
// pointer. Typing filters them, the arrow keys move along them, Space shows or hides one, and Enter
// shows one alone with the board edge, so a reader walks a board a layer at a time. Enter again
// shows the layers that were shown before. The board's owner keeps the hidden set; the popup only
// asks it to change.

import { boardText, TEXT_KINDS, TEXT_KIND_TITLES, type BoardTextSetting, type TextKind, type TextMode } from "./boardtext.js";
import type { BoardLayerRow, BoardStackView, PayloadStats } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { boardLayerListIsland, type LayerNav } from "./boardlayerlist.js";
import { filterRows, presetHidden, singleHidden, soloHidden, stepRow, toggled, type EveryLayerSetting } from "./boardlayers.js";
import type { LayerColours } from "./layercolours.js";

// LayerHost is the board a popup lists: the canvas's or a board view's.
export interface LayerHost {
  rows(): BoardLayerRow[];
  hidden(): ReadonlySet<string>;
  setHidden(hidden: Set<string>): void;
  stack?(): BoardStackView | undefined;
  stats?(): Record<string, PayloadStats> | undefined;
  everyLayer?: EveryLayerSetting;
  colours?: LayerColours;
}

export class LayerPopover {
  readonly element: HTMLElement;
  private readonly list: ReturnType<typeof boardLayerListIsland>;
  // A press anywhere outside the popup closes it, and so does Escape. The list draws its rows again
  // on every change, so a clicked row's checkbox leaves the page and the focus with it, and Escape
  // still closes the popup from wherever the focus went.
  private readonly onDocPointer = (e: Event): void => {
    const t = e.target as Node | null;
    if (this.isOpen && t && !this.element.contains(t)) this.close();
  };
  private readonly onDocKey = (e: KeyboardEvent): void => {
    if (e.key !== "Escape" || !this.isOpen || this.element.contains(e.target as Node | null)) return;
    e.preventDefault();
    e.stopPropagation();
    this.close();
  };
  private nav: LayerNav = { filter: "", cursor: null, single: null };
  // textModes sets each kind of board text On, Off or Smart (agni issue 2251).
  private readonly textModes: { element: HTMLElement; dispose: () => void };
  // before is the hidden set to go back to when single-layer mode ends.
  private before: Set<string> | null = null;

  constructor(
    private readonly host: LayerHost,
    private doc: Document = document,
  ) {
    this.element = doc.createElement("div");
    this.element.className = "board-layer-popover";
    this.element.hidden = true;
    this.element.setAttribute("role", "dialog");
    this.element.setAttribute("aria-label", "board layers");
    this.list = boardLayerListIsland(
      this.element,
      {
        onToggle: (name) => this.choose(toggled(this.host.hidden(), name)),
        onSolo: (name) => this.choose(soloHidden(this.host.rows(), name)),
        onPreset: (preset) => this.choose(presetHidden(this.host.rows(), preset)),
        everyLayer: host.everyLayer,
        colours: host.colours,
      },
      (text) => this.setFilter(text),
    );
    this.list.island.activate();
    this.textModes = textModesSection(doc, boardText());
    this.element.append(this.textModes.element);
    this.element.addEventListener("keydown", (e) => this.onKey(e));
    doc.addEventListener("keydown", this.onDocKey, true);
    doc.addEventListener("pointerdown", this.onDocPointer, true);
    doc.body.append(this.element);
  }

  get isOpen(): boolean {
    return !this.element.hidden;
  }

  // single names the row shown alone, or null.
  get single(): string | null {
    return this.nav.single;
  }

  // show opens the popup with its top left corner at the point, kept inside the window, and puts the
  // cursor in its filter. doc is the document of the board it is for, which a popout window's view
  // makes another window's (agni issue 2175), and the popup moves there.
  show(at: { x: number; y: number }, doc: Document = this.doc): void {
    if (doc !== this.doc) this.moveTo(doc);
    this.nav = { ...this.nav, filter: "", cursor: this.nav.single ?? this.nav.cursor };
    this.element.hidden = false;
    this.refresh();
    const view = this.doc.defaultView;
    const w = view?.innerWidth ?? 1024;
    const h = view?.innerHeight ?? 768;
    const box = this.element.getBoundingClientRect();
    this.element.style.left = `${Math.max(4, Math.min(at.x, w - box.width - 4))}px`;
    this.element.style.top = `${Math.max(4, Math.min(at.y, h - Math.min(box.height, h * 0.7) - 4))}px`;
    this.element.style.maxHeight = `${Math.round(h * 0.7)}px`;
    this.focusFilter();
  }

  private moveTo(doc: Document): void {
    this.close();
    this.doc.removeEventListener("keydown", this.onDocKey, true);
    this.doc.removeEventListener("pointerdown", this.onDocPointer, true);
    this.doc = doc;
    doc.addEventListener("keydown", this.onDocKey, true);
    doc.addEventListener("pointerdown", this.onDocPointer, true);
    doc.body.append(this.element);
  }

  // close hides the popup and takes the focus out of its filter, so the next key reaches the page's
  // shortcuts rather than a hidden text box.
  close(): void {
    const focused = this.doc.activeElement as HTMLElement | null;
    if (focused && this.element.contains(focused)) focused.blur();
    this.element.hidden = true;
  }

  // refresh draws the host's rows again, after the host changed them.
  refresh(): void {
    if (!this.isOpen) return;
    this.list.setState({ rows: this.host.rows(), hidden: this.host.hidden(), stack: this.host.stack?.(), stats: this.host.stats?.(), nav: this.nav });
  }

  dispose(): void {
    this.doc.removeEventListener("keydown", this.onDocKey, true);
    this.doc.removeEventListener("pointerdown", this.onDocPointer, true);
    this.list.island.deactivate();
    this.textModes.dispose();
    this.element.remove();
  }

  // choose applies a reader's choice from the list. It ends single-layer mode, keeping what it shows.
  private choose(hidden: Set<string>): void {
    this.nav = { ...this.nav, single: null };
    this.before = null;
    this.host.setHidden(hidden);
    this.refresh();
    this.focusFilter();
  }

  private focusFilter(): void {
    this.element.querySelector<HTMLInputElement>(".board-layer-filter")?.focus();
  }

  private setFilter(text: string): void {
    const shown = filterRows(this.host.rows(), text);
    const cursor = shown.some((r) => r.name === this.nav.cursor) ? this.nav.cursor : (shown[0]?.name ?? null);
    this.nav = { ...this.nav, filter: text, cursor };
    this.refresh();
  }

  // step moves the cursor, and in single-layer mode shows the row it moves to.
  step(dir: 1 | -1): void {
    const next = stepRow(filterRows(this.host.rows(), this.nav.filter), this.nav.cursor, dir);
    if (!next) return;
    this.nav = { ...this.nav, cursor: next };
    if (this.nav.single) {
      this.nav = { ...this.nav, single: next };
      this.host.setHidden(singleHidden(this.host.rows(), next));
    }
    this.refresh();
  }

  // toggleSingle shows the cursor's row alone, or shows again the rows shown before.
  // Enter on another row while one shows alone shows that row alone instead.
  toggleSingle(): void {
    const cursor = this.nav.cursor;
    if (this.nav.single && cursor && cursor !== this.nav.single) {
      this.nav = { ...this.nav, single: cursor };
      this.host.setHidden(singleHidden(this.host.rows(), cursor));
      this.refresh();
      return;
    }
    if (this.nav.single) {
      const before = this.before;
      this.nav = { ...this.nav, single: null };
      this.before = null;
      if (before) this.host.setHidden(before);
    } else {
      const name = this.nav.cursor ?? stepRow(filterRows(this.host.rows(), this.nav.filter), null, 1);
      if (!name) return;
      this.before = new Set(this.host.hidden());
      this.nav = { ...this.nav, cursor: name, single: name };
      this.host.setHidden(singleHidden(this.host.rows(), name));
    }
    this.refresh();
  }

  private onKey(e: KeyboardEvent): void {
    switch (e.key) {
      case "ArrowDown":
      case "PageDown":
        this.step(1);
        break;
      case "ArrowUp":
      case "PageUp":
        this.step(-1);
        break;
      case " ":
        if (!this.nav.cursor) return;
        this.choose(toggled(this.host.hidden(), this.nav.cursor));
        break;
      case "Enter":
        this.toggleSingle();
        break;
      case "Escape":
        this.close();
        break;
      default:
        return;
    }
    e.preventDefault();
    e.stopPropagation();
  }
}

// textModesSection is the popup's Text section: a row per kind of board text, each with On, Off and
// Smart buttons, kept in step with the reader's setting however it changes.
export function textModesSection(doc: Document, setting: BoardTextSetting): { element: HTMLElement; dispose: () => void } {
  const element = doc.createElement("div");
  element.className = "board-text-modes";
  element.setAttribute("role", "group");
  element.setAttribute("aria-label", "board text");
  const head = doc.createElement("h4");
  head.textContent = "Text";
  element.append(head);
  const buttons: { kind: TextKind; mode: TextMode; el: HTMLButtonElement }[] = [];
  for (const kind of TEXT_KINDS) {
    const row = doc.createElement("div");
    row.className = "board-text-mode";
    row.dataset.textKind = kind;
    const name = doc.createElement("span");
    name.className = "board-text-mode-name";
    name.textContent = TEXT_KIND_TITLES[kind];
    row.append(name);
    for (const mode of ["on", "off", "smart"] as const) {
      const b = doc.createElement("button");
      b.type = "button";
      b.dataset.mode = mode;
      b.textContent = mode === "on" ? "On" : mode === "off" ? "Off" : "Smart";
      b.addEventListener("click", () => setting.set(kind, mode));
      buttons.push({ kind, mode, el: b });
      row.append(b);
    }
    element.append(row);
  }
  const sync = (): void => {
    for (const b of buttons) b.el.setAttribute("aria-pressed", String(setting.mode(b.kind) === b.mode));
  };
  sync();
  return { element, dispose: setting.onChange(sync) };
}
