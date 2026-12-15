// pdfrender wraps pdf.js so the region viewer depends on a small, mockable surface instead of the
// library's API and worker wiring. The worker runs entirely in the browser, so nothing about the
// datasheet leaves the deployment boundary (C16).
import { getDocument, GlobalWorkerOptions, type PDFDocumentProxy } from "pdfjs-dist";
import type { PdfSource, RenderedPage } from "./pdfsource.js";
import { countPdfPages, type CountPages } from "./adddatasheet.js";

// build.mjs bundles the pdf.js worker, and agnids serves it at /datasheets/static/pdf.worker.js. It
// loads from the same origin, with no CDN and no network beyond agnids.
GlobalWorkerOptions.workerSrc = "/datasheets/static/pdf.worker.js";

export type { PDFDocumentProxy };
export type { PdfSource, RenderedPage } from "./pdfsource.js";

// loadPdf opens the document. The caller renders pages on demand, one page per navigation or zoom,
// rather than rasterizing the whole document up front.
export async function loadPdf(url: string): Promise<PDFDocumentProxy> {
  return getDocument({ url }).promise;
}

// renderPage rasterizes one page at the given scale (device pixels per PDF point). Each call makes
// its own canvas, so overlapping renders (a burst of zoom clicks) never contend for one canvas. The
// caller discards a stale result.
export async function renderPage(doc: PDFDocumentProxy, pageNumber: number, scale: number): Promise<RenderedPage> {
  const page = await doc.getPage(pageNumber);
  const viewport = page.getViewport({ scale });
  const canvas = document.createElement("canvas");
  canvas.width = Math.ceil(viewport.width);
  canvas.height = Math.ceil(viewport.height);
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("pdfrender: no 2d canvas context");
  await page.render({ canvas, canvasContext: ctx, viewport }).promise;
  const unscaled = page.getViewport({ scale: 1 });
  return { pageNumber, canvas, widthPts: unscaled.width, heightPts: unscaled.height, scale };
}

// rawDatasheetUrl builds the same-origin URL of the source PDF on the raw endpoint
// (/datasheets/raw/<mount>/<path...>), each segment percent-encoded to match the server's decode.
export function rawDatasheetUrl(mount: string, path: string): string {
  const segs = [mount, ...path.split("/")].filter((s) => s !== "").map(encodeURIComponent);
  return "/datasheets/raw/" + segs.join("/");
}

// realPdfSource is the shipped implementation. The composition root (datasheets.ts) passes it to
// the workbench, which knows only the port, so a test supplies a stub without loading pdf.js
// (docsite/content/architecture/web-client.md#a-library-that-cannot-load-is-a-component-that-cannot-be-tested).
export const realPdfSource: PdfSource & { countPages: CountPages } = {
  loadPdf,
  renderPage,
  rawDatasheetUrl,
  // countPages reads a picked PDF's page count for the landing page's Add a datasheet (agni issue
  // 2578).
  countPages: (bytes) => countPdfPages(getDocument, bytes),
};
