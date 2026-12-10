// The viewer improvements mission's exercise (agni issue 2190, mission #2191). A reviewer opens
// Jetson's cut beside its schematic, inspects the board, and measures on it. Then the same reviewer
// opens a ten-layer board with full plane pours, meandered tracks and a part in every grid cell. Each
// server runs with --diagnostics, so the run reports each server's peak memory and its design
// cache's held bytes beside the steps.
//
// The walk was written before the viewer can do most of it. Each step names the tickets it waits on
// (`waitsOn`). A waiting step that fails reads "not available". A waiting step that passes fails the
// walk, so the PR that makes it pass also drops the wait. `make exercise-viewer-review` passes the
// waited-on tickets GitHub reports closed as CLOSED_TICKETS, and a step waiting only on closed tickets
// must pass. A probe names a control by the `data-action` its ticket is expected to add. The PR that
// adds the control may rename it here.
//
// Timed steps and memory are judged only under `make exercise-viewer-review`, which sets JUDGE=1,
// runs headed and generates the full pour board. The gate runs this spec headless on a small pour
// board. There a timed step reads "not judged", since a small board in SwiftShader neither lags nor
// freezes the way the full one does, and its pass would say nothing.
//
// The memory baseline is viewer-review-baseline.json beside this spec, written from a run at
// v0.15.14 and moved down as a server stopped copying the board (agni issues 2195, 2207) and stopped
// keeping a parsed board once its parts were written (agni issue 2297), on the board
// `make exercise-viewer-review` generates. Under JUDGE=1 a server's peak, quiet live heap or cache
// held more than BASELINE_SLACK over its baseline fails the memory row. A run writes its own numbers to
// $(EXERCISE_OUT)/viewer-review-memory.json. A baseline is the most each server reached over several
// runs on an idle and a loaded machine, so a refresh takes the highest of those files, not one run's
// (agni issue 2325).

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page, Request, Response } from "playwright-core";
import { fromBinary } from "@bufbuild/protobuf";
import { GetBoardCatalogResponseSchema, GetBoardLayersRequestSchema, GetPartsResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { headed, launch, viewportFor } from "./browser.js";
import { timed } from "./boardopen.js";
import { screenOf } from "./boardscreen.js";
import { freePort, start, type Server } from "./childserver.js";
import { exitCode, table, waitedOn, type Row, type Status } from "./exercise-report.js";
import { showPanel } from "./panels.js";
import { BOARD_ON_CANVAS, LAYER_POP, PANE, TITLE, firstClear, openLayers, picked, pressOver } from "./picks.js";

const repoRoot = fileURLToPath(new URL("../..", import.meta.url));
const judge = process.env.JUDGE === "1";
const closed = new Set((process.env.CLOSED_TICKETS ?? "").split(",").filter((t) => t !== "").map((t) => `#${t.replace(/^#/, "")}`));

// BASELINE_SLACK is how far over its baseline a server's numbers may run before the memory row fails.
// Over twelve runs of one build the pour board's peak ran from 315 to 339 MB and its quiet live heap
// from 30.1 to 30.2 MB (agni issue 2325).
const BASELINE_SLACK = 1.1;
// POUR_RUNS is how many servers the pour board's memory row is judged over. One build's peak ranged
// from 307.9 to 383.7 MB between runs, so the row takes the median of the walk's server and fresh
// servers that open the board as the walk does (agni issue 2346).
const POUR_RUNS = 3;
// FRAME_MS is one frame at 60 Hz. Measure's readout keeps up when a move costs less.
const FRAME_MS = 1000 / 60;
// ANSWER_MS is how long a page may take to answer while a board view switches to SVG.
const ANSWER_MS = 500;
// PROBE_MS bounds a wait for a control a ticket has yet to add, so a missing one fails quickly.
const PROBE_MS = 5_000;
// STALL_GIVE_UP_MS is how long a frozen page is waited on before the step gives up on it.
const STALL_GIVE_UP_MS = 30_000;

// The dimensions board's J1 pins sit 2.54 mm apart, at (80, -65) and (80, -67.54) mm, on 1.7 mm
// lands (measure.spec.ts). Their copper is 2.54 - 1.7 = 0.84 mm apart.
const J1 = [{ x: 80, y: -65 }, { x: 80, y: -67.54 }];
const J1_GAP = "0.840 mm";

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 180_000);
afterAll(async () => {
  await browser?.close();
});

// A Served is one agni server of the exercise's own, with --diagnostics writing to a file.
interface Served {
  name: string;
  server: Server;
  diag: string;
}

async function serve(name: string, mounts: string[]): Promise<Served> {
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const diag = join(mkdtempSync(join(tmpdir(), "agni-review-diag-")), "diag.jsonl");
  const server = await start({
    what: `agni serve (viewer-review, ${name})`,
    command: inject("agniBin"),
    args: ["serve", "--addr", `:${port}`, ...mounts.flatMap((m) => ["--mount", m]), "--web-dir", "web", "--diagnostics", diag, "--diagnostics-interval", "1s"],
    cwd: repoRoot,
    base,
    health: base,
  });
  return { name, server, diag };
}

// Memory is what a server held through the run, from its --diagnostics interval lines. Peak and
// cacheHeld are the most any interval saw. Live is the most any interval's collection left, and it
// swings by up to 70% between runs of one build. Each interval line collects garbage first, and a
// collection that lands mid-build catches the build's short-lived data. Quiet is the live heap of the
// last interval with no request, what the server keeps between requests, and it barely moves.
interface Memory {
  peak: number;
  live: number;
  quiet: number;
  cacheHeld: number;
}

// IntervalLine is the part of a --diagnostics interval line the exercise reads. time is the end of
// its interval in whole seconds, and cache_kinds what the cache holds by kind (agni issue 2342).
interface IntervalLine {
  kind?: string;
  time?: number;
  peak_bytes?: number;
  live_bytes?: number;
  cache_held_bytes?: number;
  cache_kinds?: Record<string, number>;
  requests?: number;
}

function intervalsOf(diag: string): IntervalLine[] {
  if (!existsSync(diag)) return [];
  return readFileSync(diag, "utf8")
    .split("\n")
    .filter((l) => l.trim())
    .map((l) => JSON.parse(l) as IntervalLine)
    .filter((v) => v.kind === "interval");
}

function memoryOf(diag: string): Memory {
  const m: Memory = { peak: 0, live: 0, quiet: 0, cacheHeld: 0 };
  for (const v of intervalsOf(diag)) {
    if (!v.requests) m.quiet = v.live_bytes ?? 0;
    m.peak = Math.max(m.peak, v.peak_bytes ?? 0);
    m.live = Math.max(m.live, v.live_bytes ?? 0);
    m.cacheHeld = Math.max(m.cacheHeld, v.cache_held_bytes ?? 0);
  }
  return m;
}

const mb = (n: number) => `${(n / (1 << 20)).toFixed(1)} MB`;

const median = (xs: number[]): number => {
  const v = [...xs].sort((a, b) => a - b);
  return v[Math.floor(v.length / 2)];
};

// medianMemory takes each of a server's numbers as the median over runs (agni issue 2346).
function medianMemory(runs: Memory[]): Memory {
  return {
    peak: median(runs.map((r) => r.peak)),
    live: median(runs.map((r) => r.live)),
    quiet: median(runs.map((r) => r.quiet)),
    cacheHeld: median(runs.map((r) => r.cacheHeld)),
  };
}

// openPourBoard opens the pour board with every layer in WebGL and turns Measure on, which is all
// the walk's pour board steps ask its server for. The WebGL-off step stops at the view's question,
// so no SVG is drawn.
async function openPourBoard(page: Page, base: string): Promise<void> {
  await page.goto(`${base}/mounts/pb/pourboard.xml/view?mode=webgl&sheet=board&layers=all`, { waitUntil: "commit" });
  await page.waitForSelector(BOARD_ON_CANVAS, { timeout: 120_000 });
  await pressOver(page, '[data-dock-panel="canvas"]', "m");
  await page.waitForFunction(() => Number(document.querySelector<HTMLElement>(".canvas-wrap [data-measure]")?.dataset.measureFeatures ?? 0) > 0, null, { timeout: 120_000 });
}

// intervalAfter waits up to five seconds for the first interval line that ended after since, in whole
// seconds, so it reads the cache as it stood once whatever came before had answered.
async function intervalAfter(page: Page, diag: string, since: number): Promise<IntervalLine> {
  for (let i = 0; i < 50; i++) {
    const line = intervalsOf(diag).find((v) => (v.time ?? 0) > since);
    if (line) return line;
    await page.waitForTimeout(100);
  }
  throw new Error("the server wrote no interval line in five seconds");
}

// heldWords says what an interval line's cache holds by kind, largest first.
function heldWords(line: IntervalLine): string {
  const kinds = Object.entries(line.cache_kinds ?? {}).sort((a, b) => b[1] - a[1]);
  return kinds.length ? kinds.map(([k, n]) => `${k} ${mb(n)}`).join(", ") : "nothing";
}

function pourBoardDir(): string {
  if (process.env.POURBOARD_DIR) return process.env.POURBOARD_DIR;
  const dir = mkdtempSync(join(tmpdir(), "agni-review-pourboard-"));
  execFileSync("go", ["run", "./tools/pourboard", "-cols", "12", "-rows", "10", "-meander", "4", "-parts", "-keepout", "2", "-o", join(dir, "pourboard.xml")], { cwd: repoRoot, stdio: "inherit" });
  return dir;
}

// detailBoardDir holds a pour board whose planes' outer rings have 112k points inside a 452-segment
// outline, as a team's board has (agni issue 2289).
function detailBoardDir(): string {
  if (process.env.DETAILBOARD_DIR) return process.env.DETAILBOARD_DIR;
  const dir = mkdtempSync(join(tmpdir(), "agni-review-detailboard-"));
  execFileSync("go", ["run", "./tools/pourboard", "-cols", "12", "-rows", "10", "-meander", "4", "-ring-points", "28000", "-outline-points", "113", "-o", join(dir, "pourboard.xml")], { cwd: repoRoot, stdio: "inherit" });
  return dir;
}

// measureSweep opens a board in WebGL with every layer shown, turns Measure on, runs moves, and judges
// the handler's time per move and the frames drawn meanwhile against FRAME_MS. Each move's work is
// timed in the page, from a capturing listener on the window to a bubbling one, so it covers the
// tool's own mousemove handler and nothing of the test's round trip.
async function measureSweep(page: Page, url: string, moves: number, sweep: (box: { x: number; y: number; width: number; height: number }) => Promise<void>): Promise<string> {
  await page.goto(url, { waitUntil: "commit" });
  await page.waitForSelector(BOARD_ON_CANVAS, { timeout: 120_000 });
  await pressOver(page, '[data-dock-panel="canvas"]', "m");
  await page.waitForFunction(() => Number(document.querySelector<HTMLElement>(".canvas-wrap [data-measure]")?.dataset.measureFeatures ?? 0) > 0, null, { timeout: 120_000 });
  const box = await page.locator(".canvas-wrap").boundingBox();
  if (!box) throw new Error("the canvas has no box");
  await page.evaluate(() => {
    const w = window as unknown as { __moves: number[] };
    w.__moves = [];
    let t0 = 0;
    window.addEventListener("mousemove", () => (t0 = performance.now()), { capture: true });
    window.addEventListener("mousemove", () => w.__moves.push(performance.now() - t0));
    const f = window as unknown as { __frames: number[] };
    f.__frames = [];
    let last = performance.now();
    const tick = (t: number) => {
      f.__frames.push(t - last);
      last = t;
      requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  });
  const cursor = page.locator(".canvas-wrap [data-measure-cursor]");
  const before = await cursor.textContent();
  await sweep(box);
  if ((await cursor.textContent()) === before) throw new Error("the readout did not follow the cursor");
  const times = (await page.evaluate(() => (window as unknown as { __moves: number[] }).__moves)).sort((x, y) => x - y);
  if (times.length < moves / 2) throw new Error(`only ${times.length} of ${moves} moves reached the page`);
  // The frames drawn during the sweep, the first one dropped since it started before it.
  const frames = (await page.evaluate(() => (window as unknown as { __frames: number[] }).__frames)).slice(1).sort((x, y) => x - y);
  const p95Frame = frames[Math.floor(frames.length * 0.95)] ?? 0;
  const p95 = Math.max(times[Math.floor(times.length * 0.95)], p95Frame - FRAME_MS);
  const detail = `${times.length} moves, handler median ${times[times.length >> 1].toFixed(1)} ms, p95 ${times[Math.floor(times.length * 0.95)].toFixed(1)} ms; ${frames.length} frames, p95 ${p95Frame.toFixed(1)} ms, worst ${(frames[frames.length - 1] ?? 0).toFixed(1)} ms; against ${FRAME_MS.toFixed(1)} ms`;
  if (p95 > FRAME_MS) throw new Error(detail);
  return detail;
}

// crossBoard moves the cursor 120 times along a curve across the board.
async function crossBoard(page: Page, box: { x: number; y: number; width: number; height: number }): Promise<void> {
  for (let i = 0; i < 120; i++) {
    const f = i / 119;
    await page.mouse.move(box.x + box.width * (0.15 + 0.7 * f), box.y + box.height * (0.3 + 0.4 * Math.sin(f * Math.PI)));
  }
}

// LayerWatch records the board's rows and each layer the page fetched, with when it asked. The page
// reads parts by default (agni issue 2320): GetParts answers the rows and names each layer's
// geometry part by hash, and the page fetches /parts/{hash}. Under ?parts=0 GetBoardCatalog answers
// the rows and GetBoardLayers names its layers, a GET in its URL and a POST in its body.
interface LayerWatch {
  rows: Map<string, string>;
  asked: { at: number; layer: string }[];
}

function watchLayers(page: Page): LayerWatch {
  const w: LayerWatch = { rows: new Map(), asked: [] };
  const layerOf = new Map<string, string>();
  // pending holds part fetches made before the spec read the catalog that names them, since the page
  // fetches as soon as GetParts answers.
  const pending: { at: number; hash: string }[] = [];
  page.on("request", (req: Request) => {
    const url = new URL(req.url());
    if (url.pathname.startsWith("/parts/")) {
      const hash = decodeURIComponent(url.pathname.slice("/parts/".length));
      const layer = layerOf.get(hash);
      if (layer) w.asked.push({ at: Date.now(), layer });
      else pending.push({ at: Date.now(), hash });
      return;
    }
    if (!url.pathname.endsWith("/GetBoardLayers")) return;
    let bytes: Uint8Array | undefined;
    const message = url.searchParams.get("message");
    if (message) bytes = new Uint8Array(Buffer.from(message, url.searchParams.get("base64") === "1" ? "base64url" : "utf8"));
    else if (req.postDataBuffer()) bytes = new Uint8Array(req.postDataBuffer()!);
    if (!bytes) return;
    const at = Date.now();
    for (const layer of fromBinary(GetBoardLayersRequestSchema, bytes).layers) w.asked.push({ at, layer });
  });
  page.on("response", (resp: Response) => {
    if (new URL(resp.url()).pathname.endsWith("/GetParts") && resp.ok()) {
      void resp
        .body()
        .then((b) => {
          const cat = fromBinary(GetPartsResponseSchema, new Uint8Array(b)).catalog;
          if (cat.case !== "board") return;
          for (const r of cat.value.boardLayers) w.rows.set(r.name, r.side);
          for (const lp of cat.value.layers) if (lp.geometry) layerOf.set(lp.geometry.hash, lp.layer);
          for (const p of pending.splice(0)) {
            const layer = layerOf.get(p.hash);
            if (layer) w.asked.push({ at: p.at, layer });
          }
        })
        .catch(() => {});
      return;
    }
    if (!new URL(resp.url()).pathname.endsWith("/GetBoardCatalog")) return;
    void resp
      .body()
      .then((b) => {
        for (const r of fromBinary(GetBoardCatalogResponseSchema, new Uint8Array(b)).boardLayers) w.rows.set(r.name, r.side);
      })
      .catch(() => {});
  });
  return w;
}

// drawnIn waits for a sheet view's first draw, in either renderer, from its agni:sheet-drawn mark.
async function drawnIn(page: Page): Promise<void> {
  await page.waitForFunction(
    () => performance.getEntriesByName("agni:sheet-drawn").some((e) => ((e as PerformanceMark).detail as { view?: string } | null)?.view !== undefined && ((e as PerformanceMark).detail as { view?: string }).view !== "canvas"),
    null,
    { timeout: 60_000 },
  );
}

// boardBeside opens the cut's schematic on the canvas and its board in a view beside it.
async function boardBeside(page: Page, base: string): Promise<void> {
  await page.goto(`${base}/mounts/probe/boards/jetson-cut/view?mode=svg`, { waitUntil: "networkidle" });
  await page.waitForSelector("#svg-view svg", { timeout: 60_000 });
  await showPanel(page, "overview");
  const row = page.locator(".sheet-tile-row", { has: page.locator(".sheet-tile-name", { hasText: /^Board$/ }) });
  await row.locator(".sheet-tile-beside").click();
  await drawnIn(page);
}

async function select(page: Page, ref: string, add = false): Promise<void> {
  await page.keyboard.press("Control+f");
  await page.keyboard.type(ref);
  await page.keyboard.press("Enter");
  await page.locator(".query-row .query-locate", { hasText: new RegExp(`^${ref}$`) }).first().click({ timeout: 30_000, modifiers: add ? ["Shift"] : [] });
  if (!add) await picked(page, ref);
}

const propertiesText = async (page: Page): Promise<string> => (await page.locator('[data-component="properties"]').first().innerText()).replace(/\s+/g, " ");

// pressed clicks a control in the board view and returns its aria-pressed after.
async function press(page: Page, action: string): Promise<string | null> {
  const b = page.locator(`${PANE} [data-action=${action}]`).first();
  await b.click({ timeout: PROBE_MS });
  return b.getAttribute("aria-pressed");
}

describe("the viewer improvements exercise", () => {
  it("reviews a board in the browser, with the server's memory beside", async () => {
    const rows: Row[] = [];
    const passed = new Set<string>();
    const out = process.env.EXERCISE_OUT;
    if (out) mkdirSync(out, { recursive: true });
    const probe = await serve("cut", ["probe=examples/cross-probe-project", "render=core/render/testdata"]);
    const pbDir = pourBoardDir();
    const pb = await serve("pour board", [`pb=${pbDir}`]);
    const dt = await serve("detail board", [`dt=${detailBoardDir()}`]);
    // The check runs on a server of its own, so what the viewing steps' SVG drawings left in the cut
    // server's cache can't stand for what the check read (agni issue 2342).
    const ck = await serve("check", ["probe=examples/cross-probe-project"]);
    const context = await browser.newContext({ viewport: viewportFor({ width: 1400, height: 1000 }) });
    let page = await context.newPage();

    const step = async (name: string, design: string, opts: { waitsOn?: string[]; needs?: string[]; timed?: boolean }, body: () => Promise<string>): Promise<void> => {
      const waitsOn = opts.waitsOn ?? [];
      const missing = (opts.needs ?? []).filter((s) => !passed.has(s));
      if (missing.length > 0) {
        rows.push({ step: name, design, status: "not available", detail: `not reached, after ${missing.join(", ")}` });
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
      if (out) await page.screenshot({ path: join(out, `viewer-review-${rows.length + 1}-${name.replace(/\W+/g, "-")}.png`) }).catch(() => {});
      const ms = Date.now() - t0;
      if (opts.timed && !judge) {
        rows.push({ step: name, design, ms, status: "not judged", detail: `not judged outside make exercise-viewer-review: ${detail}` });
        return;
      }
      const open = waitsOn.filter((t) => !closed.has(t));
      const shut = waitsOn.filter((t) => closed.has(t));
      if (shut.length > 0) detail += ` (${shut.join(", ")} closed)`;
      rows.push({ step: name, design, ms, ...waitedOn(ok, open, detail) });
    };

    try {
      // A control, which passes today. The board draws, and the spec reads which layers it asked for
      // before the draw.
      let watch: LayerWatch = { rows: new Map(), asked: [] };
      let drawnAt = 0;
      await step("open the board", "jetson-cut", {}, async () => {
        watch = watchLayers(page);
        const t0 = Date.now();
        const open = await timed(page, () => page.goto(`${probe.server.base}/mounts/probe/boards/jetson-cut/view?mode=webgl&sheet=board&timing=1`, { waitUntil: "commit" }));
        drawnAt = t0 + open.ms;
        const before = [...new Set(watch.asked.filter((a) => a.at <= drawnAt).map((a) => a.layer))];
        if (before.length === 0) throw new Error("the board drew with no layer fetched before it");
        return `first draw in ${Math.round(open.ms)} ms, ${before.length} layers asked before it: ${before.join(", ")}`;
      });

      // #2185: the first frame asks for the side in view alone.
      await step("one side first", "jetson-cut", { needs: ["open the board"] }, async () => {
        if (watch.rows.size === 0) throw new Error("no GetParts or GetBoardCatalog answer was read");
        const before = [...new Set(watch.asked.filter((a) => a.at <= drawnAt).map((a) => a.layer))];
        const other = before.filter((l) => watch.rows.get(l) === "back" || watch.rows.get(l) === "inner");
        if (other.length > 0) throw new Error(`the first frame asked for ${other.join(", ")} from the other side or inside`);
        return `the first frame asked for ${before.join(", ")}, none from the back or inside`;
      });

      await step("board beside schematic", "jetson-cut", {}, async () => {
        await boardBeside(page, probe.server.base);
        return "the schematic on the canvas and the board in a view beside it";
      });

      // #2173: Properties gives a part's footprint, its size along its own axes, and its side. R119 is
      // an 0402 turned 180 degrees, with 0.59 by 0.64 mm pads 0.96 mm apart and a 1.85 by 0.94 mm
      // courtyard.
      await step("part size", "jetson-cut", { needs: ["board beside schematic"] }, async () => {
        await select(page, "R119");
        // The size arrives with the board's parts, after the part shows.
        await page
          .locator('[data-component="properties"]')
          .first()
          .getByText(/over pads/)
          .waitFor({ timeout: 30_000 })
          .catch(() => {});
        const text = await propertiesText(page);
        if (!/R_0402_1005Metric · 0402 \(1005 metric\)/.test(text)) throw new Error(`Properties for ${await page.locator(TITLE).textContent()} names no 0402 footprint`);
        const size = /1\.550 × 0\.640 mm over pads · courtyard 1\.850 × 0\.940 mm/.exec(text);
        if (!size) throw new Error(`Properties gives no 1.550 × 0.640 mm footprint for R119: ${text.replace(/\s+/g, " ").slice(0, 300)}`);
        if (!/\btop\b/i.test(text)) throw new Error("Properties gives no top side for R119");
        return `R119's footprint is ${size[0]}, on the top`;
      });

      // #2177: two selected parts read their centre and edge distances.
      await step("two parts apart", "jetson-cut", { needs: ["board beside schematic"] }, async () => {
        await select(page, "R119");
        await select(page, "R120", true);
        // The distances arrive with the board's features, after the area shows.
        await page
          .locator('[data-component="properties"]')
          .first()
          .getByText(/R119 to R120/)
          .waitFor({ timeout: 30_000 })
          .catch(() => {});
        const text = await propertiesText(page);
        const centre = /centre[^0-9]*(\d+(\.\d+)?)\s*mm/i.exec(text);
        const gap = /(gap|edge)[^0-9]*(\d+(\.\d+)?)\s*mm/i.exec(text);
        if (!centre || !gap) throw new Error("Properties gives no centre and edge distance for R119 and R120");
        // #2213: the board view beside follows the area of both parts rather than calling it absent.
        await page.waitForFunction((pane) => document.querySelector(pane)?.getAttribute("data-followed") === "Area (2)", PANE, { timeout: 30_000 });
        const absent = await page.locator(PANE).first().getAttribute("data-absent");
        if (absent !== "false") throw new Error(`the board view says Area (2) is not on the board (data-absent ${absent})`);
        return `R119 to R120: ${centre[1]} mm centre to centre, ${gap[2]} mm edge to edge, and the board view follows both`;
      });

      // #2178: L opens the board view's layers, Enter shows one alone, the arrow keys walk the copper
      // from top to bottom, and Enter again shows the layers there were before.
      await step("walk the layers", "jetson-cut", { needs: ["board beside schematic"] }, async () => {
        const view = page.locator(PANE).first();
        const before = await view.getAttribute("data-hidden-layers");
        await openLayers(page, `${PANE} .sheetview-stage`);
        await page.keyboard.type(".cu");
        await page.keyboard.press("Enter");
        const alone = async () => (await page.locator(`${LAYER_POP} [data-single]`).getAttribute("data-single")) ?? "";
        const walked = [await alone()];
        for (let i = 0; i < 16; i++) {
          await page.keyboard.press("ArrowDown");
          const name = await alone();
          if (name === walked[walked.length - 1]) break;
          walked.push(name);
        }
        const hiddenNow = ((await view.getAttribute("data-hidden-layers")) ?? "").split(" ");
        if (hiddenNow.includes(walked[walked.length - 1]) || !hiddenNow.includes(walked[0])) throw new Error(`single-layer mode on ${walked[walked.length - 1]} hides ${hiddenNow.join(" ")}`);
        if (walked[0] !== "F.Cu" || walked[walked.length - 1] !== "B.Cu" || walked.length < 3) throw new Error(`the walk went ${walked.join(", ")}`);
        await page.keyboard.press("Enter");
        await page.keyboard.press("Escape");
        const after = await view.getAttribute("data-hidden-layers");
        if (after !== before) throw new Error(`Enter left "${after}" hidden, not "${before}"`);
        return `L, Enter and Down walked ${walked.join(" → ")}, one layer at a time, and Enter showed the earlier layers again`;
      });

      // #2184: silkscreen hidden on the front stays hidden once the view turns to the back, and a
      // reload keeps the choice.
      await step("silk follows the flip", "jetson-cut", { needs: ["board beside schematic"] }, async () => {
        const view = page.locator(PANE).first();
        const stage = `${PANE} .sheetview-stage`;
        const hidden = async () => ((await view.getAttribute("data-hidden-layers")) ?? "").split(" ");
        if ((await view.getAttribute("data-side")) !== "front") await press(page, "flip-h");
        await openLayers(page, stage);
        await page.keyboard.type("F.Silk");
        await page.keyboard.press(" ");
        await page.keyboard.press("Escape");
        if (!(await hidden()).includes("F.SilkS")) throw new Error("Space over F.SilkS left it shown");
        await press(page, "flip-h");
        await page.waitForFunction((pane) => document.querySelector(pane)?.getAttribute("data-side") === "back", PANE, { timeout: PROBE_MS });
        if (!(await hidden()).includes("B.SilkS")) throw new Error(`B.SilkS shows after the flip: hidden ${(await hidden()).join(" ")}`);
        await boardBeside(page, probe.server.base);
        const reloaded = await hidden();
        if ((await view.getAttribute("data-side")) !== "back" || !reloaded.includes("F.SilkS") || !reloaded.includes("B.SilkS")) {
          throw new Error(`after a reload the view shows the ${await view.getAttribute("data-side")} with ${reloaded.join(" ")} hidden`);
        }
        // Put the view back as the later steps expect it.
        await openLayers(page, stage);
        for (const name of ["F.SilkS", "B.SilkS"]) await page.locator(`${LAYER_POP} .board-layer-row`, { has: page.locator(`input[aria-label="${name}"]`) }).click({ timeout: PROBE_MS });
        await page.keyboard.press("Escape");
        await press(page, "flip-h");
        return "F.SilkS hidden on the front left B.SilkS hidden after the flip, and a reload kept the side and both";
      });

      // #2226: L then "mask" lists the board's mask rows, and showing F.Mask draws each front pad's
      // window: in SVG as elements on F.Mask, in WebGL as the F.Mask chunk the view fetches.
      await step("mask windows", "jetson-cut", { needs: ["board beside schematic"] }, async () => {
        const view = page.locator(PANE).first();
        const hidden = async () => ((await view.getAttribute("data-hidden-layers")) ?? "").split(" ");
        await openLayers(page, `${PANE} .sheetview-bar`);
        const filter = page.locator(`${LAYER_POP} .board-layer-filter`);
        await filter.fill("mask");
        const rows = await page.locator(`${LAYER_POP} .board-layer-name`).allTextContents();
        if (!rows.includes("F.Mask") || !rows.includes("B.Mask")) throw new Error(`"mask" lists ${rows.join(", ") || "no row"}`);
        if (!(await hidden()).includes("F.Mask")) throw new Error("F.Mask opened shown");
        const asked = watch.asked.length;
        await filter.fill("F.Mask");
        await filter.press(" ");
        await page.keyboard.press("Escape");
        if ((await hidden()).includes("F.Mask")) throw new Error("Space left F.Mask hidden");
        const renderer = await view.getAttribute("data-renderer");
        let drawn: string;
        if (renderer === "svg") {
          const n = await page.locator(`${PANE} .sheetview-canvas [data-layer="F.Mask"] > *`).count();
          if (n === 0) throw new Error("the SVG board draws no F.Mask window");
          drawn = `${n} F.Mask windows in SVG`;
        } else {
          const deadline = Date.now() + 30_000;
          while (!watch.asked.slice(asked).some((a) => a.layer === "F.Mask") && Date.now() < deadline) await page.waitForTimeout(100);
          if (!watch.asked.slice(asked).some((a) => a.layer === "F.Mask")) throw new Error("showing F.Mask fetched no F.Mask chunk");
          drawn = "the F.Mask chunk fetched for WebGL";
        }
        // Hide it again, as the later steps expect the view.
        await openLayers(page, `${PANE} .sheetview-bar`);
        await page.locator(`${LAYER_POP} .board-layer-filter`).fill("F.Mask");
        await page.locator(`${LAYER_POP} .board-layer-filter`).press(" ");
        await page.keyboard.press("Escape");
        return `"mask" listed ${rows.join(" and ")}, hidden at open, and showing F.Mask drew ${drawn}`;
      });

      // #2182: the net names hide while the Stack view shows. The labels must show before Stack, or
      // their absence after would prove nothing.
      await step("nets hide in Stack", "jetson-cut", { needs: ["board beside schematic"] }, async () => {
        await pressOver(page, `${PANE} .sheetview-stage`, "n");
        const labels = page.locator(`${PANE} .net-labels`).first();
        await labels.waitFor({ state: "visible", timeout: 30_000 });
        await press(page, "explode");
        await page.waitForFunction((sel) => document.querySelector<HTMLElement>(`${sel}[data-exploded]`)?.dataset.exploded === "true", PANE, { timeout: 60_000 });
        if (await labels.isVisible()) throw new Error("the net names still show over the Stack view");
        await press(page, "explode");
        await labels.waitFor({ state: "visible", timeout: 30_000 });
        await pressOver(page, `${PANE} .sheetview-stage`, "n");
        return "the net names hid in the Stack view and came back after it";
      });

      // #2176: Measure gives the gap between two pads' copper, and the angle of the line.
      await step("copper gap", "dimensions", {}, async () => {
        await page.goto(`${probe.server.base}/mounts/render/dimensions.kicad_pcb/view?mode=svg`, { waitUntil: "networkidle" });
        await page.waitForSelector(BOARD_ON_CANVAS, { timeout: 60_000 });
        await pressOver(page, ".canvas-wrap", "m");
        await page.waitForFunction(() => Number(document.querySelector<HTMLElement>(".canvas-wrap [data-measure]")?.dataset.measureFeatures ?? 0) > 0, null, { timeout: 30_000 });
        const at = await screenOf(page, ".canvas-wrap");
        const [p1, p2] = J1.map(at);
        await page.mouse.click(p1.x + 2, p1.y + 2);
        await page.mouse.click(p2.x - 2, p2.y + 1);
        const text = (await page.locator(".canvas-wrap [data-measure]").innerText()).replace(/\s+/g, " ");
        if (!text.includes(J1_GAP)) throw new Error(`the readout gives no ${J1_GAP} gap: ${text}`);
        if (!text.includes("°")) throw new Error(`the readout gives no angle: ${text}`);
        return text;
      });

      // #2181: on the pour board with its planes shown, Measure's readout keeps up with the cursor,
      // across the board and in the keepout at its centre. No copper lies near the keepout, so there
      // the canvas's own snap runs inside every plane's bounds.
      await step("Measure keeps up", "pourboard", { waitsOn: ["#2181"], timed: true }, async () =>
        measureSweep(page, `${pb.server.base}/mounts/pb/pourboard.xml/view?mode=webgl&sheet=board&layers=all`, 240, async (box) => {
          await crossBoard(page, box);
          // The board fits the canvas, so the keepout sits at its centre. A spiral inside it reads no
          // feature, or the sweep missed it. A wide window fits the board by its height, so the radius
          // comes from the canvas's shorter side. The keepout's half-side is at least 3.2% of it
          // (agni issue 2294).
          const cx = box.x + box.width / 2, cy = box.y + box.height / 2;
          const reach = 0.02 * Math.min(box.width, box.height);
          for (let i = 0; i < 120; i++) {
            const a = (i / 120) * 6 * Math.PI;
            const r = reach * (0.3 + 0.7 * (i / 119));
            await page.mouse.move(cx + r * Math.cos(a), cy + r * Math.sin(a));
            if (i % 30 === 0 && (await page.locator(".canvas-wrap [data-measure-feature]").first().textContent())) throw new Error("the sweep left the keepout");
          }
        }),
      );

      // #2289: on a board whose planes' outer rings have 112k points inside a 452-segment outline, the
      // readout names a plane on many moves and gives its distance to the board edge, and still keeps up.
      await step("Measure keeps up on detailed planes", "detailboard", { waitsOn: ["#2289"], timed: true }, async () => {
        let pours = 0;
        const detail = await measureSweep(page, `${dt.server.base}/mounts/dt/pourboard.xml/view?mode=webgl&sheet=board&layers=all`, 120, async (box) => {
          for (let i = 0; i < 120; i++) {
            const f = i / 119;
            await page.mouse.move(box.x + box.width * (0.15 + 0.7 * f), box.y + box.height * (0.3 + 0.4 * Math.sin(f * Math.PI)));
            if (i % 10 === 0 && ((await page.locator(".canvas-wrap [data-measure-feature]").first().getAttribute("data-measure-feature")) ?? "").includes('"pour"')) pours++;
          }
        });
        if (pours === 0) throw new Error(`the readout never named a plane: ${detail}`);
        return `${detail}; a plane on ${pours} of 12 samples`;
      });

      // #2183: unchecking WebGL on the pour board keeps the page answering, or asks first. A view that
      // asks shows an element marked data-confirm-svg.
      await step("WebGL off answers", "pourboard", { timed: true }, async () => {
        await page.goto(`${pb.server.base}/mounts/pb/pourboard.xml/view?mode=webgl&sheet=board`, { waitUntil: "commit" });
        await page.waitForSelector("#sheet-overview, .canvas-wrap", { timeout: 120_000 });
        await showPanel(page, "overview");
        await page.locator(".sheet-tile-row .sheet-tile-beside").first().click({ timeout: 60_000 });
        await drawnIn(page);
        const box = page.locator(`${PANE} .sheetview-webgl`).first();
        if (!(await box.isChecked())) throw new Error("the board view did not open in WebGL");
        await box.click();
        // The page is asked to answer every 100 ms until the view draws in SVG, and the longest wait
        // for an answer is the stall. A page that freezes for minutes is given up on after STALL_GIVE_UP_MS.
        const t0 = Date.now();
        let worst = 0;
        let asked = false;
        for (;;) {
          const s0 = Date.now();
          const answered = await Promise.race([page.evaluate(() => true), new Promise<boolean>((r) => setTimeout(() => r(false), STALL_GIVE_UP_MS))]);
          worst = Math.max(worst, Date.now() - s0);
          if (!answered) {
            // A frozen page may stay frozen for minutes. A new page carries on.
            await page.close().catch(() => {});
            page = await context.newPage();
            throw new Error(`the page gave no answer for ${STALL_GIVE_UP_MS / 1000} s while the view switched to SVG`);
          }
          if ((await page.locator("[data-confirm-svg]").count()) > 0) {
            asked = true;
            break;
          }
          const svgDrawn = await page.evaluate(() =>
            performance.getEntriesByName("agni:sheet-drawn").some((e) => {
              const d = (e as PerformanceMark).detail as { mode?: string; view?: string } | null;
              return d?.mode === "svg" && d.view !== undefined && d.view !== "canvas";
            }),
          );
          if (svgDrawn) break;
          if (Date.now() - t0 > STALL_GIVE_UP_MS * 4) throw new Error("the view never drew in SVG");
          await new Promise((r) => setTimeout(r, 100));
        }
        if (asked) return "the view asked before switching to SVG";
        const ms = worst;
        if (ms > ANSWER_MS) throw new Error(`the page went ${ms} ms without answering while the view switched to SVG, against ${ANSWER_MS} ms`);
        return `the page answered within ${ms} ms throughout the switch to SVG, which took ${Date.now() - t0} ms`;
      });

      // #2175: the board view pops out into its own window from the Panels menu, and a part clicked in
      // the window is selected in the page. Dock brings it back. At the window's fit an 0402 such as
      // R119 is too small to click alone, so the step clicks the first part with a clear point.
      await step("pop out", "jetson-cut", { needs: ["board beside schematic"] }, async () => {
        await boardBeside(page, probe.server.base);
        // The step picks a part through the SVG view's pick layer, which a WebGL view has none of. On a
        // GPU the view opens in WebGL, so the step draws it in SVG first, as the canvas's ?mode=svg
        // does (agni issue 2263). popout.spec.ts pops a WebGL view out and draws it again.
        const webgl = page.locator(`${PANE} .sheetview-renderer input`).first();
        if (await webgl.isChecked()) {
          await webgl.uncheck({ timeout: PROBE_MS });
          await page.waitForSelector(`${PANE} .picks-front`, { timeout: 60_000 });
        }
        const boardRow = async () => {
          await page.locator(".dock-panels-btn").click({ timeout: PROBE_MS });
          return page.locator(".dock-panels-row", { hasText: /Board/ }).last();
        };
        const [win] = await Promise.all([page.waitForEvent("popup", { timeout: PROBE_MS * 2 }), (await boardRow()).locator(".dock-panels-popout").click({ timeout: PROBE_MS })]);
        await win.waitForSelector(`${PANE} .picks-front`, { timeout: 60_000 });
        const part = await firstClear(win, `${PANE} .picks-front`);
        await win.mouse.click(part.x, part.y);
        await picked(page, part.ref);
        await Promise.all([win.waitForEvent("close", { timeout: PROBE_MS * 2 }), (await boardRow()).locator(".dock-panels-popout").click({ timeout: PROBE_MS })]);
        await page.waitForSelector(PANE, { timeout: PROBE_MS });
        return `the board view opened in its own window, ${part.ref} clicked there was selected in the page, and Dock brought the view back`;
      });

      // #2342: a check on the server places its findings on sheets from the sheets' index part (#2334),
      // so after it the server holds no whole drawing. The page opens in WebGL, which draws each sheet
      // from its part, on a server nothing else has read, and the step after reads what it holds.
      let checkEnd = 0;
      let heldBefore = "";
      await step("run a check", "jetson-cut", {}, async () => {
        await page.goto(`${ck.server.base}/mounts/probe/boards/jetson-cut/view?mode=webgl`, { waitUntil: "networkidle" });
        await showPanel(page, "checks");
        await page.waitForFunction(() => /\(\d+\)/.test(document.querySelector(".checks-run")?.textContent ?? ""), null, { timeout: 60_000 });
        heldBefore = heldWords(await intervalAfter(page, ck.diag, Math.floor(Date.now() / 1000)));
        const answered = page.waitForResponse((r) => r.url().includes("/agni.v1.webapi.CheckService/CheckDesign") && r.ok(), { timeout: 120_000 });
        await page.click(".checks-run");
        await answered.catch(() => {
          throw new Error("the check never reached the server, so the server's memory after it says nothing");
        });
        await page.waitForFunction(() => document.querySelector(".checks-run")?.textContent?.trim() === "Run checks", null, { timeout: 120_000 });
        checkEnd = Date.now();
        const findings = await page.locator(".check-locate").count();
        const placed = await page.locator("tr", { has: page.locator(".check-locate") }).filter({ has: page.locator(".sheet-badge") }).count();
        if (findings === 0) throw new Error("the check listed no findings");
        if (placed === 0) throw new Error(`none of the check's ${findings} findings is placed on a sheet`);
        return `${findings} findings, ${placed} of them placed on sheets`;
      });

      await step("nothing held after a check", "jetson-cut", { needs: ["run a check"] }, async () => {
        const line = await intervalAfter(page, ck.diag, Math.floor(checkEnd / 1000));
        const kinds = line.cache_kinds ?? {};
        const held = heldWords(line);
        if ((kinds.geometry ?? 0) > 0) throw new Error(`the server holds ${mb(kinds.geometry)} of drawing after the check; before it, ${heldBefore}; after it, ${held}`);
        return `live ${mb(line.live_bytes ?? 0)}, no drawing held; before the check the cache held ${heldBefore}, after it ${held}`;
      });
    } finally {
      await context.close().catch(() => {});
      for (const s of [probe, pb, dt, ck]) s.server.assertAlive();
      await probe.server.stop();
      await pb.server.stop();
      await dt.server.stop();
      await ck.server.stop();
    }

    // The pour board's other runs, each a fresh server that opens the board as the walk did. Only a
    // judged run takes them, since the gate's small board is not judged.
    const pourRuns = [memoryOf(pb.diag)];
    if (judge && headed) {
      const ctx = await browser.newContext({ viewport: viewportFor({ width: 1400, height: 1000 }) });
      try {
        const p = await ctx.newPage();
        for (let run = 1; run < POUR_RUNS; run++) {
          const again = await serve(`pour board, run ${run + 1}`, [`pb=${pbDir}`]);
          try {
            await openPourBoard(p, again.server.base);
            await intervalAfter(p, again.diag, Math.floor(Date.now() / 1000));
            again.server.assertAlive();
          } finally {
            await again.server.stop();
          }
          pourRuns.push(memoryOf(again.diag));
        }
      } finally {
        await ctx.close().catch(() => {});
      }
    }

    // The memory rows, one per server, against the baseline.
    const baselinePath = fileURLToPath(new URL("./viewer-review-baseline.json", import.meta.url));
    const baseline = existsSync(baselinePath) ? (JSON.parse(readFileSync(baselinePath, "utf8")) as Record<string, Memory>) : {};
    const measured: Record<string, Memory> = {};
    for (const s of [probe, pb]) {
      const runs = s === pb ? pourRuns : [memoryOf(s.diag)];
      const m = medianMemory(runs);
      measured[s.name] = m;
      const b = baseline[s.name];
      let status: Status = "ok";
      let detail = `peak ${mb(m.peak)}, quiet live ${mb(m.quiet)}, most live ${mb(m.live)}, cache held ${mb(m.cacheHeld)}`;
      if (runs.length > 1) detail = `median of ${runs.length} servers, peaks ${runs.map((r) => mb(r.peak)).join(", ")}; ${detail}`;
      if (runs.some((r) => r.peak === 0)) {
        status = "fail";
        detail = "the server wrote no --diagnostics interval line";
      } else if (!judge || !headed) {
        status = "not judged";
        detail += "; judged only under make exercise-viewer-review";
      } else if (!b) {
        status = "not judged";
        detail += "; no baseline for this server";
      } else {
        detail += `; baseline peak ${mb(b.peak)}, quiet live ${mb(b.quiet)}, cache held ${mb(b.cacheHeld)}`;
        if (m.peak > b.peak * BASELINE_SLACK || m.quiet > b.quiet * BASELINE_SLACK || m.cacheHeld > b.cacheHeld * BASELINE_SLACK) status = "fail";
      }
      rows.push({ step: `server memory`, design: s.name, status, detail });
    }

    const report = `## Viewer improvements (mission #2191)\n\n${table(rows)}\n`;
    console.log(`\n${report}`);
    if (out) {
      writeFileSync(join(out, "viewer-review.md"), report);
      writeFileSync(join(out, "viewer-review-memory.json"), `${JSON.stringify(measured, null, 2)}\n`);
    }
    expect(exitCode(rows)).toBe(0);
  }, 900_000);
});
