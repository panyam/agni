// blankPage stands in for a PDF's raster when the server keeps a pushed datasheet's pages but not its
// PDF (agni issue 2595). It is a white sheet of the page's size with each text block written where it
// sits, so a person can find and box a table on it, and the workbench's overlay, zoom and drawing work
// on it as on a rendered page.
import type { Page } from "./gen/agni/v1/doc/doc_pb.js";
import type { RenderedPage } from "./pdfsource.js";

// blankPage draws page at scale device pixels per PDF point. A page with no size yet, one whose part
// has not arrived, gives null.
export function blankPage(page: Page | undefined, scale: number): RenderedPage | null {
  if (!page || page.width <= 0 || page.height <= 0) return null;
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(page.width * scale);
  canvas.height = Math.round(page.height * scale);
  // jsdom has no 2D context, and a page with none still carries its size for the overlay.
  let ctx: CanvasRenderingContext2D | null = null;
  try {
    ctx = canvas.getContext("2d");
  } catch {
    ctx = null;
  }
  if (ctx) {
    ctx.fillStyle = "#fff";
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.fillStyle = "#555";
    ctx.textBaseline = "top";
    for (const tb of page.textBlocks) {
      const b = tb.bbox;
      if (!b || !tb.text) continue;
      const size = Math.max(6, Math.min(b.height, 12)) * scale;
      ctx.font = `${size}px sans-serif`;
      ctx.fillText(tb.text, b.x * scale, b.y * scale, b.width * scale);
    }
  }
  return { pageNumber: page.number, canvas, widthPts: page.width, heightPts: page.height, scale };
}
