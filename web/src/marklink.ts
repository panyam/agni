// Links to a mark (agni issue 1614). A reviewer copies a mark's link into a chat or a ticket. The
// link opens the design the reviewer had open, and the viewer selects and frames the mark's anchor
// there. When nothing in that revision has the anchor's key, the viewer says so and offers the
// revision the mark was made on.

import { uriMount, uriPath } from "@agni/web-shared/uri.js";
import { emptyLocation, locationToUrl, type ViewerLocation } from "./router.js";
import type { MarkRow } from "./marks.js";

// PageKnobs are the parts of an address that belong to the page rather than to one question, so a
// mark's link keeps them: which board is attached, whether the netlist is read whole, and which
// stored design and rule sets the page reads.
export type PageKnobs = Pick<ViewerLocation, "flatten" | "board" | "design" | "ruleSets" | "layout" | "symbols">;

// markLink is the root-relative address that opens the design at mount and path at the mark called
// name. It leaves out the sheet and the renderer, since the mark picks its own sheet and a teammate's
// screen picks its own renderer.
export function markLink(mount: string, path: string, knobs: PageKnobs, name: string): string {
  const { flatten, board, design, ruleSets, layout, symbols } = knobs;
  return locationToUrl({ ...emptyLocation(), flatten, board, design, ruleSets, layout, symbols, mount, path, mark: name });
}

// madeOnLink is the address of the mark on the design it was made on, or "" when that design is no
// mount design, since a stored design's page is found through its entry rather than an address.
export function madeOnLink(design: string, knobs: PageKnobs, name: string): string {
  if (!design.startsWith("mount://")) return "";
  const mount = uriMount(design);
  const path = uriPath(design);
  if (!mount || !path) return "";
  return markLink(mount, path, { ...knobs, design: "", ruleSets: [] }, name);
}

// withLinks fills a row's link to itself on the open design, and its link on the design it was made
// on when that is another revision.
export function withLinks(row: MarkRow, mount: string, path: string, knobs: PageKnobs): MarkRow {
  return { ...row, link: markLink(mount, path, knobs, row.name), madeOn: row.from ? madeOnLink(row.from, knobs, row.name) : "" };
}

// MarkArrival is what a link's mark turned out to be on the open revision.
export type MarkArrival =
  // found: the anchor resolves, so the viewer selects it.
  | { kind: "found"; row: MarkRow }
  // missing: the mark is kept, but nothing in this revision has its key. madeOn is the link to the
  // revision it was made on, "" when there is none to offer.
  | { kind: "missing"; row: MarkRow; madeOn: string }
  // deleted: no mark on this series has the name.
  | { kind: "deleted" };

// markArrival finds the mark a link names among the rows ListMarks read on the open revision.
export function markArrival(rows: MarkRow[], name: string): MarkArrival {
  const row = rows.find((r) => r.name === name);
  if (!row) return { kind: "deleted" };
  if (row.reading === "missing") return { kind: "missing", row, madeOn: row.madeOn };
  return { kind: "found", row };
}

// MarkNote is the toast a link to a mark shows when it cannot select the mark. href and label offer
// the revision the mark was made on, and are "" when there is none.
export interface MarkNote {
  text: string;
  href: string;
  label: string;
}

// markNote is the toast for an arrival, or null for one the viewer selected.
export function markNote(a: MarkArrival): MarkNote | null {
  if (a.kind === "found") return null;
  if (a.kind === "deleted") return { text: "This link names a mark that has since been deleted.", href: "", label: "" };
  const text = `${a.row.title}, marked "${a.row.note}", is missing on this revision.`;
  if (!a.madeOn) return { text, href: "", label: "" };
  return { text, href: a.madeOn, label: `Open it on ${uriPath(a.row.from)}, where it was made` };
}

// markNoteView fills the mark toast's note element: the sentence, then a link to the revision the
// mark was made on when there is one. A new note reopens a toast the reader closed earlier, since
// each link to a mark asks its own question.
export function markNoteView(el: HTMLElement | null): (note: MarkNote | null) => void {
  return (note) => {
    if (!el) return;
    el.replaceChildren();
    el.classList.toggle("on", !!note);
    if (!note) return;
    el.append(note.text);
    if (note.href) {
      const a = document.createElement("a");
      a.href = note.href;
      a.dataset.action = "open-made-on";
      a.textContent = note.label;
      el.append(" ", a);
    }
    el.closest(".canvas-toast")?.classList.remove("closed");
  };
}
