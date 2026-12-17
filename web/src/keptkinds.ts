// The kinds of record a server keeps, and the store's pages show. A library says how to read a design
// and a rule set what to check it for (agni issue 2451), and both come from a project folder. A
// lexicon, a BOM mapping and a part list are each one section of how a design reads, kept on their own
// and edited only here (agni issue 2677). A symbol pack and a module are kept the same way, and a
// design names them in its read config and its check config (agni issue 2683). The pages for every
// kind are one set of panels, and a KeptKind says which kind a page shows: its names, its sections
// and its calls.
import type { ArtifactSource } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import type { Library } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import type { Lexicon } from "@panyam/agni-client/gen/agni/v1/webapi/lexicon_pb";
import type { BomMapping } from "@panyam/agni-client/gen/agni/v1/webapi/bom_mappings_pb";
import type { SymbolPack } from "@panyam/agni-client/gen/agni/v1/webapi/symbol_packs_pb";
import type { Module } from "@panyam/agni-client/gen/agni/v1/webapi/modules_pb";
import type { RuleSet } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import type { SnapshotFile } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import type { Timestamp } from "@bufbuild/protobuf/wkt";
import { bomMappingClient, lexiconClient, libraryClient, moduleClient, partListClient, ruleSetClient, symbolPackClient } from "./api.js";

// Kept is what every kind shares, all the panels read beyond their sections. A kind kept from a
// project folder has files and may have a source, and the others have neither.
export interface Kept {
  name: string;
  title: string;
  files?: SnapshotFile[];
  hash: string;
  updateTime?: Timestamp;
  source?: ArtifactSource;
}

// KeptCalls are one kind's RPCs, each answering with the record as Kept. A kind kept from a project
// folder has importFiles, link, unlink and sync, and the pages leave out the controls for a kind
// without them.
export interface KeptCalls {
  list(pageToken: string): Promise<{ items: Kept[]; next: string }>;
  get(name: string): Promise<Kept>;
  importFiles?(req: { id: string; title: string; files: SnapshotFile[] }): Promise<Kept>;
  link?(req: { id: string; title: string; source: { mount: string; path: string; ref: string } }): Promise<Kept>;
  unlink?(name: string): Promise<Kept>;
  sync?(name: string): Promise<{ kept?: Kept; changed: boolean; toVersion: string }>;
  remove(name: string): Promise<void>;
}

// StoreSpace is one of the store's URL spaces, the list page of a kind, "/lexicons/".
export type StoreSpace = "designs" | "projects" | "libraries" | "rulesets" | "lexicons" | "bomMappings" | "partLists" | "symbolPacks" | "modules";

// KeptKind is one kind as the pages show it.
export interface KeptKind {
  // list and one are the route kinds of its list page and of one record's page.
  list: Exclude<StoreSpace, "designs" | "projects">;
  one: "library" | "ruleset" | "lexicon" | "bomMapping" | "partList" | "symbolPack" | "module";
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

export const LEXICONS: KeptKind = {
  list: "lexicons",
  one: "lexicon",
  prefix: "lexicons/",
  page: "/lexicons/",
  noun: "lexicon",
  nouns: "lexicons",
  tagline: "A lexicon says what a design's names mean: which nets are rails or grounds, and the assignments that stamp properties on nets. A project or a design names the lexicon it reads under.",
  sections: (k) => {
    const l = (k as Lexicon).lexicon;
    return [
      { label: "Assignments", value: String(l?.assign.length ?? 0) },
      { label: "Keys", value: String(Object.keys(l?.keys ?? {}).length) },
    ];
  },
  calls: () => {
    const c = lexiconClient();
    return {
      list: async (pageToken) => {
        const r = await c.listLexicons({ pageToken });
        return { items: r.lexicons, next: r.nextPageToken };
      },
      get: (name) => c.getLexicon({ name }),
      remove: async (name) => {
        await c.deleteLexicon({ name });
      },
    };
  },
};

export const BOM_MAPPINGS: KeptKind = {
  list: "bomMappings",
  one: "bomMapping",
  prefix: "bomMappings/",
  page: "/bomMappings/",
  noun: "BOM mapping",
  nouns: "BOM mappings",
  tagline: "A BOM mapping says which of a BOM's columns hold the reference designator, the maker part number, the maker and the quantity. A project or a design names the mapping its BOM reads under.",
  sections: (k) => {
    const m = (k as BomMapping).mapping;
    return m?.mpnColumn ? [{ label: "Part number column", value: m.mpnColumn }] : [];
  },
  calls: () => {
    const c = bomMappingClient();
    return {
      list: async (pageToken) => {
        const r = await c.listBomMappings({ pageToken });
        return { items: r.bomMappings, next: r.nextPageToken };
      },
      get: (name) => c.getBomMapping({ name }),
      remove: async (name) => {
        await c.deleteBomMapping({ name });
      },
    };
  },
};

export const PART_LISTS: KeptKind = {
  list: "partLists",
  one: "partList",
  prefix: "partLists/",
  page: "/partLists/",
  noun: "part list",
  nouns: "part lists",
  tagline: "A part list holds the parts a team approves, each with every maker part it may be built with. A project or a design names the list a check judges its placements against.",
  sections: () => [],
  calls: () => {
    const c = partListClient();
    return {
      list: async (pageToken) => {
        const r = await c.listPartLists({ pageToken });
        return { items: r.partLists, next: r.nextPageToken };
      },
      get: (name) => c.getPartList({ name }),
      remove: async (name) => {
        await c.deletePartList({ name });
      },
    };
  },
};

export const SYMBOL_PACKS: KeptKind = {
  list: "symbolPacks",
  one: "symbolPack",
  prefix: "symbolPacks/",
  page: "/symbolPacks/",
  noun: "symbol pack",
  nouns: "symbol packs",
  tagline: "A symbol pack answers the symbol a schematic names, such as devices/res.sym, with its file. xschem and gEDA read each pin from it. A project or a design names the packs it reads under, and the first to answer a key wins.",
  sections: (k) => {
    const folder = (k as SymbolPack).config?.folder;
    return [{ label: "Source", value: folder || "its own files" }];
  },
  calls: () => {
    const c = symbolPackClient();
    return {
      list: async (pageToken) => {
        const r = await c.listSymbolPacks({ pageToken });
        return { items: r.symbolPacks, next: r.nextPageToken };
      },
      get: (name) => c.getSymbolPack({ name }),
      remove: async (name) => {
        await c.deleteSymbolPack({ name });
      },
    };
  },
};

export const MODULES: KeptKind = {
  list: "modules",
  one: "module",
  prefix: "modules/",
  page: "/modules/",
  noun: "module",
  nouns: "modules",
  tagline: "A module is a file of Datalog relations a check or a query calculates with. Its path names where its relations register, house for house.<relation>. A project or a design names the modules it is checked under.",
  sections: (k) => {
    const path = (k as Module).config?.path;
    return path ? [{ label: "Path", value: path }] : [];
  },
  calls: () => {
    const c = moduleClient();
    return {
      list: async (pageToken) => {
        const r = await c.listModules({ pageToken });
        return { items: r.modules, next: r.nextPageToken };
      },
      get: (name) => c.getModule({ name }),
      remove: async (name) => {
        await c.deleteModule({ name });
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
