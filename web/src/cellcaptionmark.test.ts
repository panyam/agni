// @vitest-environment jsdom
import { describe, expect, it } from "vitest";
import { markCaption, unmarkCaption } from "./cellcaption.js";

const SVGNS = "http://www.w3.org/2000/svg";

// A marked caption shows its note, and unmarking puts the export's text back with no trace (agni
// issues 2581, 2584).
describe("markCaption and unmarkCaption", () => {
  it("marks a caption with its note, then leaves it as it was", () => {
    const t = document.createElementNS(SVGNS, "text") as SVGElement;
    t.textContent = "40012345";
    const before = t.outerHTML;
    markCaption(t, { refDes: "U1", caption: "40012345", mpn: "TLV70033DDCR", text: "40012345", title: "U1: MPN TLV70033DDCR." });
    expect(t.getAttribute("data-caption-differs")).toBe("U1");
    expect(t.querySelector("tspan.caption-mark")?.textContent).toContain("≠");
    expect(t.querySelector("title")?.textContent).toBe("U1: MPN TLV70033DDCR.");
    expect(t.style.pointerEvents).toBe("auto");
    unmarkCaption(t, (el) => (el.textContent = "40012345"));
    expect(t.outerHTML).toBe(before);
  });
});

// An SVG drawing's Cell captions are marked in place, swapped in MPN mode, and put back when the
// marks are cleared (agni issue 2584). A caption that already names its MPN is left alone.
describe("markSvgCaptions", () => {
  const drawing = () => {
    const host = document.createElement("div");
    host.innerHTML =
      `<svg xmlns="${SVGNS}"><g data-caption-ref="U1"><text>40012345</text></g>` +
      `<g data-caption-ref="R1"><text>RC0402-10K</text></g><text>U1</text></svg>`;
    return host;
  };
  const mpns: Record<string, string> = { U1: "TLV70033DDCR", R1: "RC0402-10K" };
  const mpnOf = (r: string) => mpns[r];
  const u1 = (host: HTMLElement) => host.querySelector('g[data-caption-ref="U1"] text')!;

  it("marks U1 alone, swaps it in MPN mode, and puts it back", async () => {
    const { markSvgCaptions } = await import("./cellcaption.js");
    const host = drawing();
    const before = host.innerHTML;
    expect(markSvgCaptions(host, mpnOf, "export")).toBe(1);
    expect(u1(host).getAttribute("data-caption-differs")).toBe("U1");
    expect(host.querySelectorAll("[data-caption-differs]")).toHaveLength(1);
    expect(markSvgCaptions(host, mpnOf, "mpn")).toBe(1);
    expect(u1(host).textContent?.startsWith("TLV70033DDCR")).toBe(true);
    expect(markSvgCaptions(host, null, "export")).toBe(0);
    expect(host.innerHTML).toBe(before);
  });
});
