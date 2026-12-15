// A part captioned by its library cell rather than its MPN is marked on the drawing (agni issue 2581).
// The design is readers/edif/testdata/caption-vs-mpn.eds, the issue's one-part board. U1's caption
// reads 40012345, the cell's name, and U1's MPN, TLV70033DDCR, is a hidden property. The engine packs
// the caption as kind "cell" with U1 as its part, and the viewer joins it to the MPN Properties read.

import { beforeAll, afterAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";

const base = (): string => inject("baseUrl");

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

const DESIGN = "edif/caption-vs-mpn.eds";

async function open(page: Page, q: string): Promise<void> {
  await page.goto(`${base()}/mounts/${DESIGN}/view?${q}`, { waitUntil: "networkidle" });
  await page.waitForSelector(".sheet-tile", { state: "attached", timeout: 60_000 });
  await page.waitForFunction(() => !document.getElementById("render-busy")?.dataset.busy, null, { timeout: 60_000 });
}

// marked lists each marked caption: its part, its text with the mark, and its hover text. The WebGL
// canvas draws text in #text-overlay and the SVG drawing in #svg-view.
const marked = (page: Page, where = "#text-overlay") =>
  page.$$eval(`${where} text[data-caption-differs]`, (els) =>
    els.map((el) => ({ ref: el.getAttribute("data-caption-differs"), text: el.textContent ?? "", title: el.querySelector("title")?.textContent ?? "" })),
  );

describe("a Cell caption that is not its part's MPN", () => {
  for (const engine of ["server", "wasm"]) {
    it(`keeps the export's caption, marks it, and names the MPN on hover (${engine} engine)`, async () => {
      await withPage(browser, async (page) => {
        await open(page, `mode=webgl${engine === "wasm" ? "&engine=wasm" : ""}`);
        await expect.poll(() => marked(page).then((m) => m.length), { timeout: 30_000 }).toBe(1);
        const [u1] = await marked(page);
        expect(u1.ref).toBe("U1");
        expect(u1.text.startsWith("40012345")).toBe(true);
        expect(u1.text).toContain("≠");
        expect(u1.title).toContain("MPN TLV70033DDCR");
        // The caption takes the pointer, so the browser shows its title on hover.
        expect(await page.locator("text[data-caption-differs=U1]").evaluate((el) => getComputedStyle(el).pointerEvents)).toBe("auto");
      });
    }, 180_000);
  }

  it("marks the caption in the SVG drawing too, and swaps it there by the setting (agni issue 2584)", async () => {
    await withPage(browser, async (page) => {
      await open(page, "mode=svg");
      await expect.poll(() => marked(page, "#svg-view").then((m) => m.length), { timeout: 30_000 }).toBe(1);
      const [u1] = await marked(page, "#svg-view");
      expect(u1.ref).toBe("U1");
      expect(u1.text.startsWith("40012345")).toBe(true);
      expect(u1.title).toContain("MPN TLV70033DDCR");
      await page.click(".highlight-btn");
      await page.locator(".captions-by-mpn").check();
      await expect.poll(() => marked(page, "#svg-view").then((m) => m[0]?.text ?? ""), { timeout: 10_000 }).toMatch(/^TLV70033DDCR/);
      await page.locator(".captions-by-mpn").uncheck();
      await expect.poll(() => marked(page, "#svg-view").then((m) => m[0]?.text ?? ""), { timeout: 10_000 }).toMatch(/^40012345/);
      expect(await marked(page, "#svg-view")).toHaveLength(1);
    });
  }, 180_000);

  for (const renderer of ["svg", "webgl"]) {
    it(`marks the caption in a sheet view beside the canvas (${renderer}, agni issue 2584)`, async () => {
      await withPage(browser, async (page) => {
        await open(page, "mode=svg&devpage=1");
        await page.waitForFunction(() => "__agniViewerPage" in window, null, { timeout: 60_000 });
        type Api = { location(): { sheet: string }; openSheetView(s: string, r: string): Promise<{ id: string }> };
        const view = await page.evaluate(async (r) => {
          const api = (window as unknown as { __agniViewerPage: Api }).__agniViewerPage;
          return api.openSheetView(api.location().sheet, r);
        }, renderer);
        const inView = `[data-sheetview="${view.id}"]`;
        await expect.poll(() => marked(page, inView).then((m) => m.length), { timeout: 30_000 }).toBe(1);
        const [u1] = await marked(page, inView);
        expect(u1.ref).toBe("U1");
        expect(u1.title).toContain("MPN TLV70033DDCR");
      });
    }, 180_000);
  }

  it("draws the MPN instead when the reader captions parts by MPN, and the export's text again after", async () => {
    await withPage(browser, async (page) => {
      await open(page, "mode=webgl");
      await expect.poll(() => marked(page).then((m) => m.length), { timeout: 30_000 }).toBe(1);
      await page.click(".highlight-btn");
      await page.locator(".captions-by-mpn").check();
      await expect.poll(() => marked(page).then((m) => m[0]?.text ?? ""), { timeout: 10_000 }).toMatch(/^TLV70033DDCR/);
      expect((await marked(page))[0].title).toContain("40012345");
      await page.locator(".captions-by-mpn").uncheck();
      await expect.poll(() => marked(page).then((m) => m[0]?.text ?? ""), { timeout: 10_000 }).toMatch(/^40012345/);
      expect(await marked(page)).toHaveLength(1);
    });
  }, 180_000);
});
