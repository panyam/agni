// Dropping files on the Load page (agni issues 854 and 1072). Files go into the browser mount through
// the page's "Open files" input, which is the same path a drag takes, and into the browser's saved
// drops. The engine proposes the designs they make, and opening one reads it on its Load page and then
// opens the viewer. The server under test mounts the tutorial project as `tut`, so the dropped copy
// can be compared with the served one.

import { beforeAll, afterAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { join, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";
import { launch, withPage } from "./browser.js";
import { hideDrawers, showPanel } from "./panels.js";
import { storedZip, walk } from "./storedzip.js";

// The design's summary line, which Properties shows at the design level (agni issue 902). It names
// the read, so "faithful" in it says the schematic was drawn rather than an auto-layout.
const DESIGN_SUMMARY = '[data-component="properties"] dd[data-row="read"]';

const base = (): string => inject("baseUrl");
const repo = resolve(fileURLToPath(new URL("../..", import.meta.url)));
const tutorial = join(repo, "examples", "tutorial-project");
const gateway = join(tutorial, "boards", "gateway");
const apiPrefix = "/agni.v1.webapi.";

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

function record(page: Page): { network: string[]; errors: string[] } {
  const log = { network: [] as string[], errors: [] as string[] };
  page.on("request", (r) => log.network.push(new URL(r.url()).pathname));
  page.on("pageerror", (e) => log.errors.push(String(e)));
  return log;
}

async function runChecks(page: Page): Promise<string[]> {
  await showPanel(page, "checks");
  await page.click(".checks-run", { timeout: 60_000 });
  await page.waitForSelector(".check-locate", { timeout: 60_000 });
  const rows = await page.locator(".check-locate").allTextContents();
  await hideDrawers(page);
  return rows;
}

describe("dropping files on the Load page", () => {
  it("opens a dropped zip's declared design and finds what the server finds in the same files", async () => {
    let served: string[] = [];
    await withPage(browser, async (page) => {
      // The served run reads the tutorial without its datasheets line. No host serves a snapshot of
      // a dropped zip's params folder, so the browser engine leaves it out and says so (agni issues
      // 2523, 2542), and both runs read the same inputs.
      await page.goto(`${base()}/mounts/tutbare/boards/gateway/load`, { waitUntil: "domcontentloaded" });
      served = await runChecks(page);
    });
    await withPage(browser, async (page) => {
      const log = record(page);
      await page.goto(`${base()}/mounts/local/load/?engine=wasm`, { waitUntil: "domcontentloaded" });
      await page.waitForSelector("#drop-open:not([hidden])", { timeout: 60_000 });
      await page.setInputFiles("#drop-input", { name: "tutorial.zip", mimeType: "application/zip", buffer: storedZip(tutorial) });

      const dialog = page.locator("#drop-dialog");
      await expect.poll(() => dialog.evaluate((d) => (d as HTMLDialogElement).open), { timeout: 60_000 }).toBe(true);
      expect(await dialog.textContent()).toContain("declared by its design.yaml");
      await dialog.locator(".drop-design-open").first().click();

      const dropped = await runChecks(page);
      expect(served.length, "the served run found nothing, so agreeing with it proves nothing").toBeGreaterThan(0);
      expect([...dropped].sort()).toEqual([...served].sort());
      expect(page.url()).toMatch(/\/mounts\/local\/drop-[a-z0-9]+\/tutorial\.zip\/boards\/gateway/);

      // The design never touched the server: no analysis call, no listing, no file read.
      expect(log.network.filter((p) => p.startsWith(apiPrefix) && !p.endsWith("/ListMounts"))).toEqual([]);
      expect(log.network.some((p) => p.startsWith("/raw/"))).toBe(false);
      expect(log.errors).toEqual([]);
    });
  });

  // A file picker can pick only files, so a folder arrives through a second input that carries
  // webkitdirectory, with each file's path inside the folder, as a dragged folder's are (agni 878).
  // The project folder is picked, since the gateway's design.yaml names the project.yaml above it
  // and a design is refused without the project it extends (agni 1136).
  it("opens a folder picked whole, with the design its design.yaml declares", async () => {
    await withPage(browser, async (page) => {
      const log = record(page);
      await page.goto(`${base()}/mounts/local/load/?engine=wasm`, { waitUntil: "domcontentloaded" });
      await page.waitForSelector("#drop-folder:not([hidden])", { timeout: 60_000 });
      await page.setInputFiles("#drop-folder-input", tutorial);

      const dialog = page.locator("#drop-dialog");
      await expect.poll(() => dialog.evaluate((d) => (d as HTMLDialogElement).open), { timeout: 60_000 }).toBe(true);
      expect(await dialog.textContent()).toContain("declared by its design.yaml");
      await dialog.locator(".drop-design-open").first().click();

      expect((await runChecks(page)).length).toBeGreaterThan(0);
      expect(page.url()).toMatch(/\/mounts\/local\/drop-[a-z0-9]+\/tutorial-project\/boards\/gateway\//);
      await expect.poll(() => page.locator(DESIGN_SUMMARY).textContent(), { timeout: 30_000 }).toContain("faithful");
      expect(log.network.filter((p) => p.startsWith(apiPrefix) && !p.endsWith("/ListMounts"))).toEqual([]);
      expect(log.errors).toEqual([]);
    });
  });

  it("proposes a design.yaml for loose files and opens the design it declares", async () => {
    await withPage(browser, async (page) => {
      const log = record(page);
      await page.goto(`${base()}/mounts/local/load/?engine=wasm`, { waitUntil: "domcontentloaded" });
      await page.waitForSelector("#drop-open:not([hidden])", { timeout: 60_000 });
      const loose = walk(gateway).filter((p) => !p.endsWith("design.yaml") && !p.includes(`${sep}symbols${sep}`));
      await page.setInputFiles("#drop-input", loose);

      const dialog = page.locator("#drop-dialog");
      await expect.poll(() => dialog.evaluate((d) => (d as HTMLDialogElement).open), { timeout: 60_000 }).toBe(true);
      const yaml = await dialog.locator(".drop-design-yaml").first().inputValue();
      expect(yaml).toContain("entry: gateway.edn");
      expect(yaml).toContain("  - gateway.kicad_sch");
      expect(yaml).not.toContain("gateway-rev-c");
      await dialog.locator(".drop-design-open").first().click();

      expect((await runChecks(page)).length).toBeGreaterThan(0);
      expect(page.url()).toMatch(/\/mounts\/local\/drop-[a-z0-9]+\/gateway\.edn\/view/);
      // The schematic is drawn because the written design.yaml names gateway.kicad_sch as a companion.
      // A netlist read without it would draw an auto-layout.
      await expect.poll(() => page.locator(DESIGN_SUMMARY).textContent(), { timeout: 30_000 }).toContain("faithful");
      expect(log.network.filter((p) => p.startsWith(apiPrefix) && !p.endsWith("/ListMounts"))).toEqual([]);
      expect(log.errors).toEqual([]);
    });
  });

  // The descriptor for a design inside a zip cannot sit in the archive, so the page writes it to the
  // mount's overlay (fshost.OverlayDir) and it reads as if it did.
  it("declares and opens a design proposed from a zip with no design.yaml", async () => {
    await withPage(browser, async (page) => {
      const log = record(page);
      await page.goto(`${base()}/mounts/local/load/?engine=wasm`, { waitUntil: "domcontentloaded" });
      await page.waitForSelector("#drop-open:not([hidden])", { timeout: 60_000 });
      const zip = storedZip(gateway, (p) => !p.endsWith("design.yaml"));
      await page.setInputFiles("#drop-input", { name: "gateway.zip", mimeType: "application/zip", buffer: zip });

      const dialog = page.locator("#drop-dialog");
      await expect.poll(() => dialog.evaluate((d) => (d as HTMLDialogElement).open), { timeout: 60_000 }).toBe(true);
      expect(await dialog.locator(".drop-design-yaml").first().inputValue()).toContain("entry: gateway.edn");
      await dialog.locator(".drop-design-open").first().click();

      expect((await runChecks(page)).length).toBeGreaterThan(0);
      expect(page.url()).toMatch(/\/mounts\/local\/drop-[a-z0-9]+\/gateway\.zip\/gateway\.edn\/view/);
      await expect.poll(() => page.locator(DESIGN_SUMMARY).textContent(), { timeout: 30_000 }).toContain("faithful");
      // The zip carries the gateway's symbols/ beside the proposed design.yaml, and a design in no
      // project still reads its own symbol library (agni issue 887), so every part is drawn.
      expect((await page.locator("#undrawn-note").textContent())?.trim() ?? "").toBe("");
      expect(log.errors).toEqual([]);
    });
  });

  // A drop is kept in the browser's storage, so the viewer reopens it after a reload without the
  // Load page, and without a single request to the server.
  it("reopens a dropped design after a reload, from what the browser kept", async () => {
    await withPage(browser, async (page) => {
      const log = record(page);
      await page.goto(`${base()}/mounts/local/load/?engine=wasm`, { waitUntil: "domcontentloaded" });
      await page.waitForSelector("#drop-folder:not([hidden])", { timeout: 60_000 });
      await page.setInputFiles("#drop-folder-input", tutorial);
      const dialog = page.locator("#drop-dialog");
      await expect.poll(() => dialog.evaluate((d) => (d as HTMLDialogElement).open), { timeout: 60_000 }).toBe(true);
      await dialog.locator(".drop-design-open").first().click();
      const first = await runChecks(page);
      expect(first.length).toBeGreaterThan(0);
      const viewer = page.url();
      expect(new URL(viewer).searchParams.has("loaded"), "the Load page's marker stayed in the address").toBe(false);

      const pages: string[] = [];
      page.on("framenavigated", (f) => {
        if (f === page.mainFrame()) pages.push(new URL(f.url()).pathname);
      });
      await page.reload({ waitUntil: "domcontentloaded" });
      expect(await runChecks(page)).toEqual(first);
      expect(pages.filter((p) => p.endsWith("/load")), "a reload of a read design went back through the Load page").toEqual([]);
      expect(page.url()).toBe(viewer);

      // The drop page lists it, and deleting it sends the next open of the design back to the Load
      // page, which says the files are gone.
      await page.goto(`${base()}/mounts/local/load/?engine=wasm`, { waitUntil: "domcontentloaded" });
      const row = page.locator(".ld-drop").first();
      await expect.poll(() => row.textContent(), { timeout: 30_000 }).toContain("tutorial-project");
      await row.locator(".ld-drop-delete").click();
      // The delete is an IndexedDB transaction. A navigation that starts before it commits aborts it.
      await expect.poll(() => page.locator(".ld-drop").count(), { timeout: 30_000 }).toBe(0);
      await page.goto(viewer, { waitUntil: "domcontentloaded" });
      const failed = page.locator("#load-failed");
      await expect.poll(() => failed.isVisible(), { timeout: 60_000 }).toBe(true);
      expect(await failed.textContent()).toContain("no longer keeps");
      expect(log.network.filter((p) => p.startsWith(apiPrefix) && !p.endsWith("/ListMounts"))).toEqual([]);
      expect(log.errors).toEqual([]);
    });
  });

  it("refuses a dropped design on the server engine instead of sending it", async () => {
    await withPage(browser, async (page) => {
      const log = record(page);
      await page.goto(`${base()}/mounts/local/drop-x/board.edn/view`, { waitUntil: "domcontentloaded" });
      const note = page.locator("#engine-note");
      await expect.poll(() => note.isVisible(), { timeout: 60_000 }).toBe(true);
      expect(await note.textContent()).toContain("needs the browser engine");
      await page.waitForTimeout(1000);
      const naming = log.network.filter((p) => p.startsWith(apiPrefix) && !p.startsWith(`${apiPrefix}WorkspaceService/`) && !p.endsWith("/ListRules") && !p.endsWith("/ListRelations"));
      expect(naming).toEqual([]);
    });
  });
});
