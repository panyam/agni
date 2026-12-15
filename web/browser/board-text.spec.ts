// Board text by kind (agni issue 2251). On the Jetson cut with F.Fab shown, every part's footprint
// library notes, "Author: Antmicro" and "License: Apache-2.0", start hidden while the fab outlines
// draw, and Smart leaves no two designators or values overlapping, at the fit zoom and zoomed in. In
// both renderers: the SVG board draws its text itself, and the WebGL board through its text overlay.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch } from "./browser.js";
import { LAYER_POP, openLayers } from "./picks.js";

const base = (): string => inject("baseUrl");
const WRAP = ".canvas-wrap";

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

// showFab shows F.Fab from the canvas's layer popup.
async function showFab(page: Page): Promise<void> {
  await openLayers(page, WRAP);
  const filter = page.locator(`${LAYER_POP} .board-layer-filter`);
  await filter.fill("F.Fab");
  await filter.press(" ");
  await page.keyboard.press("Escape");
}

// shown counts the texts of a kind a reader sees: laid out, not hidden by display or visibility.
const shown = (page: Page, kind: string): Promise<number> =>
  page.evaluate(
    ([wrap, k]) =>
      [...document.querySelectorAll(`${wrap} text[data-text-kind="${k}"]`)].filter((t) => {
        const r = t.getBoundingClientRect();
        return r.width > 0 && r.height > 0 && getComputedStyle(t).visibility !== "hidden";
      }).length,
    [WRAP, kind],
  );

// overlapping counts pairs of shown designators and values whose boxes overlap.
const overlapping = (page: Page): Promise<{ pairs: number; shown: number }> =>
  page.evaluate((wrap) => {
    const boxes = [...document.querySelectorAll(`${wrap} text[data-text-kind="reference"], ${wrap} text[data-text-kind="value"]`)]
      .filter((t) => getComputedStyle(t).visibility !== "hidden")
      .map((t) => t.getBoundingClientRect())
      .filter((r) => r.width > 0 && r.height > 0);
    let pairs = 0;
    for (let i = 0; i < boxes.length; i++) {
      for (let j = i + 1; j < boxes.length; j++) {
        const a = boxes[i], b = boxes[j];
        if (a.left < b.right - 0.5 && b.left < a.right - 0.5 && a.top < b.bottom - 0.5 && b.top < a.bottom - 0.5) pairs++;
      }
    }
    return { pairs, shown: boxes.length };
  }, WRAP);

const settled = (page: Page) => page.waitForTimeout(400);

// tallPage runs body on a page 24 px taller than withPage's. The canvas's status bar takes 24 px from
// the stage (agni issue 2608), and on the Jetson cut at withPage's size that leaves its designators
// at 5.84 px at the fit zoom, under MIN_TEXT_PX. The taller page gives the stage the height it had
// before, so the spec measures Smart on the same canvas.
async function tallPage(body: (page: Page) => Promise<void>): Promise<void> {
  const page = await browser.newPage({ viewport: { width: 1400, height: 1024 } });
  try {
    await body(page);
  } finally {
    await page.close();
  }
}

describe("board text by kind", () => {
  for (const mode of ["svg", "webgl"] as const) {
    it(`hides the footprint notes and thins designators and values in ${mode}`, async () => {
      await tallPage(async (page) => {
        await page.goto(`${base()}/mounts/probe/boards/jetson-cut/jetson-cut.kicad_pcb/view?mode=${mode}&sheet=board`, { waitUntil: "networkidle" });
        await page.waitForFunction((w) => document.querySelectorAll(`${w} text[data-text-kind]`).length > 0, WRAP, { timeout: 60_000 });
        await showFab(page);
        await page.waitForFunction((w) => document.querySelectorAll(`${w} text[data-text-kind="user"]`).length >= 19, WRAP, { timeout: 30_000 });
        await settled(page);
        expect(await shown(page, "user"), "a footprint note shows").toBe(0);
        if (mode === "svg") {
          const outlines = await page.evaluate((w) => [...document.querySelectorAll(`${w} [data-layer="F.Fab"]:not(text)`)].filter((e) => e.getBoundingClientRect().width > 0).length, WRAP);
          expect(outlines, "the fab outlines draw").toBeGreaterThan(0);
        }

        const fit = await overlapping(page);
        expect(fit.shown, "Smart shows some designators and values at the fit zoom").toBeGreaterThan(0);
        expect(fit.pairs, "overlapping labels at the fit zoom").toBe(0);

        const box = (await page.locator(WRAP).boundingBox())!;
        await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
        for (let i = 0; i < 6; i++) await page.mouse.wheel(0, -240);
        await settled(page);
        const zoomed = await overlapping(page);
        expect(zoomed.shown, "Smart shows some designators and values zoomed in").toBeGreaterThan(0);
        expect(zoomed.pairs, "overlapping labels zoomed in").toBe(0);

        // Turned On from the popup, the notes show again.
        await openLayers(page, WRAP);
        await page.locator(`${LAYER_POP} .board-text-mode[data-text-kind="user"] button[data-mode="on"]`).click();
        await page.keyboard.press("Escape");
        expect(await shown(page, "user"), "notes turned On").toBeGreaterThan(0);
      });
    }, 150_000);
  }
});
