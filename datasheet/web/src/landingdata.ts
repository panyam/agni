// What the landing page reads, and how its search merges it (agni issue 2578). Four sources each name
// parts: the pushed datasheets, the corpus listing, the published specs and the drafts. The page
// reads each once, then searches all four in the browser, so a part on no board is found too. A
// source this server lacks answers nothing, and the page says which one.
import { Code, ConnectError } from "@connectrpc/connect";
import { timestampDate, type Timestamp } from "@bufbuild/protobuf/wkt";
import { dsToUrl, pushedToUrl, resolveToUrl } from "@agni/web-shared/dsrouter.js";
import { uriMount, uriPath } from "@agni/web-shared/uri.js";

// StoredDs is a pushed datasheet, as DatasheetStoreService answers it.
export interface StoredDs {
  name: string;
  title: string;
  maker: string;
  pageCount: number;
  covers: string[];
  variants: string[];
  sourceUrl: string;
  pdfStored: boolean;
  pagesPresent: number;
}

// ListedDs is one row of the corpus listing, which names a document by the parts it covers.
export interface ListedDs {
  pdf: string;
  document: string;
  title: string;
  vendor: string;
  kind: string;
  covers: string[];
  variants: string[];
  sourceUrl: string;
}

// SpecRow is the part of a published PartSpec the page reads.
export interface SpecRow {
  mpn: string;
  manufacturer: string;
}

// DraftRow is the part of a draft the page reads.
export interface DraftRow {
  mpn: string;
  documentUris: string[];
  updatedBy: string;
  updateTime?: Timestamp;
  spec?: { manufacturer: string };
}

// CatalogClients are the four calls the page reads its sources with. Each is a Connect client's
// method, and a test passes plain objects.
export interface CatalogClients {
  store: { listDatasheets(req: { pageSize: number; pageToken: string }): Promise<{ datasheets: StoredDs[]; nextPageToken: string }> };
  listing: { listDatasheets(req: { variant: string }): Promise<{ datasheets: ListedDs[] }> };
  specs: { listPartSpecs(req: { pageSize: number; pageToken: string }): Promise<{ specs: SpecRow[]; nextPageToken: string }> };
  drafts: { listDrafts(req: { documentUri: string }): Promise<{ drafts: DraftRow[] }> };
}

// Catalog is every source's rows, and a note for each source the page could not read.
export interface Catalog {
  datasheets: StoredDs[];
  listed: ListedDs[];
  specs: SpecRow[];
  drafts: DraftRow[];
  notes: string[];
}

// PAGE_SIZE and MAX_PAGES bound how much of a paged source the page reads.
const PAGE_SIZE = 200;
const MAX_PAGES = 25;

// absent says whether an error means the server has no such source, rather than a failure.
function absent(e: unknown): boolean {
  return e instanceof ConnectError && [Code.Unimplemented, Code.NotFound, Code.FailedPrecondition, Code.Unavailable].includes(e.code);
}

// settle reads one source. A source the server lacks reads as no rows with a note, and so does a
// failure, so one source never hides the other three.
async function settle<T>(what: string, read: () => Promise<T[]>, notes: string[]): Promise<T[]> {
  try {
    return await read();
  } catch (e) {
    if (absent(e)) notes.push(`This server keeps no ${what}.`);
    else {
      console.error(`reading the ${what} failed`, e);
      notes.push(`Reading the ${what} failed (see console).`);
    }
    return [];
  }
}

// paged reads every page of a paged list, up to MAX_PAGES.
async function paged<T>(call: (token: string) => Promise<{ rows: T[]; next: string }>): Promise<T[]> {
  const out: T[] = [];
  let token = "";
  for (let i = 0; i < MAX_PAGES; i++) {
    const r = await call(token);
    out.push(...r.rows);
    if (!r.next) break;
    token = r.next;
  }
  return out;
}

// loadCatalog reads the four sources at once.
export async function loadCatalog(c: CatalogClients): Promise<Catalog> {
  const notes: string[] = [];
  const [datasheets, listed, specs, drafts] = await Promise.all([
    settle(
      "pushed datasheets",
      () => paged((pageToken) => c.store.listDatasheets({ pageSize: PAGE_SIZE, pageToken }).then((r) => ({ rows: r.datasheets, next: r.nextPageToken }))),
      notes,
    ),
    settle("corpus listing", () => c.listing.listDatasheets({ variant: "" }).then((r) => r.datasheets), notes),
    settle(
      "published specs",
      () => paged((pageToken) => c.specs.listPartSpecs({ pageSize: PAGE_SIZE, pageToken }).then((r) => ({ rows: r.specs, next: r.nextPageToken }))),
      notes,
    ),
    settle("drafts", () => c.drafts.listDrafts({ documentUri: "" }).then((r) => r.drafts), notes),
  ]);
  return { datasheets, listed, specs, drafts, notes };
}

// PartResult is one part the sources name, and what each says about it.
export interface PartResult {
  // mpn is the part number as a source spells it. A pushed datasheet that names no part is a result
  // of its own, with mpn empty.
  mpn: string;
  maker: string;
  published: boolean;
  draft?: DraftRow;
  pushed: StoredDs[];
  listed: ListedDs[];
}

// partKey compares part numbers as the listing does (param.MPNKey), ignoring case and spaces.
export function partKey(mpn: string): string {
  return mpn.trim().toUpperCase();
}

// partsOfDoc are the parts a document names. Its ordering codes come first, since a BOM carries
// one, and its printed designations stand in when it names none.
function partsOfDoc(d: { variants: string[]; covers: string[] }): string[] {
  return d.variants.length > 0 ? d.variants : d.covers;
}

// partsOf merges the catalog into one result per part.
export function partsOf(cat: Catalog): PartResult[] {
  const byKey = new Map<string, PartResult>();
  const orphans: PartResult[] = [];
  const at = (mpn: string, maker: string): PartResult => {
    const k = partKey(mpn);
    let r = byKey.get(k);
    if (!r) {
      r = { mpn: mpn.trim(), maker: "", published: false, pushed: [], listed: [] };
      byKey.set(k, r);
    }
    if (!r.maker && maker) r.maker = maker;
    return r;
  };
  for (const s of cat.specs) at(s.mpn, s.manufacturer).published = true;
  for (const d of cat.drafts) at(d.mpn, d.spec?.manufacturer ?? "").draft = d;
  for (const ds of cat.datasheets) {
    const parts = partsOfDoc(ds);
    if (parts.length === 0) orphans.push({ mpn: "", maker: ds.maker, published: false, pushed: [ds], listed: [] });
    for (const p of parts) at(p, ds.maker).pushed.push(ds);
  }
  for (const row of cat.listed) for (const p of partsOfDoc(row)) at(p, row.vendor).listed.push(row);
  return [...byKey.values(), ...orphans];
}

// matches says whether q finds r: in its part number, its maker, or a title or printed designation
// of one of its documents, ignoring case.
function matches(r: PartResult, q: string): boolean {
  const hay = [r.mpn, r.maker, ...r.pushed.flatMap((d) => [d.title, ...d.covers]), ...r.listed.flatMap((d) => [d.title, ...d.covers])];
  return hay.some((h) => h.toUpperCase().includes(q));
}

// searchParts answers the parts q finds, best first: an exact part number, then one starting with
// q, then the rest by part number. limit caps how many.
export function searchParts(parts: PartResult[], q: string, limit = 50): PartResult[] {
  const want = partKey(q);
  if (!want) return [];
  const rank = (r: PartResult): number => {
    const k = partKey(r.mpn);
    return k === want ? 0 : k.startsWith(want) ? 1 : 2;
  };
  return parts
    .filter((r) => matches(r, want))
    .sort((a, b) => rank(a) - rank(b) || label(a).localeCompare(label(b)))
    .slice(0, limit);
}

// label is how a result names itself: its part number, or its datasheet's title when it has none.
export function label(r: PartResult): string {
  return r.mpn || r.pushed[0]?.title || r.pushed[0]?.name || "";
}

// Badge is one fact about a result's state, in words.
export interface Badge {
  kind: "published" | "draft" | "datasheet" | "none";
  text: string;
}

// whenText renders a timestamp as a date, or "" when there is none.
export function whenText(t?: Timestamp): string {
  return t ? timestampDate(t).toISOString().slice(0, 10) : "";
}

// draftText says who saved a draft last and when, as far as the draft records it.
export function draftText(d: DraftRow): string {
  const by = d.updatedBy ? ` by ${d.updatedBy}` : "";
  const when = whenText(d.updateTime);
  return `Draft${by}${when ? `, ${when}` : ""}`;
}

// badges are a result's states: its published spec, its draft, and its datasheet, or that it has no
// datasheet.
export function badges(r: PartResult): Badge[] {
  const out: Badge[] = [];
  if (r.published) out.push({ kind: "published", text: "Published spec" });
  if (r.draft) out.push({ kind: "draft", text: draftText(r.draft) });
  const spec = r.published || r.draft ? "" : ", no spec yet";
  if (r.pushed.length > 0) out.push({ kind: "datasheet", text: `Datasheet pushed${spec}` });
  else if (r.listed.length > 0) out.push({ kind: "datasheet", text: `Datasheet listed${spec}` });
  else out.push({ kind: "none", text: "No datasheet" });
  return out;
}

// mountedDoc is a listed document's place in a mount, or null when this server does not mount it.
function mountedDoc(row: ListedDs): { mount: string; path: string } | null {
  const mount = uriMount(row.document);
  const path = uriPath(row.document);
  return mount && path ? { mount, path } : null;
}

// openTarget is where a result opens: its pushed datasheet's page, else its listed document, else
// the part's resolve page, which asks the listing again and offers the tree.
export function openTarget(r: PartResult): string {
  if (r.pushed.length > 0) return pushedToUrl(r.pushed[0].name);
  for (const row of r.listed) {
    const at = mountedDoc(row);
    if (at) return dsToUrl(at);
  }
  return resolveToUrl({ mpn: r.mpn, symbol: "" });
}

// draftTarget is where a draft opens: the first datasheet it cites, else its part's resolve page.
export function draftTarget(d: DraftRow): string {
  for (const u of d.documentUris) {
    const mount = uriMount(u);
    const path = uriPath(u);
    if (mount && path) return dsToUrl({ mount, path });
  }
  return resolveToUrl({ mpn: d.mpn, symbol: "" });
}
