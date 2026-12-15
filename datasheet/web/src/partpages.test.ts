import { describe, it, expect, vi } from "vitest";
import { create, toBinary } from "@bufbuild/protobuf";
import { DocumentSchema, PageSchema, type Page } from "./gen/agni/v1/doc/doc_pb.js";
import { DocumentCatalogSchema } from "./gen/agni/v1/dsapi/datasheets_pb.js";
import type { PartRef } from "./gen/agni/v1/webapi/design_view_pb.js";
import { PartPages, openPushedPages, pageSpans } from "./partpages.js";

// A pushed datasheet of five pages, each part named by its page number for the test's fetch. The
// real fetch checks a part's SHA-256 (tsappkit's fetchBlob), so the names here need not be hashes.
function pushed(n: number) {
  const pages: Page[] = [];
  for (let i = 1; i <= n; i++) {
    pages.push(create(PageSchema, { number: i, width: 612, height: 792, textBlocks: [{ id: `p${i}.x1`, text: `page ${i}` }] }));
  }
  const catalog = create(DocumentCatalogSchema, {
    contentHash: "sha256:abc",
    pageCount: n,
    pages: pages.map((p) => ({ number: p.number, part: { hash: `page-${p.number}` } })),
  });
  const fetched: string[] = [];
  const fetchPart = vi.fn(async (ref: PartRef) => {
    fetched.push(ref.hash);
    const n = Number(ref.hash.replace("page-", ""));
    return toBinary(PageSchema, pages[n - 1]).slice().buffer as ArrayBuffer;
  });
  return { catalog, fetchPart, fetched };
}

describe("a pushed datasheet's pages", () => {
  it("reads the page reached and its neighbours, once each, into the document in order", async () => {
    const { catalog, fetchPart, fetched } = pushed(5);
    const pages = new PartPages(catalog, fetchPart);
    const doc = create(DocumentSchema, { contentHash: "sha256:abc", pageCount: 5 });
    const more = vi.fn();

    expect(await pages.around(3, doc, more)).toBe(true);
    expect(doc.pages.map((p) => p.number)).toContain(3);
    await vi.waitFor(() => expect(more).toHaveBeenCalled());
    expect(doc.pages.map((p) => p.number)).toEqual([2, 3, 4]);

    expect(await pages.around(4, doc, more)).toBe(false);
    await vi.waitFor(() => expect(doc.pages.map((p) => p.number)).toEqual([2, 3, 4, 5]));
    expect(pages.held()).toEqual([2, 3, 4, 5]);
    expect(fetched.sort()).toEqual(["page-2", "page-3", "page-4", "page-5"]);
    expect(doc.pages[0].textBlocks[0].text).toBe("page 2");
  });

  it("reads nothing past the last page and nothing for a page the catalog lacks", async () => {
    const { catalog, fetchPart } = pushed(2);
    const pages = new PartPages(catalog, fetchPart);
    const doc = create(DocumentSchema, { pageCount: 2 });
    await pages.around(2, doc);
    await vi.waitFor(() => expect(pages.held()).toEqual([1, 2]));
    expect(await pages.page(9)).toBeUndefined();
    expect(fetchPart).toHaveBeenCalledTimes(2);
  });

  it("refuses a part that holds another page", async () => {
    const { catalog, fetchPart } = pushed(2);
    catalog.pages[0].part = { hash: "page-2" } as PartRef;
    const pages = new PartPages(catalog, fetchPart);
    await expect(pages.page(1)).rejects.toThrow(/holds page 2/);
  });

  it("opens a datasheet from the pages read so far, and reads nothing for a page not read", async () => {
    const { catalog, fetchPart } = pushed(5);
    const getDatasheet = vi.fn(async () => ({ pageCount: 5, contentHash: "sha256:abc" }));
    const listDatasheetPages = vi.fn(async () => ({ pages: catalog.pages.slice(1, 3).map((p) => ({ number: p.number, part: p.part })) }));
    const pages = await openPushedPages("datasheets/abc", { getDatasheet, listDatasheetPages }, fetchPart);
    expect(listDatasheetPages).toHaveBeenCalledWith({ parent: "datasheets/abc" });
    expect([pages.present, pages.pageCount]).toEqual([2, 5]);
    expect((await pages.page(3))?.textBlocks[0].text).toBe("page 3");
    expect(await pages.page(1)).toBeUndefined();
    const doc = create(DocumentSchema, { pageCount: 5 });
    expect(await pages.around(1, doc)).toBe(false);
    await vi.waitFor(() => expect(doc.pages.map((p) => p.number)).toEqual([2]));
    expect(fetchPart).toHaveBeenCalledTimes(2);
  });
});

// Pushes of ranges leave gaps. Pages 1-20 and 30-50 of 50 read as two runs read and the gap between,
// in page order.
describe("the runs of pages read", () => {
  it("lists 1-20, the gap 21-29, then 30-50", () => {
    const read = [...Array.from({ length: 21 }, (_, i) => 50 - i), ...Array.from({ length: 20 }, (_, i) => i + 1)];
    expect(pageSpans(read, 50)).toEqual([
      { from: 1, to: 20, read: true },
      { from: 21, to: 29, read: false },
      { from: 30, to: 50, read: true },
    ]);
    expect(pageSpans([], 3)).toEqual([{ from: 1, to: 3, read: false }]);
  });
});
