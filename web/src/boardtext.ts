// Board text by kind (agni issue 2251). Say a reader shows F.Fab on Jetson to see each part's outline.
// Every part also draws four fab texts: its value, its designator again, and the "Author: Antmicro"
// and "License: Apache-2.0" lines its footprint library stamps. Thousands of them bury the copper,
// and hiding F.Fab would take the outlines too. So each board text carries its kind, and the reader
// sets each kind On, Off or Smart, apart from the layers.
//
// Off hides the kind. Smart draws it by priority: a label drops when it would overlap one already
// drawn, or when it is too small to read at this zoom, and a value or a note near the cursor draws
// first. Designators come before values, values before notes, and the board's own text last. The
// choice is the reader's, kept in the browser, and holds on every board.

import { liveStyle } from "./popouts.js";

export const TEXT_KINDS = ["reference", "value", "user", "gr"] as const;
export type TextKind = (typeof TEXT_KINDS)[number];
export type TextMode = "on" | "off" | "smart";
export type TextModes = Record<TextKind, TextMode>;

// TEXT_KIND_TITLES names each kind in the layer popup.
export const TEXT_KIND_TITLES: Record<TextKind, string> = { reference: "Designators", value: "Values", user: "Notes", gr: "Board text" };

// DEFAULT_TEXT_MODES opens a board with designators and values thinned, the footprint library's
// notes off, and the board's own text, such as a title or a revision, shown.
export const DEFAULT_TEXT_MODES: TextModes = { reference: "smart", value: "smart", user: "off", gr: "on" };

const STORAGE_KEY = "agni.boardText.modes";

// SMART_OFF marks a label Smart leaves out. It hides by visibility, so the next placement can still
// measure it.
export const SMART_OFF = "data-smart-off";

// parseModes reads a stored choice, keeping the default for any kind it lacks or garbles.
export function parseModes(raw: string | null): TextModes {
  const out = { ...DEFAULT_TEXT_MODES };
  if (!raw) return out;
  try {
    const v = JSON.parse(raw) as Record<string, unknown>;
    for (const k of TEXT_KINDS) {
      const m = v[k];
      if (m === "on" || m === "off" || m === "smart") out[k] = m;
    }
  } catch {
    // a garbled choice keeps the defaults
  }
  return out;
}

// textCss is the rule that applies modes: an Off kind's text hides, and a Smart kind's dropped labels
// hide by visibility.
export function textCss(modes: TextModes): string {
  return TEXT_KINDS.map((k) => {
    if (modes[k] === "off") return `text[data-text-kind="${k}"] { display: none; }`;
    if (modes[k] === "smart") return `text[data-text-kind="${k}"][${SMART_OFF}] { visibility: hidden; }`;
    return "";
  })
    .filter(Boolean)
    .join("\n");
}

// BoardTextSetting is the reader's mode for each kind of board text. It keeps the choice in storage,
// writes the rule that applies it into each document it styles, and tells its listeners when the
// choice changes, so each drawing places its Smart labels again.
export class BoardTextSetting {
  private current: TextModes;
  private readonly styles = new Map<Document, HTMLStyleElement>();
  private readonly listeners = new Set<() => void>();

  constructor(private readonly storage: () => Storage | null = () => (typeof localStorage === "undefined" ? null : localStorage)) {
    let raw: string | null = null;
    try {
      raw = this.storage()?.getItem(STORAGE_KEY) ?? null;
    } catch {
      // storage can be absent or blocked, and the defaults hold for the page
    }
    this.current = parseModes(raw);
  }

  modes(): TextModes {
    return { ...this.current };
  }

  mode(kind: TextKind): TextMode {
    return this.current[kind];
  }

  set(kind: TextKind, mode: TextMode): void {
    if (this.current[kind] === mode) return;
    this.current = { ...this.current, [kind]: mode };
    try {
      this.storage()?.setItem(STORAGE_KEY, JSON.stringify(this.current));
    } catch {
      // the choice still holds on this page
    }
    for (const el of this.styles.values()) el.textContent = textCss(this.current);
    for (const l of this.listeners) l();
  }

  // style writes the rule into doc, once per document. A popout window's document gets the page's
  // copy through liveStyle's mirroring.
  style(doc: Document = document): void {
    if (this.styles.has(doc)) return;
    const el = liveStyle(doc);
    el.textContent = textCss(this.current);
    this.styles.set(doc, el);
  }

  onChange(l: () => void): () => void {
    this.listeners.add(l);
    return () => this.listeners.delete(l);
  }
}

let shared: BoardTextSetting | null = null;

// boardText is the page's one setting, made and styled on first use.
export function boardText(): BoardTextSetting {
  if (!shared) {
    shared = new BoardTextSetting();
    if (typeof document !== "undefined") shared.style(document);
  }
  return shared;
}

// SmartLabel is one Smart label's box on screen, in CSS pixels, with its kind and size.
export interface SmartLabel {
  kind: TextKind;
  left: number;
  top: number;
  right: number;
  bottom: number;
}

// MIN_TEXT_PX is the smallest a label's glyph height may draw and still show under Smart.
export const MIN_TEXT_PX = 6;
// NEAR_PX is how close to the cursor a value or a note draws ahead of every other label.
export const NEAR_PX = 80;

const RANK: Record<TextKind, number> = { reference: 0, value: 1, user: 2, gr: 3 };
const CELL = 64;

// placeSmart picks the labels Smart draws, by index. A label smaller than MIN_TEXT_PX across its
// shorter side drops. The rest go in order: values and notes within NEAR_PX of the cursor, then by
// kind (designators, values, notes, board text), then the larger first. Each keeps its place unless
// it overlaps one already kept.
export function placeSmart(labels: SmartLabel[], cursor: { x: number; y: number } | null): Set<number> {
  const near = (l: SmartLabel): boolean => {
    if (!cursor || (l.kind !== "value" && l.kind !== "user")) return false;
    const dx = Math.max(l.left - cursor.x, 0, cursor.x - l.right);
    const dy = Math.max(l.top - cursor.y, 0, cursor.y - l.bottom);
    return dx * dx + dy * dy <= NEAR_PX * NEAR_PX;
  };
  const size = (l: SmartLabel): number => Math.min(l.right - l.left, l.bottom - l.top);
  const order = labels
    .map((l, i) => ({ l, i, near: near(l), size: size(l) }))
    .filter((c) => c.size >= MIN_TEXT_PX)
    .sort((a, b) => Number(b.near) - Number(a.near) || RANK[a.l.kind] - RANK[b.l.kind] || b.size - a.size || a.i - b.i);
  const grid = new Map<string, SmartLabel[]>();
  const kept = new Set<number>();
  const cells = (l: SmartLabel, visit: (key: string) => boolean | void): boolean => {
    for (let gx = Math.floor(l.left / CELL); gx <= Math.floor(l.right / CELL); gx++) {
      for (let gy = Math.floor(l.top / CELL); gy <= Math.floor(l.bottom / CELL); gy++) {
        if (visit(`${gx},${gy}`) === true) return true;
      }
    }
    return false;
  };
  const overlaps = (a: SmartLabel, b: SmartLabel): boolean => a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom;
  for (const { l, i } of order) {
    if (cells(l, (key) => (grid.get(key) ?? []).some((k) => overlaps(l, k)))) continue;
    kept.add(i);
    cells(l, (key) => {
      const list = grid.get(key);
      if (list) list.push(l);
      else grid.set(key, [l]);
    });
  }
  return kept;
}

// SETTLE_MS is how long a view stays still before Smart measures its labels again. A pan moves every
// label together, and the overlap between labels changes only with the zoom, so a placement per
// burst of view changes is enough.
const SETTLE_MS = 120;

// SmartText keeps one drawing's Smart labels placed (agni issue 2251). After the view settles it
// reads each Smart label's box on screen, all reads before any write, and places them. A pointer move
// places them again from those boxes, so a move reads nothing from the page. A label on a hidden
// layer has no box and takes no place.
export class SmartText {
  private labels: { el: Element; box: SmartLabel }[] = [];
  private cursor: { x: number; y: number } | null = null;
  private timer: ReturnType<typeof setTimeout> | null = null;
  private frame = 0;
  private readonly stop: () => void;

  constructor(
    private readonly root: Element,
    private readonly setting: BoardTextSetting = boardText(),
  ) {
    this.stop = setting.onChange(() => this.measure());
    root.addEventListener("pointermove", this.onMove as EventListener, { passive: true });
    root.addEventListener("pointerleave", this.onLeave);
  }

  // viewChanged places the labels again once the view has been still for SETTLE_MS.
  viewChanged(): void {
    if (this.timer) clearTimeout(this.timer);
    this.timer = setTimeout(() => {
      this.timer = null;
      this.measure();
    }, SETTLE_MS);
  }

  // measure reads the Smart labels' boxes and places them. Labels of a kind no longer Smart lose
  // their mark.
  measure(): void {
    const all = [...this.root.querySelectorAll("text[data-text-kind]")];
    const smart: { el: Element; kind: TextKind }[] = [];
    for (const el of all) {
      const kind = el.getAttribute("data-text-kind") as TextKind;
      if (this.setting.mode(kind) === "smart") smart.push({ el, kind });
      else if (el.hasAttribute(SMART_OFF)) el.removeAttribute(SMART_OFF);
    }
    this.labels = [];
    for (const { el, kind } of smart) {
      const r = el.getBoundingClientRect();
      if (r.width === 0 && r.height === 0) continue;
      this.labels.push({ el, box: { kind, left: r.left, top: r.top, right: r.right, bottom: r.bottom } });
    }
    this.place();
  }

  private place(): void {
    const kept = placeSmart(
      this.labels.map((l) => l.box),
      this.cursor,
    );
    this.labels.forEach((l, i) => {
      const off = !kept.has(i);
      if (off !== l.el.hasAttribute(SMART_OFF)) {
        if (off) l.el.setAttribute(SMART_OFF, "");
        else l.el.removeAttribute(SMART_OFF);
      }
    });
    this.shownCount = kept.size;
  }

  // counts is how many Smart labels the last placement drew, of how many it measured. It writes
  // nothing to the page: an attribute on the drawing's stage broke Measure's first clicks in SVG.
  counts(): { shown: number; measured: number } {
    return { shown: this.shownCount, measured: this.labels.length };
  }
  private shownCount = 0;

  private readonly onMove = (e: PointerEvent): void => {
    this.cursor = { x: e.clientX, y: e.clientY };
    if (this.frame || this.labels.length === 0) return;
    this.frame = requestAnimationFrame(() => {
      this.frame = 0;
      this.place();
    });
  };

  private readonly onLeave = (): void => {
    this.cursor = null;
    if (this.labels.length > 0) this.place();
  };

  dispose(): void {
    this.stop();
    if (this.timer) clearTimeout(this.timer);
    if (this.frame) cancelAnimationFrame(this.frame);
    this.root.removeEventListener("pointermove", this.onMove as EventListener);
    this.root.removeEventListener("pointerleave", this.onLeave);
  }
}
