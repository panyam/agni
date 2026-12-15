// @vitest-environment node
import { describe, it, expect } from "vitest";
import { createHash } from "node:crypto";
import { countPdfPages, partNumbers, pushCommand, sha256Hex, shellQuote } from "./adddatasheet.js";
import { makePdf } from "./testpdf.js";

// The browser side of Add a datasheet (agni issue 2578), over a PDF made here. pdf.js's legacy build
// runs in Node, so the page count comes from the same library the workbench loads.
describe("reading a picked PDF", () => {
  it("counts its pages with pdf.js", async () => {
    const { getDocument } = await import("pdfjs-dist/legacy/build/pdf.mjs");
    const pdf = makePdf(7);
    expect(await countPdfPages(getDocument, pdf)).toBe(7);
    // pdf.js was handed a copy, so the bytes still hash.
    expect(pdf.byteLength).toBeGreaterThan(0);
  });

  it("hashes it as the server names it", async () => {
    const pdf = makePdf(3);
    expect(await sha256Hex(pdf)).toBe(createHash("sha256").update(pdf).digest("hex"));
  });
});

describe("the push command", () => {
  const ds = { name: `datasheets/${"c".repeat(64)}` };
  it("names the datasheet's URL, the file, this server and the pages", () => {
    expect(pushCommand("https://ds.example", ds, "txb0104.pdf", 1, 50)).toBe(
      `agnids push https://ds.example/datasheets/${"c".repeat(64)} txb0104.pdf --remote https://ds.example --pages 1-50`,
    );
  });

  it("quotes a file name the shell would split", () => {
    expect(shellQuote("TI TXB0104 (rev B).pdf")).toBe("'TI TXB0104 (rev B).pdf'");
    expect(shellQuote("it's.pdf")).toBe(`'it'\\''s.pdf'`);
  });

  it("splits part numbers on commas and spaces", () => {
    expect(partNumbers(" TXB0104PWR, TXB0104RUTR  TXB0104ZXUR,")).toEqual(["TXB0104PWR", "TXB0104RUTR", "TXB0104ZXUR"]);
  });
});
