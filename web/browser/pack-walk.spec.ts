// Mission #2409's step 7, in part (agni issues 2423 and 2424). On rev 2b of the properties example a
// reader selects PMIC_IO_1V8, and the Properties panel lists its name's, intent's and LDO's claims and
// says the intent disagrees with the datasheet. On rev 1 under a copy of the project whose rail-prefix
// assignment overlaps feedback, the reader opens the Pack panel, makes rail-prefix yield to feedback
// and switching, and presses Try. The panel's changes match CompareAssignments row for row, and each
// claim's new standing is the one `agni explain` gives the resolved project.

import { beforeAll, afterAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { execFileSync } from "node:child_process";
import { appendFileSync, cpSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { launch, withPage } from "./browser.js";
import { showPanel } from "./panels.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const RAIL_PREFIX = "      - name: rail-prefix\n        match: ['^[0-9]+V[0-9]*_']\n        sets: {role: rail}\n";

let browser: Browser;
let server: Server;
let lab: string;

beforeAll(async () => {
  lab = mkdtempSync(join(tmpdir(), "agni-pack-"));
  // The overlap copy, as the exercise's step 4 makes it, and the resolved copy of step 5.
  for (const [name, extra] of [["overlap", ""], ["resolved", "        yields_to: [feedback, switching]\n"]]) {
    cpSync(join(repoRoot, "examples", "properties-project"), join(lab, name), { recursive: true });
    appendFileSync(join(lab, name, "project.yaml"), RAIL_PREFIX + extra);
  }
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agni serve (pack walk)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `127.0.0.1:${port}`, "--mount", `lab=${lab}`, "--mount", `props=${join(repoRoot, "examples", "properties-project")}`, "--web-dir", "web"],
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

// select finds an entity with the find box and selects it, as a reader would.
async function select(page: Page, name: string): Promise<void> {
  // The page binds "/" once the design has opened, which the Properties panel's heading shows.
  await page.locator("#properties-panel .pr-title").first().waitFor({ timeout: 60_000 });
  await page.keyboard.press("/");
  await page.keyboard.type(name);
  await page.locator(".find-row .find-label", { hasText: new RegExp(`^${name}$`) }).first().waitFor({ timeout: 60_000 });
  await page.keyboard.press("Enter");
}

describe("the claims section and the Pack panel", () => {
  it("lists PMIC_IO_1V8's claims on rev 2b and says the intent disagrees with the datasheet", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/mounts/props/boards/rev-2b/view`, { waitUntil: "domcontentloaded" });
      await showPanel(page, "properties");
      await select(page, "PMIC_IO_1V8");
      const rows = page.locator(".pr-claims .pr-claim");
      await rows.first().waitFor({ timeout: 60_000 });
      const claims = await rows.evaluateAll((trs) => trs.map((tr) => tr.getAttribute("data-claim")));
      expect(claims).toEqual(expect.arrayContaining(["volts=assign:rail-volts", "volts=intent:io_rail", "volts=datasheet:SYN-LDO-3V0"]));
      expect(await page.locator(".pr-claims .pr-disagreement").innerText()).toContain("2.94 to 3.06 V");
    });
  }, 120_000);

  it("tries rail-prefix yielding to feedback, and matches CompareAssignments and agni explain", async () => {
    const want = await compareRows();
    expect(want.length, "the overlap copy's change has rows to compare").toBeGreaterThan(0);
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/mounts/lab/overlap/boards/rev-1/view`, { waitUntil: "domcontentloaded" });
      await showPanel(page, "lexicon");
      const row = page.locator('.pack-row[data-part="assignment:rail-prefix"]');
      await row.waitFor({ timeout: 120_000 });
      await row.locator('input[aria-label="rail-prefix yields to"]').fill("feedback, switching");
      await row.locator(".pack-ranks-set").click();
      await page.locator(".pack-row-put[data-part=\"assignment:rail-prefix\"]").waitFor();
      await page.locator(".pack-try").click();
      const changes = page.locator('.pack-result[data-table="claim_changes"] .pack-change');
      await changes.first().waitFor({ timeout: 120_000 });
      const got = await changes.evaluateAll((trs) => trs.map((tr) => [...tr.querySelectorAll("td")].slice(1).map((td) => td.textContent).join("|")));
      expect(got).toEqual(want);
    });
    // Each claim the change touches stands in `agni explain` of the resolved copy as the panel said.
    const explain = execFileSync(inject("agniBin"), ["explain", join(lab, "resolved", "boards", "rev-1"), "--net", "12V_FB"], { cwd: repoRoot, encoding: "utf8" });
    for (const r of want.filter((w) => w.split("|")[2] === "12V_FB")) {
      const [change, , , , key, value, producer] = r.split("|");
      const line = explain.split("\n").find((l) => l.includes(producer) && l.trim().startsWith(key) && l.includes(value));
      expect(line, `agni explain lists ${producer}'s ${key}`).toBeDefined();
      if (change === "beaten") expect(line).toContain("beaten by");
      if (change === "counts") expect(line).toContain("counts");
    }
  }, 240_000);
});

describe("the colour-by lens", () => {
  // The lens's layers come first in what the canvas is asked to light, in the legend's order, so the
  // walk reads which nets took which value from the canvas's data-highlight (agni issue 2425).
  const lensLayers = (page: Page) =>
    page.evaluate(() => JSON.parse(document.querySelector<HTMLElement>("[data-highlight]")?.dataset.highlight ?? "[]") as { nets?: string[] }[]);
  const legend = (page: Page) => page.locator(".lens-row").evaluateAll((rows) => rows.map((r) => r.getAttribute("data-value") ?? ""));

  it("colours rev 1's 1.8 V and 3.3 V nets by two domains, and hatches PMIC_IO_1V8 on rev 2b", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/mounts/props/boards/rev-1/view`, { waitUntil: "domcontentloaded" });
      const pick = page.locator('select[aria-label="colour nets by"]');
      await pick.locator('option[value="domain"]').waitFor({ state: "attached", timeout: 120_000 });
      await pick.selectOption("domain");
      await page.locator('.lens-legend[data-key="domain"]').waitFor({ timeout: 60_000 });
      const values = await legend(page);
      const layers = await lensLayers(page);
      const layerOf = (net: string) => layers.findIndex((l) => l.nets?.includes(net));
      const io = layerOf("PMIC_IO_1V8");
      const core = layerOf("PMIC_CORE_3V3");
      expect(io, "PMIC_IO_1V8 is lit by the lens").toBeGreaterThanOrEqual(0);
      expect(core, "PMIC_CORE_3V3 is lit by the lens").toBeGreaterThanOrEqual(0);
      expect(io).not.toBe(core);
      expect(values[io]).not.toBe(values[core]);
      expect(values.slice(0, 2).every((v) => !v.startsWith("no "))).toBe(true);

      // The choice is kept per browser, so rev 2b opens under the same lens.
      await page.goto(`${server.base}/mounts/props/boards/rev-2b/view`, { waitUntil: "domcontentloaded" });
      await page.locator('.lens-legend[data-key="domain"] .lens-row[data-value="claims disagree"]').waitFor({ timeout: 120_000 });
      const rows = await legend(page);
      const hatched = (await lensLayers(page))[rows.indexOf("claims disagree")];
      expect(hatched?.nets).toContain("PMIC_IO_1V8");
      expect(hatched?.nets).not.toContain("PMIC_CORE_3V3");
    });
  }, 240_000);
});

// compareRows asks the server's PropertyService what the yield changes on the overlap copy's rev 1,
// each claim change as the panel prints it, without the snapshot column. Connect takes JSON, so the
// two calls are plain posts.
async function compareRows(): Promise<string[]> {
  const call = async (method: string, body: unknown) => {
    const r = await fetch(`${server.base}/agni.v1.webapi.${method}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
    if (!r.ok) throw new Error(`${method}: ${r.status} ${await r.text()}`);
    return r.json();
  };
  const snap = await call("SnapshotService/Ingest", { snapshot: { uri: "mount://lab/overlap/boards/rev-1" } });
  const resp = await call("PropertyService/CompareAssignments", {
    snapshots: [snap.name],
    operations: [{ put: { name: "rail-prefix", match: ["^[0-9]+V[0-9]*_"], sets: { role: "rail" }, yieldsTo: ["feedback", "switching"] } }],
  });
  const t = (resp.tables ?? []).find((x: { name: string }) => x.name === "claim_changes");
  return (t?.rows ?? []).map((r: { cells?: string[] }) => (r.cells ?? []).slice(1).join("|"));
}
