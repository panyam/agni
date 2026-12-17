// What a read config kind's page and a rule set's page share, with no DOM (agni issues 2646, 2647): how a
// draft's operation reads, how a table marks what the draft changes, and the forms' list fields.
// libraryedit.ts and rulesetedit.ts build on it, and packpage.tsx renders it.

// OpRow is one draft operation as the draft page lists it.
export interface OpRow {
  section: string;
  verb: "added" | "removed" | "changed";
  what: string;
}

// RowMark says how the draft changes one entry against the pack as it is.
export type RowMark = "" | "added in draft" | "changed in draft" | "removed in draft";

// marked pairs each entry the draft leaves with how it differs from the pack's, and lists the ones
// the draft removes at the end, so the table shows all three.
export function marked<T>(base: Map<string, T>, draft: { name: string; value: T }[], same: (a: T, b: T) => boolean): { name: string; value: T; mark: RowMark }[] {
  const out: { name: string; value: T; mark: RowMark }[] = draft.map((d) => {
    const b = base.get(d.name);
    return { ...d, mark: b === undefined ? "added in draft" : same(b, d.value) ? "" : "changed in draft" };
  });
  const kept = new Set(draft.map((d) => d.name));
  for (const [name, value] of base) {
    if (!kept.has(name)) out.push({ name, value, mark: "removed in draft" });
  }
  return out;
}

// lines splits a textarea into its non-empty lines, trimmed.
export function lines(text: string): string[] {
  return text
    .split("\n")
    .map((l) => l.trim())
    .filter(Boolean);
}

// commaList splits "a, b" into its non-empty items, trimmed.
export function commaList(text: string): string[] {
  return text
    .split(",")
    .map((l) => l.trim())
    .filter(Boolean);
}

// linkedWhy says why a linked pack's edit buttons are off.
export function linkedWhy(source: string): string {
  return `Linked to ${source}. Change the repo and Sync, or Unlink to edit here.`;
}
