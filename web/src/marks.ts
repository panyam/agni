// Marks on a design, as the Marks panel shows them (agni issue 1594, docsite
// architecture/design-marks.md). A mark is a note on a part, a pin or a net, kept on the server and
// read again on each revision of the design's series. Acknowledgements are marks too, and the Checks
// panel shows those, so this module leaves them out.

import type { MessageInitShape } from "@bufbuild/protobuf";
import { MarkReading, MarkStatus, type Mark, type MarkAnchorSchema } from "@panyam/agni-client/gen/agni/v1/webapi/marks_pb";
import type { Selection } from "./selection.js";

// MarkState is a mark's row state. A resolved mark reads resolved whatever became of its anchor.
// Otherwise it reads its AnchorReading.
export type MarkState = "open" | "resolved" | "changed" | "missing";

// AnchorReading is what became of a mark's anchor on the open revision, whatever its status. It reads
// open while the anchor is unchanged, changed when a recorded field differs, and missing when nothing
// in the revision has its key.
export type AnchorReading = "open" | "changed" | "missing";

// MarkRow is one mark in the panel.
export interface MarkRow {
  name: string;
  // key names the anchor the same way on every revision: "component:C38", "pin:R123.1", "net:GND".
  key: string;
  // title is the anchor as the Properties panel titles it, "C38", "R123.1" or "GND".
  title: string;
  sel: Selection;
  note: string;
  state: MarkState;
  // reading is what became of the anchor, kept apart from the status, so a resolved mark on a part
  // the revision removed still selects nothing (agni issue 1615).
  reading: AnchorReading;
  resolved: boolean;
  // reason names what changed, or why the anchor is missing. Empty for an open mark.
  reason: string;
  // from names the design the mark was made on when it is another revision, else "".
  from: string;
  author: string;
  when: string;
  // link opens the open design at this mark, root-relative, and madeOn opens the design the mark was
  // made on, "" when that is this one or has no address (agni issue 1614). The presenter fills both.
  link: string;
  madeOn: string;
  // list is the named list the mark belongs to, "" for the default one (agni issue 2174).
  list: string;
}

// ACK_LIST is the picker's entry for the acknowledgements, which import and export as a list though
// the Checks panel shows them. No file name can spell it, so no list of marks takes it.
export const ACK_LIST = "\u0001acknowledgements";

// listLabel is how the picker shows a list.
export function listLabel(list: string): string {
  return list === ACK_LIST ? "Acknowledgements" : list || "Marks";
}

// listsOf lists the default list first, then every other list the rows or the page name, in order.
export function listsOf(rows: MarkRow[], more: Iterable<string>): string[] {
  const named = new Set<string>();
  for (const r of rows) if (r.list) named.add(r.list);
  for (const l of more) if (l && l !== ACK_LIST) named.add(l);
  return ["", ...[...named].sort((a, b) => a.localeCompare(b))];
}

// MarksState is the Marks panel's state. available is false on a host that keeps no marks, such as
// the browser engine or a server with no store, and error says why the last action failed.
export interface MarksState {
  marks: MarkRow[];
  available: boolean;
  error: string;
  // focused names the mark a link opened the page at, "" or absent when none (agni issue 1614).
  focused?: string;
  // lists are the lists the picker offers, list is the one shown, and acks counts the
  // acknowledgements for the picker's Acknowledgements entry (agni issue 2174). marks holds only the
  // shown list's rows.
  lists?: string[];
  list?: string;
  acks?: number;
  // note says what the last import did, such as which rows matched nothing.
  note?: string;
}

export interface MarksView {
  setState: (s: MarksState) => void;
}

// anchorOf is the anchor for a selection, or undefined for one a mark cannot hold, such as an area
// or a bus.
export function anchorOf(sel: Selection): MessageInitShape<typeof MarkAnchorSchema> | undefined {
  if (sel.kind === "component" && sel.ref) return { kind: { case: "component", value: sel.ref } };
  if (sel.kind === "pin" && sel.ref && sel.pin) return { kind: { case: "pin", value: { ref: sel.ref, pin: sel.pin } } };
  if (sel.kind === "net" && sel.net) return { kind: { case: "net", value: sel.net } };
  return undefined;
}

// markRow reads a mark as a panel row, or undefined for a mark on a finding. design is the design
// the panel shows, so a mark made on another revision says where it came from.
export function markRow(m: Mark, design: string): MarkRow | undefined {
  const k = m.anchor?.kind;
  let key: string, title: string, sel: Selection;
  switch (k?.case) {
    case "component":
      key = `component:${k.value}`;
      title = k.value;
      sel = { kind: "component", ref: k.value };
      break;
    case "pin":
      key = `pin:${k.value.ref}.${k.value.pin}`;
      title = `${k.value.ref}.${k.value.pin}`;
      sel = { kind: "pin", ref: k.value.ref, pin: k.value.pin };
      break;
    case "net":
      key = `net:${k.value}`;
      title = k.value;
      sel = { kind: "net", net: k.value };
      break;
    default:
      return undefined;
  }
  const reading: AnchorReading = m.reading === MarkReading.MISSING ? "missing" : m.reading === MarkReading.CHANGED ? "changed" : "open";
  const resolved = m.status === MarkStatus.RESOLVED;
  const state: MarkState = resolved ? "resolved" : reading;
  const when = m.createTime ? new Date(Number(m.createTime.seconds) * 1000).toISOString().slice(0, 10) : "";
  return { name: m.name, key, title, sel, note: m.note, state, reading, resolved, reason: m.readingReason, from: m.design && m.design !== design ? m.design : "", author: m.author, when, link: "", madeOn: "", list: m.list ?? "" };
}

// sortMarks lists the marks still to check ahead of the resolved ones, so the list shrinks from the
// bottom as a review goes on (agni issue 1615). Within each group it keeps the server's order.
export function sortMarks(rows: MarkRow[]): MarkRow[] {
  return [...rows.filter((r) => !r.resolved), ...rows.filter((r) => r.resolved)];
}
