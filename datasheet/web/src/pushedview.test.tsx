// @vitest-environment jsdom
import { describe, it, expect, beforeEach } from "vitest";
import { vi } from "vitest";
import { create, toBinary } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { PageSchema } from "./gen/agni/v1/doc/doc_pb.js";
import { pushedViewIsland, prepareText, type PrepareOp, type PushedDeps, type PushedRecord } from "./pushedview.jsx";
import { OperationState } from "./gen/agni/v1/webapi/operations_pb.js";
import type { PdfSource, PDFDocumentProxy, RenderedPage } from "./pdfsource.js";
import { create as createMsg } from "@bufbuild/protobuf";
import { PartSpecSchema, type PartSpec } from "./gen/agni/v1/param/param_pb.js";
import { makePdf } from "./testpdf.js";
import { createHash } from "node:crypto";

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
  uploads: { pdf: Uint8Array; contentHash: string; prepare?: boolean }[];
  // ops is what listOperations answers, newest first, and opCalls counts its calls.
  ops: PrepareOp[];
  opCalls: number;
  transcribed: string[];
  specs: PartSpec[];
  drafts: { mpn: string; spec?: PartSpec }[];
  copied: string[];
}

function fake(rec: PushedRecord = record()): Fake {
  const f: Fake = { fetched: [], renders: [], loaded: [], uploads: [], ops: [], opCalls: 0, transcribed: [], specs: [], drafts: [], copied: [], deps: undefined as never };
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
      uploadDatasheetBlobs: async (req) => {
        f.uploads.push({ pdf: req.pdf, contentHash: req.contentHash });
        return {};
      },
    },
    operations: {
      listOperations: async () => {
        f.opCalls++;
        return { operations: f.ops };
      },
    },
    facts: {
      batchGetPartSpecs: async () => ({ specs: f.specs }),
      listDrafts: async () => ({ drafts: f.drafts }),
    },
    fetchPart: async (ref) => {
      f.fetched.push(ref.hash);
      const b = parts.get(ref.hash);
      if (!b) throw new Error(`no part ${ref.hash}`);
      return b;
    },
    pdf,
    origin: "https://agni.example.com",
    copy: async (text) => {
      f.copied.push(text);
    },
    transcribe: (rec) => {
      f.transcribed.push(rec.name);
    },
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

function op(state: OperationState, pagesDone: number, pages: number): PrepareOp {
  return { name: "operations/1", state, pagesDone, pages, error: "" };
}

describe("prepareText", () => {
  it("says nothing for no operation or a done one", () => {
    expect(prepareText(null)).toBe("");
    expect(prepareText(op(OperationState.DONE, 9, 9))).toBe("");
  });
});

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

  // This version can't upload from the browser, so Upload pages prints the commands that send the
  // missing pages, prefilled with the datasheet's URL and the PDF's file name.
  it("prints a push command for each run of missing pages when Upload pages is pressed", async () => {
    const f = fake(record({ fileName: "txb0104.pdf" }));
    const el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-upload")).toBeTruthy());
    expect(el.querySelector(".pv-upload-help")).toBeNull();
    (el.querySelector(".pv-upload") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector(".pv-upload-help")).toBeTruthy());
    expect(el.querySelector(".pv-upload-note")?.textContent).toContain("can't upload pages from the browser");
    const cmds = [...el.querySelectorAll(".pv-upload-cmd")].map((c) => c.textContent);
    expect(cmds).toEqual([`agnids push https://agni.example.com/datasheets/${ID} txb0104.pdf --remote https://agni.example.com --pages 21-29`]);
    (el.querySelector(".pv-upload-help .ld-copy") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(f.copied).toEqual(cmds));
  });

  it("names a placeholder for the PDF when the datasheet records no file name", async () => {
    const el = open(fake(record({ fileName: "" })));
    await vi.waitFor(() => expect(el.querySelector(".pv-upload")).toBeTruthy());
    (el.querySelector(".pv-upload") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector(".pv-upload-cmd")).toBeTruthy());
    expect(el.querySelector(".pv-upload-cmd")?.textContent).toContain(" <file.pdf> --remote ");
    expect(el.querySelector(".pv-upload-help")?.textContent).toContain("Replace <file.pdf> with the PDF's path.");
  });

  it("offers no upload once every page is read", async () => {
    const f = fake(record({ pagesPresent: 50 }));
    f.deps.store.listDatasheetPages = async () => ({ pages: Array.from({ length: 50 }, (_, i) => ({ number: i + 1, part: { hash: "page-1" } as never })) });
    const el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-title")).toBeTruthy());
    expect(el.querySelector(".pv-upload")).toBeNull();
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

// A datasheet pushed with --no-pdf, or whose PDF blob went. The page still shows each extracted page's
// words and regions, and the facts citing it, with a link to the source and Attach PDF.
describe("a pushed datasheet whose PDF is not stored", () => {
  const notStored = () => record({ pdfStored: false, pdfUri: "" });

  it("says so, links the source, and shows an extracted page's words and regions", async () => {
    const f = fake(notStored());
    const el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-nopdf")).toBeTruthy());
    expect(el.querySelector(".pv-nopdf-label")?.textContent).toBe("PDF not stored here.");
    expect(el.querySelector(".pv-source")?.getAttribute("href")).toBe("https://example.com/txb0104.pdf");
    expect(el.querySelector(".pv-attach")?.textContent).toContain("Attach PDF");
    await vi.waitFor(() => expect(regions(el)).toEqual(["p1.t1"]));
    expect([...el.querySelectorAll(".pv-text")].map((t) => t.textContent)).toEqual(["SYNTH0104 page 1"]);
    expect(sheet(el)?.style.aspectRatio).toBe(`${W} / ${H}`);
    expect(f.loaded).toEqual([]);
    expect(f.renders).toEqual([]);
  });

  it("says a gap page has nothing to show without the PDF", async () => {
    const el = open(fake(notStored()));
    await vi.waitFor(() => expect(el.querySelector(".pv-span-gap")).toBeTruthy());
    (el.querySelector(".pv-span-gap") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector(".pv-nopage")?.textContent).toBe("Page 21 is not extracted yet, and this server does not keep the PDF."));
    expect(sheet(el)).toBeNull();
  });

  it("lists the facts citing it, each opening its page and region with the cited words", async () => {
    const f = fake(notStored());
    const spec = (mpn: string, rows: { symbol: string; page: number; region: string; doc: string; max?: number }[]) =>
      createMsg(PartSpecSchema, {
        mpn,
        docs: [
          { id: "ds1", contentHash: `sha256:${ID}`, title: "SCES520" },
          { id: "other", contentHash: "sha256:someotherpdf", title: "app note" },
        ],
        parameters: rows.map((r) => ({ symbol: r.symbol, unit: "V", value: { max: r.max ?? 3.6 }, prov: { docRef: r.doc, page: r.page }, attributes: { region: r.region } })),
      });
    f.specs = [
      spec("TXB0104PWR", [
        { symbol: "VCCA", page: 5, region: "p5.t1", doc: "ds1" },
        { symbol: "VIH", page: 2, region: "p2.x1", doc: "ds1", max: 5.5 },
        // An app note's row cites another PDF, so it is not this datasheet's fact.
        { symbol: "VOH", page: 1, region: "", doc: "other" },
      ]),
    ];
    f.drafts = [
      { mpn: "TXB0104RUTR", spec: spec("TXB0104RUTR", [{ symbol: "VCCB", page: 31, region: "p31.t1", doc: "ds1" }]) },
      // A draft for a part this datasheet does not name is left out.
      { mpn: "LM1117", spec: spec("LM1117", [{ symbol: "VIN", page: 3, region: "", doc: "ds1" }]) },
    ];
    const el = open(f);
    const facts = () =>
      [...el.querySelectorAll(".pv-fact")].map((b) => [".pv-fact-name", ".pv-fact-val", ".pv-fact-part", ".pv-cite"].map((c) => b.querySelector(c)?.textContent).join(" | "));
    await vi.waitFor(() => expect(facts().length).toBe(3));
    expect(facts()).toEqual([
      "VIH | max 5.5 V | TXB0104PWR, published | page 2, p2.x1",
      "VCCA | max 3.6 V | TXB0104PWR, published | page 5, p5.t1",
      "VCCB | max 3.6 V | TXB0104RUTR, draft | page 31, p31.t1",
    ]);
    // A fact opens its page with its region selected, and quotes the region's words once the page is read.
    (el.querySelectorAll(".pv-fact")[0] as HTMLButtonElement).click();
    await vi.waitFor(() => expect(sheet(el)?.dataset.page).toBe("2"));
    await vi.waitFor(() => expect(el.querySelector(".pv-text.selected")?.textContent).toBe("SYNTH0104 page 2"));
    expect(el.querySelectorAll(".pv-fact")[0].querySelector(".pv-quote")?.textContent).toBe("SYNTH0104 page 2");
    (el.querySelectorAll(".pv-fact")[2] as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector('.pv-region.selected')?.getAttribute("data-region")).toBe("p31.t1"));
  });

  it("refuses to attach a PDF whose SHA-256 is not the datasheet's, and sends nothing", async () => {
    const f = fake(notStored());
    const el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-attach input")).toBeTruthy());
    const wrong = makePdf(50, "OTHER");
    const sha = createHash("sha256").update(wrong).digest("hex");
    const input = el.querySelector(".pv-attach input") as HTMLInputElement;
    Object.defineProperty(input, "files", { configurable: true, value: [new File([wrong as BlobPart], "other.pdf")] });
    input.dispatchEvent(new Event("change", { bubbles: true }));
    await vi.waitFor(() => expect(el.querySelector(".pv-attach-error")).toBeTruthy());
    expect(el.querySelector(".pv-attach-error")?.textContent).toBe(`other.pdf is not this datasheet's PDF. Its SHA-256 is ${sha}, and the datasheet's is ${ID}.`);
    expect(f.uploads).toEqual([]);
  });

  it("attaches the datasheet's own PDF, then shows it", async () => {
    const pdf = makePdf(50);
    const id = createHash("sha256").update(pdf).digest("hex");
    let rec = record({ name: `datasheets/${id}`, contentHash: `sha256:${id}`, pdfStored: false, pdfUri: "" });
    const f = fake(rec);
    f.deps.store.getDatasheet = async () => rec;
    f.deps.store.uploadDatasheetBlobs = async (req) => {
      f.uploads.push({ pdf: req.pdf, contentHash: req.contentHash, prepare: req.prepare });
      rec = { ...rec, pdfStored: true, pdfUri: `/datasheets/pushed/${id}/pdf` };
      return {};
    };
    const el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-attach input")).toBeTruthy());
    const input = el.querySelector(".pv-attach input") as HTMLInputElement;
    Object.defineProperty(input, "files", { configurable: true, value: [new File([pdf as BlobPart], "txb0104.pdf")] });
    input.dispatchEvent(new Event("change", { bubbles: true }));
    await vi.waitFor(() => expect(f.uploads.length).toBe(1));
    expect(f.uploads[0].contentHash).toBe(`sha256:${id}`);
    expect(f.uploads[0].pdf.byteLength).toBe(pdf.byteLength);
    await vi.waitFor(() => expect(f.loaded).toEqual([`/datasheets/pushed/${id}/pdf`]));
    await vi.waitFor(() => expect(f.renders).toContain(1));
    expect(el.querySelector(".pv-nopdf")).toBeNull();
    expect(el.querySelector(".pv-attach-ok")?.textContent).toBe("Attached txb0104.pdf.");
  });

  // An attached PDF asks the server to read its pages, and the page follows the operation until it
  // is done, then reads the datasheet again so the new pages show (agni issue 2577).
  it("asks the server to read an attached PDF's pages and follows its progress", async () => {
    const pdf = makePdf(50);
    const id = createHash("sha256").update(pdf).digest("hex");
    let rec = record({ name: `datasheets/${id}`, contentHash: `sha256:${id}`, pdfStored: false, pdfUri: "" });
    const f = fake(rec);
    let reads = 0;
    f.deps.store.getDatasheet = async () => {
      reads++;
      return rec;
    };
    f.deps.store.uploadDatasheetBlobs = async (req) => {
      f.uploads.push({ pdf: req.pdf, contentHash: req.contentHash, prepare: req.prepare });
      rec = { ...rec, pdfStored: true, pdfUri: `/datasheets/pushed/${id}/pdf` };
      f.ops = [op(OperationState.RUNNING, 3, 9)];
      return { operation: "operations/1" };
    };
    vi.useFakeTimers({ shouldAdvanceTime: true });
    try {
      const el = open(f);
      await vi.waitFor(() => expect(el.querySelector(".pv-attach input")).toBeTruthy());
      const input = el.querySelector(".pv-attach input") as HTMLInputElement;
      Object.defineProperty(input, "files", { configurable: true, value: [new File([pdf as BlobPart], "txb0104.pdf")] });
      input.dispatchEvent(new Event("change", { bubbles: true }));
      await vi.waitFor(() => expect(f.uploads.length).toBe(1));
      expect(f.uploads[0].prepare).toBe(true);
      await vi.waitFor(() => expect(el.querySelector(".pv-prepare")?.textContent).toBe("Reading pages on the server: 3 of 9."));
      const before = reads;
      f.ops = [op(OperationState.DONE, 9, 9)];
      await vi.advanceTimersByTimeAsync(2500);
      await vi.waitFor(() => expect(reads).toBeGreaterThan(before));
      await vi.waitFor(() => expect(el.querySelector(".pv-prepare")).toBeNull());
    } finally {
      vi.useRealTimers();
    }
  });

  // A datasheet whose PDF is stored and pages are missing shows the operation an earlier attach left.
  it("shows a queued or failed preparing on open", async () => {
    const f = fake();
    f.ops = [op(OperationState.QUEUED, 0, 0)];
    let el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-prepare")?.textContent).toContain("Queued to be read on the server"));
    document.body.replaceChildren();
    const g = fake();
    g.ops = [{ ...op(OperationState.FAILED, 0, 9), error: "pdf2doc: page 21 is a scanned image" }];
    el = open(g);
    await vi.waitFor(() => expect(el.querySelector(".pv-prepare")?.textContent).toBe("The server could not read the pages: pdf2doc: page 21 is a scanned image"));
    // A whole datasheet asks nothing about preparing.
    document.body.replaceChildren();
    const h = fake(record({ pageCount: READ.length }));
    open(h);
    await new Promise((r) => setTimeout(r, 20));
    expect(h.opCalls).toBe(0);
  });

  // A pushed datasheet is transcribed in the workbench, as a mounted PDF is (agni issue 2595).
  it("opens the workbench over the datasheet from Transcribe values", async () => {
    const f = fake();
    const el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-transcribe")).toBeTruthy());
    (el.querySelector(".pv-transcribe") as HTMLButtonElement).click();
    expect(f.transcribed).toEqual([`datasheets/${ID}`]);
  });

  it("offers no transcribing with no PDF and no page read", async () => {
    const el = open(fake(record({ pdfStored: false, pdfUri: "" })));
    await vi.waitFor(() => expect(el.querySelector(".pv-title")).toBeTruthy());
    expect(el.querySelector(".pv-transcribe")).toBeTruthy();
    document.body.replaceChildren();
    const g = fake(record({ pdfStored: false, pdfUri: "", pagesPresent: 0 }));
    g.deps.store.listDatasheetPages = async () => ({ pages: [] });
    const bare = open(g);
    await vi.waitFor(() => expect(bare.querySelector(".pv-title")).toBeTruthy());
    expect(bare.querySelector(".pv-transcribe")).toBeNull();
  });

  it("shows the server's refusal of the PDF", async () => {
    const pdf = makePdf(4);
    const id = createHash("sha256").update(pdf).digest("hex");
    const f = fake(record({ name: `datasheets/${id}`, contentHash: `sha256:${id}`, pdfStored: false, pdfUri: "" }));
    f.deps.store.uploadDatasheetBlobs = async () => {
      throw new ConnectError("the PDF has 4 pages, not 50", Code.InvalidArgument);
    };
    const el = open(f);
    await vi.waitFor(() => expect(el.querySelector(".pv-attach input")).toBeTruthy());
    const input = el.querySelector(".pv-attach input") as HTMLInputElement;
    Object.defineProperty(input, "files", { configurable: true, value: [new File([pdf as BlobPart], "x.pdf")] });
    input.dispatchEvent(new Event("change", { bubbles: true }));
    await vi.waitFor(() => expect(el.querySelector(".pv-attach-error")?.textContent).toBe("The server refused the PDF: the PDF has 4 pages, not 50"));
  });
});
