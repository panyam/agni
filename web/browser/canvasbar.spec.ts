// The canvas toolbar keeps Back, Forward, the sheet pager and the agreement chip in one place while
// the readout changes (agni issue 2001). The readout names the sheet, so its width changes from one
// sheet to the next. Before the fix the bar was a wrapping flex row, and a long readout pushed the
// controls onto a second row or into the middle. jsdom has no layout, so only a browser shows it.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch } from "./browser.js";

const base = (): string => inject("baseUrl");
const SHEET = "#svg-view";
const CONTROLS = ["selection-back", "selection-forward", "prev-sheet", "next-sheet"].map((a) => `#steps [data-action="${a}"]`);

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

async function openCut(page: Page): Promise<void> {
  await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg`, { waitUntil: "networkidle" });
  await page.waitForSelector(`${SHEET} svg`, { timeout: 60_000 });
  await page.waitForFunction(() => document.querySelector("#steps [data-sheet-place]")?.textContent?.includes(" of "), null, { timeout: 15_000 });
}

// boxes reads where each step control and the agreement chip sit, rounded to whole pixels.
async function boxes(page: Page): Promise<string> {
  return page.evaluate((sels) => {
    return sels
      .map((s) => {
        const el = document.querySelector(s);
        if (!el) throw new Error(`no ${s} on the page`);
        const r = el.getBoundingClientRect();
        return `${s} ${Math.round(r.left)},${Math.round(r.top)} ${Math.round(r.width)}x${Math.round(r.height)}`;
      })
      .join("\n");
  }, [...CONTROLS, "#agreement"]);
}

async function setReadout(page: Page, text: string): Promise<void> {
  await page.evaluate((t) => {
    document.getElementById("readout")!.textContent = t;
  }, text);
}

describe("the canvas toolbar", () => {
  for (const width of [1000, 700]) {
    it(`keeps the step controls in place whatever the readout says, at ${width} px`, async () => {
      const page = await browser.newPage({ viewport: { width, height: 900 } });
      try {
        await openCut(page);
        await setReadout(page, "sheet a — 1 primitives");
        const short = await boxes(page);
        const shortHeight = await page.locator("#readout").evaluate((el) => el.getBoundingClientRect().height);
        // The readout takes pointer events for its tooltip, so its box must stay as wide as its text.
        // A row-wide box blocked clicks on the sheet under it.
        const shortWidth = await page.locator("#readout").evaluate((el) => el.getBoundingClientRect().width);
        expect(shortWidth, "a short readout spans the bar").toBeLessThan(300);
        await setReadout(page, `sheet ${"a_long_hierarchical_sheet_identifier/".repeat(6)} — 12345 primitives, 67890 vertices`);
        expect(await boxes(page)).toBe(short);
        const longHeight = await page.locator("#readout").evaluate((el) => el.getBoundingClientRect().height);
        expect(longHeight, "a long readout wraps onto a second line").toBe(shortHeight);
      } finally {
        await page.close();
      }
    }, 120_000);
  }

  it("keeps the step controls in place on every sheet, and the readout's full text in its tooltip", async () => {
    const page = await browser.newPage({ viewport: { width: 1000, height: 900 } });
    try {
      await openCut(page);
      const order = await page.$$eval(".sheet-tile-name", (els) => els.map((e) => (e.textContent ?? "").trim()).filter((n) => n !== "Board"));
      expect(order.length).toBeGreaterThanOrEqual(3);
      const first = await boxes(page);
      let stepped = 0;
      while (!(await page.locator('#steps [data-action="next-sheet"]').isDisabled())) {
        const before = await page.locator(".sheet-tile.active .sheet-tile-name").textContent();
        await page.locator(SHEET).click({ position: { x: 5, y: 5 } }).catch(() => {});
        await page.keyboard.press(".");
        await page.waitForFunction((b) => document.querySelector(".sheet-tile.active .sheet-tile-name")?.textContent !== b, before, { timeout: 15_000 });
        await page.waitForTimeout(300);
        expect(await boxes(page), `the controls moved on sheet ${stepped + 2}`).toBe(first);
        const readout = page.locator("#readout");
        expect(await readout.getAttribute("title")).toBe(await readout.textContent());
        stepped++;
      }
      expect(stepped).toBeGreaterThanOrEqual(2);
    } finally {
      await page.close();
    }
  }, 150_000);

  // agni issue 2029: on a board, the tools under the bar sit in one row, each as wide as its text,
  // with the step controls where they were on a schematic sheet. Measure once sat in the bar's grid
  // with no slot and stretched across its wide first column. Measure and Nets are now the keys M and
  // N, and the keys button lists them (agni issue 2184).
  it("keeps the keys button and Find as wide as their text on a board, in one row", async () => {
    const page = await browser.newPage({ viewport: { width: 1440, height: 900 } });
    try {
      await openCut(page);
      const onSchematic = await boxes(page);
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg&sheet=board`, { waitUntil: "networkidle" });
      await page.waitForSelector('body[data-board-on-canvas="true"]', { timeout: 60_000 });
      const tools = await page.evaluate(() =>
        [".canvas-keys", ".find-open"].map((s) => {
          const r = document.querySelector(s)!.getBoundingClientRect();
          return { s, width: r.width, top: Math.round(r.top) };
        }),
      );
      for (const t of tools) expect(t.width, `${t.s} spans the canvas`).toBeLessThan(100);
      expect(new Set(tools.map((t) => t.top)).size, "the tools share one row").toBe(1);
      expect(await page.locator(".canvas-measure, .canvas-nets").count(), "Measure and Nets are keys now").toBe(0);
      expect(await boxes(page), "a board moved the step controls").toBe(onSchematic);
    } finally {
      await page.close();
    }
  }, 120_000);
});
