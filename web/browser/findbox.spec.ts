// The find box (agni issue 2035). jsdom has no dock, no drawing and no inventory read, so only a
// browser shows / putting the cursor in the box on a real page, the list filling from the design's
// names as the reader types, and Enter lighting the match on the board. The design is the gate's cut
// of Jetson, drawn in SVG on headless Chrome.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";

const base = (): string => inject("baseUrl");
const NET = "/USB Debug, PD/FTDI_3V3";

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

async function openBoard(page: Page): Promise<void> {
  await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg&sheet=board`, { waitUntil: "networkidle" });
  await page.waitForSelector("#svg-view svg", { timeout: 30_000 });
}

// lit is what the page last asked the drawing to light.
const lit = (page: Page) => page.evaluate(() => (document.querySelector("[data-highlight]") as HTMLElement | null)?.dataset.highlight ?? "");

describe("the find box", () => {
  it("finds a net as the reader types and lights it on Enter", async () => {
    await withPage(browser, async (page) => {
      await openBoard(page);
      await page.locator("#svg-view").click({ position: { x: 5, y: 5 } });
      await page.keyboard.press("/");
      expect(await page.evaluate(() => document.activeElement?.classList.contains("find-input"))).toBe(true);
      await page.keyboard.type("ftdi_3v3");
      await page.waitForSelector(".find-row", { timeout: 30_000 });
      expect(await page.locator(".find-row .find-label").first().innerText()).toBe(NET);
      await page.keyboard.press("Enter");
      await page.waitForFunction((net) => (document.querySelector("[data-highlight]") as HTMLElement | null)?.dataset.highlight?.includes(JSON.stringify(net)), NET, { timeout: 30_000 });
    });
  }, 90_000);

  it("lights every match of a pattern at once", async () => {
    await withPage(browser, async (page) => {
      await openBoard(page);
      await page.locator("#svg-view").click({ position: { x: 5, y: 5 } });
      await page.keyboard.press("/");
      await page.keyboard.type("*UART3_DEBUG*");
      await page.waitForSelector(".find-row", { timeout: 30_000 });
      const count = Number(await page.locator(".find-box").getAttribute("data-find-count"));
      expect(count).toBeGreaterThan(1);
      const names = await page.locator(".find-row[data-kind='net'] .find-label").allInnerTexts();
      await page.keyboard.press("Enter");
      await page.waitForFunction((n) => {
        const h = (document.querySelector("[data-highlight]") as HTMLElement | null)?.dataset.highlight ?? "";
        return n.every((x) => h.includes(JSON.stringify(x)));
      }, names, { timeout: 30_000 });
      expect(names).toEqual(["/USB Debug, PD/UART3_DEBUG.RX", "/USB Debug, PD/UART3_DEBUG.TX"]);
      expect(await lit(page)).not.toContain(JSON.stringify(NET));
    });
  }, 90_000);

  it("finds a net by its letters with gaps (agni issue 2052)", async () => {
    await withPage(browser, async (page) => {
      await openBoard(page);
      await page.locator("#svg-view").click({ position: { x: 5, y: 5 } });
      await page.keyboard.press("/");
      await page.keyboard.type("ftdi3v3");
      await page.waitForSelector(".find-row", { timeout: 30_000 });
      expect(await page.locator(".find-row .find-label").first().innerText()).toBe(NET);
    });
  }, 90_000);

  it("opens a sheet that draws a pattern's matches, and counts the rest (agni issue 2052)", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector("#svg-view svg", { timeout: 30_000 });
      expect(new URL(page.url()).searchParams.get("sheet")).toBeNull();
      await page.locator("#svg-view").click({ position: { x: 5, y: 5 } });
      await page.keyboard.press("/");
      await page.keyboard.type("*GND*");
      await page.waitForSelector(".find-row", { timeout: 30_000 });
      // The engine's pin names come after the find box opens (agni issue 2319), so the count settles
      // once they are in.
      await page.waitForSelector(".find-box:not([data-find-pending])", { timeout: 30_000 });
      expect(await page.locator(".find-box").getAttribute("data-find-count")).toBe("3");
      await page.keyboard.press("Enter");
      await page.waitForSelector(".find-box[data-find-lit]", { timeout: 30_000 });
      expect(await page.locator(".find-box").getAttribute("data-find-lit")).toBe("1/2/1");
      expect(await page.locator(".find-count").innerText()).toBe("1 lit here, 2 on 1 other sheet");
      await page.waitForFunction(() => new URLSearchParams(location.search).get("sheet") === "/USB Debug, PD", undefined, { timeout: 30_000 });
    });
  }, 90_000);
});
