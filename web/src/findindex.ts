// The viewer's find box searches a design's parts, nets and pins by name as the reader types (agni
// issue 2035). It searches the inventory Properties reads once per open, so a keystroke asks the engine
// nothing and answers the same on a schematic sheet and on the board.
//
// A query matches case-insensitively. Without a wildcard it matches a name that holds it. When no
// name does, it matches a name that holds its letters in order with gaps (agni issues 2052, 2074).
// So "usbc4" finds "/USB Hub/USBC4_D+" outright, and "usbc4dp" finds it by its letters. With * or ?
// it is a pattern over the whole name, so "*USBC*_D*" finds each USB-C pair and "U1" alone does not
// match "U12". scorer ranks a name, and find drops the gap matches when anything closer matched.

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

// GAP_RANK is the rank of a match by letters in order with gaps. A lower rank comes first.
const GAP_RANK = 5;

// GAP_MIN is the fewest letters a query needs before it matches with gaps. A shorter query, such as
// "u1", would match most of a board's names.
const GAP_MIN = 3;

// SEPARATORS split a name into words. A gap match skips them without counting them as gaps.
const SEPARATORS = new Set(["/", "_", ".", "-", "+", " ", ",", "(", ")", "[", "]"]);

// score says how well a name matches a query, lower first, and null for no match. A pattern scores 0
// on a match. A plain query ranks:
//   0. the whole name;
//   1. a name that starts with the query;
//   2. a hierarchical net's last segment that starts with it, so "usbc4" puts "/USB Hub/USBC4_D+" up;
//   3. the query at the start of a word;
//   4. the query anywhere;
//   5. its letters in order with gaps, plus how many letters the gaps skip.
// In a gap match a query's p matches a name's + and its n a name's -, as a differential pair is
// written either way. So "usbc4dp" finds "USBC4_D+".
export function score(query: string, text: string): number | null {
  return scorer(query)?.(text) ?? null;
}

// scorer is score with the query read once, for scoring many names. It is null for an empty query.
export function scorer(query: string): ((text: string) => number | null) | null {
  const q = query.trim().toLowerCase();
  if (!q) return null;
  if (isPattern(q)) {
    const re = patternOf(q);
    return (text) => (re.test(text.toLowerCase()) ? 0 : null);
  }
  const letters = [...q].filter((c) => !SEPARATORS.has(c) || c === "+" || c === "-");
  return (text) => {
    const t = text.toLowerCase();
    if (t === q) return 0;
    if (t.startsWith(q)) return 1;
    if (t.slice(t.lastIndexOf("/") + 1).startsWith(q)) return 2;
    let at = t.indexOf(q);
    if (at >= 0) {
      for (; at >= 0; at = t.indexOf(q, at + 1)) if (SEPARATORS.has(t[at - 1] ?? "/")) return 3;
      return 4;
    }
    const gaps = gapMatch(letters, t);
    return gaps === null ? null : GAP_RANK + gaps;
  };
}

// matcher turns a query into a test on a name, and null for an empty query.
export function matcher(query: string): ((text: string) => boolean) | null {
  const s = scorer(query);
  return s && ((text) => s(text) !== null);
}

function patternOf(q: string): RegExp {
  return new RegExp(`^${q.replace(/[.+^${}()|[\]\\]/g, "\\$&").replace(/\*/g, ".*").replace(/\?/g, ".")}$`, "s");
}

// gapMatch finds a query's letters in order in a name and returns the fewest letters skipped
// between the first and the last, or null. Separators in the query are dropped, and separators in
// the name are skipped for free. Each place the query's first letter appears is tried as a start.
function gapMatch(q: readonly string[], t: string): number | null {
  if (q.length < GAP_MIN) return null;
  let best: number | null = null;
  for (let start = 0; start < t.length; start++) {
    if (!same(q[0], t[start])) continue;
    let gaps = 0;
    let j = 1;
    for (let i = start + 1; i < t.length && j < q.length; i++) {
      if (same(q[j], t[i])) j++;
      else if (!SEPARATORS.has(t[i])) gaps++;
    }
    if (j < q.length) break;
    if (best === null || gaps < best) best = gaps;
    if (best === 0) break;
  }
  return best;
}

function same(q: string, t: string): boolean {
  return q === t || (q === "p" && t === "+") || (q === "n" && t === "-");
}

const KIND_ORDER: Record<FindKind, number> = { part: 0, net: 1, pin: 2 };

// find matches a query against entries. Each selection appears once, by its entry that scored best.
// Matches by letters with gaps list only when nothing holds the query outright.
// Matches sort by score, then by kind (parts, nets, pins), then the shorter name.
export function find(entries: readonly FindEntry[], query: string): FindResult {
  const pattern = isPattern(query);
  const score = scorer(query);
  if (!score) return { matches: [], pattern };
  const best = new Map<string, { e: FindEntry; r: number }>();
  for (const e of entries) {
    const r = score(e.text);
    if (r === null) continue;
    const key = selKey(e.sel);
    const had = best.get(key);
    if (!had || r < had.r) best.set(key, { e, r });
  }
  // A gap match lists only when no name holds the query, so "J14" lists J14 and its pins and not
  // every J1.A14 (agni issue 2074).
  let hits = [...best.values()];
  if (hits.some((h) => h.r < GAP_RANK)) hits = hits.filter((h) => h.r < GAP_RANK);
  hits.sort((a, b) => a.r - b.r || KIND_ORDER[a.e.kind] - KIND_ORDER[b.e.kind] || a.e.text.length - b.e.text.length || a.e.text.localeCompare(b.e.text));
  return { matches: hits.map((h) => h.e), pattern };
}

// LitCount says where a pattern's matches are drawn: how many on the sheet on show, how many only
// elsewhere, and on how many other sheets.
export interface LitCount {
  here: number;
  elsewhere: number;
  sheets: number;
}

// litCount counts a pattern's matches by where they are drawn. drawnOn holds each match's sheets, as
// LocateSubjects answers. A match drawn nowhere counts in neither.
export function litCount(current: string, drawnOn: readonly (readonly string[])[]): LitCount {
  let here = 0;
  let elsewhere = 0;
  const others = new Set<string>();
  for (const sheets of drawnOn) {
    if (sheets.includes(current)) here++;
    else if (sheets.length > 0) {
      elsewhere++;
      for (const s of sheets) others.add(s);
    }
  }
  return { here, elsewhere, sheets: others.size };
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
