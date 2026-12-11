// The board measuring tool reads millimetres in the board's own frame, in both renderers (agni issue
// 133), and the copper under the cursor (agni issue 2027). The board is core/render/testdata/dimensions.kicad_pcb, whose pad centres are held to
// kicad-cli's by TestBoardPadsSitWhereKiCadPutsThem. J1's two pins sit 2.54 mm apart on a header
// turned to 270 degrees, at (80, -65) and (80, -67.54) mm.
//
// The spec finds the pads the way a reader would, by the readout. It moves the cursor to two points,
// reads where the tool says they are, and from that places J1's pins on screen. Each click lands
// near a pin rather than on its centre, so the reading is exact only if the tool snaps.

import { afterAll, beforeAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";
import { screenOf } from "./boardscreen.js";
import { BOARD_ON_CANVAS, PANE, openBeside, pressOver } from "./picks.js";

const base = (): string => inject("baseUrl");

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

const PIN_1 = { x: 80, y: -65 };
const PIN_2 = { x: 80, y: -67.54 };

async function measureJ1(page: Page, stage: string): Promise<string> {
  const at = await screenOf(page, stage);
  const p1 = at(PIN_1);
  const p2 = at(PIN_2);
  // Off each pin's centre by a couple of pixels, still on its 1.7 mm land.
  await page.mouse.click(p1.x + 2, p1.y + 2);
  await page.mouse.click(p2.x - 2, p2.y + 1);
  return (await page.locator(`${stage} [data-measure-span]`).textContent()) ?? "";
}

describe("the board measuring tool", () => {
  for (const mode of ["svg", "webgl"] as const) {
    it(`measures J1's pitch to the micrometre in ${mode}`, async () => {
      await withPage(browser, async (page) => {
        await page.goto(`${base()}/mounts/render/dimensions.kicad_pcb/view?mode=${mode}`, { waitUntil: "networkidle" });
        // M over the canvas turns Measure on (agni issue 2184).
        await page.waitForSelector(BOARD_ON_CANVAS, { timeout: 30_000 });
        await pressOver(page, ".canvas-wrap", "m");
        expect(await page.locator("#view").getAttribute("data-measuring")).toBe("true");
        // The board's features load once Measure turns on. A click before they arrive reads no copper,
        // so the span has no gap.
        await page.waitForFunction(() => Number(document.querySelector<HTMLElement>(".canvas-wrap [data-measure]")?.dataset.measureFeatures ?? 0) > 0, null, { timeout: 30_000 });

        expect(await measureJ1(page, ".canvas-wrap")).toBe("2.540 mm centre to centre  gap 0.840 mm  270.0°  (Δx 0.000, Δy -2.540)");
        expect(await page.locator(".canvas-wrap [data-measure]").getAttribute("data-measure-points")).toBe("2");
        expect(await page.locator(".canvas-wrap .measure-lines line").count()).toBe(1);
        // Measuring selects nothing. Properties still names the design.
        expect(await page.locator('[data-component="properties"] .pr-title').textContent()).toBe("dimensions.kicad_pcb");

        await page.locator(".canvas-wrap [data-action=measure-unit]").click();
        expect(await page.locator(".canvas-wrap [data-measure-span]").textContent()).toBe("100.0 mil centre to centre  gap 33.1 mil  270.0°  (Δx 0.0, Δy -100.0)");

        await page.keyboard.press("Escape");
        expect(await page.locator("#view").getAttribute("data-measuring")).toBe("false");
        expect(await page.locator(".canvas-wrap [data-measure]").isHidden()).toBe(true);
      });
    }, 120_000);
  }

  // The tool reads the copper under the cursor once Measure turns on (agni issue 2027): J1's pin 1 is
  // a pad whose size and part the readout names. Alt places a free point, so a span from it is no
  // longer centre to centre.
  for (const mode of ["svg", "webgl"] as const) {
    it(`reads the pad under the cursor and places a free point with Alt in ${mode}`, async () => {
      await withPage(browser, async (page) => {
        await page.goto(`${base()}/mounts/render/dimensions.kicad_pcb/view?mode=${mode}`, { waitUntil: "networkidle" });
        await page.waitForSelector(BOARD_ON_CANVAS, { timeout: 30_000 });
        await pressOver(page, ".canvas-wrap", "m");
        await page.waitForFunction(() => Number(document.querySelector<HTMLElement>(".canvas-wrap [data-measure]")?.dataset.measureFeatures ?? 0) > 0, null, { timeout: 30_000 });
        const at = await screenOf(page, ".canvas-wrap");
        const p1 = at(PIN_1);
        const p2 = at(PIN_2);
        await page.mouse.move(p1.x + 2, p1.y + 2);
        const facts = JSON.parse((await page.locator(".canvas-wrap [data-measure-feature]").getAttribute("data-measure-feature")) || "{}");
        expect(facts).toMatchObject({ kind: "pad", ref: "J1", pin: "1" });
        expect(await page.locator(".canvas-wrap [data-measure-feature]").textContent()).toMatch(/^pad J1\.1 /);
        await page.mouse.click(p1.x + 2, p1.y + 2);
        await page.keyboard.down("Alt");
        await page.mouse.move(p2.x - 2, p2.y + 1);
        await page.mouse.click(p2.x - 2, p2.y + 1);
        await page.keyboard.up("Alt");
        const span = (await page.locator(".canvas-wrap [data-measure-span]").textContent()) ?? "";
        expect(span).not.toContain("centre to centre");
        expect(span).not.toBe("2.540 mm  270.0°  (Δx 0.000, Δy -2.540)");
      });
    }, 120_000);
  }

  it("measures in a board view beside the canvas", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/render/dimensions.kicad_pcb/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector("#svg-view svg", { timeout: 30_000 });
      await openBeside(page, "Board");
      const stage = `${PANE} .sheetview-stage`;
      await pressOver(page, stage, "m");
      expect(await page.locator(PANE).getAttribute("data-measuring")).toBe("true");
      // The view's tool reads the copper under its cursor, as the canvas's does (agni issue 2056).
      await page.waitForFunction((sel) => Number(document.querySelector<HTMLElement>(`${sel} [data-measure]`)?.dataset.measureFeatures ?? 0) > 0, stage, { timeout: 30_000 });
      const pin1 = (await screenOf(page, stage))(PIN_1);
      await page.mouse.move(pin1.x + 2, pin1.y + 2);
      const facts = JSON.parse((await page.locator(`${stage} [data-measure-feature]`).getAttribute("data-measure-feature")) || "{}");
      expect(facts).toMatchObject({ kind: "pad", ref: "J1", pin: "1" });
      expect(await page.locator(`${stage} [data-measure-feature]`).textContent()).toMatch(/^pad J1\.1 /);
      expect(await measureJ1(page, stage)).toBe("2.540 mm centre to centre  gap 0.840 mm  270.0°  (Δx 0.000, Δy -2.540)");
      // The canvas's own tool stays off, so one view's clicks measure in that view alone.
      expect(await page.locator(".canvas-wrap [data-measure]").isHidden()).toBe(true);
      // A press on the unit button switches units and sets no point, as a reader's mouse would.
      const unit = await page.locator(`${stage} [data-action=measure-unit]`).boundingBox();
      if (!unit) throw new Error("the unit button is not on screen");
      // The pointer arrives first, and the cursor's readout changes as it does.
      await page.mouse.move(unit.x + unit.width / 2, unit.y + unit.height / 2);
      await page.mouse.down();
      await page.mouse.up();
      expect(await page.locator(`${stage} [data-measure-span]`).textContent()).toBe("100.0 mil centre to centre  gap 33.1 mil  270.0°  (Δx 0.0, Δy -100.0)");
    });
  }, 120_000);

  // A reader often keeps the schematic on the canvas and the board in a view. The view's tool still
  // reads the copper under its cursor (agni issue 2056).
  it("reads a pad in a board view beside a schematic canvas", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/tut/boards/gateway/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector("#svg-view svg", { timeout: 30_000 });
      expect(await page.locator(BOARD_ON_CANVAS).count()).toBe(0);
      await openBeside(page, "Board");
      const stage = `${PANE} .sheetview-stage`;
      await pressOver(page, stage, "m");
      await page.waitForFunction((sel) => Number(document.querySelector<HTMLElement>(`${sel} [data-measure]`)?.dataset.measureFeatures ?? 0) > 0, stage, { timeout: 30_000 });
      // An idle board view parks its drawing as an image, so the pointer wakes it before the spec reads
      // the live svg's pads.
      const box = await page.locator(stage).boundingBox();
      if (!box) throw new Error("the board view is not on screen");
      await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
      await page.waitForFunction((sel) => !document.querySelector(`${sel} img.svg-parked`)?.checkVisibility(), stage, { timeout: 10_000 });
      // The first pad on screen, at its centre. Gateway's pads span about 3 px at fit zoom.
      const pad = await page.$$eval(`${PANE} .sheetview-canvas svg [data-kind="pin"][data-ref][data-pin]`, (els) => {
        for (const el of els) {
          const r = el.getBoundingClientRect();
          if (r.width >= 2 && r.height >= 2) return { ref: el.getAttribute("data-ref")!, pin: el.getAttribute("data-pin")!, x: r.left + r.width / 2, y: r.top + r.height / 2 };
        }
        return null;
      });
      if (!pad) throw new Error("the board view draws no pad on screen");
      await page.mouse.move(pad.x, pad.y);
      const facts = JSON.parse((await page.locator(`${stage} [data-measure-feature]`).getAttribute("data-measure-feature")) || "{}");
      expect(facts).toMatchObject({ kind: "pad", ref: pad.ref, pin: pad.pin });
    });
  }, 120_000);

  it("hides on a schematic", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/kicad/bus.kicad_sch/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector("#svg-view svg", { timeout: 30_000 });
      expect(await page.locator(BOARD_ON_CANVAS).count()).toBe(0);
    });
  }, 120_000);
});
