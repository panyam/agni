// Marks on a design, as the Marks panel shows them (agni issue 1594, docsite
// architecture/design-marks.md). A mark is a note on a part, a pin or a net, kept on the server and
// read again on each revision of the design's series. Acknowledgements are marks too, and the Checks
// panel shows those, so this module leaves them out.

import type { MessageInitShape } from "@bufbuild/protobuf";
import { MarkReading, MarkStatus, type Mark, type MarkAnchorSchema } from "@panyam/agni-client/gen/agni/v1/webapi/marks_pb";
import type { Selection } from "./selection.js";

// MarkState is a mark's row state. A resolved mark reads resolved whatever became of its anchor.
// Otherwise it reads open while its anchor is unchanged, changed when a recorded field differs, and
// missing when nothing in the revision has its key.
export type MarkState = "open" | "resolved" | "changed" | "missing";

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
  // reason names what changed, or why the anchor is missing. Empty for an open mark.
  reason: string;
  // from names the design the mark was made on when it is another revision, else "".
  from: string;
  author: string;
  when: string;
}

// MarksState is the Marks panel's state. available is false on a host that keeps no marks, such as
// the browser engine or a server with no store, and error says why the last action failed.
export interface MarksState {
  marks: MarkRow[];
  available: boolean;
  error: string;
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
  const state: MarkState =
    m.status === MarkStatus.RESOLVED ? "resolved" : m.reading === MarkReading.MISSING ? "missing" : m.reading === MarkReading.CHANGED ? "changed" : "open";
  const when = m.createTime ? new Date(Number(m.createTime.seconds) * 1000).toISOString().slice(0, 10) : "";
  return { name: m.name, key, title, sel, note: m.note, state, reason: m.readingReason, from: m.design && m.design !== design ? m.design : "", author: m.author, when };
}
