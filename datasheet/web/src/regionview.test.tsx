// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { workbenchIsland } from "./regionview.jsx";
import type { PdfSource, PDFDocumentProxy, RenderedPage } from "./pdfsource.js";
import { fitInto } from "@agni/web-shared/panzoom.js";
import { emptySpec } from "./bank.js";
import { create, toBinary } from "@bufbuild/protobuf";
import { DocumentSchema, PageSchema } from "./gen/agni/v1/doc/doc_pb.js";
import { ProposeCandidatesResponseSchema } from "./gen/agni/v1/dsapi/datasheet_pb.js";
import { LimitKind } from "./gen/agni/v1/param/param_pb.js";

// The datasheet workbench's first component test. What kept it untested was one dependency. pdf.js
// rasterizes onto a 2d canvas context, which jsdom does not have, so nothing could render this
// component at all. With the PdfSource injected, a stub page is enough, and the wiring that was
// exercised only by hand comes under test: the non-passive wheel listener, the live-transform /
// settled-rasterize split, and fit-on-first-page.
//
// The rasterizing itself is NOT under test here and cannot be. This asserts what the workbench does
// around a renderer, never what the renderer draws.

const client = vi.hoisted(() => ({
  getDocument: vi.fn(async () => ({ extracted: false, extractAvailable: false, document: undefined })),
  listDrafts: vi.fn(async () => ({ drafts: [] })),
  getDraft: vi.fn(async () => ({ found: false })),
  getAnnotations: vi.fn(async () => ({ sets: [] })),
  saveDraft: vi.fn(async () => ({ version: "v2", problems: [] })),
  extractDocIR: vi.fn(async () => ({})),
  proposeCandidates: vi.fn(async () => ({ extracted: true, refused: 0, candidates: [] as unknown[] })),
  getDerivation: vi.fn(async () => ({ extracted: true, derives: true, manifest: { gaps: [] as unknown[] } })),
}));
// A pushed datasheet's record and parts (agni issue 2577): the catalog and each page, by hash.
const pushed = vi.hoisted(() => ({
  parts: new Map<string, ArrayBuffer>(),
  fetched: [] as string[],
  // listed are the pages the datasheet has read so far, by number.
  listed: [] as number[],
  store: {
    getDatasheet: async () => ({ pageCount: 5, contentHash: "sha256:txb" }),
    listDatasheetPages: async () => ({ pages: [] as { number: number; part: { hash: string } }[] }),
  },
}));
vi.mock("./api.js", () => ({
  datasheetClient: () => client,
  datasheetStoreClient: () => pushed.store,
  // The corpus lists none of these datasheets, so a new draft cites no revision (agni issue 290).
  listingClient: () => ({ getDatasheet: async () => Promise.reject(new Error("not listed")) }),
  partFetcher: () => async (ref: { hash: string }) => {
    pushed.fetched.push(ref.hash);
    const b = pushed.parts.get(ref.hash);
    if (!b) throw new Error(`no part ${ref.hash}`);
    return b;
  },
}));

// PAGE_PTS is the stub page's size in PDF points, roughly US Letter, so the fit assertion below is
// a real ratio rather than a number that happens to come out even.
const PAGE_W = 612;
const PAGE_H = 792;
const VIEWPORT_W = 900;
const VIEWPORT_H = 600;

const renders: { page: number; scale: number }[] = [];

function stubPdf(numPages = 3): PdfSource {
  return {
    rawDatasheetUrl: (mount, path) => `/datasheets/raw/${mount}/${path}`,
    loadPdf: async () => ({ numPages }) as unknown as PDFDocumentProxy,
    renderPage: async (_doc, pageNumber, scale) => {
      renders.push({ page: pageNumber, scale });
      // A canvas element jsdom is happy to create and this component only ever inserts.
      const canvas = document.createElement("canvas");
      canvas.width = Math.ceil(PAGE_W * scale);
      canvas.height = Math.ceil(PAGE_H * scale);
      return { pageNumber, canvas, widthPts: PAGE_W, heightPts: PAGE_H, scale } satisfies RenderedPage;
    },
  };
}

// The viewport sizes itself from layout, which jsdom does not do, so the box is stated here. Without
// it every fit computes against a zero-sized host and the assertion would be vacuous.
function stubLayout(): void {
  Object.defineProperty(HTMLElement.prototype, "clientWidth", { configurable: true, value: VIEWPORT_W });
  Object.defineProperty(HTMLElement.prototype, "clientHeight", { configurable: true, value: VIEWPORT_H });
  Element.prototype.getBoundingClientRect = () =>
    ({ left: 0, top: 0, right: VIEWPORT_W, bottom: VIEWPORT_H, width: VIEWPORT_W, height: VIEWPORT_H, x: 0, y: 0, toJSON: () => ({}) }) as DOMRect;
}

function openWorkbench(numPages = 3) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  const { island, view } = workbenchIsland(el, null, () => {}, stubPdf(numPages));
  island.activate();
  view.load("ds", "vendor/txb0104.pdf");
  return { el, view };
}

const pageEl = (el: HTMLElement): HTMLElement | null => el.querySelector(".ds-page-canvas");
// settled waits for the crisp raster to catch up with the live view, so the stretch factor returns to
// 1 when the bitmap on screen was rasterized at the scale the page is currently shown at. Opening a
// datasheet is itself a zoom (the fit), so a test that skipped this would be racing that settle.
const settled = async (el: HTMLElement): Promise<void> => {
  await vi.waitFor(() => expect(cssScaleOf(el)).toBeCloseTo(1, 3), { timeout: 2000 });
};
const transformOf = (el: HTMLElement): string => pageEl(el)?.style.transform ?? "";
// cssScaleOf reads scale(N) out of the page's transform, which is how much the already-rasterized
// bitmap is being stretched.
const cssScaleOf = (el: HTMLElement): number => Number(/scale\(([\d.]+)\)/.exec(transformOf(el))?.[1] ?? NaN);

beforeEach(() => {
  document.body.replaceChildren();
  renders.length = 0;
  stubLayout();
});

describe("workbench viewport", () => {
  it("opens a datasheet and rasterizes its first page", async () => {
    const { el } = openWorkbench();
    await vi.waitFor(() => expect(pageEl(el)).toBeTruthy());

    expect(renders[0].page).toBe(1);
    expect(client.getDocument).toHaveBeenCalled();
  });

  // A newly opened datasheet fits the viewport, so the first thing an author sees is the whole page
  // rather than its top-left corner at whatever scale the last one used.
  it("fits the first page to the viewport", async () => {
    const { el } = openWorkbench();
    await settled(el);

    // Height is the binding dimension for a portrait page in a landscape viewport, less the 4%
    // margin fitInto leaves. The arithmetic is panzoom's and covered in panzoom.test.ts; what this
    // asserts is the WIRING, that opening a datasheet fits it to the viewport's real size, so it
    // calls the same function rather than restating the formula. The second line checks the fit is
    // not BASE_SCALE, so this cannot pass with no fit happening at all.
    const fit = fitInto(PAGE_W, PAGE_H, VIEWPORT_W, VIEWPORT_H).scale;
    expect(renders[renders.length - 1].scale).toBeCloseTo(fit, 3);
    expect(renders[0].scale).not.toBeCloseTo(fit, 2);
  });

  // The split the ledger named. A wheel notch moves the page NOW, by stretching the bitmap already
  // on screen, and only asks pdf.js for a crisp raster once the gesture holds still. Rasterizing per
  // notch would blank the page on every one, because each render is async with nothing to show while
  // it runs.
  it("zooms on the live transform first and re-rasterizes only after the zoom settles", async () => {
    const { el } = openWorkbench();
    // Let the open's own fit settle first, or its re-raster is indistinguishable from the wheel's.
    await settled(el);
    const rendersBefore = renders.length;
    const scaleBefore = renders[rendersBefore - 1].scale;

    const viewport = el.querySelector(".ds-viewport") as HTMLElement;
    viewport.dispatchEvent(new WheelEvent("wheel", { deltaY: -120, clientX: 450, clientY: 300, bubbles: true, cancelable: true }));

    // Immediately the bitmap on screen is being stretched, and no new raster was asked for.
    expect(cssScaleOf(el)).toBeGreaterThan(1);
    expect(renders.length).toBe(rendersBefore);

    // Then the settle lands one render, at the scale the gesture ended on.
    await vi.waitFor(() => expect(renders.length).toBe(rendersBefore + 1), { timeout: 2000 });
    expect(renders[renders.length - 1].scale).toBeGreaterThan(scaleBefore);
    // And once the crisp raster arrives the stretch is retired rather than compounding.
    await vi.waitFor(() => expect(cssScaleOf(el)).toBeCloseTo(1, 3));
  });

  // The listener has to be non-passive, or the browser scrolls the page out from under the zoom.
  it("consumes the wheel event rather than letting the page scroll", async () => {
    const { el } = openWorkbench();
    await vi.waitFor(() => expect(pageEl(el)).toBeTruthy());

    const viewport = el.querySelector(".ds-viewport") as HTMLElement;
    const e = new WheelEvent("wheel", { deltaY: -120, clientX: 10, clientY: 10, bubbles: true, cancelable: true });
    viewport.dispatchEvent(e);
    expect(e.defaultPrevented).toBe(true);
  });
});

// A resolve request opens its part's draft (agni issue 261). A family datasheet is cited by one draft
// per part, and the first one listed is whichever the store returns first.
describe("workbench opened to resolve a part", () => {
  const draft = (mpn: string) => ({ mpn, version: "v1", documentUris: ["mount://ds/rp/rp-family.pdf"], spec: emptySpec("rp/rp-family.pdf", "RP family", "") });

  function openFor(mpn: string) {
    const el = document.createElement("div");
    document.body.appendChild(el);
    const { island, view } = workbenchIsland(el, null, () => {}, stubPdf());
    island.activate();
    view.load("ds", "rp/rp-family.pdf", { mpn, symbol: "IOVDD" });
    return el;
  }

  it("shows the part's own draft, not the first one citing the datasheet", async () => {
    client.listDrafts.mockResolvedValueOnce({ drafts: [draft("RP2350"), draft("RP2040")] } as never);
    const el = openFor("rp2040");
    await vi.waitFor(() => expect(el.querySelector(".tx-draft.active")?.textContent).toBe("RP2040"));
  });

  // agni issue 2633: a needs row names the maker, the start form shows it, and the draft starts
  // naming it, looked up under that maker.
  it("starts the part's draft naming the maker the link names", async () => {
    client.listDrafts.mockResolvedValueOnce({ drafts: [] } as never);
    client.getDraft.mockClear();
    client.saveDraft.mockClear();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const { island, view } = workbenchIsland(el, null, () => {}, stubPdf());
    island.activate();
    view.load("ds", "rp/rp-family.pdf", { mpn: "RP2040", symbol: "IOVDD", maker: "Raspberry Pi Ltd" });
    await vi.waitFor(() => expect((el.querySelector("[data-testid=start-maker]") as HTMLInputElement | null)?.value).toBe("Raspberry Pi Ltd"));
    [...el.querySelectorAll("button")].find((b) => b.textContent === "Start draft")!.click();
    await vi.waitFor(() => expect(client.saveDraft).toHaveBeenCalled());
    expect(client.getDraft).toHaveBeenCalledWith({ mpn: "RP2040", manufacturer: "Raspberry Pi Ltd" });
    const saved = (client.saveDraft.mock.calls[0] as unknown as [{ draft: { mpn: string; spec: { manufacturer: string } } }])[0].draft;
    expect(saved.mpn).toBe("RP2040");
    expect(saved.spec.manufacturer).toBe("Raspberry Pi Ltd");
  });

  it("offers the part's MPN for a new draft when none exists for it", async () => {
    client.listDrafts.mockResolvedValueOnce({ drafts: [draft("RP2350")] } as never);
    const el = openFor("RP2040");
    await vi.waitFor(() => expect((el.querySelector('input[placeholder="LM1117"]') as HTMLInputElement | null)?.value).toBe("RP2040"));
  });
});

// Accepting a proposed value is the confirmation a draft waits for (agni issue 261). With no draft
// for the part yet, Accept starts one under the resolve request's MPN and saves the row verified.
describe("accepting a proposed value", () => {
  it("saves the row into the part's draft, verified, with the proposer's method", async () => {
    client.getDocument.mockResolvedValueOnce({
      extracted: true,
      extractAvailable: false,
      document: create(DocumentSchema, { contentHash: "abc", title: "RP2040 Datasheet" }),
    } as never);
    client.proposeCandidates.mockResolvedValueOnce(
      create(ProposeCandidatesResponseSchema, {
        extracted: true,
        candidates: [
          {
            candidate: { citation: { page: 643, regionId: "p643.t1", row: 3, col: 4, quote: "3.63" }, source: "derived", confidence: 0.9 },
            parameter: { symbol: "IOVDD", limitKind: LimitKind.ABSOLUTE_MAX, value: { max: 3.63 }, unit: "V", prov: { page: 643, method: "derived" } },
          },
        ],
      }) as never,
    );
    client.saveDraft.mockClear();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const { island, view } = workbenchIsland(el, null, () => {}, stubPdf());
    island.activate();
    view.load("ds", "rp2040/rp2040-datasheet.pdf", { mpn: "RP2040", symbol: "IOVDD" });

    await vi.waitFor(() => expect(el.querySelector(".cd-accept-btn")).toBeTruthy());
    expect(client.proposeCandidates).toHaveBeenCalledWith(expect.objectContaining({ mpn: "RP2040", symbol: "IOVDD", uri: "mount://ds/rp2040/rp2040-datasheet.pdf" }));
    (el.querySelector(".cd-accept-btn") as HTMLButtonElement).click();

    await vi.waitFor(() => expect(client.saveDraft.mock.calls.some((c) => (c as unknown as [{ draft: { spec: { parameters: unknown[] } } }])[0].draft.spec.parameters.length === 1)).toBe(true));
    const saved = (client.saveDraft.mock.calls[client.saveDraft.mock.calls.length - 1] as unknown as [{ draft: { mpn: string; spec: { parameters: { symbol: string; prov?: { method: string }; verification?: { docContentHash: string } }[] } } }])[0].draft;
    expect(saved.mpn).toBe("RP2040");
    const p = saved.spec.parameters[0];
    expect(p.symbol).toBe("IOVDD");
    expect(p.prov?.method).toBe("derived");
    expect(p.verification?.docContentHash).toBe("abc");
  });
});

// A draft started from the family datasheet, accepting a value while reading the errata (agni issue
// 2531). The row cites the errata, which joins the draft's documents.
describe("a row written while reading another datasheet of the draft", () => {
  it("cites the open datasheet, not the draft's first document", async () => {
    client.getDocument.mockResolvedValueOnce({
      extracted: true,
      extractAvailable: false,
      document: create(DocumentSchema, { contentHash: "sha256:errata", title: "RP errata" }),
    } as never);
    client.listDrafts.mockResolvedValueOnce({
      drafts: [{ mpn: "RP2040", version: "v1", documentUris: ["mount://ds/rp/family.pdf"], spec: emptySpec("rp/family.pdf", "RP family", "sha256:family") }],
    } as never);
    client.proposeCandidates.mockResolvedValueOnce(
      create(ProposeCandidatesResponseSchema, {
        extracted: true,
        candidates: [
          {
            candidate: { citation: { page: 2, regionId: "p2.t1", row: 1, col: 2, quote: "3.6" }, source: "derive/v1", confidence: 0.9 },
            parameter: { symbol: "IOVDD", limitKind: LimitKind.ABSOLUTE_MAX, value: { max: 3.6 }, unit: "V", prov: { page: 2, method: "derive/v1" } },
          },
        ],
      }) as never,
    );
    client.saveDraft.mockClear();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const { island, view } = workbenchIsland(el, null, () => {}, stubPdf());
    island.activate();
    view.load("ds", "rp/errata.pdf", { mpn: "RP2040", symbol: "IOVDD" });

    await vi.waitFor(() => expect(el.querySelector(".cd-accept-btn")).toBeTruthy());
    (el.querySelector(".cd-accept-btn") as HTMLButtonElement).click();
    type Saved = { draft: { spec: { docs: { id: string; locator: string; contentHash: string }[]; parameters: { prov?: { docRef: string }; verification?: { docContentHash: string } }[] } } };
    await vi.waitFor(() => expect(client.saveDraft.mock.calls.length).toBeGreaterThan(0));
    const saved = (client.saveDraft.mock.calls[client.saveDraft.mock.calls.length - 1] as unknown as [Saved])[0].draft.spec;
    expect(saved.docs.map((d) => [d.id, d.locator, d.contentHash])).toEqual([
      ["family", "rp/family.pdf", "sha256:family"],
      ["errata", "rp/errata.pdf", "sha256:errata"],
    ]);
    expect(saved.parameters[0].prov?.docRef).toBe("errata");
    expect(saved.parameters[0].verification?.docContentHash).toBe("sha256:errata");
  });
});

// A located region is panned into view (agni issue 2531). The person has zoomed into the top of the
// page, and the cited table sits near its foot, out of sight until locate moves the page.
describe("locating a region", () => {
  it("pans a region out of sight to the viewport's middle, keeping the zoom", async () => {
    const table = { x: 100, y: 650, width: 300, height: 100 };
    client.getDocument.mockResolvedValueOnce({
      extracted: true,
      extractAvailable: false,
      document: create(DocumentSchema, { pages: [{ number: 1, width: PAGE_W, height: PAGE_H, tables: [{ id: "p1.t1", bbox: table }] }] }),
    } as never);
    const { el, view } = openWorkbench();
    await settled(el);
    const viewport = el.querySelector(".ds-viewport") as HTMLElement;
    for (let i = 0; i < 4; i++) {
      viewport.dispatchEvent(new WheelEvent("wheel", { deltaY: -120, clientX: 0, clientY: 0, bubbles: true, cancelable: true }));
    }
    await settled(el);
    const scale = renders[renders.length - 1].scale;
    const at = (): { tx: number; ty: number } => {
      const m = /translate\(([-\d.]+)px, ([-\d.]+)px\)/.exec(transformOf(el));
      return { tx: Number(m?.[1]), ty: Number(m?.[2]) };
    };
    // Zoomed toward the top-left, the table's middle is below the viewport.
    expect(at().ty + (table.y + table.height / 2) * scale).toBeGreaterThan(VIEWPORT_H);

    view.locate(1, "p1.t1");
    await vi.waitFor(() => expect(at().tx + (table.x + table.width / 2) * scale).toBeCloseTo(VIEWPORT_W / 2, 1));
    expect(at().ty + (table.y + table.height / 2) * scale).toBeCloseTo(VIEWPORT_H / 2, 1);
    expect(cssScaleOf(el)).toBeCloseTo(1, 3);
    expect(el.querySelector(".ds-region.selected")).toBeTruthy();
  });
});

// A pushed datasheet opens from its header, and each page's regions come from its part when the
// person reaches the page, with the pages beside it fetched ahead. A page not read yet shows the PDF
// with no regions, and the toolbar says how many pages are read (agni issue 2577).
describe("a pushed datasheet", () => {
  it("reads each page's regions from its part as the person reaches it", async () => {
    const buf = (b: Uint8Array): ArrayBuffer => b.slice().buffer as ArrayBuffer;
    pushed.parts.clear();
    pushed.fetched.length = 0;
    // Pages 1 and 3 of 5 are read. Page 2 is not.
    const read = [1, 3];
    for (const i of read) {
      const page = create(PageSchema, { number: i, width: PAGE_W, height: PAGE_H, tables: [{ id: `p${i}.t1`, bbox: { x: 72, y: 100, width: 300, height: 80 } }] });
      pushed.parts.set(`page-${i}`, buf(toBinary(PageSchema, page)));
    }
    pushed.store.listDatasheetPages = async () => ({ pages: read.map((n) => ({ number: n, part: { hash: `page-${n}` } })) });
    client.getDocument.mockResolvedValueOnce({
      extracted: true,
      extractAvailable: false,
      datasheet: "datasheets/txb",
      pagesPresent: 2,
      document: create(DocumentSchema, { contentHash: "sha256:txb", title: "TXB0104", pageCount: 5 }),
    } as never);
    const { el, view } = openWorkbench();

    await vi.waitFor(() => expect(el.querySelector('[data-region="p1.t1"]')).toBeTruthy());
    expect(client.getDocument).toHaveBeenLastCalledWith(expect.objectContaining({ pagesFromParts: true }));
    expect(el.querySelector(".ds-pushed")?.textContent).toContain("Pages 2 of 5 extracted");
    // Page 1's neighbour, page 2, has no part, so only page 1's was fetched.
    await vi.waitFor(() => expect([...pushed.fetched].sort()).toEqual(["page-1"]));

    view.locate(2, "");
    await vi.waitFor(() => expect(renders.some((r) => r.page === 2)).toBe(true));
    expect(el.querySelector("[data-region]")).toBeNull();
    await vi.waitFor(() => expect([...pushed.fetched].sort()).toEqual(["page-1", "page-3"]));

    view.locate(3, "p3.t1");
    await vi.waitFor(() => expect(el.querySelector('[data-region="p3.t1"]')).toBeTruthy());
    expect(el.querySelector('[data-region="p1.t1"]')).toBeNull();
  });
});

// Two pushes leave a gap: one read pages 1-20 and another 30-50 of a 50-page PDF. The workbench lists
// the runs in page order with 21-29 marked not extracted yet, still walks every page of the PDF, and
// draws a gap page with no regions.
describe("a pushed datasheet with a gap", () => {
  it("lists 1-20, the gap, then 30-50, and walks into the gap", async () => {
    const buf = (b: Uint8Array): ArrayBuffer => b.slice().buffer as ArrayBuffer;
    pushed.parts.clear();
    pushed.fetched.length = 0;
    const read = [...Array.from({ length: 20 }, (_, i) => i + 1), ...Array.from({ length: 21 }, (_, i) => i + 30)];
    for (const n of read) {
      const page = create(PageSchema, { number: n, width: PAGE_W, height: PAGE_H, tables: [{ id: `p${n}.t1`, bbox: { x: 72, y: 100, width: 300, height: 80 } }] });
      pushed.parts.set(`page-${n}`, buf(toBinary(PageSchema, page)));
    }
    pushed.store.getDatasheet = async () => ({ pageCount: 50, contentHash: "sha256:gap" });
    // The server lists them in page order; the workbench must not depend on it, so they come shuffled.
    pushed.store.listDatasheetPages = async () => ({ pages: [...read].reverse().map((n) => ({ number: n, part: { hash: `page-${n}` } })) });
    client.getDocument.mockResolvedValueOnce({
      extracted: true,
      extractAvailable: false,
      datasheet: "datasheets/gap",
      pagesPresent: 41,
      document: create(DocumentSchema, { contentHash: "sha256:gap", pageCount: 50 }),
    } as never);
    const { el, view } = openWorkbench(50);

    await vi.waitFor(() => expect(el.querySelector('[data-region="p1.t1"]')).toBeTruthy());
    const status = el.querySelector(".ds-pushed");
    expect(status?.textContent).toContain("Pages 41 of 50 extracted");
    const spans = [...(status?.querySelectorAll(".ds-span-read, .ds-span-gap") ?? [])].map((s) => `${s.className}:${s.textContent?.trim()}`);
    expect(spans).toEqual(["ds-span-read:1–20", "ds-span-gap:21–29 (not yet)", "ds-span-read:30–50"]);

    view.locate(25, "");
    await vi.waitFor(() => expect(renders.some((r) => r.page === 25)).toBe(true));
    expect(el.querySelector("[data-region]")).toBeNull();
    expect(pushed.fetched).not.toContain("page-25");

    view.locate(30, "p30.t1");
    await vi.waitFor(() => expect(el.querySelector('[data-region="p30.t1"]')).toBeTruthy());
  });
});

// A pushed datasheet no folder mounts opens in the workbench by its id, and every call names it as
// datasheets/{sha256} (agni issue 2595). With no PDF kept, each page is a blank sheet from its part,
// and proposing, accepting and saving work on it as on a mounted PDF.
describe("a pushed datasheet no folder mounts", () => {
  const ID = "a".repeat(64);
  const HASH = `sha256:${ID}`;

  // own counts this test's PDF loads and renders alone, since an earlier test's render can land late.
  const own = { loaded: [] as string[], rendered: [] as number[] };
  function openPushed(pdfUri: string) {
    own.loaded.length = 0;
    own.rendered.length = 0;
    const base = stubPdf();
    const pdf: PdfSource = {
      ...base,
      loadPdf: async (url) => (own.loaded.push(url), base.loadPdf(url)),
      renderPage: async (d, n, sc) => (own.rendered.push(n), base.renderPage(d, n, sc)),
    };
    const buf = (b: Uint8Array): ArrayBuffer => b.slice().buffer as ArrayBuffer;
    pushed.parts.clear();
    pushed.fetched.length = 0;
    const page = create(PageSchema, {
      number: 1,
      width: PAGE_W,
      height: PAGE_H,
      textBlocks: [{ id: "p1.x1", text: "Absolute Maximum Ratings", kind: "heading", bbox: { x: 72, y: 60, width: 300, height: 20 } }],
      tables: [{ id: "p1.t1", bbox: { x: 72, y: 100, width: 300, height: 80 } }],
    });
    pushed.parts.set("page-1", buf(toBinary(PageSchema, page)));
    pushed.store.getDatasheet = async () => ({ pageCount: 2, contentHash: HASH });
    pushed.store.listDatasheetPages = async () => ({ pages: [{ number: 1, part: { hash: "page-1" } }] });
    client.getDocument.mockClear();
    client.listDrafts.mockClear();
    client.getAnnotations.mockClear();
    client.proposeCandidates.mockClear();
    client.saveDraft.mockClear();
    client.getDocument.mockResolvedValueOnce({
      extracted: true,
      extractAvailable: false,
      datasheet: `datasheets/${ID}`,
      pagesPresent: 1,
      document: create(DocumentSchema, { contentHash: HASH, title: "TXB0104", pageCount: 2 }),
    } as never);
    client.proposeCandidates.mockResolvedValueOnce(
      create(ProposeCandidatesResponseSchema, {
        extracted: true,
        candidates: [
          {
            candidate: { citation: { page: 1, regionId: "p1.t1", row: 1, col: 2, quote: "4.6" }, source: "derived", confidence: 0.9 },
            parameter: { symbol: "VCCA", limitKind: LimitKind.ABSOLUTE_MAX, value: { max: 4.6 }, unit: "V", prov: { page: 1, method: "derived" } },
          },
        ],
      }) as never,
    );
    const el = document.createElement("div");
    document.body.appendChild(el);
    const { island, view } = workbenchIsland(el, null, () => {}, pdf);
    island.activate();
    view.loadPushed(ID, "TXB0104.pdf", pdfUri, { mpn: "TXB0104PWR", symbol: "VCCA" });
    return el;
  }

  it("names the datasheet in every call and draws its page with no PDF", async () => {
    const el = openPushed("");
    await vi.waitFor(() => expect(el.querySelector('[data-region="p1.t1"]')).toBeTruthy());
    expect(own.loaded).toEqual([]);
    expect(own.rendered).toEqual([]);
    expect(client.getDocument).toHaveBeenCalledWith({ datasheet: `datasheets/${ID}`, pagesFromParts: true });
    expect(client.listDrafts).toHaveBeenCalledWith({ contentHash: HASH });
    expect(client.getAnnotations).toHaveBeenCalledWith({ datasheet: `datasheets/${ID}` });
    expect(el.querySelector(".ds-doc-name")?.textContent).toBe("TXB0104.pdf");

    await vi.waitFor(() => expect(el.querySelector(".cd-accept-btn")).toBeTruthy());
    const asked = client.proposeCandidates.mock.calls[0] as unknown as [Record<string, unknown>];
    expect(asked[0]).toMatchObject({ datasheet: `datasheets/${ID}`, mpn: "TXB0104PWR", symbol: "VCCA" });
    expect(asked[0].uri).toBeUndefined();
    (el.querySelector(".cd-accept-btn") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(client.saveDraft.mock.calls.some((c) => (c as unknown as [{ draft: { spec: { parameters: unknown[] } } }])[0].draft.spec.parameters.length === 1)).toBe(true));
    const saved = (client.saveDraft.mock.calls[client.saveDraft.mock.calls.length - 1] as unknown as [
      { draft: { mpn: string; documentUris: string[]; spec: { docs: { locator: string; contentHash: string }[]; parameters: { verification?: { docContentHash: string } }[] } } },
    ])[0].draft;
    expect(saved.mpn).toBe("TXB0104PWR");
    expect(saved.documentUris).toEqual([]);
    expect(saved.spec.docs.map((d) => [d.locator, d.contentHash])).toEqual([["TXB0104.pdf", HASH]]);
    expect(saved.spec.parameters[0].verification?.docContentHash).toBe(HASH);
  });

  it("renders the kept PDF when the server keeps one", async () => {
    const el = openPushed(`/datasheets/pushed/${ID}/pdf`);
    await vi.waitFor(() => expect(own.rendered).toContain(1));
    expect(own.loaded).toEqual([`/datasheets/pushed/${ID}/pdf`]);
    await vi.waitFor(() => expect(el.querySelector('[data-region="p1.t1"]')).toBeTruthy());
  });
});

// agni issue 1212: the parts panel's citation link names a page, and the workbench opens there.
describe("workbench opened at a cited page", () => {
  it("rasterizes the page the link cites, held to the document's pages", async () => {
    for (const [asked, want] of [[3, 3], [9, 3]]) {
      document.body.replaceChildren();
      renders.length = 0;
      const el = document.createElement("div");
      document.body.appendChild(el);
      const { island, view } = workbenchIsland(el, null, () => {}, stubPdf(3));
      island.activate();
      view.load("ds", "ti/lm1117.pdf", { mpn: "LM1117", symbol: "VIN", page: asked });
      await vi.waitFor(() => expect(renders.length).toBeGreaterThan(0));
      expect(renders[0].page).toBe(want);
    }
  });
});

// agni issue 1212: the workbench asks the server for the derive run over the document it opened, and
// hands the gaps to the sidebar, each with the page its table sits on.
describe("a derive run's gaps", () => {
  function openWithGaps(want?: { mpn: string; symbol: string }) {
    const gaps = vi.fn();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const { island, view } = workbenchIsland(el, null, () => {}, stubPdf(), gaps);
    island.activate();
    view.load("ds", "ti/lm1117.pdf", want);
    return gaps;
  }

  it("asks for the run for the part opened, and groups its gaps with their pages", async () => {
    client.getDocument.mockResolvedValueOnce({
      extracted: true,
      extractAvailable: false,
      document: create(DocumentSchema, { contentHash: "abc", pages: [{ number: 4, tables: [{ id: "p4.t9" }] }] }),
    } as never);
    client.getDerivation.mockClear();
    client.getDerivation.mockResolvedValueOnce({
      extracted: true,
      derives: true,
      manifest: { gaps: [{ kind: "unclassified-table", region: "p4.t9", detail: "7.4 Thermal Information" }] },
    } as never);
    const gaps = openWithGaps({ mpn: "LM1117", symbol: "VIN" });
    await vi.waitFor(() => expect(gaps).toHaveBeenLastCalledWith(expect.objectContaining({ status: "ok" })));
    expect(client.getDerivation).toHaveBeenCalledWith({ uri: "mount://ds/ti/lm1117.pdf", mpn: "LM1117" });
    expect(gaps.mock.calls.map((c) => c[0].status)).toEqual(["loading", "ok"]);
    expect(gaps.mock.lastCall![0]).toEqual({
      status: "ok",
      total: 1,
      groups: [{ kind: "unclassified-table", gaps: [{ kind: "unclassified-table", region: "p4.t9", detail: "7.4 Thermal Information", page: 4 }] }],
    });
  });

  it("asks nothing of a datasheet with no doc-IR, and says why", async () => {
    client.getDerivation.mockClear();
    const gaps = openWithGaps();
    await vi.waitFor(() => expect(gaps).toHaveBeenCalledWith({ status: "unextracted" }));
    expect(client.getDerivation).not.toHaveBeenCalled();
  });

  it("says a server runs no recipes rather than showing an empty list", async () => {
    client.getDocument.mockResolvedValueOnce({ extracted: true, extractAvailable: false, document: create(DocumentSchema, { contentHash: "abc" }) } as never);
    client.getDerivation.mockResolvedValueOnce({ extracted: true, derives: false } as never);
    const gaps = openWithGaps();
    await vi.waitFor(() => expect(gaps).toHaveBeenLastCalledWith({ status: "noderive" }));
  });
});
