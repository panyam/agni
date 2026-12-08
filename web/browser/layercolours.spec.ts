// A reader sets a board layer's colour, and the canvas and a board view beside it draw the layer in it
// (agni issue 2179). The colour is the reader's, kept in the browser, so it is still there after a
// reload, and the row's reset puts the server's colour back. Only a browser draws the pixels, so the
// spec counts them off a screenshot of each drawing, in both renderers.
//
// The board is the cross-probe cut of Jetson (examples/cross-probe-project), which opens on its
// front with F.Cu shown.

import { beforeAll, afterAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";
import { hideDrawers, showPanel } from "./panels.js";
import { PANE } from "./picks.js";

const base = (): string => inject("baseUrl");

// F_CU is F.Cu's colour as the server draws it (core/render's DefaultStyle), and PICKED the reader's.
// No layer a board opens with draws near PICKED.
const F_CU = "#c83434";
const PICKED = "#33ff00";
const VIEW = `${PANE} canvas.sheetview-gl`;
const CANVAS_GL = "canvas#view";
const OVERVIEW = '[data-component="sheet-overview"]';
const SWATCH = `${OVERVIEW} input[data-layer-colour="F.Cu"]`;

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

// pixelsOf counts the pixels of a screenshot of sel whose red or green channel leads the other two by
// a margin. A thin trace antialiases into the board's background, so a hue counts its edges where an
// exact colour would miss them.
async function pixelsOf(page: Page, sel: string, hue: "red" | "green"): Promise<number> {
  const box = await page.locator(sel).first().boundingBox();
  if (!box || box.width < 1 || box.height < 1) throw new Error(`${sel} has no box`);
  const png = await page.screenshot({ clip: box });
  return page.evaluate(
    async ({ b64, lead }) => {
      const img = new Image();
      img.src = `data:image/png;base64,${b64}`;
      await img.decode();
      const c = document.createElement("canvas");
      c.width = img.width;
      c.height = img.height;
      const ctx = c.getContext("2d")!;
      ctx.drawImage(img, 0, 0);
      const d = ctx.getImageData(0, 0, c.width, c.height).data;
      const others = lead === 0 ? [1, 2] : [0, 2];
      let n = 0;
      for (let i = 0; i < d.length; i += 4) {
        if (others.every((o) => d[i + lead] - d[i + o] > 60)) n++;
      }
      return n;
    },
    { b64: png.toString("base64"), lead: hue === "red" ? 0 : 1 },
  );
}

async function drawn(page: Page): Promise<void> {
  await page.waitForFunction(() => performance.getEntriesByName("agni:sheet-drawn").length > 0, null, { timeout: 60_000 });
  await page.waitForFunction(() => !document.getElementById("render-busy")?.dataset.busy, null, { timeout: 60_000 });
}

// boardBeside opens the board in a view beside the canvas from its Sheets tile, and waits for the view
// to draw in whichever renderer the canvas uses.
async function boardBeside(page: Page): Promise<void> {
  await showPanel(page, "overview");
  const row = page.locator(".sheet-tile-row", { has: page.locator(".sheet-tile-name", { hasText: /^Board$/ }) });
  await row.locator(".sheet-tile-beside").click();
  await page.waitForFunction(
    () => performance.getEntriesByName("agni:sheet-drawn").some((e) => ((e as PerformanceMark).detail as { view?: string } | null)?.view !== "canvas"),
    null,
    { timeout: 60_000 },
  );
}

// svgColours lists the colours an SVG drawing paints F.Cu's own-coloured fills and strokes in, as the
// browser computes them after every style rule.
function svgColours(page: Page, root: string): Promise<string[]> {
  return page.evaluate(
    ({ root, from }) => {
      const out = new Set<string>();
      const els = document.querySelectorAll<SVGElement>(`${root} [data-layer="F.Cu"] [fill="${from}"], ${root} [data-layer="F.Cu"] [stroke="${from}"]`);
      for (const el of els) {
        const cs = getComputedStyle(el);
        out.add(el.getAttribute("fill") === from ? cs.fill : cs.stroke);
      }
      return [...out].sort();
    },
    { root, from: F_CU },
  );
}

const RGB_F_CU = "rgb(200, 52, 52)";
const RGB_PICKED = "rgb(51, 255, 0)";

describe("a reader's layer colour", () => {
  it("draws F.Cu in it on the SVG canvas and beside it, after a reload, until reset", async () => {
    const VIEW_SVG = `${PANE} .sheetview-canvas`;
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg&sheet=board`, { waitUntil: "networkidle" });
      await drawn(page);
      await boardBeside(page);
      for (const root of ["#svg-view", VIEW_SVG]) expect(await svgColours(page, root)).toEqual([RGB_F_CU]);

      await showPanel(page, "overview");
      await page.locator(SWATCH).fill(PICKED);
      for (const root of ["#svg-view", VIEW_SVG]) await expect.poll(() => svgColours(page, root), { timeout: 10_000 }).toEqual([RGB_PICKED]);

      await page.reload({ waitUntil: "networkidle" });
      await drawn(page);
      await showPanel(page, "overview");
      expect(await page.locator(SWATCH).inputValue()).toBe(PICKED);
      await expect.poll(() => svgColours(page, "#svg-view"), { timeout: 10_000 }).toEqual([RGB_PICKED]);

      await page.locator(`${OVERVIEW} .board-layer-colour-reset[aria-label="reset F.Cu colour"]`).click();
      await expect.poll(() => svgColours(page, "#svg-view"), { timeout: 10_000 }).toEqual([RGB_F_CU]);
      expect(await page.locator(SWATCH).inputValue()).toBe(F_CU);
    });
  }, 240_000);

  // WebGL has no elements to read, so the spec counts the drawing's pixels. The cut fills a corner of
  // its outline, so F.Cu covers only some hundreds of pixels, and the counts compare with the count
  // before the change rather than a fixed floor.
  it("draws F.Cu in it on the WebGL canvas and beside it, after a reload, until reset", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=webgl&sheet=board`, { waitUntil: "networkidle" });
      await drawn(page);
      await boardBeside(page);
      const before = new Map<string, number>();
      for (const sel of [CANVAS_GL, VIEW]) {
        const red = await pixelsOf(page, sel, "red");
        expect(red, `${sel} draws F.Cu`).toBeGreaterThan(50);
        expect(await pixelsOf(page, sel, "green")).toBeLessThan(red / 10);
        before.set(sel, red);
      }

      // The Sheets drawer greys the page behind it, so the counts wait for it to close.
      await showPanel(page, "overview");
      await page.locator(SWATCH).fill(PICKED);
      await hideDrawers(page);
      for (const sel of [CANVAS_GL, VIEW]) {
        const red = before.get(sel)!;
        // Every red pixel the cut draws is F.Cu, so red all but goes. A lime edge fades into the
        // background sooner than a red one, so green counts about half the red it replaced.
        await expect.poll(() => pixelsOf(page, sel, "red"), { timeout: 30_000 }).toBeLessThan(red / 10);
        expect(await pixelsOf(page, sel, "green")).toBeGreaterThan(red / 4);
      }

      await page.reload({ waitUntil: "networkidle" });
      await drawn(page);
      await showPanel(page, "overview");
      expect(await page.locator(SWATCH).inputValue()).toBe(PICKED);
      await hideDrawers(page);
      await expect.poll(() => pixelsOf(page, CANVAS_GL, "green"), { timeout: 30_000 }).toBeGreaterThan(before.get(CANVAS_GL)! / 4);

      await showPanel(page, "overview");
      await page.locator(`${OVERVIEW} .board-layer-colour-reset[aria-label="reset F.Cu colour"]`).click();
      await hideDrawers(page);
      await expect.poll(() => pixelsOf(page, CANVAS_GL, "red"), { timeout: 30_000 }).toBeGreaterThan(before.get(CANVAS_GL)! / 2);
      expect(await pixelsOf(page, CANVAS_GL, "green")).toBeLessThan(before.get(CANVAS_GL)! / 10);
    });
  }, 240_000);
});
