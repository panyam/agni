// Locating a part or net moves the canvas to a sheet that draws it and zooms to it (agni issue 2587).
// The design is readers/kicad/testdata/hier_numeric_root.kicad_sch, a KiCad hierarchy whose root
// sheet draws no resistor and whose child sheets draw one each. The page contract's locateEntity is
// what viewer_locate_entity and an answer's entity buttons call.

import { beforeAll, afterAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";

const base = (): string => inject("baseUrl");

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

const DESIGN = "kicad/hier_numeric_root.kicad_sch";

type Loc = { sheet: string };
type Api = {
  location(): Loc;
  locateEntity(kind: string, subject: string, opts?: { sheet?: string }): Promise<void>;
  showSheet(id: string): Promise<void>;
};
const api = (page: Page) => (window as unknown as { __agniViewerPage: Api }).__agniViewerPage;

async function open(page: Page, mode: string): Promise<void> {
  await page.goto(`${base()}/mounts/${DESIGN}/view?mode=${mode}&devpage=1`, { waitUntil: "networkidle" });
  await page.waitForFunction(() => "__agniViewerPage" in window, null, { timeout: 60_000 });
  await page.waitForFunction(() => !document.getElementById("render-busy")?.dataset.busy, null, { timeout: 60_000 });
}

const sheet = (page: Page) => page.evaluate(() => (window as unknown as { __agniViewerPage: Api }).__agniViewerPage.location().sheet);
const locate = (page: Page, kind: string, subject: string) =>
  page.evaluate(([k, s]) => (window as unknown as { __agniViewerPage: Api }).__agniViewerPage.locateEntity(k, s), [kind, subject] as const);

// zoom is the drawing's width over its host's, as glide.spec.ts reads it: 1 is fit to the view.
const zoom = (page: Page) =>
  page.evaluate(() => {
    const host = document.querySelector("#svg-view")!;
    const doc = host.querySelector("svg");
    return doc ? doc.getBoundingClientRect().width / host.getBoundingClientRect().width : 0;
  });

describe("locating an entity the sheet on show doesn't draw", () => {
  for (const mode of ["svg", "webgl"]) {
    it(`opens a sheet that draws it and names that sheet (${mode})`, async () => {
      await withPage(browser, async (page) => {
        await open(page, mode);
        expect(await sheet(page)).toBe("/");
        const moved: Record<string, string> = {};
        for (const r of ["R1", "R2", "R3", "R4"]) {
          await locate(page, "component", r);
          moved[r] = await sheet(page);
        }
        expect(moved).toEqual({ R1: "/Power", R2: "/IO", R3: "/Power/1", R4: "/IO/1" });
        // A part on the sheet on show keeps that sheet.
        await locate(page, "component", "R4");
        expect(await sheet(page)).toBe("/IO/1");
        await expect(locate(page, "component", "NOPE")).rejects.toThrow(/NOPE is drawn on no sheet/);
      });
    }, 180_000);
  }
});

describe("framing a located entity", () => {
  it("zooms a view fit to the sheet in to the part, and keeps a reader's own closer zoom", async () => {
    await withPage(browser, async (page) => {
      await open(page, "svg");
      await page.evaluate(() => (window as unknown as { __agniViewerPage: Api }).__agniViewerPage.showSheet("/Power"));
      await page.waitForFunction(() => !document.getElementById("render-busy")?.dataset.busy, null, { timeout: 60_000 });
      const fit = await zoom(page);
      expect(fit).toBeGreaterThan(0);
      await locate(page, "component", "R1");
      const framed = await zoom(page);
      expect(framed).toBeGreaterThan(fit * 1.5);
      // The reader zooms in further on the part, at the middle of the view where the reveal put it.
      const host = (await page.locator("#svg-view").boundingBox())!;
      await page.mouse.move(host.x + host.width / 2, host.y + host.height / 2);
      await page.mouse.wheel(0, -400);
      await expect.poll(() => zoom(page), { timeout: 5_000 }).toBeGreaterThan(framed * 1.2);
      const closer = await zoom(page);
      await locate(page, "component", "R1");
      expect(Math.abs((await zoom(page)) - closer) / closer).toBeLessThan(0.01);
    });
  }, 180_000);
});
