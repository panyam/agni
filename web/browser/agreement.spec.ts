// The schematic-board agreement lists open as a dock panel (agni issue 2003), in the Compare drawer on
// the right (agni issue 2257). Before agni issue 2003 they opened in a popover above the canvas that
// nothing could move or close. A press on the chip compares and never puts the panel away (agni
// issue 2188). jsdom has no layout, so only a browser shows where the panel lands.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";

const base = (): string => inject("baseUrl");
const SHEET = "#svg-view";
const CHIP = '[data-action="agreement"]';
const PANEL = "[data-agreement]";

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

type Box = { left: number; top: number; right: number; bottom: number };
const box = (page: Page, sel: string): Promise<Box | null> =>
  page.evaluate((s) => {
    const el = document.querySelector(s);
    if (!el) return null;
    const r = el.getBoundingClientRect();
    if (r.width === 0 || r.height === 0) return null;
    return { left: r.left, top: r.top, right: r.right, bottom: r.bottom };
  }, sel);
const visible = (page: Page): Promise<boolean> =>
  page.locator(PANEL).first().evaluate((el) => el.checkVisibility({ visibilityProperty: true }));
const PARTS = /[\d,]+ of [\d,]+ parts/;
// comparisons counts the page's DiffDesigns calls from now on.
function comparisons(page: Page): () => number {
  let n = 0;
  page.on("request", (r) => {
    if (r.url().includes("DiffDesigns")) n++;
  });
  return () => n;
}
const overlaps = (a: Box, b: Box): boolean => a.left < b.right - 1 && b.left < a.right - 1 && a.top < b.bottom - 1 && b.top < a.bottom - 1;

describe("the agreement panel", () => {
  // The open drawer covers the chip at the right of the canvas bar, so the panel's Refresh compares
  // again (agni issue 2257).
  it("opens in the Compare drawer at the right of the sheet, and Refresh compares again and leaves it open", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector(`${SHEET} svg`, { timeout: 60_000 });
      const count = comparisons(page);
      await page.locator(CHIP).first().click();
      await page.waitForFunction((p) => /[\d,]+ of [\d,]+ parts/.test(document.querySelector(p)?.textContent ?? ""), PANEL, { timeout: 60_000 });
      expect(await page.locator(PANEL).first().evaluate((el) => el.checkVisibility({ visibilityProperty: true })), "the panel is hidden").toBe(true);
      const panel = await box(page, PANEL);
      const sheet = await box(page, SHEET);
      expect(panel, "the panel is not on screen").not.toBeNull();
      expect(sheet, "the sheet is not on screen").not.toBeNull();
      expect(sheet!.right - sheet!.left, "the sheet keeps a usable width").toBeGreaterThan(300);
      expect(await page.locator(PANEL).first().evaluate((el) => el.closest(".dock-drawer") !== null), "the panel sits in a drawer").toBe(true);
      expect(panel!.left, "the drawer opens at the sheet's right").toBeGreaterThan((sheet!.left + sheet!.right) / 2);
      expect(overlaps(panel!, { ...sheet!, right: (sheet!.left + sheet!.right) / 2 }), "the panel covers the sheet's left half").toBe(false);
      expect(await page.locator(CHIP).first().getAttribute("aria-expanded")).toBe("true");

      const first = count();
      expect(first, "the first press compares").toBeGreaterThan(0);

      expect(await page.locator(`${PANEL} [data-action="agreement-compare"]`).first().textContent()).toBe("Refresh");
      await page.locator(`${PANEL} [data-action="agreement-compare"]`).first().click();
      await expect.poll(count, { message: "Refresh compares again" }).toBeGreaterThan(first);
      await page.waitForFunction((p) => /[\d,]+ of [\d,]+ parts/.test(document.querySelector(p)?.textContent ?? ""), PANEL, { timeout: 60_000 });
      expect(await visible(page), "Refresh leaves the panel open").toBe(true);
      expect(await page.locator(CHIP).first().getAttribute("aria-expanded")).toBe("true");
      expect(await page.locator(`${PANEL} [data-action="agreement-compare"]`).first().textContent()).toBe("Refresh");
    });
  }, 150_000);

  // agni issue 2188: the saved layout brings the panel back in its drawer, and empty. It offers
  // Compare, and a press on the chip opens the drawer and fills it, rather than putting it away.
  it("fills an open, empty panel from one press on the chip, and compares nothing before", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector(`${SHEET} svg`, { timeout: 60_000 });
      await page.locator(CHIP).first().click();
      await page.waitForFunction((p) => /[\d,]+ of [\d,]+ parts/.test(document.querySelector(p)?.textContent ?? ""), PANEL, { timeout: 60_000 });

      const count = comparisons(page);
      await page.reload({ waitUntil: "networkidle" });
      await page.waitForSelector(`${SHEET} svg`, { timeout: 60_000 });
      await expect.poll(() => page.locator(`${PANEL} [data-action="agreement-compare"]`).first().textContent(), { message: "the panel comes back empty" }).toBe("Compare");
      expect(count(), "opening the design compares nothing").toBe(0);

      await page.locator(CHIP).first().click();
      await page.waitForFunction((p) => /[\d,]+ of [\d,]+ parts/.test(document.querySelector(p)?.textContent ?? ""), PANEL, { timeout: 60_000 });
      expect(await visible(page), "the press leaves the panel open").toBe(true);
      expect(PARTS.test((await page.locator(PANEL).first().textContent()) ?? "")).toBe(true);
    });
  }, 150_000);
});
