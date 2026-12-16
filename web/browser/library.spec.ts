// The designs page uploads designs to a server's store, and they come back after a restart (agni
// issues 1719, 1697). It drives the pages as a person does. Two Jetson baseboards go up as two designs
// of the series jetson through the new-design form. The Jetson project's rules go up as a rule set from
// its folder, and the newer design is validated against it, which keeps a report. The two designs go
// into a project with the rule set as its default, and the newer one is diffed against the older. Its
// schematic is replaced on its page, which marks the report as run on earlier files. The server
// restarts over the same --store and --uploads, everything reads back, and the newer design opens
// in the viewer.
//
// It uploads the Jetson revisions 1.1.2 and 1.1.3 when `make samples-revisions` fetched them, and
// otherwise the oracle corpus's Jetson board twice, so the gate runs it without the revisions.
// SCREENSHOT_DIR keeps a screenshot of each page it reaches.

import { afterAll, beforeAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { cpSync, existsSync, mkdirSync, mkdtempSync, appendFileSync, readFileSync, writeFileSync } from "node:fs";
import { createHash } from "node:crypto";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { launch, withPage } from "./browser.js";
import { hideDrawers, showPanel } from "./panels.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const samples = join(repoRoot, "tools", "samples");
const revisions = join(samples, "revisions");
// LIBRARY_ORACLE=1 uploads the oracle corpus's board even where the revisions were fetched, as the
// gate does without them.
const useRevisions = process.env.LIBRARY_ORACLE !== "1" && existsSync(join(revisions, "jetson-agx-thor-baseboard-1.1.2"));
const older = useRevisions ? join(revisions, "jetson-agx-thor-baseboard-1.1.2") : join(samples, "boards", "jetson-agx-thor-baseboard");
const newer = useRevisions ? join(revisions, "jetson-agx-thor-baseboard-1.1.3") : older;
const shots = process.env.SCREENSHOT_DIR ?? "";

let browser: Browser;
let server: Server;
let port: number;
let store: string;
let uploads: string;

async function serve(): Promise<Server> {
  const base = `http://127.0.0.1:${port}`;
  return start({
    what: "agni serve (library)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `127.0.0.1:${port}`, "--store", pathToFileURL(store).href, "--uploads", pathToFileURL(uploads).href, "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
}

async function shot(page: Page, name: string): Promise<void> {
  if (!shots) return;
  mkdirSync(shots, { recursive: true });
  await page.screenshot({ path: join(shots, name), fullPage: true });
}

// designPage matches a design's own page, /designs/<id>, whose id the server picks (agni issue 2568).
const designPage = (u: URL) => /^\/designs\/[a-z0-9]+$/.test(u.pathname);

// openedId is the id of the design whose page the browser shows.
const openedId = (page: Page) => new URL(page.url()).pathname.slice("/designs/".length);

// newDesign opens New on the list page, which shows the new-design form.
async function newDesign(page: Page) {
  await page.goto(`${server.base}/designs/`);
  await page.getByTestId("new-btn").click();
  const form = page.getByTestId("new-design");
  expect(await form.locator("h2").textContent()).toBe("New design");
  return form;
}

// makeEmpty makes an empty design through New, and returns the id the server picked.
async function makeEmpty(page: Page, title: string): Promise<string> {
  const form = await newDesign(page);
  await form.locator('input[name="title"]').fill(title);
  await form.locator("button.lb-submit").click();
  await page.waitForURL(designPage, { timeout: 60_000 });
  return openedId(page);
}

// addFiles sends files to the design page's Add files control as kind, opening it first when the
// design holds artifacts and so shows it closed (agni issue 2568).
async function addFiles(page: Page, kind: string, files: string[]): Promise<void> {
  const add = page.getByTestId("add-artifact");
  if ((await add.getAttribute("open")) === null) await add.locator("summary").first().click();
  await page.getByTestId("artifact-kind").selectOption(kind);
  await page.getByTestId("add-files-files").setInputFiles(files);
}

// upload makes a design through the list page's form from a folder, and returns the id the server
// picked. The design takes the folder's name as its title.
async function upload(page: Page, folder: string): Promise<string> {
  const form = await newDesign(page);
  await form.getByTestId("new-more").locator("summary").click();
  await form.locator('select[name="series"] option[value="series/jetson"]').waitFor({ state: "attached" });
  await form.locator('select[name="series"]').selectOption("series/jetson");
  await page.getByTestId("new-files-folder").setInputFiles(folder);
  // The form shows what it will send before it sends it (agni issue 2204).
  await expect.poll(() => form.getByTestId("new-picked").textContent()).toMatch(/^\d+ files, [\d.]+ (KB|MB)/);
  await form.locator("button.lb-submit").click();
  // A folder with files no reader opens says so before the page moves on (agni issue 2212).
  const leftOut = form.getByTestId("new-left-out");
  await Promise.race([page.waitForURL(designPage, { timeout: 120_000 }), leftOut.waitFor({ timeout: 120_000 })]);
  if (await leftOut.isVisible()) await form.getByTestId("new-open").click();
  await page.waitForURL(designPage, { timeout: 60_000 });
  await page.locator("tr[data-artifact]").nth(1).waitFor({ timeout: 60_000 });
  return openedId(page);
}

// makeSeries makes the series jetson over Connect's JSON codec, with the id the uploads pick it by.
// The series walk makes one from a project's page (agni issue 2442).
async function makeSeries(): Promise<void> {
  const r = await fetch(`${server.base}/agni.v1.webapi.ProjectService/CreateSeries`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ seriesId: "jetson", series: { title: "Jetson" } }),
  });
  expect(r.status).toBe(200);
}

// moveSeries puts a series in a project over Connect's JSON codec. A series names its project, and
// its designs move with it (agni issue 2441).
async function moveSeries(name: string, project: string): Promise<void> {
  const r = await fetch(`${server.base}/agni.v1.webapi.ProjectService/UpdateSeries`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ series: { name, project }, updateMask: "project" }),
  });
  expect(r.status).toBe(200);
}

// artifactFiles asks the server for an artifact's files by hash, over Connect's JSON codec.
async function artifactFiles(name: string): Promise<Record<string, string>> {
  const r = await fetch(`${server.base}/agni.v1.webapi.DesignService/GetArtifact`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: JSON.stringify({ name }),
  });
  const a = (await r.json()) as { files: { path: string; sha256: string }[] };
  return Object.fromEntries(a.files.map((f) => [f.path, f.sha256]));
}

beforeAll(async () => {
  store = mkdtempSync(join(tmpdir(), "agni-library-store-"));
  uploads = mkdtempSync(join(tmpdir(), "agni-library-uploads-"));
  port = await freePort();
  server = await serve();
  browser = await launch();
}, 120_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

describe("the designs page", () => {
  it("uploads two designs of a series, replaces a schematic, and keeps both across a restart", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/`);
      await shot(page, "landing.png");
      await page.goto(`${server.base}/designs/`);
      await expect.poll(() => page.getByTestId("library-status").textContent()).toBe("No designs yet. Press New to add one.");

      await makeSeries();
      const old = await upload(page, older);
      const neu = await upload(page, newer);
      const types = await page.locator("tr[data-artifact] td:nth-child(2)").allTextContents();
      expect(types.sort()).toEqual(["board", "schematic"]);
      await shot(page, "design.png");

      await page.goto(`${server.base}/designs/`);
      await page.locator(`[data-design="designs/${neu}"]`).waitFor();
      expect(await page.locator(".lb-series").getAttribute("data-series")).toBe("series/jetson");
      expect(await page.locator(`[data-design="designs/${old}"] .lb-rev`).textContent()).toBe("@1");
      expect(await page.locator(`[data-design="designs/${neu}"] .lb-rev`).textContent()).toBe("@2");
      await shot(page, "library.png");

      // The Jetson project's rules go up as a rule set from a copy of its folder holding a design too.
      // The server keeps the files project.yaml names and never asks for the design's.
      const project = mkdtempSync(join(tmpdir(), "agni-library-project-"));
      for (const f of ["project.yaml", "profiles", "params", "checklist"]) cpSync(join(repoRoot, "examples", "jetson-project", f), join(project, f), { recursive: true });
      mkdirSync(join(project, "boards", "big"), { recursive: true });
      cpSync(join(newer, "jetson-agx-thor-baseboard.kicad_pcb"), join(project, "boards", "big", "jetson-agx-thor-baseboard.kicad_pcb"));
      await page.goto(`${server.base}/rulesets/`);
      await page.getByTestId("kept-files-folder").setInputFiles(project);
      await page.getByTestId("kept-upload").locator("text=files picked").waitFor();
      await page.getByTestId("kept-upload").locator("button.lb-submit").click();
      await page.waitForURL(`${server.base}/rulesets/jetson`, { timeout: 60_000 });
      await expect.poll(() => page.locator("[data-testid=kept-sections] tr").allTextContents()).toContain("Profilesprofiles");
      expect(await page.locator(".lb-files li").allTextContents()).not.toContain("boards/big/jetson-agx-thor-baseboard.kicad_pcb");
      // The power checklist is a folder of item files (agni issue 1812), and they go up with the rule set.
      expect(await page.locator("[data-testid=kept-sections] tr").allTextContents()).toContain("Checklistsreview, drc, power");
      expect(await page.locator(".lb-files li").allTextContents()).toEqual(expect.arrayContaining(["checklist/01-power/p1-bulk.md", "checklist/01-power/p2-decoupling.md"]));
      await shot(page, "ruleset.png");

      // Validate 1.1.3 against the rule set, which keeps a report as a tab.
      await page.goto(`${server.base}/designs/${neu}`);
      await page.getByTestId("validate").locator("summary").click();
      await page.locator('input[name="ruleset"][value="rulesets/jetson"]').check();
      await page.getByTestId("validate").locator("button.lb-submit").click();
      await page.getByTestId("report").waitFor({ timeout: 120_000 });
      expect(await page.getByTestId("report-state").textContent()).toBe("current");
      const findings = Number(await page.getByTestId("report").getAttribute("data-total"));
      expect(findings).toBeGreaterThan(0);
      expect(await page.locator(".lb-rule").count()).toBeGreaterThan(0);
      await shot(page, "report.png");

      // A finding in the report opens the viewer on its own verdict, which the canvas lights.
      const finding = await page.locator(".lb-rule li a.lb-subject").first().getAttribute("href");
      expect(finding).toMatch(new RegExp(`^/designs/${neu}/view\\?ruleset=jetson&verdict=.+&rule=`));
      await page.goto(`${server.base}${finding}`);
      await page.waitForURL(new RegExp(`/mounts/uploads/${neu}/.*/view\\?.*verdict=`), { timeout: 120_000 });
      await page.waitForFunction(() => [...document.querySelectorAll("[data-highlight]")].some((e) => e.getAttribute("data-highlight") !== ""), null, { timeout: 120_000 });
      await shot(page, "finding.png");
      await page.goBack();
      await page.getByTestId("report").waitFor({ timeout: 60_000 });

      // The report opens the viewer on 1.1.3 read by name under the rule set, and the viewer's own run
      // checks it under the rule set's naming rules, which a read by file address lacks.
      await page.getByTestId("report-view").click();
      await page.waitForURL(new RegExp(`/mounts/uploads/${neu}/[0-9a-f]{12}/schematic/.*/view\\?.*design=designs%2F${neu}.*ruleset=jetson`), { timeout: 120_000 });
      await page.locator(".sheet-tile-name").first().waitFor({ state: "attached", timeout: 120_000 });
      await showPanel(page, "checks");
      await page.click(".checks-run", { timeout: 120_000 });
      await page.locator("text=jetson/active-low-overbar").first().waitFor({ state: "attached", timeout: 120_000 });
      await hideDrawers(page);
      await shot(page, "viewer-under-ruleset.png");

      // A project holds both designs once their series moves into it, with the rule set as its default.
      await page.goto(`${server.base}/projects/`);
      // New project asks for a title, and the server picks the id (agni issues 2568, 2660).
      await page.locator("[data-action=new-project]").click();
      await page.getByTestId("new-project").locator('input[name="title"]').fill("Bench");
      await page.getByTestId("new-project").locator("[data-action=save]").click();
      await page.waitForURL(/\/projects\/p[a-z2-7]{7}$/);
      const bench = new URL(page.url()).pathname;
      await moveSeries("series/jetson", bench.slice(1));
      await page.reload();
      for (const d of [`designs/${old}`, `designs/${neu}`]) {
        // The older revision waits folded under its series (agni issue 2568).
        await page.locator(`[data-testid=project-series] [data-design="${d}"]`).waitFor({ state: "attached" });
      }
      await page.locator("[data-action=edit-project]").click();
      const edit = page.getByTestId("edit-project");
      await edit.getByTestId("add-ruleset").locator("select").selectOption("rulesets/jetson");
      await edit.getByTestId("add-ruleset").locator("button").click();
      await edit.locator("[data-action=save]").click();
      await edit.waitFor({ state: "detached" });
      await page.locator('[data-testid=project-rulesets] li[data-ruleset="rulesets/jetson"]').waitFor();
      await shot(page, "project.png");

      // The newer design diffs against the older from its page.
      await page.goto(`${server.base}/designs/${neu}`);
      await page.getByTestId("diff-with").locator("select").selectOption(`designs/${old}`);
      const diff = await page.getByTestId("diff-with").locator("a.lb-open").getAttribute("href");
      // The link names both designs, so the viewer reads each by name (agni issue 2566), and the
      // comparison opens with a legend and no error.
      expect(diff).toBe(`/designs/${neu}/view?against=designs%2F${old}`);
      await page.goto(`${server.base}${diff}`);
      await page.locator(".diff-legend .diff-chip").first().waitFor({ timeout: 60_000 });
      expect(await page.locator(".diff-error").count(), await page.locator(".diff-error").allInnerTexts().then((t) => t.join(" "))).toBe(0);

      // Replace 1.1.3's schematic with the files it holds, one sheet edited. A folder's stray sheets
      // stay out, as the server left them out of the artifact.
      const before = await artifactFiles(`designs/${neu}/artifacts/schematic`);
      const edited = mkdtempSync(join(tmpdir(), "agni-library-sch-"));
      for (const f of Object.keys(before)) cpSync(join(newer, f), join(edited, f));
      appendFileSync(join(edited, "power.kicad_sch"), "\n");
      await page.goto(`${server.base}/designs/${neu}`);
      await page.getByTestId("replace-schematic-folder").setInputFiles(edited);
      await expect.poll(async () => (await artifactFiles(`designs/${neu}/artifacts/schematic`))["power.kicad_sch"], { timeout: 60_000 }).not.toBe(before["power.kicad_sch"]);
      const after = await artifactFiles(`designs/${neu}/artifacts/schematic`);
      expect(Object.keys(after).sort()).toEqual(Object.keys(before).sort());
      await page.reload();
      await expect.poll(() => page.getByTestId("report-state").textContent(), { timeout: 30_000 }).toBe("run on earlier design files");

      // The server restarts over the same store, and the page reads everything back.
      await server.stop();
      server = await serve();
      await page.goto(`${server.base}/designs/`);
      await page.locator(`[data-design="designs/${neu}"]`).waitFor({ timeout: 30_000 });
      expect(await page.locator(".lb-row[data-design]").count()).toBe(2);
      expect(await page.locator(`[data-design="designs/${neu}"] .lb-rev`).textContent()).toBe("@2");
      await page.goto(`${server.base}${bench}`);
      await page.locator(`[data-testid=project-series] [data-design="designs/${old}"]`).waitFor({ state: "attached", timeout: 30_000 });
      expect(await page.locator("[data-testid=project-series] [data-design]").count()).toBe(2);
      expect(await page.locator("[data-testid=project-rulesets] li").count()).toBe(1);
      await page.goto(`${server.base}/designs/${neu}`);
      await expect.poll(() => page.getByTestId("report-state").textContent(), { timeout: 30_000 }).toBe("run on earlier design files");
      expect(Number(await page.getByTestId("report").getAttribute("data-total"))).toBe(findings);

      // The newer design's View button opens it in the viewer, through its view in the uploads mount
      // (agni issue 2568).
      await page.goto(`${server.base}/designs/`);
      await page.locator(`[data-design="designs/${neu}"] a.lb-view`).click();
      await page.waitForURL(new RegExp(`/mounts/uploads/${neu}/[0-9a-f]{12}/schematic/.*/view`));
      await page.locator(".sheet-tile-name").first().waitFor({ state: "attached", timeout: 120_000 });
      await shot(page, "viewer.png");
    });
  }, 600_000);

  // agni issue 2212: New from folder says which files it left out before it opens the design, since the
  // design's page cannot know.
  it("says what New from folder left out before it opens the design", async () => {
    const folder = mkdtempSync(join(tmpdir(), "agni-library-new-"));
    cpSync(older, folder, { recursive: true });
    writeFileSync(join(folder, "README.md"), `notes for ${folder}\n`);
    await withPage(browser, async (page) => {
      const form = await newDesign(page);
      await page.getByTestId("new-files-folder").setInputFiles(folder);
      await expect.poll(() => form.getByTestId("new-picked").textContent()).toMatch(/^\d+ files/);
      await form.locator("button.lb-submit").click();
      await expect.poll(() => form.getByTestId("new-left-out").textContent(), { timeout: 120_000 }).toMatch(/^Left out \d+ files? no reader opens: .*README\.md/);
      expect(page.url()).toBe(`${server.base}/designs/`);
      await shot(page, "new-left-out.png");
      await form.getByTestId("new-open").click();
      await page.waitForURL(designPage, { timeout: 60_000 });
    });
  }, 300_000);

  // agni issues 2203 and 2204: New makes an empty design, and a folder added on its page sends only
  // the files the design reads. A README and a node_modules stay on the machine.
  it("makes an empty design, and adds a folder to it without the files no reader opens", async () => {
    const folder = mkdtempSync(join(tmpdir(), "agni-library-extra-"));
    cpSync(older, folder, { recursive: true });
    const readme = `notes for ${folder}\n`;
    const leftPad = `module.exports = "${folder}";\n`;
    writeFileSync(join(folder, "README.md"), readme);
    mkdirSync(join(folder, "node_modules", "left-pad"), { recursive: true });
    writeFileSync(join(folder, "node_modules", "left-pad", "index.js"), leftPad);
    const blob = (b: string | Buffer) => {
      const h = createHash("sha256").update(b).digest("hex");
      return join(uploads, "blobs", "sha256", h.slice(0, 2), h.slice(2));
    };
    const board = readFileSync(join(older, "jetson-agx-thor-baseboard.kicad_pcb"));

    await withPage(browser, async (page) => {
      await makeEmpty(page, "Jetson, empty");
      await page.getByTestId("no-artifacts").waitFor();
      await shot(page, "empty-design.png");

      await page.getByTestId("artifact-kind").selectOption("folder");
      await page.getByTestId("add-files-folder").setInputFiles(folder);
      await expect.poll(() => page.getByTestId("left-out").textContent(), { timeout: 120_000 }).toMatch(/^Left out \d+ files? no reader opens: /);
      await page.locator("tr[data-artifact]").nth(1).waitFor({ timeout: 60_000 });
      expect((await page.locator("tr[data-artifact] td:nth-child(2)").allTextContents()).sort()).toEqual(["board", "schematic"]);
      await shot(page, "left-out.png");
    });
    // The board went up, and neither extra file did.
    expect(existsSync(blob(board)), "the board's contents are kept").toBe(true);
    expect(existsSync(blob(readme)), "the README stayed behind").toBe(false);
    expect(existsSync(blob(leftPad)), "node_modules stayed behind").toBe(false);
  }, 300_000);

  // agni issues 2205, 2206 and 2218: a board added as a board, alone or with its .kicad_pro, is
  // one board artifact, and a schematic added as a board is refused with what it reads as.
  it("adds a board on its own as a board, and refuses a schematic picked as one", async () => {
    const pcb = join(older, "jetson-agx-thor-baseboard.kicad_pcb");
    const pro = join(older, "jetson-agx-thor-baseboard.kicad_pro");
    const sch = join(older, "jetson-agx-thor-baseboard.kicad_sch");
    await withPage(browser, async (page) => {
      const addBoard = async (title: string, files: string[]) => {
        await makeEmpty(page, title);
        await page.getByTestId("no-artifacts").waitFor();
        await addFiles(page, "board", files);
        await page.locator('tr[data-artifact="board"]').waitFor({ timeout: 120_000 });
        expect(await page.locator("tr[data-artifact] td:nth-child(2)").allTextContents()).toEqual(["board"]);
      };
      await addBoard("bb-board", [pcb]);
      await shot(page, "board-alone.png");
      await addBoard("bb-board-pro", [pcb, pro]);

      await addFiles(page, "board", [sch]);
      await expect.poll(() => page.getByTestId("design-status").textContent(), { timeout: 120_000 }).toMatch(/read as a schematic, from jetson-agx-thor-baseboard\.kicad_sch, not a board/);
      expect(await page.locator("tr[data-artifact]").count()).toBe(1);
      await shot(page, "board-refused.png");
    });
  }, 300_000);

  // agni issue 2219: the viewer's Sheets drawer shows a stored design's slots, and a board added there
  // opens the design's new version with the board in its slot.
  it("adds a board from the viewer's Sheets drawer, and opens the new version", async () => {
    const gateway = join(repoRoot, "examples", "tutorial-project", "boards", "gateway");
    await withPage(browser, async (page) => {
      const id = await makeEmpty(page, "Jetson, viewer slots");
      await addFiles(page, "schematic", [join(gateway, "gateway.kicad_sch")]);
      await page.locator('tr[data-artifact="schematic"]').waitFor({ timeout: 120_000 });

      // The page leads with Open in viewer (agni issue 2568).
      await page.getByTestId("open-viewer").click();
      await page.waitForURL(new RegExp(`/mounts/uploads/${id}/[0-9a-f]{12}/schematic/gateway\\.kicad_sch/view\\?.*design=designs%2F${id}`), { timeout: 60_000 });
      const before = new URL(page.url()).pathname;
      await showPanel(page, "overview");
      const slot = (k: string) => page.locator(`[data-testid="sheet-slots"] [data-testid="slot-${k}"]`);
      await expect.poll(() => slot("schematic").getAttribute("data-held"), { timeout: 60_000 }).toBe("schematic");
      expect(await slot("board").textContent()).toContain("none yet");
      expect(await page.locator(".sheet-board-pick").count()).toBe(0);
      await shot(page, "viewer-slots.png");

      await page.getByTestId("slot-board-pick-files").setInputFiles([join(gateway, "gateway.kicad_pcb")]);
      await page.waitForURL((u) => u.pathname.startsWith(`/mounts/uploads/${id}/`) && u.pathname !== before, { timeout: 120_000 });
      await showPanel(page, "overview");
      await expect.poll(() => slot("board").getAttribute("data-held"), { timeout: 60_000 }).toBe("board");
      await shot(page, "viewer-slots-board.png");
    });
  }, 300_000);

  // agni issue 2202: a server with no --store says so as the page loads, before any form is filled.
  it("says up front when the server keeps no designs", async () => {
    const bare = await freePort();
    const base = `http://127.0.0.1:${bare}`;
    const storeless = await start({ what: "agni serve (no store)", command: inject("agniBin"), args: ["serve", "--addr", `127.0.0.1:${bare}`, "--web-dir", "web"], cwd: repoRoot, base, health: base });
    try {
      await withPage(browser, async (page) => {
        await page.goto(`${base}/designs/`);
        await expect.poll(() => page.getByTestId("library-status").textContent()).toMatch(/^This server keeps no designs of its own\./);
        expect(await page.getByTestId("new-btn").isDisabled()).toBe(true);
        expect(await page.getByTestId("new-btn").getAttribute("title")).toMatch(/Start it with --store and --uploads/);
        await shot(page, "no-store.png");
      });
    } finally {
      await storeless.stop();
    }
  }, 120_000);
});
