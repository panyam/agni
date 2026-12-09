// A board view popped out into its own window, for a second monitor (agni issue 2175). The view keeps
// working there: a part clicked in the window selects it on the schematic in the page, and a net
// selected on the schematic lights on the board in the window. Dock brings it back, a WebGL view
// draws again on a fresh canvas, and a reload opens no window.
//
// The board is the cross-probe cut of Jetson (examples/cross-probe-project).

import { beforeAll, afterAll, describe, expect, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";
import { LAYER_POP, PANE, clearPoint, firstClear, lit, openBeside, openViewer, picked, pressOver } from "./picks.js";

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

// panelsRow is the Panels menu's row for the board view, with the menu open.
async function panelsRow(page: Page) {
  await page.locator(".dock-panels-btn").click();
  return page.locator(".dock-panels-row", { hasText: /Board/ }).last();
}

// popOut pops the board view out from its ⧉ in the Panels menu, and returns the window it opened.
async function popOut(page: Page): Promise<Page> {
  const row = await panelsRow(page);
  const [popup] = await Promise.all([page.waitForEvent("popup", { timeout: 15_000 }), row.locator(".dock-panels-popout").click()]);
  await popup.waitForSelector(PANE, { timeout: 15_000 });
  return popup;
}

// dockBack docks the view again from its row in the Panels menu, and waits for the window to close.
async function dockBack(page: Page, popup: Page): Promise<void> {
  const row = await panelsRow(page);
  await Promise.all([popup.waitForEvent("close", { timeout: 15_000 }), row.locator(".dock-panels-popout").click()]);
  await page.waitForSelector(PANE, { timeout: 15_000 });
}

// sharedNet names a net the schematic on the page and the board in the window both draw, with a point
// on the schematic that picks it alone.
async function sharedNet(page: Page, popup: Page): Promise<string> {
  const nets = (p: Page, sel: string) => p.$$eval(`${sel} [data-kind="net"][data-net]`, (es) => [...new Set(es.map((e) => e.getAttribute("data-net")!))]);
  const onBoard = new Set(await nets(popup, PANE));
  const both = (await nets(page, "#svg-view")).filter((n) => onBoard.has(n));
  for (const n of both) {
    if (await clearPoint(page, `#svg-view [data-kind="net"][data-net="${n}"]`, n, "net").catch(() => null)) return n;
  }
  throw new Error(`no net of ${both.length} the schematic and the board share has a clear point`);
}

describe("a board view popped out", () => {
  it("selects across the windows both ways, docks back, and opens no window on reload", async () => {
    await withPage(browser, async (page) => {
      await openViewer(page, "probe/boards/jetson-cut");
      await openBeside(page, "Board");
      await page.waitForSelector(`${PANE} .picks-front`, { timeout: 30_000 });
      const popup = await popOut(page);
      expect(await page.locator(PANE).count()).toBe(0);
      await popup.waitForSelector(`${PANE} .picks-front`, { timeout: 30_000 });
      // The window has the page's styles and theme.
      expect(await popup.evaluate(() => document.documentElement.dataset.theme)).toBe("light");
      expect(await popup.evaluate(() => getComputedStyle(document.querySelector(".sheetview-canvas")!).position)).not.toBe("static");

      // A part clicked on the board in the window is selected in the page and lit on its schematic.
      const part = await firstClear(popup, `${PANE} .picks-front`);
      await popup.mouse.click(part.x, part.y);
      await picked(page, part.ref);
      await lit(page, "#svg-view");

      // A net picked on the schematic lights on the board in the window: the window's highlight is
      // drawn again, for the net, once the page has selected it.
      const overlay = (p: Page) => p.evaluate((pane) => document.querySelector(`${pane} .highlight-overlay`)?.innerHTML ?? "", PANE);
      const partOverlay = await overlay(popup);
      expect(partOverlay).not.toBe("");
      const net = await sharedNet(page, popup);
      const onNet = await clearPoint(page, `#svg-view [data-kind="net"][data-net="${net}"]`, net, "net");
      await page.mouse.click(onNet.x, onNet.y);
      await picked(page, net);
      await expect.poll(() => overlay(popup), { timeout: 30_000 }).not.toBe(partOverlay);
      expect(await popup.evaluate((pane) => document.querySelectorAll(`${pane} .highlight-overlay svg *`).length, PANE)).toBeGreaterThan(0);

      await dockBack(page, popup);
      expect(await page.locator(`${PANE} .picks-front`).count()).toBeGreaterThan(0);

      let opened = false;
      page.on("popup", () => (opened = true));
      await page.reload({ waitUntil: "networkidle" });
      await page.waitForSelector("#svg-view svg", { timeout: 30_000 });
      await page.waitForTimeout(1500);
      expect(opened).toBe(false);
    });
  }, 240_000);

  // The page's keys reach the window (agni issue 2243). L opens the layer popup in the window, M turns
  // Measure on for the board there, and N draws the net names on its copper.
  it("takes the board keys in the window", async () => {
    await withPage(browser, async (page) => {
      await openViewer(page, "probe/boards/jetson-cut");
      await openBeside(page, "Board");
      await page.waitForSelector(`${PANE} .picks-front`, { timeout: 30_000 });
      const popup = await popOut(page);
      await popup.waitForSelector(`${PANE} .picks-front`, { timeout: 30_000 });

      await pressOver(popup, PANE, "l");
      await popup.waitForSelector(LAYER_POP, { timeout: 10_000 });
      expect(await page.locator(LAYER_POP).count()).toBe(0);
      await popup.keyboard.press("Escape");
      await popup.waitForSelector(LAYER_POP, { state: "detached", timeout: 10_000 }).catch(() => popup.waitForSelector(LAYER_POP, { state: "hidden", timeout: 10_000 }));

      await pressOver(popup, PANE, "m");
      await popup.waitForFunction((p) => document.querySelector<HTMLElement>(p)?.dataset.measuring === "true", PANE, { timeout: 10_000 });
      await popup.keyboard.press("Escape");

      await pressOver(popup, PANE, "n");
      await popup.waitForFunction((p) => document.querySelector<HTMLElement>(`${p} .net-labels`)?.dataset.netLabelsMs !== undefined, PANE, { timeout: 60_000 });
    });
  }, 240_000);

  it("draws a WebGL view again after it docks back", async () => {
    await withPage(browser, async (page) => {
      await openViewer(page, "probe/boards/jetson-cut");
      await openBeside(page, "Board");
      await page.locator(`${PANE} .sheetview-renderer input`).check();
      await page.waitForFunction((p) => Number(document.querySelector<HTMLElement>(`${p} canvas.sheetview-gl`)?.dataset.draws ?? 0) > 0, PANE, { timeout: 60_000 });
      const popup = await popOut(page);
      await popup.waitForFunction((p) => Number(document.querySelector<HTMLElement>(`${p} canvas.sheetview-gl`)?.dataset.draws ?? 0) > 0, PANE, { timeout: 60_000 });
      const before = await popup.evaluate((p) => document.querySelector(`${p} canvas.sheetview-gl`) !== null, PANE);
      expect(before).toBe(true);
      await dockBack(page, popup);
      // The view's canvas is a fresh one, made in the page, and it draws.
      await page.waitForFunction((p) => Number(document.querySelector<HTMLElement>(`${p} canvas.sheetview-gl`)?.dataset.draws ?? 0) > 0, PANE, { timeout: 60_000 });
      const lost = await page.evaluate((p) => document.querySelector<HTMLCanvasElement>(`${p} canvas.sheetview-gl`)!.getContext("webgl2")?.isContextLost() ?? true, PANE);
      expect(lost).toBe(false);
    });
  }, 240_000);
});
