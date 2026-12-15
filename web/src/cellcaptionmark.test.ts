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
