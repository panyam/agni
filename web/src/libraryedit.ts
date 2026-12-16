// The library page's presenter (agni issues 2638, 2646). A library is one versioned unit, and every
// section's edit goes into one draft of it. These functions say what a draft's operations change, in
// the page's words, and turn a form's text into the messages the section services take. They read no
// DOM, so librarypage.tsx renders them and the tests call them directly.

import type { Assignment, KeySpec } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import type { BomMapping } from "@panyam/agni-client/gen/agni/v1/config/bom_pb";
import type { ApprovedPart } from "@panyam/agni-client/gen/agni/v1/ir/ir_pb";
import type { PackOperation } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import type { LibraryConfig } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { summaryOf } from "./pack.js";
import { lines, type OpRow } from "./packedit.js";

export { commaList, lines, marked, type RowMark } from "./packedit.js";

// Section is one page of a library. overview leads, and draft lists the draft's operations.
export type Section = "overview" | "bom-mapping" | "assignments" | "keys" | "approved-parts" | "draft";

export const SECTIONS: { id: Section; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "bom-mapping", label: "BOM mapping" },
  { id: "assignments", label: "Assignments" },
  { id: "keys", label: "Keys" },
  { id: "approved-parts", label: "Approved parts" },
  { id: "draft", label: "Draft" },
];

// sectionOf reads a library page's section from the path after its id, "" or "keys", and answers
// overview for one it does not know.
export function sectionOf(rest: string): Section {
  return SECTIONS.find((s) => s.id === rest)?.id ?? "overview";
}

// opRow says what one operation does. A put of an entry base already holds changes it, and one base
// lacks adds it. Without base, a put reads as changed.
export function opRow(op: PackOperation, base?: LibraryConfig): OpRow & { section: Section } {
  switch (op.op.case) {
    case "putAssignment": {
      const name = op.op.value.name;
      const had = !base || (base.lexicon?.assign ?? []).some((a) => a.name === name);
      return { section: "assignments", verb: had ? "changed" : "added", what: `${name}: ${summaryOf(op.op.value)}` };
    }
    case "removeAssignment":
      return { section: "assignments", verb: "removed", what: op.op.value };
    case "putKey": {
      const had = !base || op.op.value.name in (base.lexicon?.keys ?? {});
      return { section: "keys", verb: had ? "changed" : "added", what: `${op.op.value.name}: ${op.op.value.spec ? keySummary(op.op.value.spec) : ""}` };
    }
    case "removeKey":
      return { section: "keys", verb: "removed", what: op.op.value };
    case "putBomMapping":
      return { section: "bom-mapping", verb: "changed", what: bomSummary(op.op.value) || "maps no BOM" };
    case "putApprovedPart": {
      const ap = op.op.value;
      // A part's id is its part number unless someone named one, so a put of a part base approves
      // under either changes it (agni issue 2645).
      const had = !base || (base.approvedParts ?? []).some((b) => (ap.id && b.id === ap.id) || b.partNumber === ap.partNumber);
      return { section: "approved-parts", verb: had ? "changed" : "added", what: `${ap.partNumber}: ${sourcesSummary(ap)}` };
    }
    case "removeApprovedPart":
      return { section: "approved-parts", verb: "removed", what: partOfID(op.op.value) };
    default:
      return { section: "overview", verb: "changed", what: op.op.case ?? "an operation" };
  }
}

// changesBySection counts a draft's operations per section.
export function changesBySection(ops: PackOperation[]): Map<Section, number> {
  const out = new Map<Section, number>();
  for (const op of ops) {
    const s = opRow(op).section;
    out.set(s, (out.get(s) ?? 0) + 1);
  }
  return out;
}

// sourcesSummary lists an approved part's sources, "GRM155R61H104KE14D (Murata), CL05B104KB5NNNC (Samsung)".
export function sourcesSummary(ap: ApprovedPart): string {
  return ap.sources.map((s) => (s.manufacturer ? `${s.mpn} (${s.manufacturer})` : s.mpn)).join(", ") || "no source";
}

// partOfID reads an approved part's id back as the part number it escapes, "SST26VF064B-104I%2FSM"
// as SST26VF064B-104I/SM. An id someone chose reads as itself.
export function partOfID(id: string): string {
  try {
    return decodeURIComponent(id);
  } catch {
    return id;
  }
}

// BOM_FIELDS are a BOM mapping's columns in the order the page shows them, each with what it reads.
export const BOM_FIELDS: { field: "refDesColumn" | "mpnColumn" | "manufacturerColumn" | "quantityColumn" | "partNumberColumn"; reads: string }[] = [
  { field: "refDesColumn", reads: "Designators" },
  { field: "mpnColumn", reads: "MPN" },
  { field: "manufacturerColumn", reads: "Manufacturer" },
  { field: "quantityColumn", reads: "Quantity" },
  { field: "partNumberColumn", reads: "Team part number" },
];

// bomSummary says which columns a mapping reads, "Designators from Ref, MPN from MPN".
export function bomSummary(m: BomMapping): string {
  return BOM_FIELDS.filter((f) => m[f.field])
    .map((f) => `${f.reads} from ${m[f.field]}`)
    .join(", ");
}

// mappedColumns counts the columns a mapping reads.
export function mappedColumns(m: BomMapping | undefined): number {
  return m ? BOM_FIELDS.filter((f) => m[f.field]).length : 0;
}

// keySummary says a key's type and what it allows, "enum (rail, ground)" or "voltage, tolerance 0.05".
export function keySummary(k: KeySpec): string {
  const parts = [k.type || "string"];
  if (k.values.length) parts[0] += ` (${k.values.join(", ")})`;
  if (k.tolerance !== undefined) parts.push(`tolerance ${k.tolerance}`);
  return parts.join(", ");
}

// setBy names the assignments that set key, as the keys table's Set by column shows it.
export function setBy(key: string, assignments: Assignment[]): string[] {
  return assignments.filter((a) => key in a.sets).map((a) => a.name);
}

// Overview is one row of the library's overview: a section, what it holds, and whether it has a page
// that edits it yet.
export interface OverviewRow {
  section: string;
  page?: Section;
  holds: string;
  changes: number;
}

// overviewRows describes each section of cfg, counting the draft's changes to each.
export function overviewRows(cfg: LibraryConfig | undefined, ops: PackOperation[]): OverviewRow[] {
  const changes = changesBySection(ops);
  const n = (count: number, one: string, many: string) => (count === 0 ? "none" : count === 1 ? `1 ${one}` : `${count} ${many}`);
  const cols = mappedColumns(cfg?.bom);
  const parts = cfg?.approvedParts ?? [];
  return [
    { section: "BOM mapping", page: "bom-mapping", holds: cols ? n(cols, "column mapped", "columns mapped") : "maps no BOM", changes: changes.get("bom-mapping") ?? 0 },
    { section: "Assignments", page: "assignments", holds: n(cfg?.lexicon?.assign.length ?? 0, "assignment", "assignments"), changes: changes.get("assignments") ?? 0 },
    { section: "Keys", page: "keys", holds: n(Object.keys(cfg?.lexicon?.keys ?? {}).length, "key", "keys"), changes: changes.get("keys") ?? 0 },
    { section: "Approved parts", page: "approved-parts", holds: n(parts.length, "part", "parts"), changes: changes.get("approved-parts") ?? 0 },
    { section: "Symbol paths", holds: n(cfg?.symbolPathUris.length ?? 0, "path", "paths"), changes: 0 },
    { section: "Datalog modules", holds: n((cfg?.libraryUris.length ?? 0) + (cfg?.libraryModules.length ?? 0), "module", "modules"), changes: 0 },
  ];
}

// parseSets reads one key=value per line into a map. A line with no "=" is an error naming it.
export function parseSets(text: string): { sets: Record<string, string>; error: string } {
  const sets: Record<string, string> = {};
  for (const l of lines(text)) {
    const i = l.indexOf("=");
    if (i <= 0) return { sets, error: `"${l}" is not key=value` };
    sets[l.slice(0, i).trim()] = l.slice(i + 1).trim();
  }
  return { sets, error: "" };
}

// setsText writes a map as parseSets reads it, one key=value per line in key order.
export function setsText(sets: Record<string, string>): string {
  return Object.keys(sets)
    .sort()
    .map((k) => `${k}=${sets[k]}`)
    .join("\n");
}

// parseTolerance reads a tolerance field: empty is none, and anything else must be a number at least
// 0 and below 1.
export function parseTolerance(text: string): { tolerance?: number; error: string } {
  if (text.trim() === "") return { error: "" };
  const t = Number(text);
  if (!Number.isFinite(t) || t < 0 || t >= 1) return { error: "Tolerance is a fraction of the value, at least 0 and below 1." };
  return { tolerance: t, error: "" };
}
