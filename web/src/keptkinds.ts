// The two kinds of record a server keeps from a project folder (agni issue 2451): a library, how to
// read a design, and a rule set, what to check it for. The store's pages for both are one set of
// panels, and a KeptKind says which kind a page shows: its names, its sections and its calls.
import type { ArtifactSource } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import type { Library } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import type { RuleSet } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import type { SnapshotFile } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import { libraryClient, ruleSetClient } from "./api.js";

// Kept is what a library and a rule set share, all the panels read beyond their sections.
export interface Kept {
  name: string;
  title: string;
  files: SnapshotFile[];
  hash: string;
  updateTime?: Timestamp;
  source?: ArtifactSource;
}

// KeptCalls are one kind's RPCs, each answering with the record as Kept.
export interface KeptCalls {
  list(pageToken: string): Promise<{ items: Kept[]; next: string }>;
  get(name: string): Promise<Kept>;
  importFiles(req: { id: string; title: string; files: SnapshotFile[] }): Promise<Kept>;
  link(req: { id: string; title: string; source: { mount: string; path: string; ref: string } }): Promise<Kept>;
  unlink(name: string): Promise<Kept>;
  sync(name: string): Promise<{ kept?: Kept; changed: boolean; toVersion: string }>;
  remove(name: string): Promise<void>;
}

// KeptKind is one kind as the pages show it.
export interface KeptKind {
  // list and one are the route kinds of its list page and of one record's page.
  list: "libraries" | "rulesets";
  one: "library" | "ruleset";
  // prefix starts a record's name, "libraries/", and page is its pages' URL space, "/libraries/".
  prefix: string;
  page: string;
  noun: string;
  nouns: string;
  // tagline says on the list page what the kind holds.
  tagline: string;
  calls(): KeptCalls;
  // sections are the record's config, one labelled row each, for its page.
  sections(k: Kept): { label: string; value: string }[];
}

function libraryRows(l: Library): { label: string; value: string }[] {
  const c = l.config;
  const rows: { label: string; value: string }[] = [];
  if (c?.lexicon) rows.push({ label: "Lexicon", value: `declared${c.lexicon.assign.length ? `, ${c.lexicon.assign.length} assignments` : ""}` });
  if (c?.bom) rows.push({ label: "BOM mapping", value: "declared" });
  if (c?.symbolPathUris.length) rows.push({ label: "Symbols", value: c.symbolPathUris.join(", ") });
  if (c?.libraryUris.length) rows.push({ label: "Part libraries", value: c.libraryUris.join(", ") });
  return rows;
}

function ruleSetRows(r: RuleSet): { label: string; value: string }[] {
  const c = r.config;
  const rows: { label: string; value: string }[] = [];
  if (c?.namingNamespace || c?.namingRules.length) {
    const n = c.namingRules.length;
    rows.push({ label: "Naming rules", value: `${c.namingNamespace} (${n === 1 ? "1 rule" : `${n} rules`})` });
  }
  if (c?.checklists.length) rows.push({ label: "Checklists", value: c.checklists.map((x) => x.name).join(", ") });
  if (c?.profileUris.length) rows.push({ label: "Profiles", value: c.profileUris.join(", ") });
  if (c?.paramUris.length) rows.push({ label: "Params", value: c.paramUris.join(", ") });
  if (c?.querySetUris.length) rows.push({ label: "Query sets", value: c.querySetUris.join(", ") });
  if (c?.ruleUris.length) rows.push({ label: "Rules", value: c.ruleUris.join(", ") });
  return rows;
}

export const LIBRARIES: KeptKind = {
  list: "libraries",
  one: "library",
  prefix: "libraries/",
  page: "/libraries/",
  noun: "library",
  nouns: "libraries",
  tagline: "A library says how to read a design: its symbols, part libraries, BOM mapping and naming lexicon. A design names the libraries it reads under, and its next revision keeps them.",
  sections: (k) => libraryRows(k as Library),
  calls: () => {
    const c = libraryClient();
    return {
      list: async (pageToken) => {
        const r = await c.listLibraries({ pageToken });
        return { items: r.libraries, next: r.nextPageToken };
      },
      get: (name) => c.getLibrary({ name }),
      importFiles: (req) => c.importLibraryFiles({ libraryId: req.id, title: req.title, files: req.files }),
      link: (req) => c.linkLibrary({ libraryId: req.id, title: req.title, source: req.source }),
      unlink: (name) => c.unlinkLibrary({ name }),
      sync: async (name) => {
        const r = await c.syncLibrary({ name });
        return { kept: r.library, changed: r.changed, toVersion: r.toVersion };
      },
      remove: async (name) => {
        await c.deleteLibrary({ name });
      },
    };
  },
};

export const RULE_SETS: KeptKind = {
  list: "rulesets",
  one: "ruleset",
  prefix: "rulesets/",
  page: "/rulesets/",
  noun: "rule set",
  nouns: "rule sets",
  tagline: "A rule set says what to check a design for: its naming rules, checklists, interface profiles, datasheet parameters and rules. A project names the rule sets its designs are checked under, and a check or a report names more.",
  sections: (k) => ruleSetRows(k as RuleSet),
  calls: () => {
    const c = ruleSetClient();
    return {
      list: async (pageToken) => {
        const r = await c.listRuleSets({ pageToken });
        return { items: r.ruleSets, next: r.nextPageToken };
      },
      get: (name) => c.getRuleSet({ name }),
      importFiles: (req) => c.importRuleSetFiles({ ruleSetId: req.id, title: req.title, files: req.files }),
      link: (req) => c.linkRuleSet({ ruleSetId: req.id, title: req.title, source: req.source }),
      unlink: (name) => c.unlinkRuleSet({ name }),
      sync: async (name) => {
        const r = await c.syncRuleSet({ name });
        return { kept: r.ruleSet, changed: r.changed, toVersion: r.toVersion };
      },
      remove: async (name) => {
        await c.deleteRuleSet({ name });
      },
    };
  },
};

// listKept pages through every record of kind k the server keeps.
export async function listKept(k: KeptKind): Promise<Kept[]> {
  const out: Kept[] = [];
  const calls = k.calls();
  let pageToken = "";
  for (let i = 0; i < 1000; i++) {
    const r = await calls.list(pageToken);
    out.push(...r.items);
    if (!r.next) break;
    pageToken = r.next;
  }
  return out;
}
