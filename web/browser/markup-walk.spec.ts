// The markup walk, mission #1611's exercise (agni issue 1612). During a review an engineer marks a
// few places on a design with notes, and acknowledges two findings with a reason, one for the team
// and one for themselves. The next day they reopen the design at its next revision, read what
// became of each mark and acknowledgement, click each one, resolve two, and open one by its link.
//
// The walk was written before the viewer can do any of it, so each step names the tickets it waits
// on, as the cross-probe walk does. A waiting step that fails reads "not available", and a waiting
// step that passes fails the walk, so the PR that makes a step pass also removes its wait. A step
// that needs an earlier one reads "not reached" until that one passes. `make -C exercises markup`
// tells the walk which tickets are closed (CLOSED_TICKETS), and a step whose tickets have all closed
// must pass.
//
// It names the controls the tickets are to build. architecture/design-marks.md describes the
// resource behind them, and a ticket that names a control differently changes it here in the same PR.
// - with a part, pin or net selected, data-action="mark" opens [data-mark-note], and Enter keeps the
//   note as a mark (#1594)
// - the Marks panel (data-dock-panel="marks") lists one [data-mark] row per mark. A row carries
//   data-mark-key, such as "component:C38", "pin:R123.1" or "net:GND", and data-mark-state, one of
//   open, resolved, changed and missing (#1594, #1616)
// - a click on a row selects its entity in every linked view (#1594)
// - a row's data-action="resolve" resolves it, and the panel's data-action="hide-resolved" hides
//   the resolved rows (#1615)
// - a row's data-mark-link holds a link that opens the design at the mark, and focuses its row with
//   data-mark-focused. A link to a mark the revision lacks says so in #mark-note, whose
//   data-action="open-made-on" opens the revision the mark was made on (#1614)
// - a finding row's data-action="acknowledge" opens [data-ack-reason], with ack and cancel. A
//   signed-in reader's [data-ack-for] select picks who sees it: everyone, me, or one of their groups.
//   The acknowledged row moves into [data-checks-group="acknowledged"] and carries data-ack-state,
//   one of acknowledged, changed and missing (#2397, #2398)
// - the Marks panel's .marks-list-pick chooses the list shown, Acknowledgements included.
//   [data-marks-file] takes a CSV that becomes a list named after the file, the role="status" line
//   says what the import did, and data-action="export-marks" saves the list shown as CSV (#2174).
//   data-action="rename-list" opens [data-list-rename], and data-action="delete-list" deletes a named
//   list on its second click (#2720)
//
// The walk runs on a server of its own with sign-in, since an acknowledgement for oneself needs one.
// alice walks, and bob is the teammate. bob reads alice's own acknowledgement as a failing finding,
// and opens each mark's link.
//
// After the next revision opens, the reader imports a bring-up list someone sent as CSV: five parts,
// a net, a pin and a misspelt row. Every name is on both revisions of both walks, since the cut is
// taken from Jetson and rev B changes neither.
const BRING_UP = ["mark,note", "C38,check its value", "c44,", "U6,ran hot", "R119,", "TP76,probe here", "GND,return", "R123.1,TX side", "R1l9,a typo for R119"].join("\n") + "\n";
const BRING_UP_MARKS = 7;

// The gate walks the cut of Jetson (examples/cross-probe-project) and reopens it at boards/jetson-cut-r2,
// which removes C34, renames UART3_DEBUG.TX and changes C38's value. WALK_DESIGN=jetson walks the
// whole board (examples/jetson-project) and reopens it at rev B, which fits R357 and renames
// PDC_I2C1_IRQn. Neither board's revision removes a connector, so the connector's mark stays open.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { launch, viewportFor } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";
import { showPanel } from "./panels.js";
import { exitCode, table, waitedOn, type Row } from "./exercise-report.js";
import { picked } from "./picks.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const PASSWORDS = { alice: "alice's long password", bob: "bob's long password" } as const;
type Person = keyof typeof PASSWORDS;
let server: Server;
const base = (): string => server.base;
const SHEET = "#svg-view";

// A mark is made on one revision and read on the next. key is the mark's data-mark-key. title is the
// name the walk types in the find box, and the selection's title then reads it. sheet is where the
// entity is drawn, and after is the state the mark reads on the next revision.
type Mark = {
  key: string;
  title: string;
  sheet: string;
  note: string;
  after: "open" | "changed" | "missing";
};
// An acknowledgement names a finding by its rule and subject, and after is its state on the next
// revision.
// forWhom is the [data-ack-for] choice: everyone, or me for alice alone.
type Ack = { rule: string; kind: string; subject: string; forWhom: "everyone" | "me"; reason: string; after: "acknowledged" | "changed" | "missing" };

const walks = {
  cut: {
    mount: "probe",
    path: "boards/jetson-cut",
    next: "boards/jetson-cut-r2",
    about: "the cut of Jetson's baseboard, then its next revision",
    marks: [
      { key: "component:C34", title: "C34", sheet: "Power", note: "check the sense filter", after: "missing" },
      { key: "component:C38", title: "C38", sheet: "Power", note: "suspect, check its value", after: "changed" },
      // The cut holds no connector. TP76, a test point, stands in for one.
      { key: "component:TP76", title: "TP76", sheet: "Power", note: "probe here at bring-up", after: "open" },
      // R123.1 stays, and its net is the one the revision renames, so its mark reads changed.
      { key: "pin:R123.1", title: "R123.1", sheet: "USB Debug, PD", note: "is this the TX side", after: "changed" },
      { key: "net:GND", title: "GND", sheet: "Power", note: "return path", after: "changed" },
      { key: "net:/USB Debug, PD/UART3_DEBUG.TX", title: "/USB Debug, PD/UART3_DEBUG.TX", sheet: "USB Debug, PD", note: "debug UART", after: "missing" },
    ] as Mark[],
    acks: [
      { rule: "bulk-cap", kind: "net", subject: "/Power/USBPD1_HV", forWhom: "everyone", reason: "load cap fitted at assembly", after: "changed" },
      { rule: "single-pin-net", kind: "net", subject: "/USB Debug, PD/UART3_DEBUG.TX", forWhom: "me", reason: "debug header pin, fitted on the bench", after: "missing" },
    ] as Ack[],
    link: "component:C38",
    resolve: ["component:TP76", "pin:R123.1"],
  },
  jetson: {
    mount: "jetson",
    path: "boards/jetson",
    next: "boards/jetson-rev-b",
    about: "Antmicro's open-source baseboard for the Jetson AGX Thor module, then its rev B",
    marks: [
      { key: "component:R357", title: "R357", sheet: "SoM_IO", note: "should this pull-up be fitted", after: "changed" },
      { key: "component:C38", title: "C38", sheet: "Power", note: "suspect, check its value", after: "open" },
      { key: "component:J12", title: "J12", sheet: "SFP", note: "check the cage's ground", after: "open" },
      { key: "pin:R123.1", title: "R123.1", sheet: "USB Debug, PD", note: "is this the TX side", after: "open" },
      { key: "net:GND", title: "GND", sheet: "Power", note: "return path", after: "open" },
      { key: "net:/USB Debug, PD/PDC_I2C1_IRQn", title: "/USB Debug, PD/PDC_I2C1_IRQn", sheet: "USB Debug, PD", note: "active low, spell it with an overbar", after: "missing" },
    ] as Mark[],
    acks: [
      { rule: "reverse-blocking-absent", kind: "net", subject: "VCC_IN", forWhom: "everyone", reason: "the supply module blocks reverse current", after: "acknowledged" },
      { rule: "jetson/active-low-overbar", kind: "net", subject: "/USB Debug, PD/PDC_I2C1_IRQn", forWhom: "me", reason: "renamed in rev B", after: "missing" },
    ] as Ack[],
    link: "component:C38",
    resolve: ["component:J12", "pin:R123.1"],
  },
};
type Walk = (typeof walks)[keyof typeof walks];
// The gate walks the cut. WALK_DESIGN walks the one it names.
const chosen = process.env.WALK_DESIGN ? [process.env.WALK_DESIGN] : ["cut"];
for (const w of chosen) {
  if (!(w in walks)) throw new Error(`WALK_DESIGN=${w} names no walk; use one of ${Object.keys(walks).join(", ")}`);
}

let browser: Browser;
beforeAll(async () => {
  const store = pathToFileURL(mkdtempSync(join(tmpdir(), "agni-markup-store-"))).href;
  for (const [name, password] of Object.entries(PASSWORDS)) {
    execFileSync(inject("agniBin"), ["users", "add", name, "--store", store, "--password-stdin"], { input: `${password}\n`, cwd: repoRoot });
  }
  const port = await freePort();
  const at = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agni serve (markup walk, alice and bob)",
    command: inject("agniBin"),
    args: [
      "serve", "--addr", `127.0.0.1:${port}`, "--auth", "tokens", "--local-accounts", "--store", store,
      "--mount", "probe=examples/cross-probe-project",
      "--mount", "jetson=examples/jetson-project",
      "--model-path", "tools/samples/remote/kicad-models",
      "--model-var", "ANT3DMDL=tools/samples/remote/antmicro-models/hardware-components",
      "--web-dir", "web",
    ],
    cwd: repoRoot,
    base: at,
    health: `${at}/healthz`,
  });
  browser = await launch();
}, 180_000);
afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

// signedIn opens url in a fresh browser context as who, through the sign-in form the server sends
// a page to, and returns the page once the design draws.
async function signedIn(who: Person, url: string): Promise<Page> {
  const ctx = await browser.newContext({ viewport: viewportFor({ width: 1400, height: 1000 }) });
  const page = await ctx.newPage();
  await page.goto(url);
  await page.waitForURL((u) => u.pathname === "/signin", { timeout: 30_000 });
  await page.locator("#username").fill(who);
  await page.locator("#password").fill(PASSWORDS[who]);
  await page.locator('form[action="/signin/local"] button[type="submit"]').click();
  await page.waitForURL((u) => u.pathname.startsWith("/mounts/"), { timeout: 60_000 });
  return page;
}

const closed = new Set((process.env.CLOSED_TICKETS ?? "").split(",").filter((t) => t !== "").map((t) => `#${t.replace(/^#/, "")}`));

// open loads a design and waits for its schematic to draw.
async function open(page: Page, url: string): Promise<void> {
  await page.goto(url, { waitUntil: "networkidle" });
  await page.waitForFunction(() => document.querySelectorAll("#svg-view svg *").length > 0, null, { timeout: 120_000 });
}

// tile clicks a Sheets tile by its exact name, which puts that sheet on the canvas.
async function tile(page: Page, name: string): Promise<void> {
  await showPanel(page, "overview");
  const tiles = page.locator(".sheet-tile");
  for (let i = 0; i < (await tiles.count()); i++) {
    if (((await tiles.nth(i).locator(".sheet-tile-name").textContent()) ?? "").trim() === name) {
      await tiles.nth(i).click();
      await page.waitForFunction((n) => document.querySelector(".sheet-tile.active .sheet-tile-name")?.textContent === n, name, { timeout: 30_000 });
      return;
    }
  }
  throw new Error(`no Sheets tile is named ${name}`);
}

// select picks a mark's entity by its name in the find box, as a reader looks up GND or a part they
// were told about. The cross-probe walk covers picking by a click.
async function select(page: Page, m: Mark): Promise<void> {
  await tile(page, m.sheet);
  await page.locator(SHEET).click({ position: { x: 5, y: 5 } });
  await page.keyboard.press("/");
  await page.keyboard.type(m.title);
  await page.waitForSelector(".find-row", { timeout: 30_000 });
  const labels = await page.locator(".find-row .find-label").allInnerTexts();
  const at = labels.findIndex((l) => l.trim() === m.title);
  if (at < 0) throw new Error(`the find box lists ${JSON.stringify(labels.slice(0, 5))}, not ${m.title}`);
  await page.locator(".find-row").nth(at).click({ timeout: 5_000 });
  await picked(page, m.title);
}

// closeDrawers closes every open drawer with Escape, as a reader does. An open drawer owns Escape.
async function closeDrawers(page: Page): Promise<void> {
  for (let i = 0; i < 3 && (await page.locator(".dock-drawer-scrim:visible").count()) > 0; i++) await page.keyboard.press("Escape");
}

// markRow is a mark's row in the Marks panel.
const markRow = (page: Page, key: string) => page.locator(`[data-dock-panel="marks"] [data-mark][data-mark-key="${key.replace(/"/g, '\\"')}"]`).first();

// runChecks runs the design's checks and opens every grouped finding, so each instance's row is in
// the page.
async function runChecks(page: Page): Promise<void> {
  await showPanel(page, "checks");
  await page.waitForFunction(() => /\(\d+\)|Run checks/.test(document.querySelector(".checks-run")?.textContent ?? ""), null, { timeout: 60_000 });
  await page.click(".checks-run");
  await page.waitForFunction(() => document.querySelector(".checks-run")?.textContent?.trim() === "Run checks", null, { timeout: 300_000 });
  await page.locator(".check-locate").first().waitFor({ state: "attached", timeout: 60_000 });
  const twists = page.locator(".check-exp-btn:not(.open)");
  for (let i = await twists.count(); i > 0; i--) await twists.first().click({ timeout: 5_000 });
}

// acked names the step that acknowledges a.
const acked = (a: Ack): string => `acknowledge ${a.rule} on ${a.subject} for ${a.forWhom === "everyone" ? "everyone" : "myself"}`;

// findingRow is the row of a finding on a subject, an instance row when its rule groups several.
const findingRow = (page: Page, a: Ack) => page.locator("tr", { has: page.locator(`.check-locate[title^="locate ${a.kind} ${a.subject.replace(/"/g, '\\"')}"]`) }).first();

for (const name of chosen) {
  const walk: Walk = walks[name as keyof typeof walks];
  const label = `${walk.path.split("/").pop()} (${walk.mount})`;
  describe(`the markup walk on ${name}`, () => {
    it("marks a design and finds each mark again on the next revision", async () => {
      const rows: Row[] = [];
      const passed = new Set<string>();
      const out = process.env.EXERCISE_OUT;
      if (out) mkdirSync(out, { recursive: true });
      const first = `${base()}/mounts/${walk.mount}/${walk.path}/view?mode=svg`;
      const next = `${base()}/mounts/${walk.mount}/${walk.next}/view?mode=svg`;
      const page = await signedIn("alice", first);
      const pageErrors: string[] = [];
      page.on("pageerror", (e) => pageErrors.push(String(e)));

      let n = 0;
      const step = async (name: string, opts: { waitsOn?: string[]; needs?: string[] }, body: () => Promise<string>): Promise<void> => {
        n++;
        const waitsOn = opts.waitsOn ?? [];
        const missing = (opts.needs ?? []).filter((s) => !passed.has(s));
        if (missing.length > 0) {
          rows.push({ step: name, design: label, status: "not available", detail: `not reached, after ${missing.join(", ")}` });
          return;
        }
        const t0 = Date.now();
        let ok = false;
        let detail: string;
        try {
          detail = await body();
          ok = true;
          passed.add(name);
        } catch (e) {
          detail = (e instanceof Error ? e.message : String(e)).split("\n")[0];
        }
        if (out) await page.screenshot({ path: join(out, `markup-${n}-${name.replace(/\W+/g, "-")}.png`) }).catch(() => {});
        const open = waitsOn.filter((t) => !closed.has(t));
        const shut = waitsOn.filter((t) => closed.has(t));
        if (shut.length > 0) detail += ` (${shut.join(", ")} closed)`;
        rows.push({ step: name, design: label, ms: Date.now() - t0, ...waitedOn(ok, open, detail) });
      };

      try {
        // The controls pass today. The design opens, each entity to mark can be selected, and the
        // checks raise the two findings the walk acknowledges.
        await step("open", {}, async () => {
          await open(page, first);
          return `${await page.locator("#sheet-overview .sheet-tile").count()} sheets listed`;
        });

        for (const m of walk.marks) {
          await step(`select ${m.title}`, { needs: ["open"] }, async () => {
            await select(page, m);
            return `selected on ${m.sheet}`;
          });
          await step(`mark ${m.title}`, { needs: [`select ${m.title}`] }, async () => {
            await page.locator('[data-action="mark"]').first().click({ timeout: 5_000 });
            await page.locator("[data-mark-note]").first().fill(m.note);
            await page.keyboard.press("Enter");
            // Keeping a mark brings the Marks panel forward.
            await page.locator('[data-dock-panel="marks"]').waitFor({ state: "visible", timeout: 10_000 });
            await markRow(page, m.key).waitFor({ state: "attached", timeout: 10_000 });
            // The Marks drawer covers the drawing, and the next step selects on it.
            await closeDrawers(page);
            return `"${m.note}" kept on ${m.key}`;
          });
        }

        await step("the checks raise the findings to acknowledge", { needs: ["open"] }, async () => {
          await runChecks(page);
          const absent = [];
          for (const a of walk.acks) if ((await findingRow(page, a).count()) === 0) absent.push(`${a.rule} on ${a.subject}`);
          if (absent.length > 0) throw new Error(`the checks raise no ${absent.join(", no ")}`);
          return walk.acks.map((a) => `${a.rule} on ${a.subject}`).join(", ");
        });

        for (const a of walk.acks) {
          await step(acked(a), { needs: ["the checks raise the findings to acknowledge"] }, async () => {
            await showPanel(page, "checks");
            await findingRow(page, a).locator('[data-action="acknowledge"]').click({ timeout: 5_000 });
            await page.locator("[data-ack-reason]").first().fill(a.reason);
            await page.locator("[data-ack-for]").first().selectOption(a.forWhom, { timeout: 5_000 });
            await page.locator("[data-ack-reason]").first().press("Enter");
            const grouped = page.locator('[data-checks-group="acknowledged"]').locator(`.check-locate[title^="locate ${a.kind} ${a.subject}"]`);
            await grouped.first().waitFor({ state: "attached", timeout: 10_000 });
            return `grouped under Acknowledged, "${a.reason}"`;
          });
        }

        // bob, a teammate, runs the checks on the same revision. alice's acknowledgement for everyone
        // is grouped for him too, and her own one is a failing finding with nothing to say it was
        // acknowledged.
        const everyone = walk.acks.find((a) => a.forWhom === "everyone")!;
        const mine = walk.acks.find((a) => a.forWhom === "me")!;
        await step(`bob reads ${mine.rule} on ${mine.subject} as failing`, { needs: walk.acks.map(acked) }, async () => {
          const bob = await signedIn("bob", first);
          try {
            await bob.waitForFunction(() => document.querySelectorAll("#svg-view svg *").length > 0, null, { timeout: 120_000 });
            await runChecks(bob);
            const grouped = (a: Ack) => bob.locator('[data-checks-group="acknowledged"]').locator(`.check-locate[title^="locate ${a.kind} ${a.subject}"]`);
            await grouped(everyone).first().waitFor({ state: "attached", timeout: 10_000 }).catch(() => {
              throw new Error(`bob does not see ${everyone.rule} on ${everyone.subject} under Acknowledged`);
            });
            if ((await grouped(mine).count()) > 0) throw new Error(`bob sees alice's own acknowledgement of ${mine.rule} on ${mine.subject}`);
            if ((await findingRow(bob, mine).count()) === 0) throw new Error(`bob's checks list no ${mine.rule} on ${mine.subject}`);
            if (out) await bob.screenshot({ path: join(out, `markup-${n}-bob.png`) }).catch(() => {});
            return `${everyone.rule} grouped under Acknowledged, ${mine.rule} failing`;
          } finally {
            await bob.context().close();
          }
        });

        // The next day: the reader opens the next revision, and every mark and acknowledgement made on
        // the last one is listed with what became of it.
        await step("open the next revision", {}, async () => {
          await open(page, next);
          return `${walk.next} opened`;
        });

        await step("each mark reads what changed", { needs: ["open the next revision"] }, async () => {
          await showPanel(page, "marks");
          const wrong = [];
          const seen = [];
          for (const m of walk.marks) {
            const row = markRow(page, m.key);
            await row.waitFor({ state: "attached", timeout: 10_000 });
            const state = await row.getAttribute("data-mark-state");
            seen.push(`${m.key} ${state}`);
            if (state !== m.after) wrong.push(`${m.key} reads ${state}, want ${m.after}`);
          }
          if (wrong.length > 0) throw new Error(wrong.join("; "));
          return seen.join(", ");
        });

        await step("a click on a mark selects it", { needs: ["each mark reads what changed"] }, async () => {
          const found = walk.marks.filter((m) => m.after !== "missing");
          for (const m of found) {
            await markRow(page, m.key).click({ timeout: 5_000 });
            await picked(page, m.title);
          }
          return `${found.map((m) => m.title).join(", ")} each selected from its mark`;
        });

        await step("resolve two marks and hide them", { needs: ["each mark reads what changed"] }, async () => {
          for (const key of walk.resolve) {
            await markRow(page, key).locator('[data-action="resolve"]').click({ timeout: 5_000 });
            // The server keeps the status, so the row turns resolved once it answers.
            await page
              .locator(`[data-dock-panel="marks"] [data-mark][data-mark-key="${key.replace(/"/g, '\\"')}"][data-mark-state="resolved"]`)
              .waitFor({ state: "attached", timeout: 10_000 })
              .catch(() => {
                throw new Error(`${key} did not resolve`);
              });
          }
          await page.locator('[data-dock-panel="marks"] [data-action="hide-resolved"]').click({ timeout: 5_000 });
          for (const key of walk.resolve) if (await markRow(page, key).isVisible()) throw new Error(`${key} is resolved and still shown`);
          return `${walk.resolve.join(" and ")} resolved and hidden`;
        });

        for (const a of walk.acks) {
          await step(`${a.rule} on ${a.subject} reads ${a.after}`, { needs: ["open the next revision", acked(a)] }, async () => {
            await runChecks(page);
            const row = page.locator(`[data-ack-state]`, { has: page.locator(`.check-locate[title^="locate ${a.kind} ${a.subject}"]`) }).first();
            await row.waitFor({ state: "attached", timeout: 10_000 });
            const state = await row.getAttribute("data-ack-state");
            if (state !== a.after) throw new Error(`reads ${state}, want ${a.after}`);
            const inGroup = (await page.locator('[data-checks-group="acknowledged"]').locator(`.check-locate[title^="locate ${a.kind} ${a.subject}"]`).count()) > 0;
            if (a.after === "changed" && inGroup) throw new Error("what it judged changed, and it is still grouped under Acknowledged");
            const note = row.locator(".check-ack-changed");
            return `${state}${(await note.count()) > 0 ? `: ${((await note.first().textContent()) ?? "").trim()}` : ""}`;
          });
        }

        // A list someone sent comes in as CSV and goes back out the same way (agni issue 2174).
        const marksPanel = page.locator('[data-dock-panel="marks"]');
        const importCsv = async (): Promise<string> => {
          await showPanel(page, "marks");
          await marksPanel.locator("[data-marks-file]").setInputFiles({ name: "bring-up.csv", mimeType: "text/csv", buffer: Buffer.from(BRING_UP) });
          const said = marksPanel.locator('[role="status"]');
          await said.waitFor({ state: "visible", timeout: 30_000 });
          await page.waitForFunction(() => /added to/.test(document.querySelector('[data-dock-panel="marks"] [role="status"]')?.textContent ?? ""), null, { timeout: 30_000 });
          return ((await said.textContent()) ?? "").trim();
        };
        const shownRows = () => marksPanel.locator("[data-mark]").count();
        await step("import a bring-up list of five parts, a net, a pin and a typo", { needs: ["open the next revision"] }, async () => {
          const said = await importCsv();
          if (!said.startsWith(`${BRING_UP_MARKS} marks added to bring-up`) || !said.includes("R1l9")) throw new Error(`the import says "${said}"`);
          if ((await shownRows()) !== BRING_UP_MARKS) throw new Error(`the bring-up list shows ${await shownRows()} marks`);
          return said;
        });
        await step("importing the same file again adds nothing", { needs: ["import a bring-up list of five parts, a net, a pin and a typo"] }, async () => {
          const said = await importCsv();
          if (!said.startsWith(`0 marks added to bring-up; ${BRING_UP_MARKS} already marked`)) throw new Error(`the second import says "${said}"`);
          return said;
        });
        const exported = async (): Promise<string> => {
          const [dl] = await Promise.all([page.waitForEvent("download", { timeout: 10_000 }), marksPanel.locator('[data-action="export-marks"]').click({ timeout: 5_000 })]);
          const chunks: Buffer[] = [];
          for await (const c of await dl.createReadStream()) chunks.push(c as Buffer);
          return Buffer.concat(chunks).toString("utf8");
        };
        await step("export writes the list's rows back", { needs: ["import a bring-up list of five parts, a net, a pin and a typo"] }, async () => {
          const rows = (await exported()).trim().split("\n");
          const marks = rows.slice(1).map((r) => r.split(",")[0]).sort();
          const want = ["C38", "C44", "GND", "R119", "R123.1", "TP76", "U6"];
          if (rows[0] !== "mark,note,status" || JSON.stringify(marks) !== JSON.stringify(want)) throw new Error(`the file holds ${JSON.stringify(rows)}`);
          return `${rows.length - 1} rows: ${marks.join(", ")}`;
        });
        const team = walk.acks.find((a) => a.forWhom === "everyone")!;
        await step("the acknowledgements export with their reasons", { needs: ["open the next revision", acked(team)] }, async () => {
          await showPanel(page, "marks");
          const pick = marksPanel.locator(".marks-list-pick");
          const ackValue = await pick.evaluate((el: HTMLSelectElement) => [...el.options].find((o) => o.textContent?.startsWith("Acknowledgements"))?.value ?? "");
          await pick.selectOption(ackValue);
          const text = await exported();
          const row = text.split("\n").find((r) => r.includes(team.subject));
          if (!row || !row.startsWith(`${team.rule}:`) || !row.includes(team.reason)) throw new Error(`the file holds ${JSON.stringify(text)}`);
          await pick.selectOption("");
          return row;
        });
        await step("two lists keep their marks apart across a reload", { needs: ["import a bring-up list of five parts, a net, a pin and a typo"] }, async () => {
          await open(page, next);
          await showPanel(page, "marks");
          const pick = marksPanel.locator(".marks-list-pick");
          await marksPanel.locator("[data-mark]").first().waitFor({ state: "attached", timeout: 30_000 });
          const mine = await shownRows();
          await pick.selectOption("bring-up");
          await page.waitForFunction((n) => document.querySelectorAll('[data-dock-panel="marks"] [data-mark]').length === n, BRING_UP_MARKS, { timeout: 10_000 });
          await pick.selectOption("");
          if (mine !== walk.marks.length) throw new Error(`Marks shows ${mine} marks, want ${walk.marks.length}`);
          return `Marks holds ${mine}, bring-up holds ${BRING_UP_MARKS}`;
        });

        await step("rename the bring-up list, then delete it with its marks", { needs: ["two lists keep their marks apart across a reload"] }, async () => {
          const pick = marksPanel.locator(".marks-list-pick");
          await pick.selectOption("bring-up");
          await marksPanel.locator('[data-action="rename-list"]').click({ timeout: 5_000 });
          await marksPanel.locator("[data-list-rename]").fill("bench");
          await page.keyboard.press("Enter");
          await page.waitForFunction(() => (document.querySelector<HTMLSelectElement>('[data-dock-panel="marks"] .marks-list-pick')?.value ?? "") === "bench", null, { timeout: 10_000 });
          const moved = await shownRows();
          if (moved !== BRING_UP_MARKS) throw new Error(`bench shows ${moved} marks after the rename, want ${BRING_UP_MARKS}`);
          const del = marksPanel.locator('[data-action="delete-list"]');
          await del.click({ timeout: 5_000 });
          await del.click({ timeout: 5_000 });
          await page.waitForFunction(() => /^Deleted bench/.test(document.querySelector('[data-dock-panel="marks"] [role="status"]')?.textContent ?? ""), null, { timeout: 10_000 });
          const lists = await pick.evaluate((el: HTMLSelectElement) => [...el.options].map((o) => o.value));
          if (lists.includes("bench") || lists.includes("bring-up")) throw new Error(`the picker still offers ${JSON.stringify(lists)}`);
          if ((await shownRows()) !== walk.marks.length) throw new Error(`Marks shows ${await shownRows()} marks after the delete, want ${walk.marks.length}`);
          return `bring-up renamed to bench with its ${moved} marks, then deleted; Marks keeps ${walk.marks.length}`;
        });

        await step("no page errors", {}, async () => {
          if (pageErrors.length) throw new Error(pageErrors.join("; "));
          return "none";
        });

        // These open links as bob, the teammate, in a fresh browser, so they go after the page error
        // check.
        const linked = walk.marks.find((m) => m.key === walk.link)!;
        const fresh = async (href: string, body: (p: Page) => Promise<string>): Promise<string> => {
          const p = await signedIn("bob", new URL(href, base()).toString());
          const ctx = p.context();
          try {
            await p.waitForLoadState("networkidle");
            try {
              return await body(p);
            } finally {
              // The step's own screenshot is of the reviewer's page, so the teammate's gets its own.
              if (out) await p.screenshot({ path: join(out, `markup-${n}-link.png`) }).catch(() => {});
            }
          } finally {
            await ctx.close();
          }
        };
        await step(`open ${linked.title} by its mark's link`, { needs: ["each mark reads what changed"] }, async () => {
          const href = await markRow(page, linked.key).getAttribute("data-mark-link");
          if (!href) throw new Error(`${linked.key}'s row has no data-mark-link`);
          return fresh(href, async (p) => {
            await picked(p, linked.title);
            await markRow(p, linked.key).and(p.locator("[data-mark-focused]")).waitFor({ state: "visible", timeout: 10_000 });
            return `${href} opened for bob with ${linked.title} selected and its note showing`;
          });
        });

        // A link to a mark this revision lacks opens the design, says so, and offers the revision
        // the mark was made on, where the link selects it.
        const lost = walk.marks.find((m) => m.after === "missing")!;
        await step(`open ${lost.title} by its mark's link, and where it was made`, { needs: ["each mark reads what changed"] }, async () => {
          const href = await markRow(page, lost.key).getAttribute("data-mark-link");
          if (!href) throw new Error(`${lost.key}'s row has no data-mark-link`);
          return fresh(href, async (p) => {
            const note = p.locator("#mark-note.on");
            await note.waitFor({ state: "visible", timeout: 30_000 });
            const said = ((await note.textContent()) ?? "").trim();
            if (!said.includes("missing")) throw new Error(`the toast says "${said}"`);
            if (out) await p.screenshot({ path: join(out, `markup-${n}-missing.png`) }).catch(() => {});
            await note.locator('[data-action="open-made-on"]').click({ timeout: 5_000 });
            await p.waitForURL((u) => u.pathname.includes(`/${walk.path}/view`), { timeout: 30_000 });
            await picked(p, lost.title);
            return `"${said}", then selected on ${walk.path}`;
          });
        });
      } finally {
        const report = `## Markup walk, ${walk.about}\n\n${table(rows)}\n`;
        process.stdout.write(`\n${report}\n`);
        if (out) writeFileSync(join(out, "markup.md"), report);
        await page.close();
      }
      const broken = rows.filter((r) => r.status === "fail").map((r) => `${r.step}: ${r.detail}`);
      expect(exitCode(rows), broken.join("\n")).toBe(0);
    }, 900_000);
  });
}
