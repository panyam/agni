// The library pages keep a board's revisions in series (agni issue 2442). It drives the pages as a
// person does. A project MotherBoard gets a series DV0 from its page, and DV0 two revisions uploaded
// from its page. A series DV1 starts from DV0 @2, named as its predecessor. Archiving DV0 @1 takes it
// out of DV0's list until the page asks for archived revisions, and deleting DV0 @2 is refused,
// naming DV1 @1, which came after it. The boards are small netlists the walk writes.
//
// The viewer then reads DV1 @1 by name (agni issue 2436). Its crumb names MotherBoard, DV1 and @1,
// one click compares it against DV0 @2, and its compare picker lists DV0 @3 as archived once asked.
import { afterAll, beforeAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { launch, withPage } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const shots = process.env.SCREENSHOT_DIR ?? "";

let browser: Browser;
let server: Server;
let boards: string;

// board writes a netlist folder whose revision n adds one resistor, so each revision differs.
function board(name: string, n: number): string {
  const dir = join(boards, name);
  mkdirSync(dir, { recursive: true });
  const parts = ["R1", "R2", ...Array.from({ length: n }, (_, i) => `R${i + 3}`)].join(" ");
  const last = `R${n + 2}`;
  writeFileSync(
    join(dir, "mb.tel"),
    `$PACKAGES\n'RES-10K' ! 'RC0603FR-0710KL' ;  ${parts}\n'IC-MCU' ! 'STM32G0B1' ;  U1\n$NETS\n'+3V3' ;  U1.1 R1.1 R2.1\n'SDA' ;  U1.2 R1.2 ${last}.1\n'SCL' ;  U1.3 R2.2\n'GND' ;  U1.4 ${last}.2\n$END\n`,
  );
  return dir;
}

async function shot(page: Page, name: string): Promise<void> {
  if (!shots) return;
  mkdirSync(shots, { recursive: true });
  await page.screenshot({ path: join(shots, name), fullPage: true });
}

// makeSeries makes a series from a project's page and returns its page's path.
async function makeSeries(page: Page, project: string, title: string, snap = ""): Promise<string> {
  await page.goto(project);
  await page.locator("[data-action=new-series]").click();
  const form = page.getByTestId("new-series");
  await form.locator('input[name="title"]').fill(title);
  await form.locator("input[value=later]").check();
  if (snap) await shot(page, snap);
  await form.locator("[data-action=save]").click();
  const row = page.locator("[data-testid=project-series] tbody tr", { hasText: title });
  await row.waitFor({ timeout: 30_000 });
  return (await row.locator("a").getAttribute("href")) ?? "";
}

// upload opens New revision on a series' page and sends a folder as its next revision, after predecessor when one is named,
// and waits for the list to hold count revisions.
async function upload(page: Page, folder: string, count: number, predecessor = "", snap = ""): Promise<void> {
  // New revision opens a modal holding the upload (agni issue 2660), and the upload closes it.
  await page.locator("[data-action=new-revision]").click();
  const form = page.getByTestId("next-revision");
  await form.locator('input[name="predecessor"]').fill(predecessor);
  await page.getByTestId("next-files-folder").setInputFiles(folder);
  await form.getByTestId("next-picked").waitFor();
  if (snap) await shot(page, snap);
  await form.locator("button[type=submit]").click();
  await expect.poll(() => page.locator("[data-testid=revisions] tbody tr").count(), { timeout: 60_000 }).toBe(count);
}

beforeAll(async () => {
  boards = mkdtempSync(join(tmpdir(), "agni-series-boards-"));
  const store = mkdtempSync(join(tmpdir(), "agni-series-store-"));
  const uploads = mkdtempSync(join(tmpdir(), "agni-series-uploads-"));
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agni serve (series)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `127.0.0.1:${port}`, "--store", pathToFileURL(store).href, "--uploads", pathToFileURL(uploads).href, "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
  browser = await launch();
}, 120_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

describe("a board's revisions on the library pages", () => {
  it("makes a project and DV0, uploads two revisions, starts DV1 from DV0 @2, archives @1, refuses a delete, and diffs DV1 @1 against its predecessor", async () => {
    await withPage(browser, async (page) => {
      const base = server.base;
      await page.goto(`${base}/projects/`);
      await page.locator("[data-action=new-project]").click();
      const made = page.getByTestId("new-project");
      await made.locator('input[name="title"]').fill("MotherBoard");
      await made.getByText("More").click();
      await shot(page, "new-project.png");
      await made.locator("[data-action=save]").click();
      await page.waitForURL(/\/projects\/p[a-z2-7]{7}$/, { timeout: 30_000 });
      const project = page.url();

      const dv0 = base + (await makeSeries(page, project, "DV0", "new-series.png"));
      await shot(page, "project-series.png");
      await page.goto(dv0);
      await upload(page, board("r1", 1), 1);
      await upload(page, board("r2", 2), 2, "", "new-revision.png");
      const rows = page.locator("[data-testid=revisions] tbody tr");
      expect(await rows.evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.revision))).toEqual(["1", "2"]);
      const d1 = (await rows.nth(0).getAttribute("data-design")) ?? "";
      const d2 = (await rows.nth(1).getAttribute("data-design")) ?? "";
      expect(await rows.nth(1).locator(".lb-after a").getAttribute("href")).toBe(`/designs/${d1.slice("designs/".length)}`);
      await shot(page, "series.png");

      const dv0Id = dv0.slice(dv0.lastIndexOf("/") + 1);
      const dv1 = base + (await makeSeries(page, project, "DV1"));
      await page.goto(dv1);
      await upload(page, board("dv1", 3), 1, `series/${dv0Id}@2`);
      const e1Row = page.locator("[data-testid=revisions] tbody tr").first();
      const e1 = (await e1Row.getAttribute("data-design")) ?? "";
      expect(await e1Row.locator(".lb-after a").getAttribute("href")).toBe(`/designs/${d2.slice("designs/".length)}`);

      // A design's page names what it reads under, and edits its title and libraries in a modal.
      await page.goto(`${base}/designs/${d2.slice("designs/".length)}`);
      await page.getByTestId("reads-under").waitFor();
      await shot(page, "design.png");
      await page.locator("[data-action=edit-design]").click();
      await page.getByTestId("design-info").waitFor();
      await shot(page, "edit-design.png");
      await page.getByTestId("design-info").locator("[data-action=cancel]").click();

      await page.goto(`${base}/designs/${d1.slice("designs/".length)}`);
      await page.getByTestId("archive").click();
      await expect.poll(() => page.getByTestId("archive").textContent(), { timeout: 30_000 }).toBe("Unarchive");
      await page.goto(dv0);
      await expect.poll(() => page.locator("[data-testid=revisions] tbody tr").count(), { timeout: 30_000 }).toBe(1);
      await page.getByTestId("show-archived").check();
      await expect.poll(() => page.locator("[data-testid=revisions] tbody tr").count(), { timeout: 30_000 }).toBe(2);
      expect(await page.locator(`[data-design="${d1}"] .lb-archived`).textContent()).toBe("archived");

      await page.goto(`${base}/designs/${d2.slice("designs/".length)}`);
      await page.getByTestId("delete").click();
      const refused = page.getByTestId("delete-refused");
      await refused.waitFor({ timeout: 30_000 });
      expect(await refused.locator("li").evaluateAll((els) => els.map((e) => (e as HTMLElement).dataset.design))).toEqual([e1]);
      await shot(page, "delete-refused.png");

      await page.goto(dv0);
      await upload(page, board("r3", 3), 2);
      const d3 = (await page.locator('[data-testid=revisions] tr[data-revision="3"]').getAttribute("data-design")) ?? "";
      await page.goto(`${base}/designs/${d3.slice("designs/".length)}`);
      await page.getByTestId("archive").click();
      await expect.poll(() => page.getByTestId("archive").textContent(), { timeout: 30_000 }).toBe("Unarchive");

      await page.goto(`${base}/designs/${e1.slice("designs/".length)}/view`);
      const nav = page.getByTestId("series-nav");
      await nav.waitFor({ timeout: 60_000 });
      expect(await nav.locator("a").allTextContents()).toEqual(["MotherBoard", "DV1"]);
      expect(await nav.locator(".series-rev").textContent()).toBe("@1");
      expect(await nav.getByTestId("compare-predecessor").textContent()).toBe("Compare with DV0 @2");
      await nav.getByTestId("compare-predecessor").click();
      await page.waitForSelector(".diff-legend .diff-chip", { timeout: 60_000 });
      expect(await page.locator(".diff-error").count()).toBe(0);
      expect(await page.locator(".diff-file").first().getAttribute("title")).toContain(d2.slice("designs/".length));
      expect(await page.locator(".diff-file").last().getAttribute("title")).toContain(e1.slice("designs/".length));
      expect(await page.locator(".diff-legend .diff-chip", { hasText: /added/ }).count()).toBeGreaterThan(0);
      await shot(page, "viewer-predecessor.png");

      await page.locator(".compare-btn").click();
      const related = page.getByTestId("compare-related");
      await related.locator("li").first().waitFor({ timeout: 30_000 });
      expect(await related.locator("li").first().textContent()).toBe("DV0 @2 · predecessor");
      expect(await related.locator(`li[data-design="${d3}"]`).count()).toBe(0);
      await related.getByTestId("compare-show-archived").check();
      await expect.poll(() => related.locator(`li[data-design="${d3}"]`).textContent(), { timeout: 30_000 }).toBe("DV0 @3 · archived");
      await shot(page, "viewer-related.png");
    });
  }, 300_000);
});
