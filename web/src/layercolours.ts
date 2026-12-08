// A reader's own board layer colours (agni issue 2179). A reader sets a colour on a layer row, and the
// canvas and every board view draw that layer in it. The colour is the reader's, in this browser, so
// F.Cu set to orange draws orange on every board the reader opens. A per-design choice can go over it
// later under the design's key, with nothing stored here changing.
//
// Both renderers recolour what the server drew, with no new fetch. A row's colour is the colour the
// server drew its layer in, so each change matches that colour: SVG by a rule on the elements of the
// row's selector whose fill or stroke is that colour, and WebGL by the row's packed groups whose colour
// is that colour. Matching the colour leaves alone what a row's selector or groups hold in another
// colour, such as a part's invisible pick area or a via's drill hole.

import type { BoardLayerRow } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";

// LAYER_COLOURS_KEY keeps a reader's layer colours, in this browser, as a JSON object of row name to
// "#rrggbb".
export const LAYER_COLOURS_KEY = "agni.boardLayers.colours";

const HEX = /^#[0-9a-f]{6}$/;

// normalHex is a colour as the store keeps it, "#rrggbb" in lower case, or null for anything else.
// Only a value that passes goes into a style rule.
export function normalHex(c: string): string | null {
  const v = c.trim().toLowerCase();
  return HEX.test(v) ? v : null;
}

// recolourable says a reader can set a row's colour. Pours and Zones gather every copper layer's
// pours or zones, which already take their own layer's colour, so they have no colour of their own.
export function recolourable(r: BoardLayerRow): boolean {
  return r.kind !== "pours" && r.kind !== "zones";
}

// LayerColours is the reader's layer colours. Every board on the page reads one, and a change
// reaches each one through subscribe.
export class LayerColours {
  private value: Map<string, string>;
  private readonly listeners = new Set<() => void>();

  constructor(private readonly storage: Storage | null) {
    this.value = parseColours(storage?.getItem(LAYER_COLOURS_KEY) ?? null);
  }

  // all is the reader's colours by row name.
  get all(): ReadonlyMap<string, string> {
    return this.value;
  }

  // get is the reader's colour for a row, or undefined when the row draws in the server's.
  get(name: string): string | undefined {
    return this.value.get(name);
  }

  // set keeps a colour for a row. A value that isn't "#rrggbb" is ignored.
  set(name: string, colour: string): void {
    const c = normalHex(colour);
    if (!c || this.value.get(name) === c) return;
    this.value = new Map(this.value).set(name, c);
    this.changed();
  }

  // reset puts a row back in the server's colour.
  reset(name: string): void {
    if (!this.value.has(name)) return;
    this.value = new Map(this.value);
    this.value.delete(name);
    this.changed();
  }

  subscribe(l: () => void): () => void {
    this.listeners.add(l);
    return () => this.listeners.delete(l);
  }

  private changed(): void {
    try {
      if (this.value.size === 0) this.storage?.removeItem(LAYER_COLOURS_KEY);
      else this.storage?.setItem(LAYER_COLOURS_KEY, JSON.stringify(Object.fromEntries(this.value)));
    } catch {
      // A full or refused store keeps the colours for this page alone.
    }
    for (const l of this.listeners) l();
  }
}

// parseColours reads stored colours back. It keeps each entry whose value is "#rrggbb" and drops the
// rest, so a value from a hand edit or an older page loses only its bad entries.
export function parseColours(raw: string | null): Map<string, string> {
  const out = new Map<string, string>();
  if (raw == null) return out;
  try {
    const v: unknown = JSON.parse(raw);
    if (v && typeof v === "object" && !Array.isArray(v)) {
      for (const [name, c] of Object.entries(v as Record<string, unknown>)) {
        const hex = typeof c === "string" ? normalHex(c) : null;
        if (hex) out.set(name, hex);
      }
    }
  } catch {
    // fall through
  }
  return out;
}

// Recolour is one row's change for WebGL: the groups to recolour where their packed colour is from.
export interface Recolour {
  groups: number[];
  from: string;
  to: string;
}

// LayerColouring is what each renderer applies for a board's rows: CSS for the SVG drawing, and the
// group changes for WebGL and its text.
export interface LayerColouring {
  css: string;
  groups: Recolour[];
}

// layerColouring turns the reader's colours into what each renderer applies to a board's rows. scope
// limits the CSS to one surface's drawing, as layerHiding's does. A row the reader left alone, or set
// to the colour it already draws in, adds nothing.
export function layerColouring(rows: BoardLayerRow[], colours: ReadonlyMap<string, string>, scope: string): LayerColouring {
  const css: string[] = [];
  const groups: Recolour[] = [];
  for (const r of rows) {
    const to = colours.get(r.name);
    const from = normalHex(r.color);
    if (!to || !from || to === from || !recolourable(r)) continue;
    if (r.svgSelector) {
      for (const prop of ["fill", "stroke"]) {
        const at = `[${prop}="${from}" i]`;
        css.push(`${scope} :is(${r.svgSelector})${at}, ${scope} :is(${r.svgSelector}) ${at} { ${prop}: ${to}; }`);
      }
    }
    if (r.groups.length > 0) groups.push({ groups: [...r.groups], from, to });
  }
  return { css: css.join("\n"), groups };
}

// groupColours resolves the WebGL changes against a packed sheet's group colours, as group to new
// colour. A group whose packed colour isn't the row's is left alone.
export function groupColours(changes: readonly Recolour[], packed: readonly string[]): Map<number, string> {
  const out = new Map<number, string>();
  for (const ch of changes) {
    for (const g of ch.groups) {
      if (normalHex(packed[g] ?? "") === ch.from) out.set(g, ch.to);
    }
  }
  return out;
}
