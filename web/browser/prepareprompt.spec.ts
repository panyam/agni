// The prepare prompt over the page's loader (agni issue 2729). A serve-role host refuses a view
// nobody prepared, and the page asks whether to prepare it while its loader still says it's reading.
// The loader covers the page above every dialog, so only a browser shows which one takes the click.

import { beforeAll, afterAll, describe, expect, it, inject } from "vitest";
import type { Browser } from "playwright-core";
import { launch, withPage } from "./browser.js";

const base = (): string => inject("baseUrl");

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

describe("the prepare prompt", () => {
  it("hides the loader while it asks, and takes the click", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/kicad/hier_bus_root.kicad_sch/view?mode=svg`, { waitUntil: "networkidle" });
      await page.waitForSelector(".query-mode", { timeout: 30_000 });
      const seen = await page.evaluate(() => {
        const busy = document.getElementById("render-busy")!;
        busy.classList.add("on");
        busy.textContent = "Reading the schematic";
        // The markup promptView in web/src/prepareprompt.ts appends to the body.
        const dialog = document.createElement("div");
        dialog.className = "prepare-prompt";
        const yes = document.createElement("button");
        yes.textContent = "Prepare it";
        dialog.append(yes);
        document.body.append(dialog);
        const r = yes.getBoundingClientRect();
        const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
        const whileAsking = getComputedStyle(busy).display;
        dialog.remove();
        return { hitButton: hit === yes, whileAsking, after: getComputedStyle(busy).display };
      });
      expect(seen.hitButton, "the point under Prepare it hits the button, not the loader").toBe(true);
      expect(seen.whileAsking, "the loader is hidden while the prompt asks").toBe("none");
      expect(seen.after, "the loader shows again once the prompt closes").toBe("flex");
    });
  }, 90_000);
});
