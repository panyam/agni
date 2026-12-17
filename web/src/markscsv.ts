// Marks travel as CSV (agni issue 2174). A test engineer sends forty test points to probe, a layout
// review leaves thirty nets to look at, and the Marks panel turns the file into a list of marks. The
// same panel writes a list back out in the same shape, so it goes back to whoever sent it.
//
// A row is `mark,note,status`. The mark is a part's reference (C38), a pin as REF.PIN (U1.1) or a
// net's name. In the acknowledgements' list it is a finding's verdict id, such as
// `bulk-cap:(net:/Power/USBPD1_HV)`, and the note is the reason. The note and the status are
// optional, and the status is open or resolved. The browser parses and writes the file, and the
// server keeps only the marks.

import type { MessageInitShape } from "@bufbuild/protobuf";
import type { MarkAnchorSchema } from "@panyam/agni-client/gen/agni/v1/webapi/marks_pb";
import type { Inventory } from "./properties.js";

// CsvRow is one row of an imported file. line counts from 1, as an editor does.
export interface CsvRow {
  line: number;
  mark: string;
  note: string;
  resolved: boolean;
}

// HEADER_WORDS are the first cells that make a first row a header. A first row that names a part
// nobody has is a typo the import lists, so only these words are skipped.
const HEADER_WORDS = new Set(["mark", "ref", "refdes", "ref des", "reference", "designator", "part", "net", "pin", "name", "anchor", "finding", "verdict", "id"]);

// parseCsv splits RFC 4180 text into rows of cells. A quoted cell may hold commas, newlines and ""
// for a quote. Line ends may be \n or \r\n.
export function parseCsv(text: string): string[][] {
  const rows: string[][] = [];
  let row: string[] = [];
  let cell = "";
  let quoted = false;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quoted) {
      if (c === '"' && text[i + 1] === '"') {
        cell += '"';
        i++;
      } else if (c === '"') quoted = false;
      else cell += c;
    } else if (c === '"') quoted = true;
    else if (c === ",") {
      row.push(cell);
      cell = "";
    } else if (c === "\n" || c === "\r") {
      if (c === "\r" && text[i + 1] === "\n") i++;
      row.push(cell);
      rows.push(row);
      row = [];
      cell = "";
    } else cell += c;
  }
  if (cell !== "" || row.length > 0) {
    row.push(cell);
    rows.push(row);
  }
  return rows;
}

// readMarksCsv reads an imported file's rows. It skips blank rows and a header row, and trims each
// cell. A status other than resolved reads open.
export function readMarksCsv(text: string): CsvRow[] {
  const out: CsvRow[] = [];
  parseCsv(text.replace(/^\uFEFF/, "")).forEach((cells, i) => {
    const mark = (cells[0] ?? "").trim();
    if (!mark) return;
    if (i === 0 && HEADER_WORDS.has(mark.toLowerCase())) return;
    out.push({ line: i + 1, mark, note: (cells[1] ?? "").trim(), resolved: (cells[2] ?? "").trim().toLowerCase() === "resolved" });
  });
  return out;
}

// csvCell quotes a cell that holds a comma, a quote, a newline, or space at either end.
function csvCell(s: string): string {
  return /[",\r\n]|^\s|\s$/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
}

// writeMarksCsv writes rows as the file readMarksCsv reads, with a header, so an exported list
// imports again as the same list.
export function writeMarksCsv(rows: { mark: string; note: string; resolved: boolean }[]): string {
  const lines = ["mark,note,status", ...rows.map((r) => [r.mark, r.note, r.resolved ? "resolved" : "open"].map(csvCell).join(","))];
  return lines.join("\n") + "\n";
}

// listNameOf names the list an imported file becomes: its file name without the extension.
export function listNameOf(filename: string): string {
  const base = filename.split(/[\\/]/).pop() ?? filename;
  return base.replace(/\.[^.]*$/, "").trim() || "imported";
}

// csvFilename is the file an exported list is saved as.
export function csvFilename(list: string): string {
  return `${(list || "marks").replace(/[\\/:*?"<>|]+/g, "-")}.csv`;
}

export type MarkAnchorInit = MessageInitShape<typeof MarkAnchorSchema>;

// Match is an imported row and the anchor it names, with the anchor spelt as the design spells it.
// key names the anchor as a panel row's key does, so an import can tell a mark the list already has.
export interface Match {
  row: CsvRow;
  anchor: MarkAnchorInit;
  key: string;
}

// MarkNames finds the design's own spelling of a name, whatever its case.
export interface MarkNames {
  part(name: string): string | undefined;
  net(name: string): string | undefined;
  // pin finds a part's pin by its number or its functional name, and answers its number.
  pin(ref: string, pin: string): string | undefined;
}

function folded(names: Iterable<string>): Map<string, string> {
  const m = new Map<string, string>();
  for (const n of names) if (n && !m.has(n.toLowerCase())) m.set(n.toLowerCase(), n);
  return m;
}

// namesOf reads the names Properties loaded for the open design. Only a connected pin is in it,
// since the inventory lists pins by the net they reach.
export function namesOf(inv: Inventory): MarkNames {
  const parts = folded(inv.components.keys());
  const nets = folded(inv.nets.keys());
  const pins = new Map<string, Map<string, string>>();
  for (const [ref, ps] of inv.pinsOf) {
    const m = new Map<string, string>();
    for (const p of ps) {
      m.set(p.pin.toLowerCase(), p.pin);
      if (p.name && !m.has(p.name.toLowerCase())) m.set(p.name.toLowerCase(), p.pin);
    }
    pins.set(ref, m);
  }
  return {
    part: (n) => parts.get(n.toLowerCase()),
    net: (n) => nets.get(n.toLowerCase()),
    pin: (ref, pin) => pins.get(ref)?.get(pin.toLowerCase()),
  };
}

// matchMark finds the part, pin or net a row's first cell names. A part comes first, then a pin, then
// a net, so U1 is the part even on a design with a net named U1. A pin splits at its last dot,
// so a part named U1.A still finds its pin U1.A.3.
//
// The names hold only pins on a net. So a known part's pin the names lack, such as an unconnected
// U1.7, goes to the server as typed, and the server says whether the part's type declares it (agni
// issue 2720). It is tried last, after the nets.
export function matchMark(mark: string, names: MarkNames): { anchor: MarkAnchorInit; key: string } | undefined {
  const part = names.part(mark);
  if (part) return { anchor: { kind: { case: "component", value: part } }, key: `component:${part}` };
  const dot = mark.lastIndexOf(".");
  const ref = dot > 0 ? names.part(mark.slice(0, dot)) : undefined;
  const pin = ref ? (names.pin(ref, mark.slice(dot + 1)) ?? "") : "";
  const pinAt = (p: string) => ({ anchor: { kind: { case: "pin" as const, value: { ref: ref!, pin: p } } }, key: `pin:${ref}.${p}` });
  if (pin) return pinAt(pin);
  const net = names.net(mark);
  if (net) return { anchor: { kind: { case: "net", value: net } }, key: `net:${net}` };
  const typed = mark.slice(dot + 1);
  if (ref && typed) return pinAt(typed);
  return undefined;
}

// Imported is what an import makes of a file: the rows to mark, the rows that name a mark the list
// already holds, and the rows that match nothing, so a typo shows.
export interface Imported<M> {
  add: M[];
  already: CsvRow[];
  unmatched: CsvRow[];
}

// sortImport matches each row and sorts it by what the import does with it. have holds the keys the
// list already marks. A file naming one anchor twice adds it once.
export function sortImport<M extends { key: string }>(rows: CsvRow[], match: (row: CsvRow) => M | undefined, have: Set<string>): Imported<M> {
  const out: Imported<M> = { add: [], already: [], unmatched: [] };
  const seen = new Set(have);
  for (const row of rows) {
    const m = match(row);
    if (!m) out.unmatched.push(row);
    else if (seen.has(m.key)) out.already.push(row);
    else {
      seen.add(m.key);
      out.add.push(m);
    }
  }
  return out;
}

// importNote says what an import did, one clause per outcome that happened.
export function importNote(list: string, added: number, already: number, unmatched: CsvRow[]): string {
  const parts = [`${added} ${added === 1 ? "mark" : "marks"} added to ${list || "Marks"}`];
  if (already) parts.push(`${already} already marked`);
  if (unmatched.length) parts.push(`${unmatched.length} matched nothing: ${unmatched.map((r) => `line ${r.line} ${r.mark}`).join(", ")}`);
  return parts.join("; ") + ".";
}
