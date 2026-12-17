// The store's pages beyond the design list (agni issue 1697): which page a URL addresses, how the
// design list filters, how a report reads as current or stale, and how a library or a rule set goes
// up from a dropped project folder. The panels in librarypanels.tsx and storepanels.tsx render these.
import type { Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import type { Report } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import type { SnapshotFile } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { uriMount, uriPath } from "@agni/web-shared/uri.js";
import { emptyLocation, locationToUrl } from "./router.js";
import { manifestOf, missingHashes, stripCommonFolder, uploadMissing, type Picked, type UploadsClient } from "./libraryupload.js";
import type { Kept, KeptKind } from "./keptkinds.js";

// StoreRoute is the page a URL under /designs/, /projects/, /libraries/ or /rulesets/ addresses.
export type StoreRoute =
  | { kind: "designs" }
  | { kind: "design"; id: string }
  | { kind: "projects" }
  | { kind: "project"; id: string }
  | { kind: "libraries" }
  | { kind: "library"; id: string; section: string }
  | { kind: "rulesets" }
  | { kind: "ruleset"; id: string; section: string }
  | { kind: "lexicons" }
  | { kind: "lexicon"; id: string; section: string }
  | { kind: "bomMappings" }
  | { kind: "bomMapping"; id: string; section: string }
  | { kind: "partLists" }
  | { kind: "partList"; id: string; section: string }
  | { kind: "symbolPacks" }
  | { kind: "symbolPack"; id: string; section: string }
  | { kind: "modules" }
  | { kind: "module"; id: string; section: string }
  | { kind: "series"; id: string };

// PROJECTS_PREFIX, LIBRARIES_PREFIX and RULESETS_PREFIX mirror projectsPrefix, librariesPrefix and
// ruleSetsPrefix in cmd/agni/webpage.go.
export const PROJECTS_PREFIX = "/projects/";
export const LIBRARIES_PREFIX = "/libraries/";
export const RULESETS_PREFIX = "/rulesets/";
// LEXICONS_PREFIX, BOM_MAPPINGS_PREFIX and PART_LISTS_PREFIX mirror the prefixes of the same names
// in cmd/agni/webpage.go. Each is its resources' name, so a page's path is its resource's (agni issue
// 2677).
export const LEXICONS_PREFIX = "/lexicons/";
export const BOM_MAPPINGS_PREFIX = "/bomMappings/";
export const PART_LISTS_PREFIX = "/partLists/";
// SYMBOL_PACKS_PREFIX and MODULES_PREFIX mirror the prefixes of the same names in
// cmd/agni/webpage.go (agni issue 2683).
export const SYMBOL_PACKS_PREFIX = "/symbolPacks/";
export const MODULES_PREFIX = "/modules/";
// SERIES_PREFIX mirrors seriesPrefix in cmd/agni/webpage.go. A series has a page of its own and no
// list, since a project's page lists its series (agni issue 2442).
export const SERIES_PREFIX = "/series/";
const DESIGNS = "/designs/";

// storeRoute reads a pathname. A path under none of the prefixes is the design list, and /series/
// alone is the projects' list, which leads to each project's series.
export function storeRoute(pathname: string): StoreRoute {
  if (pathname.startsWith(SERIES_PREFIX)) {
    const id = pathname.slice(SERIES_PREFIX.length).replace(/\/+$/, "");
    return id === "" ? { kind: "projects" } : { kind: "series", id: decodeURIComponent(id) };
  }
  for (const [prefix, list, one] of [
    [DESIGNS, "designs", "design"],
    [PROJECTS_PREFIX, "projects", "project"],
    [LIBRARIES_PREFIX, "libraries", "library"],
    [RULESETS_PREFIX, "rulesets", "ruleset"],
    [LEXICONS_PREFIX, "lexicons", "lexicon"],
    [BOM_MAPPINGS_PREFIX, "bomMappings", "bomMapping"],
    [PART_LISTS_PREFIX, "partLists", "partList"],
    [SYMBOL_PACKS_PREFIX, "symbolPacks", "symbolPack"],
    [MODULES_PREFIX, "modules", "module"],
  ] as const) {
    if (!pathname.startsWith(prefix)) continue;
    const rest = pathname.slice(prefix.length).replace(/\/+$/, "");
    if (rest === "") return { kind: list };
    // A library's and a rule set's page has a page per section, /libraries/<id>/<section> (agni
    // issues 2646, 2647).
    if (one !== "design" && one !== "project") {
      const [id, ...section] = rest.split("/");
      return { kind: one, id: decodeURIComponent(id), section: section.join("/") };
    }
    return { kind: one, id: decodeURIComponent(rest) };
  }
  return { kind: "designs" };
}

// projectUrl is one project's page, and keptUrl one library's or rule set's.
export function projectUrl(id: string): string {
  return PROJECTS_PREFIX + encodeURIComponent(id);
}

export function keptUrl(k: KeptKind, id: string): string {
  return k.page + encodeURIComponent(id);
}

// keptSectionUrl is one section of a library's or a rule set's page, the overview for "overview".
export function keptSectionUrl(k: KeptKind, id: string, section: string): string {
  return k.page + encodeURIComponent(id) + (section && section !== "overview" ? `/${section}` : "");
}

// librarySectionUrl is one section of a library's page.
export function librarySectionUrl(id: string, section: string): string {
  return LIBRARIES_PREFIX + encodeURIComponent(id) + (section && section !== "overview" ? `/${section}` : "");
}

// keptPageOf is the page of a library or a rule set by its resource name.
export function keptPageOf(name: string): string {
  const base = name.split("@")[0];
  const kind = base.slice(0, base.indexOf("/") + 1) || "rulesets/";
  return `/${kind}${encodeURIComponent(lastSegment(base))}`;
}

// ConfigRow is one reference a design reads or is checked under, and where it comes from.
export interface ConfigRow {
  kind: string;
  ref: string;
  from: "design" | "project";
}

interface Configs {
  readConfig?: { lexicon: string; bomMapping: string; partList: string; symbolPacks: string[] };
  checkConfig?: { ruleSets: string[]; modules: string[] };
}

// resolvedConfig lists what a design reads and is checked under by kind, each field from the design
// when it sets it, else from its project, as the server resolves a read (agni issue 2678). A
// repeated field comes whole from one place.
export function resolvedConfig(design: Configs, project?: Configs): ConfigRow[] {
  const out: ConfigRow[] = [];
  const one = (kind: string, own: string | undefined, theirs: string | undefined) => {
    if (own) out.push({ kind, ref: own, from: "design" });
    else if (theirs) out.push({ kind, ref: theirs, from: "project" });
  };
  const many = (kind: string, own: string[] | undefined, theirs: string[] | undefined) => {
    const from = own?.length ? "design" : "project";
    for (const ref of (own?.length ? own : theirs) ?? []) out.push({ kind, ref, from });
  };
  one("Lexicon", design.readConfig?.lexicon, project?.readConfig?.lexicon);
  one("BOM mapping", design.readConfig?.bomMapping, project?.readConfig?.bomMapping);
  one("Part list", design.readConfig?.partList, project?.readConfig?.partList);
  many("Symbol pack", design.readConfig?.symbolPacks, project?.readConfig?.symbolPacks);
  many("Rule set", design.checkConfig?.ruleSets, project?.checkConfig?.ruleSets);
  many("Module", design.checkConfig?.modules, project?.checkConfig?.modules);
  return out;
}

// seriesUrl is one series' page.
export function seriesUrl(id: string): string {
  return SERIES_PREFIX + encodeURIComponent(id);
}

// lastSegment is the id at the end of a resource name, "rulesets/jetson" giving "jetson".
export function lastSegment(name: string): string {
  return name.slice(name.lastIndexOf("/") + 1);
}

// KEPT_HERE is the design list's filter value for the designs this server stores.
export const KEPT_HERE = "";

// whereOf is where a design is kept: KEPT_HERE for a stored one, or the mount its folder is in.
export function whereOf(d: Design): string {
  if (!d.readOnly) return KEPT_HERE;
  return uriMount(d.uri || d.entryUri);
}

// wheres lists the mounts the designs come from, sorted, for the list's filter.
export function wheres(designs: Design[]): string[] {
  return [...new Set(designs.filter((d) => d.readOnly).map(whereOf))].sort();
}

// DesignFilter narrows the design list. text matches the id, title or series, ignoring case. where
// is KEPT_HERE, a mount's name, or undefined for every design.
export interface DesignFilter {
  text: string;
  where?: string;
}

// filterDesigns keeps the designs f matches, in the order given.
export function filterDesigns(designs: Design[], f: DesignFilter): Design[] {
  const needle = f.text.trim().toLowerCase();
  return designs.filter((d) => {
    if (f.where !== undefined && whereOf(d) !== f.where) return false;
    if (!needle) return true;
    return [d.name.replace(/^designs\//, ""), d.title, d.series].some((s) => s.toLowerCase().includes(needle));
  });
}

// reportState says whether a report ran on the design, its libraries and its rule sets as they are
// now.
export function reportState(r: Report): string {
  const said: string[] = [];
  if (r.designChanged) said.push("run on earlier design files");
  for (const p of [...r.librariesChanged, ...r.ruleSetsChanged]) said.push(`${p} changed since`);
  return said.length ? said.join("; ") : "current";
}

// diffUrl opens the viewer on a, compared against b, or "" when either has no file a reader opens.
// It names both designs, so the viewer reads each by name, with its project and the parts the server
// prepared. A serving replica refuses a design read by its files alone (agni issue 2566).
export function diffUrl(a: Design, b: Design): string {
  if (!a.entryUri || !b.entryUri) return "";
  return `${designViewUrl(a.name, [])}?${new URLSearchParams({ against: b.name }).toString()}`;
}

// designViewUrl opens the viewer on a stored design read by name and checked under rule sets, in
// order (agni issues 1697, 2451). The server redirects it to the design's current entry.
export function designViewUrl(design: string, ruleSets: string[]): string {
  const q = new URLSearchParams();
  for (const k of ruleSets) q.append("ruleset", lastSegment(k));
  const qs = q.toString();
  return `${DESIGNS}${encodeURIComponent(design.replace(/^designs\//, ""))}/view${qs ? `?${qs}` : ""}`;
}

// ReportFinding is the part of a report's finding a link reads.
interface ReportFinding {
  rule: string;
  verdictIds: string[];
}

// findingUrl opens the viewer on the verdict a report's finding was projected from, checked under
// the report's rule sets, or "" for a finding of a rule that states no verdicts (agni issue 1753). The link
// names the rule, so the viewer runs that one rule to find the verdict.
export function findingUrl(design: string, ruleSets: string[], f: ReportFinding): string {
  const id = f.verdictIds[0];
  if (!id) return "";
  const q = new URLSearchParams();
  q.set("verdict", id);
  q.set("rule", f.rule);
  const base = designViewUrl(design, ruleSets);
  return `${base}${base.includes("?") ? "&" : "?"}${q.toString()}`;
}

// KeptImportClient is the part of a kind's calls the upload form calls.
export interface KeptImportClient {
  importFiles(req: { id: string; title: string; files: SnapshotFile[] }): Promise<Kept>;
}

// importRounds bounds how many times an import asks again. The server names project.yaml's contents,
// then the files it names, so two rounds of uploads and a third call are the most one needs.
const importRounds = 4;

// importKept keeps the library or rule set a dropped project folder makes. The server reads its
// project.yaml and asks only for the files that kind holds, so a folder's designs are never sent.
export async function importKept(c: KeptImportClient, uploads: UploadsClient, req: { id: string; title: string }, files: Picked): Promise<Kept> {
  const m = await manifestOf(stripCommonFolder(files));
  if (m.files.length === 0) throw new Error("nothing to send: every file picked is hidden");
  const sent = new Set<string>();
  for (let i = 0; ; i++) {
    try {
      return await c.importFiles({ ...req, files: m.files });
    } catch (err) {
      const missing = missingHashes(err).filter((h) => !sent.has(h));
      if (missing.length === 0 || i + 1 >= importRounds) throw err;
      await uploadMissing(uploads, m, missing);
      for (const h of missing) sent.add(h);
    }
  }
}

// keptSourceWords says where a linked library or rule set was read from, as `agni rulesets get`
// prints it: "rules@main at 3f2a9c1b04de, followed". An uploaded one has none, and gives "".
export function keptSourceWords(p: Kept): string {
  const s = p.source;
  if (!s?.readHash) return "";
  let out = s.mount + (s.path ? `/${s.path}` : "") + (s.ref ? `@${s.ref}` : "");
  if (s.version && s.version !== s.ref) out += ` at ${s.version.slice(0, 12)}`;
  return out + (s.follow ? ", followed" : ", pinned");
}

// KeptLinkClient is the part of a kind's calls the link form calls.
export interface KeptLinkClient {
  link(req: { id: string; title: string; source: { mount: string; path: string; ref: string } }): Promise<Kept>;
}

// linkKept points a library or a rule set at a project folder in a mount at a ref (agni issue 1801).
// An empty id takes project.yaml's name, an empty path is the mount's root, and an empty ref follows
// the mount's branch.
export function linkKept(c: KeptLinkClient, req: { id: string; mount: string; path: string; ref: string }): Promise<Kept> {
  const path = req.path.trim().replace(/^\/+|\/+$/g, "");
  return c.link({ id: req.id.trim(), title: "", source: { mount: req.mount, path, ref: req.ref.trim() } });
}
