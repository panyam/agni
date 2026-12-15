// The viewer's drawers and their shortcuts (agni issues 1549 and 1542). Sheets opens from the left,
// and Checks and Review from the right. jsdom lays nothing out and dispatches no browser shortcut,
// so only a browser shows that a button or a key puts a panel on screen and takes it off again.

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

async function open(page: Page): Promise<void> {
  await page.goto(`${base()}/mounts/kicad/hier_bus_root.kicad_sch/view?mode=svg`, { waitUntil: "networkidle" });
  await page.waitForSelector(".query-mode", { timeout: 30_000 });
  await page.locator(".dock-drawer-btn").first().waitFor({ timeout: 30_000 });
}

// shown reports whether a panel's content is on screen, in the grid or in an open drawer.
const shown = (page: Page, id: string): Promise<boolean> =>
  page.evaluate((id) => {
    const hole = document.querySelector(`[data-dock-panel="${id}"]`);
    if (!hole || hole.closest("#panel-park")) return false;
    const r = hole.getBoundingClientRect();
    if (r.width === 0 || getComputedStyle(hole).visibility === "hidden") return false;
    return r.right > 0 && r.left < innerWidth;
  }, id);

describe("the drawer buttons", () => {
  for (const id of ["overview", "checks", "review", "agreement"]) {
    it(`open and close the ${id} drawer`, async () => {
      await withPage(browser, async (page) => {
        await open(page);
        expect(await shown(page, id), "a drawer starts closed").toBe(false);
        const button = page.locator(`.dock-drawer-btn[data-panel="${id}"]`);
        await button.click();
        await expect.poll(() => shown(page, id)).toBe(true);
        expect(await button.getAttribute("class")).toContain("active");
        await button.click();
        await expect.poll(() => shown(page, id)).toBe(false);
        expect(await button.getAttribute("class")).not.toContain("active");
      });
    }, 90_000);
  }

  // agni issue 2029: the buttons stand in rails down the page's edges, Sheets on the left beside the
  // drawer it opens, and Checks, Review and Compare on the right (agni issue 2257). Each is taller
  // than it is wide, its text turned, and an open drawer leaves its button in view.
  it("stand in rails down the page's left and right edges", async () => {
    await withPage(browser, async (page) => {
      await open(page);
      const at = () =>
        page.evaluate(() =>
          [...document.querySelectorAll<HTMLElement>(".dock-drawer-btn")].map((b) => {
            const r = b.getBoundingClientRect();
            return { id: b.dataset.panel, left: Math.round(r.left), right: Math.round(innerWidth - r.right), tall: r.height > r.width, visible: document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2) === b };
          }),
        );
      const before = await at();
      expect(before.map((b) => b.id)).toEqual(["overview", "checks", "review", "agreement"]);
      expect(before[0].left).toBeLessThan(4);
      for (const b of before.slice(1)) expect(b.right).toBeLessThan(4);
      for (const b of before) expect(b.tall, `${b.id} stands upright`).toBe(true);
      await page.locator('.dock-drawer-btn[data-panel="checks"]').click();
      await expect.poll(() => shown(page, "checks")).toBe(true);
      expect((await at()).find((b) => b.id === "checks")?.visible, "the open drawer covers its button").toBe(true);
    });
  }, 90_000);

  // goapplib issue 148. A drawer left open came back open on the next page, and its scrim took
  // every click on the drawing.
  it("brings a drawer left open back closed after a reload, with its tab still in front", async () => {
    await withPage(browser, async (page) => {
      await open(page);
      await page.locator('.dock-drawer-btn[data-panel="review"]').click();
      await expect.poll(() => shown(page, "review")).toBe(true);
      await page.reload({ waitUntil: "networkidle" });
      await page.locator(".dock-drawer-btn").first().waitFor({ timeout: 30_000 });
      expect(await shown(page, "review"), "the drawer comes back closed").toBe(false);
      expect(await page.locator(".dock-drawer-scrim:visible").count()).toBe(0);
      await page.locator('.dock-drawer-btn[data-panel="review"]').click();
      await expect.poll(() => shown(page, "review"), { message: "Review is still the drawer's front tab" }).toBe(true);
    });
  }, 90_000);

  // agni issue 2189: each chip opens a drawer of its own, and a panel moves between drawers, into a
  // new one, and back to the grid from its tab's ⋯ menu. A reload keeps the chips.
  it("gives each drawer its own chip and tabs, as panels move between them", async () => {
    await withPage(browser, async (page) => {
      await open(page);
      const rightChips = () => page.evaluate(() => [...document.querySelectorAll<HTMLElement>("#dock-rail-right .dock-drawer-btn")].map((b) => b.textContent));
      const openTabs = () => page.evaluate(() => [...document.querySelectorAll<HTMLElement>(".dock-drawer-tab")].filter((t) => t.getBoundingClientRect().width > 0 && t.closest<HTMLElement>(".dock-drawer")?.getBoundingClientRect().right! > 0 && t.closest<HTMLElement>(".dock-drawer")!.getBoundingClientRect().left < innerWidth).map((t) => t.dataset.panel));
      const move = async (id: string, to: string) => {
        await page.locator(`.dock-drawer-tab[data-panel="${id}"] .dock-drawer-tab-menu`).click();
        // A drawer target shows once its edge is picked, and every label names its edge.
        const edge = /\b(left|right|top|bottom)\b/.exec(to)?.[1];
        if (edge) await page.locator(`.dock-menu-edges [data-edge="${edge}"]`).click();
        await page.locator(`.dock-menu-item[aria-label="${to}"]`).click();
      };
      expect(await rightChips()).toEqual(["Checks", "Review", "Agreement"]);

      await page.locator('.dock-drawer-btn[data-panel="checks"]').click();
      await expect.poll(openTabs).toEqual(["checks", "rules", "lexicon", "coverage", "marks"]);
      await move("rules", "Move to Review (right)");
      await expect.poll(openTabs, { message: "Rules opens beside Review, in Review's drawer" }).toEqual(["review", "rules"]);
      expect(await rightChips()).toEqual(["Checks", "Review", "Agreement"]);

      await page.locator('.dock-drawer-btn[data-panel="checks"]').click();
      await expect.poll(openTabs, { message: "Checks' drawer lost Rules" }).toEqual(["checks", "lexicon", "coverage", "marks"]);
      await move("lexicon", "New drawer on the right");
      await expect.poll(rightChips, { message: "a new drawer adds a chip" }).toEqual(["Checks", "Review", "Agreement", "Pack"]);

      await page.reload({ waitUntil: "networkidle" });
      await page.locator(".dock-drawer-btn").first().waitFor({ timeout: 30_000 });
      expect(await rightChips(), "a reload keeps the chips").toEqual(["Checks", "Review", "Agreement", "Pack"]);

      await page.locator('.dock-drawer-btn[data-panel="lexicon"]').click();
      await expect.poll(openTabs).toEqual(["lexicon"]);
      await move("lexicon", "Dock");
      await expect.poll(rightChips, { message: "an emptied drawer takes its chip with it" }).toEqual(["Checks", "Review", "Agreement"]);
    });
  }, 120_000);

  it("closes the Sheets drawer once a sheet is picked, on that sheet", async () => {
    await withPage(browser, async (page) => {
      await open(page);
      await page.locator('.dock-drawer-btn[data-panel="overview"]').click();
      // The second tile is the sub-sheet, since the root opens first.
      const tile = page.locator(".sheet-tile").nth(1);
      const name = (await tile.locator(".sheet-tile-name").textContent())?.trim() ?? "";
      expect(name).not.toBe("");
      await tile.click();
      await page.waitForFunction((n) => document.querySelector(".sheet-tile.active .sheet-tile-name")?.textContent?.trim() === n, name, { timeout: 30_000 });
      await expect.poll(() => shown(page, "overview")).toBe(false);
    });
  }, 90_000);
});

describe("the dock's shortcuts", () => {
  for (const mod of ["Meta", "Control"]) {
    it(`${mod}+G shows and hides the Sheets drawer`, async () => {
      await withPage(browser, async (page) => {
        await open(page);
        await page.locator("#svg-view").click({ position: { x: 5, y: 5 } });
        await page.keyboard.press(`${mod}+g`);
        await expect.poll(() => shown(page, "overview")).toBe(true);
        await page.keyboard.press(`${mod}+g`);
        await expect.poll(() => shown(page, "overview")).toBe(false);
      });
    }, 90_000);

    it(`${mod}+Shift+F brings Query forward from behind Trace and focuses the query box`, async () => {
      await withPage(browser, async (page) => {
        await open(page);
        await page.locator(".dv-default-tab-content", { hasText: /^Trace$/ }).first().click();
        await expect.poll(() => shown(page, "query")).toBe(false);
        await page.locator("#svg-view").click({ position: { x: 5, y: 5 } });
        await page.keyboard.press(`${mod}+Shift+f`);
        await expect.poll(() => shown(page, "query")).toBe(true);
        await expect.poll(() => page.evaluate(() => document.activeElement?.classList.contains("query-text"))).toBe(true);
      });
    }, 90_000);
  }

  it("closes an open drawer for Control+Shift+F, so the query box is not under it", async () => {
    await withPage(browser, async (page) => {
      await open(page);
      await page.locator('.dock-drawer-btn[data-panel="checks"]').click();
      await expect.poll(() => shown(page, "checks")).toBe(true);
      await page.keyboard.press("Control+Shift+f");
      await expect.poll(() => shown(page, "checks")).toBe(false);
      await expect.poll(() => page.evaluate(() => document.activeElement?.classList.contains("query-text"))).toBe(true);
    });
  }, 90_000);

  it("closes an open drawer on Escape and keeps the highlight, which the next Escape clears", async () => {
    await withPage(browser, async (page) => {
      await open(page);
      const lit = () => page.evaluate(() => (document.querySelector("[data-highlight]") as HTMLElement | null)?.dataset.highlight ?? "");
      await page.keyboard.press("Control+f");
      await page.keyboard.type("R1");
      await page.keyboard.press("Enter");
      await page.locator(".query-row .query-locate", { hasText: /^R1$/ }).first().click({ timeout: 30_000 });
      await expect.poll(lit, { timeout: 30_000 }).toContain('"R1"');

      await page.locator('.dock-drawer-btn[data-panel="checks"]').click();
      await expect.poll(() => shown(page, "checks")).toBe(true);
      await page.keyboard.press("Escape");
      await expect.poll(() => shown(page, "checks")).toBe(false);
      expect(await lit()).toContain('"R1"');

      await page.keyboard.press("Escape");
      await expect.poll(lit).not.toContain('"R1"');
    });
  }, 90_000);

  it("leaves Control+G to a text field", async () => {
    await withPage(browser, async (page) => {
      await open(page);
      await page.locator("textarea.query-text").focus();
      await page.keyboard.press("Control+g");
      await page.waitForTimeout(300);
      expect(await shown(page, "overview")).toBe(false);
    });
  }, 90_000);
});
