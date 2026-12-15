// @vitest-environment jsdom
import { describe, it, expect, beforeEach } from "vitest";
import { vi } from "vitest";
import { create, toBinary } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { PageSchema } from "./gen/agni/v1/doc/doc_pb.js";
import { pushedViewIsland, type PushedDeps, type PushedRecord } from "./pushedview.jsx";
import type { PdfSource, PDFDocumentProxy, RenderedPage } from "./pdfsource.js";

// A pushed datasheet's page at /datasheets/<sha256> (agni issue 2578). Two pushes read pages 1-20 and
// 30-50 of a 50-page PDF. The page says which, walks every page number, draws an extracted page's
// regions from its part, and shows a gap page's PDF with none.

const W = 612;
const H = 792;
const ID = "d".repeat(64);
const READ = [...Array.from({ length: 20 }, (_, i) => i + 1), ...Array.from({ length: 21 }, (_, i) => i + 30)];

function record(over: Partial<PushedRecord> = {}): PushedRecord {
  return {
    name: `datasheets/${ID}`,
    contentHash: `sha256:${ID}`,
    title: "TXB0104 4-bit voltage translator",
    maker: "Texas Instruments",
    pageCount: 50,
    covers: ["TXB0104"],
    variants: ["TXB0104PWR", "TXB0104RUTR"],
    sourceUrl: "https://example.com/txb0104.pdf",
    pdfStored: true,
    pagesPresent: READ.length,
    pdfUri: `/datasheets/pushed/${ID}/pdf`,
    ...over,
  };
}

interface Fake {
  deps: PushedDeps;
  fetched: string[];
  renders: number[];
  loaded: string[];
}

function fake(rec: PushedRecord = record()): Fake {
  const f: Fake = { fetched: [], renders: [], loaded: [], deps: undefined as never };
  const parts = new Map<string, ArrayBuffer>();
  for (const n of READ) {
    const page = create(PageSchema, {
      number: n,
      width: W,
      height: H,
      tables: [{ id: `p${n}.t1`, title: `Table on page ${n}`, bbox: { x: 72, y: 100, width: 300, height: 80 } }],
      textBlocks: [{ id: `p${n}.x1`, text: `SYNTH0104 page ${n}`, kind: "heading", bbox: { x: 72, y: 60, width: 300, height: 24 } }],
    });
    parts.set(`page-${n}`, toBinary(PageSchema, page).slice().buffer as ArrayBuffer);
  }
  const pdf: PdfSource = {
    rawDatasheetUrl: () => "",
    loadPdf: async (url) => {
      f.loaded.push(url);
      return { numPages: rec.pageCount } as unknown as PDFDocumentProxy;
    },
    renderPage: async (_d, pageNumber, scale) => {
      f.renders.push(pageNumber);
      const canvas = document.createElement("canvas");
      return { pageNumber, canvas, widthPts: W, heightPts: H, scale } satisfies RenderedPage;
    },
  };
  f.deps = {
    store: {
      getDatasheet: async () => rec,
      // The server lists them in page order, and the page must not depend on it, so they come shuffled.
      listDatasheetPages: async () => ({ pages: [...READ].reverse().map((n) => ({ number: n, part: { hash: `page-${n}` } as never })) }),
    },
    fetchPart: async (ref) => {
      f.fetched.push(ref.hash);
      const b = parts.get(ref.hash);
      if (!b) throw new Error(`no part ${ref.hash}`);
      return b;
    },
    pdf,
  };
  return f;
}

function open(f: Fake): HTMLElement {
  const el = document.createElement("div");
  document.body.appendChild(el);
  const { island, view } = pushedViewIsland(el, null, f.deps);
  island.activate();
  view.open(ID);
  return el;
}

const sheet = (el: HTMLElement) => el.querySelector(".pv-sheet") as HTMLElement | null;
const regions = (el: HTMLElement) => [...el.querySelectorAll(".pv-region")].map((r) => (r as HTMLElement).dataset.region);

beforeEach(() => document.body.replaceChildren());

describe("a pushed datasheet's page", () => {
  it("names the datasheet and its parts, and lists its pages with the gap", async () => {
    const el = open(fake());
    await vi.waitFor(() => expect(el.querySelector(".pv-title")).toBeTruthy());
    expect(el.querySelector(".pv-title")?.textContent).toBe("TXB0104 4-bit voltage translator");
    expect(el.querySelector(".pv-parts")?.textContent).toBe("TXB0104PWR, TXB0104RUTR, TXB0104");
    expect(el.querySelector(".pv-maker")?.textContent).toBe("Texas Instruments");
    expect(el.querySelector(".pv-extracted")?.textContent).toBe("Pages 41 of 50 extracted: 1–20, 21–29 (not yet), 30–50");
    expect([...el.querySelectorAll(".pv-span-gap")].map((s) => s.textContent)).toEqual(["21–29 (not yet)"]);
  });

  it("walks every page, with an extracted page's regions and a gap page's PDF alone", async () => {
    const f = fake();
    const el = open(f);
    await vi.waitFor(() => expect(regions(el)).toEqual(["p1.t1"]));
    expect(f.loaded).toEqual([`/datasheets/pushed/${ID}/pdf`]);
    const next = el.querySelector(".pv-next") as HTMLButtonElement;
    const seen: number[] = [1];
    for (let n = 2; n <= 50; n++) {
      next.click();
      await vi.waitFor(() => expect(sheet(el)?.dataset.page).toBe(String(n)));
      await vi.waitFor(() => expect(f.renders).toContain(n));
      const gap = n >= 21 && n <= 29;
      if (gap) {
        expect(regions(el)).toEqual([]);
        expect(el.querySelector(".pv-state")?.textContent).toBe(`Page ${n} is not extracted yet`);
      } else {
        await vi.waitFor(() => expect(regions(el)).toEqual([`p${n}.t1`]));
        expect(el.querySelector(".pv-state")?.textContent).toBe(`Page ${n} is extracted`);
      }
      seen.push(n);
    }
    // The count guard: the walk visited all 50 page numbers, and stopped at the last.
    expect(seen.length).toBe(50);
    expect(next.disabled).toBe(true);
    // A gap page has no part, so none was asked for.
    expect(f.fetched.filter((h) => /^page-2[1-9]$/.test(h))).toEqual([]);
  });

  it("jumps to a run's first page from the header", async () => {
    const el = open(fake());
    await vi.waitFor(() => expect(el.querySelector(".pv-span-gap")).toBeTruthy());
    (el.querySelector(".pv-span-gap") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(sheet(el)?.dataset.page).toBe("21"));
  });

  it("places a region in percent of its page", async () => {
    const el = open(fake());
    await vi.waitFor(() => expect(regions(el)).toEqual(["p1.t1"]));
    const r = el.querySelector(".pv-region") as HTMLElement;
    expect([r.style.left, r.style.top, r.style.width]).toEqual([`${(72 / W) * 100}%`, `${(100 / H) * 100}%`, `${(300 / W) * 100}%`]);
  });

  it("says when the server has no such datasheet", async () => {
    const f = fake();
    f.deps.store.getDatasheet = async () => {
      throw new ConnectError("no such datasheet", Code.NotFound);
    };
    const el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-error")?.textContent).toBe(`This server has no datasheet ${ID}.`));
  });
});
