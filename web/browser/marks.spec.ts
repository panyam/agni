// A mark survives a server restart (agni issue 1594). The spec runs its own server on a store of its
// own, marks C38 on the gate's cut of Jetson, stops the server, starts it again on the same store,
// reopens the design and clicks the mark. The click has to land on C38 again. It then resolves the
// mark, and a reload must still read it resolved (agni issue 1615).

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { launch, withPage } from "./browser.js";
import { freePort, start } from "./childserver.js";
import { showPanel } from "./panels.js";
import { picked } from "./picks.js";

const repoRoot = fileURLToPath(new URL("../../", import.meta.url));
const store = pathToFileURL(mkdtempSync(join(tmpdir(), "agni-marks-store-"))).href;

async function serve() {
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const server = await start({
    what: "agni serve (marks)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `:${port}`, "--mount", "probe=examples/cross-probe-project", "--store", store, "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
  return { base, server };
}

async function open(page: Page, base: string): Promise<void> {
  await page.goto(`${base}/mounts/probe/boards/jetson-cut/view?mode=svg`, { waitUntil: "networkidle" });
  await page.waitForFunction(() => document.querySelectorAll("#svg-view svg *").length > 0, null, { timeout: 60_000 });
}

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

describe("a mark", () => {
  it("is found again after the server restarts, and a click on it selects its part", async () => {
    const first = await serve();
    try {
      await withPage(browser, async (page) => {
        await open(page, first.base);
        await page.locator("#svg-view").click({ position: { x: 5, y: 5 } });
        await page.keyboard.press("/");
        await page.keyboard.type("C38");
        await page.waitForSelector(".find-row");
        const labels = await page.locator(".find-row .find-label").allInnerTexts();
        await page.locator(".find-row").nth(labels.findIndex((l) => l.trim() === "C38")).click();
        await picked(page, "C38");
        // The find box keeps the focus, and a shortcut never fires in a text field.
        await page.locator('[data-component="properties"] .pr-title').click();
        await page.keyboard.press("b");
        await page.locator("[data-mark-note]").fill("suspect, check its value");
        await page.keyboard.press("Enter");
        await page.locator('[data-mark-key="component:C38"]').waitFor({ timeout: 10_000 });
      });
    } finally {
      await first.server.stop();
    }

    const again = await serve();
    try {
      await withPage(browser, async (page) => {
        await open(page, again.base);
        await showPanel(page, "marks");
        const row = page.locator('[data-mark-key="component:C38"]');
        await row.waitFor({ timeout: 10_000 });
        expect(await row.getAttribute("data-mark-state")).toBe("open");
        expect(await row.textContent()).toContain("suspect, check its value");
        await row.click();
        await picked(page, "C38");

        // Resolving is kept on the server, so a reload still reads it resolved (agni issue 1615).
        await row.locator('[data-action="resolve"]').click();
        await page.waitForFunction(() => document.querySelector('[data-mark-key="component:C38"]')?.getAttribute("data-mark-state") === "resolved", null, { timeout: 10_000 });
        await open(page, again.base);
        await showPanel(page, "marks");
        await row.waitFor({ timeout: 10_000 });
        expect(await row.getAttribute("data-mark-state")).toBe("resolved");
        await page.locator('[data-action="hide-resolved"]').click();
        expect(await row.count()).toBe(0);
      });
    } finally {
      await again.server.stop();
    }
  }, 240_000);
});
