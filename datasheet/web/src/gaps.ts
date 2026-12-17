// A derive run's gap list for the open document, grouped for the workbench's sidebar (agni issue
// 1212). A gap is something the run saw and did not extract, such as a table no recipe classifies.
// GetDerivation returns the run's manifest, and these pure functions turn its gaps into rows a person
// clicks to see the table on its page.

import type { Gap } from "./gen/agni/v1/derive/derive_pb.js";
import type { Document } from "./gen/agni/v1/doc/doc_pb.js";

// GapRow is one gap. page is the page holding its region, or 0 when the doc-IR has no such region,
// as for a gap about the whole document.
export interface GapRow {
  kind: string;
  region: string;
  detail: string;
  page: number;
}

// GapGroup holds every gap of one kind.
export interface GapGroup {
  kind: string;
  gaps: GapRow[];
}

// GapsState is what the sidebar shows for the open document.
//   - idle: no document is open.
//   - loading: the run was asked for.
//   - unextracted: the document has no doc-IR, so there is nothing to run over.
//   - noderive: this server's corpus runs no recipes.
//   - error: the run failed, and message says how.
//   - ok: the run's gaps, grouped. An empty list is a run that missed nothing.
export type GapsState =
  | { status: "idle" }
  | { status: "loading" }
  | { status: "unextracted" }
  | { status: "noderive" }
  | { status: "error"; message: string }
  | { status: "ok"; groups: GapGroup[]; total: number };

// regionPage is the number of the page whose table, figure or text block has the id regionId, or 0
// when no page of doc has one.
export function regionPage(doc: Document | undefined, regionId: string): number {
  if (!regionId) return 0;
  for (const pg of doc?.pages ?? []) {
    if (pg.tables.some((t) => t.id === regionId) || pg.figures.some((f) => f.id === regionId) || pg.textBlocks.some((b) => b.id === regionId)) {
      return pg.number;
    }
  }
  return 0;
}

// groupGaps groups gaps by kind, the kinds in name order and each kind's gaps in the run's order.
export function groupGaps(gaps: Gap[], doc: Document | undefined): GapGroup[] {
  const byKind = new Map<string, GapRow[]>();
  for (const g of gaps) {
    const rows = byKind.get(g.kind) ?? [];
    rows.push({ kind: g.kind, region: g.region, detail: g.detail, page: regionPage(doc, g.region) });
    byKind.set(g.kind, rows);
  }
  return [...byKind.keys()].sort().map((kind) => ({ kind, gaps: byKind.get(kind)! }));
}
