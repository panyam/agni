// A pushed datasheet's pages, read from its parts (agni issue 2577). The workbench lists the pages
// read so far once, then fetches each page's part as the person reaches it, with the pages either
// side fetched ahead. A page not read yet has no part, and shows with no regions. A page is one agni.v1.doc.Page's bytes, named by their SHA-256, and tsappkit's
// fetchBlob checks the bytes against the name and the size. A datasheet in a corpus's derived folder
// still loads whole through GetDocument.
import { create, fromBinary } from "@bufbuild/protobuf";
import { fetchBlob } from "@panyam/tsappkit";
import { PageSchema, type Document, type Page } from "./gen/agni/v1/doc/doc_pb.js";
import { DocumentCatalogSchema, type DocumentCatalog } from "./gen/agni/v1/dsapi/datasheets_pb.js";
import type { PartRef } from "./gen/agni/v1/webapi/design_view_pb.js";

// PARTS_BASE is where agnids serves the parts by hash.
export const PARTS_BASE = "/datasheets/parts";

// FetchPart reads one part's bytes by its ref.
export type FetchPart = (ref: PartRef) => Promise<ArrayBuffer>;

// fetchDatasheetPart is FetchPart over agnids' parts path, checking each part's hash and size.
export const fetchDatasheetPart: FetchPart = (ref) => fetchBlob(ref, { base: PARTS_BASE });

// StoreClient is the part of DatasheetStoreService opening a pushed datasheet needs.
export interface StoreClient {
  getDatasheet(req: { name: string }): Promise<{ pageCount: number; contentHash: string }>;
  listDatasheetPages(req: { parent: string }): Promise<{ pages: { number: number; part?: PartRef }[] }>;
}

// openPushedPages lists the pages of the pushed datasheet name read so far, and answers them to read.
export async function openPushedPages(name: string, client: StoreClient, fetchPart: FetchPart = fetchDatasheetPart): Promise<PartPages> {
  const [rec, list] = await Promise.all([client.getDatasheet({ name }), client.listDatasheetPages({ parent: name })]);
  const catalog = create(DocumentCatalogSchema, {
    contentHash: rec.contentHash,
    pageCount: rec.pageCount,
    pages: list.pages.filter((p) => p.part).map((p) => ({ number: p.number, part: p.part })),
  });
  return new PartPages(catalog, fetchPart);
}

// PartPages reads a catalog's pages on demand and keeps each it read.
export class PartPages {
  private loaded = new Map<number, Page>();
  private pending = new Map<number, Promise<Page>>();

  constructor(
    readonly catalog: DocumentCatalog,
    private fetchPart: FetchPart = fetchDatasheetPart,
  ) {}

  get pageCount(): number {
    return this.catalog.pageCount;
  }

  // present is how many pages have been read, of pageCount.
  get present(): number {
    return this.catalog.pages.length;
  }

  // spans are the document's pages in order, as runs read and runs not read yet.
  spans(): PageSpan[] {
    return pageSpans(
      this.catalog.pages.map((p) => p.number),
      this.pageCount,
    );
  }

  // page reads page n, once however often it is asked for. A number the catalog lacks answers
  // undefined.
  page(n: number): Promise<Page | undefined> {
    const done = this.loaded.get(n);
    if (done) return Promise.resolve(done);
    const ref = this.catalog.pages.find((p) => p.number === n)?.part;
    if (!ref) return Promise.resolve(undefined);
    let p = this.pending.get(n);
    if (!p) {
      p = this.fetchPart(ref).then((b) => {
        const pg = fromBinary(PageSchema, new Uint8Array(b));
        if (pg.number !== n) throw new Error(`the part of page ${n} holds page ${pg.number}`);
        this.loaded.set(n, pg);
        return pg;
      });
      p.finally(() => this.pending.delete(n)).catch(() => undefined);
      this.pending.set(n, p);
    }
    return p;
  }

  // around reads page n and then the pages either side, and puts each it read into doc's pages in
  // page order. It answers once page n is in doc, and true when doc changed. The neighbours land
  // later, and onMore hears when they do.
  async around(n: number, doc: Document, onMore?: () => void): Promise<boolean> {
    const pg = await this.page(n);
    const changed = pg ? insertPage(doc, pg) : false;
    const ahead = [n - 1, n + 1].filter((m) => m >= 1 && m <= this.pageCount && !this.loaded.has(m));
    if (ahead.length > 0) {
      Promise.all(ahead.map((m) => this.page(m)))
        .then((pages) => {
          const more = pages.map((p) => (p ? insertPage(doc, p) : false)).some(Boolean);
          if (more) onMore?.();
        })
        .catch((e) => console.warn("prefetching a page failed", e));
    }
    return changed;
  }

  // held is the page numbers read so far, in order.
  held(): number[] {
    return [...this.loaded.keys()].sort((a, b) => a - b);
  }
}

// insertPage puts pg into doc's pages in page order, and answers false when doc had it.
export function insertPage(doc: Document, pg: Page): boolean {
  if (doc.pages.some((p) => p.number === pg.number)) return false;
  const at = doc.pages.findIndex((p) => p.number > pg.number);
  if (at < 0) doc.pages.push(pg);
  else doc.pages.splice(at, 0, pg);
  return true;
}

// PageSpan is a run of pages from..to, all read or all not read yet.
export interface PageSpan {
  from: number;
  to: number;
  read: boolean;
}

// pageSpans splits pages 1..total into runs, in page order, by whether each is among read. Pushes of
// ranges can leave gaps, such as 1-20 and 30-50 with 21-29 not read yet, and a gap is a run of its
// own rather than hidden.
export function pageSpans(read: number[], total: number): PageSpan[] {
  const have = new Set(read);
  const out: PageSpan[] = [];
  for (let n = 1; n <= total; n++) {
    const r = have.has(n);
    const last = out[out.length - 1];
    if (last && last.read === r) last.to = n;
    else out.push({ from: n, to: n, read: r });
  }
  return out;
}
