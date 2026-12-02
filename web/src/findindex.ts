// The viewer's find box searches a design's parts, nets and pins by name as the reader types (agni
// issue 2035). It searches the inventory Properties reads once per open, so a keystroke asks the engine
// nothing and answers the same on a schematic sheet and on the board.
//
// A query matches case-insensitively. Without a wildcard it matches anywhere in a name, so "usbc4"
// finds "/USB Hub/USBC4_D+". With * or ? it is a pattern over the whole name, so "*USBC*_D*" finds
// each USB-C pair and "U1" alone does not match "U12". matches is the one function that decides, so
// a later matching rule replaces it and nothing else.

import type { Inventory } from "./properties.js";
import type { Selection } from "./selection.js";

export type FindKind = "part" | "net" | "pin";

// FindEntry is one name the box can find. text is what the query matches, label what a result row
// shows, and sel what choosing it selects.
export interface FindEntry {
  kind: FindKind;
  text: string;
  label: string;
  sel: Selection;
}

// FindResult is a query's matches, best first, and whether the query was a pattern. A pattern lights
// every match, and a plain query picks one.
export interface FindResult {
  matches: FindEntry[];
  pattern: boolean;
}

// findEntries lists every part, net and pin the inventory holds. A part is found by its designator
// and by its value, a pin as REF.PIN and by its functional name.
export function findEntries(inv: Inventory): FindEntry[] {
  const out: FindEntry[] = [];
  for (const [ref, c] of inv.components) {
    const sel: Selection = { kind: "component", ref };
    out.push({ kind: "part", text: ref, label: ref, sel });
    // The value as the file wrote it, such as "10k", which Properties shows too.
    const value = c.value?.input ?? "";
    if (value && value !== ref) out.push({ kind: "part", text: value, label: `${ref} (${value})`, sel });
  }
  for (const name of inv.nets.keys()) {
    if (name) out.push({ kind: "net", text: name, label: name, sel: { kind: "net", net: name } });
  }
  for (const [ref, pins] of inv.pinsOf) {
    for (const p of pins) {
      const sel: Selection = { kind: "pin", ref, pin: p.pin };
      out.push({ kind: "pin", text: `${ref}.${p.pin}`, label: `${ref}.${p.pin}`, sel });
      if (p.name && p.name !== p.pin) out.push({ kind: "pin", text: `${ref}.${p.name}`, label: `${ref}.${p.pin} (${p.name})`, sel });
    }
  }
  return out;
}

// isPattern says the query carries a wildcard.
export function isPattern(query: string): boolean {
  return /[*?]/.test(query);
}

// matcher turns a query into a test on a name, and null for an empty query.
export function matcher(query: string): ((text: string) => boolean) | null {
  const q = query.trim().toLowerCase();
  if (!q) return null;
  if (!isPattern(q)) return (text) => text.toLowerCase().includes(q);
  const re = new RegExp(`^${q.replace(/[.+^${}()|[\]\\]/g, "\\$&").replace(/\*/g, ".*").replace(/\?/g, ".")}$`, "s");
  return (text) => re.test(text.toLowerCase());
}

const KIND_ORDER: Record<FindKind, number> = { part: 0, net: 1, pin: 2 };

// find matches a query against entries. Each selection appears once, by the first entry that matched
// it. A plain query ranks a whole-name match first, then a name that starts with the query, then the
// rest, and within each by kind (parts, nets, pins) and then the shorter name.
export function find(entries: readonly FindEntry[], query: string): FindResult {
  const test = matcher(query);
  const pattern = isPattern(query);
  if (!test) return { matches: [], pattern };
  const q = query.trim().toLowerCase();
  const rank = (e: FindEntry): number => {
    if (pattern) return 0;
    const t = e.text.toLowerCase();
    return t === q ? 0 : t.startsWith(q) ? 1 : 2;
  };
  const seen = new Set<string>();
  const hits: { e: FindEntry; r: number }[] = [];
  for (const e of entries) {
    if (!test(e.text)) continue;
    const key = selKey(e.sel);
    if (seen.has(key)) continue;
    seen.add(key);
    hits.push({ e, r: rank(e) });
  }
  hits.sort((a, b) => a.r - b.r || KIND_ORDER[a.e.kind] - KIND_ORDER[b.e.kind] || a.e.text.length - b.e.text.length || a.e.text.localeCompare(b.e.text));
  return { matches: hits.map((h) => h.e), pattern };
}

// membersOfMatches gathers matches into an area's members, for lighting every match of a pattern
// at once: parts as refs, pins as REF.PIN and nets as wires.
export function membersOfMatches(matches: readonly FindEntry[]): { refs: string[]; pins: string[]; wires: string[] } {
  const refs: string[] = [];
  const pins: string[] = [];
  const wires: string[] = [];
  for (const m of matches) {
    if (m.sel.kind === "component" && m.sel.ref) refs.push(m.sel.ref);
    else if (m.sel.kind === "pin" && m.sel.ref && m.sel.pin) pins.push(`${m.sel.ref}.${m.sel.pin}`);
    else if (m.sel.kind === "net" && m.sel.net) wires.push(m.sel.net);
  }
  return { refs, pins, wires };
}

function selKey(s: Selection): string {
  return `${s.kind}\u0000${s.ref ?? ""}\u0000${s.pin ?? ""}\u0000${s.net ?? ""}`;
}
