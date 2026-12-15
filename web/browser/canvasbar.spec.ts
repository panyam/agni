// The canvas toolbar keeps Back, Forward, the sheet pager and the agreement chip in one place while
// the readout changes (agni issue 2001). The readout names the sheet, so its width changes from one
// sheet to the next. Before the fix the bar was a wrapping flex row, and a long readout pushed the
// controls onto a second row or into the middle. The bar is one row now, with the sheet steps at its
// right end, and the readout and the agreement chip sit in a status bar below the drawing (agni issue
// 2608). jsdom has no layout, so only a browser shows it.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch } from "./browser.js";
import { showPanel } from "./panels.js";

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

// belowStage says whether sel's box lies wholly below the stage the sheet draws on, so it covers no
// part of the drawing.
async function belowStage(page: Page, sel: string): Promise<boolean> {
  return page.evaluate((sel) => {
    const el = document.querySelector(sel)!.getBoundingClientRect();
    const stage = document.querySelector(".canvas-stage")!.getBoundingClientRect();
    return el.height > 0 && el.top >= stage.bottom - 0.5;
  }, sel);
}

// stepsInStage reads where the sheet steps sit against the stage's top right corner.
async function stepsInStage(page: Page): Promise<string> {
  return page.evaluate(() => {
    const steps = document.querySelector("#steps")!.getBoundingClientRect();
    const stage = document.querySelector(".canvas-stage")!.getBoundingClientRect();
    return `right ${Math.round(stage.right - steps.right)} top ${Math.round(steps.top - stage.top)} ${Math.round(steps.width)}x${Math.round(steps.height)}`;
  });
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
        // The readout takes pointer events for its tooltip. It once sat over the sheet, and a row-wide
        // box blocked clicks on the drawing under it. It sits below the drawing now.
        expect(await belowStage(page, "#readout"), "the readout sits over the drawing").toBe(true);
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

  // agni issue 2608: with the board beside the schematic at 1600 px, the canvas is about 640 px wide.
  // The bar took four rows there and covered the top of the sheet. It is one row now, and the sheet
  // steps sit at the stage's top right on every design.
  it("keeps the bar to one row with the board beside the schematic at 1600 px", async () => {
    const page = await browser.newPage({ viewport: { width: 1600, height: 900 } });
    try {
      await openCut(page);
      await showPanel(page, "overview");
      await page.locator(".sheet-tile-row", { has: page.locator(".sheet-tile-name", { hasText: /^Board$/ }) }).first().locator(".sheet-tile-beside").click();
      await page.locator("[data-sheetview]").first().waitFor({ timeout: 60_000 });
      await page.waitForTimeout(500);
      const measured = await page.evaluate(() => {
        const h = (s: string) => document.querySelector(s)!.getBoundingClientRect().height;
        return { stage: document.querySelector(".canvas-stage")!.getBoundingClientRect().width, bar: h(".canvas-bar"), steps: h("#steps"), controls: h("#controls") };
      });
      expect(measured.stage, "the board beside the schematic narrows the canvas").toBeLessThan(800);
      expect(measured.bar, "the bar wraps onto a second row").toBeLessThanOrEqual(Math.max(measured.steps, measured.controls) + 1);
      expect(await belowStage(page, "#readout"), "the readout sits over the drawing").toBe(true);
      expect(await belowStage(page, "#agreement"), "the agreement chip sits over the drawing").toBe(true);
      const onCut = await stepsInStage(page);
      expect(onCut).toMatch(/^right 8 top 8 /);
      await page.locator('#agreement [data-action="agreement"]').click();
      await page.locator("[data-agreement]").waitFor({ state: "visible", timeout: 30_000 });

      await page.goto(`${base()}/mounts/probe/boards/jetson-cut-r2/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector(`${SHEET} svg`, { timeout: 60_000 });
      expect(await stepsInStage(page), "the steps moved on another design").toBe(onCut);
    } finally {
      await page.close();
    }
  }, 180_000);
});

// agni issue 2608: the back-annotation note says once that the export renamed placements. It shows
// as a toast with a close button, stays closed for that design in that tab, and Notes in the status
// bar shows it again.
describe("the back-annotation toast", () => {
  const open = async (page: Page, design: string) => {
    await page.goto(`${base()}/mounts/edif/${design}/view?mode=svg`, { waitUntil: "networkidle" });
    await page.waitForSelector(`${SHEET} svg`, { timeout: 60_000 });
  };
  const toast = (page: Page) => page.locator('.canvas-toast[data-toast="back-annotated"]');

  it("closes, stays closed on a reload, and comes back from Notes", async () => {
    const page = await browser.newPage({ viewport: { width: 1600, height: 900 } });
    try {
      await open(page, "backannotate-only.eds");
      await toast(page).waitFor({ state: "visible", timeout: 30_000 });
      expect(await toast(page).locator("#back-annotated-note").textContent()).toContain("back-annotates");
      expect(await page.locator("#toast-notes").isVisible(), "Notes shows before anything is closed").toBe(false);
      const sits = await page.evaluate(() => {
        const t = document.querySelector('.canvas-toast[data-toast="back-annotated"]')!.getBoundingClientRect();
        const bar = document.querySelector(".canvas-bar")!.getBoundingClientRect();
        const stage = document.querySelector(".canvas-stage")!.getBoundingClientRect();
        return { belowBar: t.top >= bar.bottom, right: Math.round(stage.right - t.right), width: t.width };
      });
      expect(sits.belowBar, "the toast covers the bar").toBe(true);
      expect(sits.right, "the toast sits off the stage's right edge").toBe(8);
      expect(sits.width).toBeLessThanOrEqual(440);

      await toast(page).locator('[data-action="close-toast"]').click();
      expect(await toast(page).isVisible()).toBe(false);
      await page.reload({ waitUntil: "networkidle" });
      await page.waitForSelector(`${SHEET} svg`, { timeout: 60_000 });
      await page.waitForFunction(() => document.getElementById("back-annotated-note")?.classList.contains("on"), null, { timeout: 30_000 });
      expect(await toast(page).isVisible(), "a reload brought the closed toast back").toBe(false);
      await expect.poll(() => page.locator("#toast-notes").textContent()).toBe("1 note");

      await page.locator("#toast-notes").click();
      expect(await toast(page).isVisible()).toBe(true);
    } finally {
      await page.close();
    }
  }, 120_000);

  it("shows no toast on a design the export did not rename", async () => {
    // The control: a toast shown on every open would pass the test above.
    const page = await browser.newPage({ viewport: { width: 1600, height: 900 } });
    try {
      await open(page, "multisheet.eds");
      await page.waitForTimeout(1500);
      expect(await page.locator(".canvas-toast:visible").count()).toBe(0);
      expect(await page.locator("#toast-notes").isVisible()).toBe(false);
    } finally {
      await page.close();
    }
  }, 120_000);
});
