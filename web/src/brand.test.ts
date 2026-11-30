// @vitest-environment jsdom
import { describe, expect, it } from "vitest";
import { brandName } from "./brand.js";

// The bundles title their pages with the deployment's name from the shell's meta tag (agni issue
// 1986), and with Agni's own when the shell carries none.
describe("brandName", () => {
  it("reads the shell's brand and falls back to Agni", () => {
    const doc = document.implementation.createHTMLDocument("t");
    expect(brandName(doc)).toBe("Agni");
    const meta = doc.createElement("meta");
    meta.setAttribute("name", "agni-brand");
    meta.setAttribute("content", "Acme EDA");
    doc.head.appendChild(meta);
    expect(brandName(doc)).toBe("Acme EDA");
    meta.setAttribute("content", "  ");
    expect(brandName(doc)).toBe("Agni");
  });
});
