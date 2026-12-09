// With ?parts=1 a WebGL canvas reads each schematic sheet from its part (agni issue 2240): GetParts
// lists the sheets once, and each sheet's packed drawing comes from /parts/{hash}, so the page sends
// no GetSheet for a sheet. The design is a KiCad hierarchy, so switching sheets fetches another part.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";
import { showPanel } from "./panels.js";

const base = (): string => inject("baseUrl");

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

// drawnCount is how many first draws of the canvas the page has marked.
async function drawnCount(page: Page): Promise<number> {
  return page.evaluate(() => performance.getEntriesByName("agni:sheet-drawn").filter((e) => ((e as PerformanceMark).detail as { view?: string } | null)?.view === "canvas").length);
}

describe("sheets from their parts", () => {
  it("draws each sheet from its part, with no GetSheet", async () => {
    await withPage(browser, async (page) => {
      const asked: string[] = [];
      page.on("request", (r) => {
        const p = new URL(r.url()).pathname;
        if (p.endsWith("/GetSheet") || p.endsWith("/GetParts") || p.startsWith("/parts/")) asked.push(p.startsWith("/parts/") ? "/parts/" : p.slice(p.lastIndexOf("/")));
      });
      await page.goto(`${base()}/mounts/kicad/hier_numeric_root.kicad_sch/view?mode=webgl&parts=1`, { waitUntil: "networkidle" });
      await page.waitForFunction(() => performance.getEntriesByName("agni:sheet-drawn").length > 0, null, { timeout: 60_000 });
      const first = asked.filter((a) => a === "/parts/").length;
      expect(first, `requests: ${asked.join(" ")}`).toBeGreaterThan(0);

      const before = await drawnCount(page);
      await showPanel(page, "overview");
      await page.locator(".sheet-tile", { hasText: /^IO$/ }).click();
      await page.waitForFunction(() => document.querySelector(".sheet-tile.active .sheet-tile-name")?.textContent === "IO", null, { timeout: 30_000 });
      await page.waitForLoadState("networkidle", { timeout: 30_000 });
      expect(await drawnCount(page)).toBeGreaterThanOrEqual(before);
      expect(asked.filter((a) => a === "/parts/").length, `requests: ${asked.join(" ")}`).toBeGreaterThan(first);
      expect(asked.filter((a) => a === "/GetParts").length).toBe(1);
      expect(asked).not.toContain("/GetSheet");
    });
  }, 120_000);
});
