// The rule set page's presenter (agni issue 2647). A rule set is one versioned unit, and every part's
// edit goes into one draft of it. These functions say what a draft's operations change, describe each
// part in a line, and list the parameters each assert template takes. They read no DOM, so
// rulesetpage.tsx renders them and the tests call them directly.

import type { Assert, EdgeClass, GroupKind } from "@panyam/agni-client/gen/agni/v1/config/packs_pb";
import type { PackOperation } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import type { RuleSetConfig } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import type { OpRow } from "./packedit.js";

// RuleSetSection is one page of a rule set. overview leads, and draft lists the draft's operations.
export type RuleSetSection = "overview" | "asserts" | "edge-classes" | "group-kinds" | "draft";

export const RULESET_SECTIONS: { id: RuleSetSection; label: string }[] = [
  { id: "overview", label: "Overview" },
  { id: "asserts", label: "Asserts" },
  { id: "edge-classes", label: "Edge classes" },
  { id: "group-kinds", label: "Group kinds" },
  { id: "draft", label: "Draft" },
];

// ruleSetSectionOf reads a rule set page's section from the path after its id, and answers overview
// for one it does not know.
export function ruleSetSectionOf(rest: string): RuleSetSection {
  return RULESET_SECTIONS.find((s) => s.id === rest)?.id ?? "overview";
}

// TemplateParam is a parameter an assert template reads beyond kind.
export type TemplateParam = "roles" | "host" | "high" | "low" | "clamp" | "to" | "count";

// TEMPLATES lists each shipped assert template with the parameters it reads beyond kind. It copies
// core/pack's Templates, and both test suites read core/pack/testdata/templates_twin.json so the two
// stay one list.
export const TEMPLATES: Record<string, TemplateParam[]> = {
  attached: ["to", "count"],
  "esd-protected": ["clamp"],
  "host-present": ["host"],
  "not-dangling": [],
  "pulled-up": ["roles"],
  "roles-present": ["roles"],
  terminated: ["high", "low"],
};

// PARAM_LABELS says what each parameter is, as the assert form labels it.
export const PARAM_LABELS: Record<TemplateParam, string> = {
  roles: "Roles",
  host: "Host role",
  high: "High role",
  low: "Low role",
  clamp: "Clamp reached through (edge class)",
  to: "Attached to (group kind)",
  count: "How many",
};

// assertSummary says what an assert checks, "pulled-up over i2c: roles scl, sda".
export function assertSummary(a: Assert): string {
  const p = a.params;
  const args: string[] = [];
  if (p?.roles.length) args.push(`roles ${p.roles.join(", ")}`);
  if (p?.host) args.push(`host ${p.host}`);
  if (p?.high || p?.low) args.push(`high ${p.high}, low ${p.low}`);
  if (p?.clamp) args.push(`clamp through ${p.clamp}`);
  if (p?.to) args.push(`${p.count} of ${p.to}`);
  return `${a.template} over ${p?.kind || "no kind"}${args.length ? `: ${args.join("; ")}` : ""}`;
}

// edgeClassSummary says what a path may cross, "parts of class tvs, through rails".
export function edgeClassSummary(e: EdgeClass): string {
  const parts: string[] = [];
  const f = e.part;
  if (f?.class.length) parts.push(`parts of class ${f.class.join(" or ")}`);
  if (f?.notClass.length) parts.push(`not ${f.notClass.join(" or ")}`);
  if (f?.maxConnectedPins) parts.push(`at most ${f.maxConnectedPins} pins`);
  for (const [k, v] of Object.entries(f?.properties ?? {}).sort()) parts.push(`${k}=${v}`);
  if (!parts.length) parts.push("any part");
  if (e.throughRails) parts.push("through rails");
  if (e.pairedPins) parts.push("between paired pins");
  const stops = Object.entries(e.stopAt).sort();
  if (stops.length) parts.push(`stops at ${stops.map(([k, v]) => `${k}=${v}`).join(", ")}`);
  return parts.join(", ");
}

// groupKindSummary says what makes a group and its roles, "key bus, role signal, roles scl, sda".
export function groupKindSummary(g: GroupKind): string {
  const parts = [`key ${g.key}`];
  if (g.role) parts.push(`role ${g.role}`);
  if (g.roles.length) parts.push(`roles ${g.roles.join(", ")}`);
  if (g.links?.attaches) parts.push(`attaches to ${g.links.attaches} through ${g.links.through}`);
  return parts.join(", ");
}

// ruleSetOpRow says what one operation of a rule set's draft does. A put of a part base already
// holds changes it, and one base lacks adds it. Without base, a put reads as changed.
export function ruleSetOpRow(op: PackOperation, base?: RuleSetConfig): OpRow & { section: RuleSetSection } {
  switch (op.op.case) {
    case "putEdgeClass": {
      const n = op.op.value.name;
      return { section: "edge-classes", verb: !base || n in base.edgeClasses ? "changed" : "added", what: `${n}: ${op.op.value.edgeClass ? edgeClassSummary(op.op.value.edgeClass) : ""}` };
    }
    case "removeEdgeClass":
      return { section: "edge-classes", verb: "removed", what: op.op.value };
    case "putGroupKind": {
      const n = op.op.value.name;
      return { section: "group-kinds", verb: !base || n in base.groupKinds ? "changed" : "added", what: `${n}: ${op.op.value.groupKind ? groupKindSummary(op.op.value.groupKind) : ""}` };
    }
    case "removeGroupKind":
      return { section: "group-kinds", verb: "removed", what: op.op.value };
    case "putAssert": {
      const n = op.op.value.name;
      return { section: "asserts", verb: !base || base.asserts.some((a) => a.name === n) ? "changed" : "added", what: `${n}: ${assertSummary(op.op.value)}` };
    }
    case "removeAssert":
      return { section: "asserts", verb: "removed", what: op.op.value };
    default:
      return { section: "overview", verb: "changed", what: op.op.case ?? "an operation" };
  }
}

// ruleSetChanges counts a rule set draft's operations per section.
export function ruleSetChanges(ops: PackOperation[]): Map<string, number> {
  const out = new Map<string, number>();
  for (const op of ops) {
    const s = ruleSetOpRow(op).section;
    out.set(s, (out.get(s) ?? 0) + 1);
  }
  return out;
}

// partRows describes the three kinds of part a rule set holds, with the draft's changes to each.
export function partRows(cfg: RuleSetConfig | undefined, ops: PackOperation[]): { section: string; page: RuleSetSection; holds: string; changes: number }[] {
  const changes = ruleSetChanges(ops);
  const n = (count: number, one: string, many: string) => (count === 0 ? "none" : count === 1 ? `1 ${one}` : `${count} ${many}`);
  return [
    { section: "Asserts", page: "asserts", holds: n(cfg?.asserts.length ?? 0, "assert", "asserts"), changes: changes.get("asserts") ?? 0 },
    { section: "Edge classes", page: "edge-classes", holds: n(Object.keys(cfg?.edgeClasses ?? {}).length, "edge class", "edge classes"), changes: changes.get("edge-classes") ?? 0 },
    { section: "Group kinds", page: "group-kinds", holds: n(Object.keys(cfg?.groupKinds ?? {}).length, "group kind", "group kinds"), changes: changes.get("group-kinds") ?? 0 },
  ];
}
