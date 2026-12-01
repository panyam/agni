// The schematic-board agreement lists open as a dock panel beside the sheet they are about, and a
// second click on the chip puts them away (agni issue 2003). Before the fix they opened in a popover
// above the canvas that nothing could move or close, so it covered the sheet. jsdom has no layout,
// so only a browser shows where the panel lands.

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
const overlaps = (a: Box, b: Box): boolean => a.left < b.right - 1 && b.left < a.right - 1 && a.top < b.bottom - 1 && b.top < a.bottom - 1;

describe("the agreement panel", () => {
  it("opens beside the sheet without covering it, and closes from the chip", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector(`${SHEET} svg`, { timeout: 60_000 });
      await page.locator(CHIP).first().click();
      await page.waitForFunction((p) => /[\d,]+ of [\d,]+ parts/.test(document.querySelector(p)?.textContent ?? ""), PANEL, { timeout: 60_000 });
      expect(await page.locator(PANEL).first().evaluate((el) => el.checkVisibility({ visibilityProperty: true })), "the panel is hidden").toBe(true);
      const panel = await box(page, PANEL);
      const sheet = await box(page, SHEET);
      expect(panel, "the panel is not on screen").not.toBeNull();
      expect(sheet, "the sheet is not on screen").not.toBeNull();
      expect(sheet!.right - sheet!.left, "the sheet keeps a usable width").toBeGreaterThan(300);
      expect(overlaps(panel!, sheet!), "the panel covers the sheet").toBe(false);
      expect(await page.locator(CHIP).first().getAttribute("aria-expanded")).toBe("true");

      await page.locator(CHIP).first().click();
      // dockview hides a tab behind another with visibility, so the panel keeps its box.
      await page.waitForFunction((p) => {
        const el = document.querySelector(p);
        return !el || !el.checkVisibility({ visibilityProperty: true });
      }, PANEL, { timeout: 10_000 });
      expect(await page.locator(CHIP).first().getAttribute("aria-expanded")).toBe("false");
    });
  }, 150_000);
});
