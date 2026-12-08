// The viewer's dark theme (agni issue 2179). A reader picks dark from the theme button, and the page
// and every drawing go dark at once, with no reload: the panels through BasePage's variables, and a
// sheet the server drew in DefaultStyle as DarkStyle would. Only a browser computes the style rules
// and draws the pixels.
//
// The board is the cross-probe cut of Jetson (examples/cross-probe-project).

import { beforeAll, afterAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch } from "./browser.js";
import { hideDrawers, showPanel } from "./panels.js";
import { PANE } from "./picks.js";

const base = (): string => inject("baseUrl");
const BOARD = (mode: string) => `${base()}/mounts/probe/boards/jetson-cut/view?mode=${mode}&sheet=board`;

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

// withTheme opens a page whose reader chose theme, or the system's when theme is null.
async function withTheme(theme: string | null, scheme: "light" | "dark", fn: (page: Page) => Promise<void>): Promise<void> {
  const ctx = await browser.newContext({ viewport: { width: 1400, height: 900 }, colorScheme: scheme, reducedMotion: "reduce" });
  if (theme) await ctx.addInitScript((t) => localStorage.setItem("theme", t), theme);
  try {
    await fn(await ctx.newPage());
  } finally {
    await ctx.close();
  }
}

async function drawn(page: Page): Promise<void> {
  await page.waitForFunction(() => performance.getEntriesByName("agni:sheet-drawn").length > 0, null, { timeout: 60_000 });
  await page.waitForFunction(() => !document.getElementById("render-busy")?.dataset.busy, null, { timeout: 60_000 });
}

// computed is the colour the browser paints the first element sel matches, in fill or in the page's
// background.
function computed(page: Page, sel: string, prop: "fill" | "backgroundColor" | "color"): Promise<string> {
  return page.evaluate(
    ({ sel, prop }) => {
      const el = document.querySelector(sel);
      if (!el) throw new Error(`no ${sel}`);
      return getComputedStyle(el)[prop];
    },
    { sel, prop },
  );
}

// luminance is a "rgb(r, g, b)" colour's relative luminance, as WCAG defines it.
function luminance(rgb: string): number {
  const [r, g, b] = (rgb.match(/\d+/g) ?? []).slice(0, 3).map((v) => {
    const c = Number(v) / 255;
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
}

const PAGE_BG = '#svg-view [fill="#fdfdfb"]';

describe("the dark theme", () => {
  it("draws the page, the board and its silkscreen dark, and a reader's layer colour still wins", async () => {
    await withTheme("dark", "light", async (page) => {
      await page.goto(BOARD("svg"), { waitUntil: "networkidle" });
      await drawn(page);
      expect(await page.evaluate(() => document.documentElement.dataset.theme)).toBe("dark");
      const body = await computed(page, "body", "backgroundColor");
      expect(luminance(body)).toBeLessThan(0.05);
      expect(luminance(await computed(page, "body", "color"))).toBeGreaterThan(0.5);

      // The sheet's page draws DarkStyle's #111111, and F.SilkS text DarkStyle's silk, which reads on it.
      const sheet = await computed(page, PAGE_BG, "fill");
      expect(sheet).toBe("rgb(17, 17, 17)");
      const silk = await computed(page, '#svg-view text[data-layer="F.SilkS"]', "fill");
      expect(silk).toBe("rgb(242, 237, 161)");
      expect(contrast(silk, sheet)).toBeGreaterThan(7);

      // F.Cu draws in DefaultStyle's red on both themes, and the reader's colour wins over the theme.
      const fcu = '#svg-view [data-layer="F.Cu"] [stroke="#c83434"]';
      expect(await page.evaluate((s) => getComputedStyle(document.querySelector(s)!).stroke, fcu)).toBe("rgb(200, 52, 52)");
      await showPanel(page, "overview");
      await page.locator('[data-component="sheet-overview"] input[data-layer-colour="F.Cu"]').fill("#33ff00");
      await expect.poll(() => page.evaluate((s) => getComputedStyle(document.querySelector(s)!).stroke, fcu)).toBe("rgb(51, 255, 0)");
      await page.locator('[data-component="sheet-overview"] .board-layer-colour-reset').first().click();
    });
  }, 180_000);

  it("switches from the button with no reload, and then follows the system", async () => {
    await withTheme("light", "light", async (page) => {
      await page.goto(BOARD("svg"), { waitUntil: "networkidle" });
      await drawn(page);
      const marker = await page.evaluate(() => ((window as unknown as { agniMarker: number }).agniMarker = Math.random()));
      expect(await computed(page, PAGE_BG, "fill")).toBe("rgb(253, 253, 251)");

      await page.locator("#theme-toggle").click();
      expect(await page.locator("#theme-toggle").getAttribute("data-theme")).toBe("dark");
      await expect.poll(() => computed(page, PAGE_BG, "fill")).toBe("rgb(17, 17, 17)");
      expect(luminance(await computed(page, "body", "backgroundColor"))).toBeLessThan(0.05);

      // Next is the system's, which this context says is light, and the page goes light again.
      await page.locator("#theme-toggle").click();
      expect(await page.locator("#theme-toggle").getAttribute("data-theme")).toBe("system");
      await expect.poll(() => computed(page, PAGE_BG, "fill")).toBe("rgb(253, 253, 251)");
      await page.emulateMedia({ colorScheme: "dark" });
      await expect.poll(() => page.evaluate(() => document.documentElement.dataset.theme)).toBe("dark");
      expect(await page.evaluate(() => (window as unknown as { agniMarker: number }).agniMarker)).toBe(marker);
    });
  }, 180_000);

  // WebGL has no elements to read, so the spec counts the canvas's dark pixels: DarkStyle's page is
  // #111111, and DefaultStyle's would be near white.
  it("draws a WebGL board dark, and goes light again from the button", async () => {
    await withTheme("dark", "light", async (page) => {
      await page.goto(BOARD("webgl"), { waitUntil: "networkidle" });
      await drawn(page);
      await hideDrawers(page);
      expect(await darkShare(page, "canvas#view")).toBeGreaterThan(0.6);
      await page.locator("#theme-toggle").click(); // dark to the system's, light here
      await expect.poll(() => darkShare(page, "canvas#view"), { timeout: 30_000 }).toBeLessThan(0.1);
    });
  }, 180_000);

  it("draws a board view beside the canvas dark", async () => {
    await withTheme("dark", "light", async (page) => {
      await page.goto(BOARD("svg"), { waitUntil: "networkidle" });
      await drawn(page);
      await showPanel(page, "overview");
      await page.locator(".sheet-tile-row", { has: page.locator(".sheet-tile-name", { hasText: /^Board$/ }) }).locator(".sheet-tile-beside").click();
      await page.waitForSelector(`${PANE} .sheetview-canvas svg [fill="#fdfdfb"]`, { timeout: 60_000 });
      expect(await computed(page, `${PANE} .sheetview-canvas svg [fill="#fdfdfb"]`, "fill")).toBe("rgb(17, 17, 17)");
    });
  }, 180_000);
});

// darkShare is the share of a screenshot of sel's pixels darker than a quarter of full brightness.
async function darkShare(page: Page, sel: string): Promise<number> {
  const box = await page.locator(sel).first().boundingBox();
  if (!box || box.width < 1 || box.height < 1) throw new Error(`${sel} has no box`);
  const png = await page.screenshot({ clip: box });
  return page.evaluate(async (b64) => {
    const img = new Image();
    img.src = `data:image/png;base64,${b64}`;
    await img.decode();
    const c = document.createElement("canvas");
    c.width = img.width;
    c.height = img.height;
    const ctx = c.getContext("2d")!;
    ctx.drawImage(img, 0, 0);
    const d = ctx.getImageData(0, 0, c.width, c.height).data;
    let dark = 0;
    for (let i = 0; i < d.length; i += 4) if (d[i] + d[i + 1] + d[i + 2] < 3 * 64) dark++;
    return dark / (d.length / 4);
  }, png.toString("base64"));
}
