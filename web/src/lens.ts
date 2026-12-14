// The colour-by lens (agni issue 2425). Imagine a reader who wants to see where the 1.8 V nets run.
// They pick a key, domain, and each net's path takes the colour of its effective value, with a legend
// beside the drawing. A net whose claims disagree is hatched as well, so the mark does not rely on
// colour alone. PropertyService.ListKeyValues says each net's value, and this module turns the answer
// into highlight layers the canvas draws under everything else.

import type { ListKeyValuesResponse, ListLensKeysResponse } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { DEFAULT_HIGHLIGHT_COLOR, HighlightShape, type HighlightSpec } from "./highlights.js";

// LENS_PALETTE is the lens's eight colours, told apart under the common colour-vision deficiencies.
// The focus highlighter's magenta is never among them.
export const LENS_PALETTE = ["#e69f00", "#56b4e9", "#009e73", "#f0e442", "#0072b2", "#d55e00", "#17becf", "#9467bd"];
// LENS_OTHER colours the values past the eighth, LENS_NONE a net with no value, and LENS_HATCH the
// stripes over a net whose claims disagree.
export const LENS_OTHER = "#8c564b";
export const LENS_NONE = "#b0b0b0";
export const LENS_HATCH = "#222222";
// LENS_ALPHA is the coloured paths' opacity, under the focus marker's.
export const LENS_ALPHA = 0.7;

export const LENS_KEY_STORAGE = "agni-lens-key";

// LegendRow is one line of the legend.
export interface LegendRow {
  label: string;
  color: string;
  nets: number;
}

export interface LensState {
  // keys are the keys the lens offers, each with its value count.
  keys: { key: string; values: number }[];
  // key is the key the nets are coloured by, "" with the lens off.
  key: string;
  legend: LegendRow[];
  // others counts the values folded under "other", so the legend can say so.
  others: number;
  // hatched counts the nets whose claims disagree.
  hatched: number;
  error: string;
}

export function emptyLens(): LensState {
  return { keys: [], key: "", legend: [], others: 0, hatched: 0, error: "" };
}

// lensKeys reads ListLensKeys into the keys the control offers.
export function lensKeys(resp: ListLensKeysResponse): LensState["keys"] {
  return resp.keys.map((k) => ({ key: k.key, values: k.values }));
}

// lensOf colours each net by its value of key: the eight most common values take the palette in
// order, the rest share "other", and a net with no value is grey. It returns the legend and the
// highlight layers, the colours first and the hatch over them.
export function lensOf(
  key: string,
  resp: ListKeyValuesResponse,
): { legend: LegendRow[]; others: number; hatched: number; specs: HighlightSpec[]; byNet: Map<string, { value: string; color: string }> } {
  const byValue = new Map<string, string[]>();
  const none: string[] = [];
  const hatch: string[] = [];
  for (const n of resp.nets) {
    if (n.disagrees) hatch.push(n.net);
    if (!n.value) {
      none.push(n.net);
      continue;
    }
    const list = byValue.get(n.value) ?? [];
    list.push(n.net);
    byValue.set(n.value, list);
  }
  const ranked = [...byValue.entries()].sort((a, b) => b[1].length - a[1].length || a[0].localeCompare(b[0]));
  const shown = ranked.slice(0, LENS_PALETTE.length);
  const rest = ranked.slice(LENS_PALETTE.length);
  const legend: LegendRow[] = shown.map(([value, nets], i) => ({ label: value, color: LENS_PALETTE[i], nets: nets.length }));
  const specs: HighlightSpec[] = shown.map(([, nets], i) => path(nets, LENS_PALETTE[i]));
  const byNet = new Map<string, { value: string; color: string }>();
  shown.forEach(([value, nets], i) => nets.forEach((n) => byNet.set(n, { value, color: LENS_PALETTE[i] })));
  for (const [value, nets] of rest) for (const n of nets) byNet.set(n, { value, color: LENS_OTHER });
  const otherNets = rest.flatMap(([, nets]) => nets);
  if (otherNets.length > 0) {
    legend.push({ label: `other (${rest.length} values)`, color: LENS_OTHER, nets: otherNets.length });
    specs.push(path(otherNets, LENS_OTHER));
  }
  if (none.length > 0) {
    legend.push({ label: `no ${key}`, color: LENS_NONE, nets: none.length });
    specs.push(path(none, LENS_NONE));
  }
  if (hatch.length > 0) {
    legend.push({ label: "claims disagree", color: LENS_HATCH, nets: hatch.length });
    specs.push({ nets: hatch, color: LENS_HATCH, shape: HighlightShape.HATCH } as HighlightSpec);
  }
  return { legend, others: rest.length, hatched: hatch.length, specs, byNet };
}

function path(nets: string[], color: string): HighlightSpec {
  return { nets, color, alpha: LENS_ALPHA, shape: HighlightShape.PATH } as HighlightSpec;
}

// paletteAvoidsFocus is the guard the palette keeps: the focus highlighter's colour is never a lens
// colour, so a focused net never reads as a lens value.
export function paletteAvoidsFocus(): boolean {
  const focus = DEFAULT_HIGHLIGHT_COLOR.toLowerCase();
  return ![...LENS_PALETTE, LENS_OTHER, LENS_NONE, LENS_HATCH].some((c) => c.toLowerCase() === focus);
}

export interface LensView {
  setState: (s: LensState) => void;
}

export interface LensPorts {
  // snapshot is the open design under the convention in effect, "" with none open.
  snapshot: () => Promise<string>;
  listLensKeys: (snapshot: string) => Promise<ListLensKeysResponse>;
  listKeyValues: (snapshot: string, key: string) => Promise<ListKeyValuesResponse>;
  // draw hands the layers to the canvas, under its other highlights. An empty list clears the lens.
  draw: (specs: HighlightSpec[]) => void;
  // values hears each net's value of the lens key and its colour, for the board's net labels. Null
  // clears them.
  values?: (byNet: Map<string, { value: string; color: string }> | null) => void;
  storage: () => Pick<Storage, "getItem" | "setItem" | "removeItem"> | null;
}

// LensPresenter keeps the chosen key, per browser, and recolours when the design or the key changes.
export class LensPresenter {
  private state = emptyLens();
  private ticket = 0;

  constructor(
    private view: LensView,
    private ports: LensPorts,
  ) {}

  private push(patch: Partial<LensState>): void {
    this.state = { ...this.state, ...patch };
    this.view.setState(this.state);
  }

  current(): LensState {
    return this.state;
  }

  // reload reads the keys for the open design and colours it by the saved key, if it is offered.
  async reload(): Promise<void> {
    const t = ++this.ticket;
    try {
      const snapshot = await this.ports.snapshot();
      if (!snapshot) return;
      const keys = lensKeys(await this.ports.listLensKeys(snapshot));
      if (t !== this.ticket) return;
      const saved = this.ports.storage()?.getItem(LENS_KEY_STORAGE) ?? "";
      this.push({ keys, error: "" });
      await this.colour(keys.some((k) => k.key === saved) ? saved : "", false);
    } catch (e) {
      if (t === this.ticket) this.push({ error: e instanceof Error ? e.message : String(e) });
    }
  }

  // choose colours by key, or turns the lens off for "", and keeps the choice for the next visit.
  async choose(key: string): Promise<void> {
    await this.colour(key, true);
  }

  private async colour(key: string, save: boolean): Promise<void> {
    const t = ++this.ticket;
    if (save) {
      const store = this.ports.storage();
      if (key) store?.setItem(LENS_KEY_STORAGE, key);
      else store?.removeItem(LENS_KEY_STORAGE);
    }
    if (!key) {
      this.ports.draw([]);
      this.ports.values?.(null);
      this.push({ key: "", legend: [], others: 0, hatched: 0, error: "" });
      return;
    }
    try {
      const snapshot = await this.ports.snapshot();
      if (!snapshot) return;
      const resp = await this.ports.listKeyValues(snapshot, key);
      if (t !== this.ticket) return;
      const lens = lensOf(key, resp);
      this.ports.draw(lens.specs);
      this.ports.values?.(lens.byNet);
      this.push({ key, legend: lens.legend, others: lens.others, hatched: lens.hatched, error: "" });
    } catch (e) {
      if (t === this.ticket) this.push({ error: e instanceof Error ? e.message : String(e) });
    }
  }
}
