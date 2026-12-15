// The Checks panel's acknowledge form (agni issue 2397). jsdom has no layout, and the form once
// squeezed the row it sits in: the subject column shrank to a few letters and the form's own
// buttons wrapped mid-word. The design is the gate's cut of Jetson, on the suite's server, which
// keeps marks under its store. The markup walk shares that store and acknowledges findings on the
// same design, so the spec takes the first net finding still open to acknowledge.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { launch, withPage } from "./browser.js";
import { showPanel } from "./panels.js";

const base = (): string => inject("baseUrl");

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

async function checked(page: Page): Promise<void> {
  await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=svg`, { waitUntil: "networkidle" });
  await page.waitForFunction(() => document.querySelectorAll("#svg-view svg *").length > 0, null, { timeout: 60_000 });
  await showPanel(page, "checks");
  await page.click(".checks-run");
  await page.waitForFunction(() => document.querySelector(".checks-run")?.textContent?.trim() === "Run checks", null, { timeout: 120_000 });
}

describe("the acknowledge form", () => {
  it("opens without squeezing its row", async () => {
    await withPage(browser, async (page) => {
      await checked(page);
      const open = page.locator("tr").filter({ has: page.locator('.check-locate[title^="locate net "]') }).filter({ has: page.locator('[data-action="acknowledge"]') });
      const title = (await open.first().locator(".check-locate").first().getAttribute("title"))!;
      const row = page.locator("tr", { has: page.locator(`.check-locate[title="${title}"]`) }).first();
      const subject = row.locator(".check-subject");
      const before = (await subject.boundingBox())!.width;
      await row.locator('[data-action="acknowledge"]').click();
      await page.locator("[data-ack-reason]").waitFor();
      const after = (await subject.boundingBox())!.width;
      expect(after, `the subject column went from ${before} to ${after} px wide`).toBeGreaterThan(before * 0.9);
      for (const sel of [".check-ack-save", ".check-ack-cancel"]) {
        const button = row.locator(sel);
        // One line of a button with its padding is about 1.6 font sizes tall, and two lines about 2.8.
        const tall = await button.evaluate((e) => e.getBoundingClientRect().height / parseFloat(getComputedStyle(e).fontSize));
        expect(tall, `${sel} is ${tall.toFixed(1)} font sizes tall, so its label wraps`).toBeLessThan(2.2);
      }
    });
  }, 180_000);
});
