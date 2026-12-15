// A pushed datasheet's pages, read from its parts (agni issue 2577). The workbench fetches the
// datasheet's catalog once, then each page's part as the person reaches it, with the pages either
// side fetched ahead. A page is one agni.v1.doc.Page's bytes, named by their SHA-256, and tsappkit's
// fetchBlob checks the bytes against the name and the size. A datasheet in a corpus's derived folder
// still loads whole through GetDocument.
import { fromBinary } from "@bufbuild/protobuf";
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

// readCatalog fetches and decodes a datasheet's catalog part.
export async function readCatalog(ref: PartRef, fetchPart: FetchPart = fetchDatasheetPart): Promise<DocumentCatalog> {
  return fromBinary(DocumentCatalogSchema, new Uint8Array(await fetchPart(ref)));
}

// StoreClient is the part of DatasheetStoreService opening a pushed datasheet needs.
export interface StoreClient {
  getDatasheet(req: { name: string }): Promise<{ catalog?: PartRef }>;
}

// openPushedPages reads the catalog of the pushed datasheet name and answers its pages to read.
export async function openPushedPages(name: string, client: StoreClient, fetchPart: FetchPart = fetchDatasheetPart): Promise<PartPages> {
  const rec = await client.getDatasheet({ name });
  if (!rec.catalog) throw new Error(`${name} names no catalog`);
  return new PartPages(await readCatalog(rec.catalog, fetchPart), fetchPart);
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
