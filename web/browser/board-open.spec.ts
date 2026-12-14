// The board-open mission's exercise (agni issue 1500, mission #1499). It times how long Jetson's board
// takes to draw in the viewer, six ways:
//
//   server, ingest       a fresh `agni serve` over an empty answers store, whose first open ingests
//                        the design and builds its parts. It is reported and not judged (agni 2509).
//   server, cold         a fresh `agni serve` over the store the ingest filled, and a fresh browser
//   server, reload       the same page reloaded
//   server, new browser  a fresh browser on that warm server, as a teammate's first visit is
//   wasm, cold           a fresh browser with ?engine=wasm, so OPFS is empty, as a demo visitor's is
//   wasm, reload         the same page reloaded
//
// Each time runs from the navigation to the canvas's first WebGL `agni:sheet-drawn` mark on the
// board, read on the wall clock, so it spans a redirect through /load. The page runs with ?timing,
// and each row names the requests that held it longest and the files a browser engine fetched
// (openDetail in exercise-report.ts).
//
// `make exercise-board-open` walks Jetson, headed, three times, and judges each median against the
// mission's targets: 1.5 s cold and 0.5 s on a reload. The gate walks the cut once and judges
// nothing, since headless Chrome draws WebGL in SwiftShader. The table goes to
// EXERCISE_OUT/board-open.md for the mission log.

import { afterAll, beforeAll, expect, it } from "vitest";
import type { Browser, BrowserContext } from "playwright-core";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { loadavg, tmpdir } from "node:os";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { launch } from "./browser.js";
import { designs, freshPage, serve, timed, type Open } from "./boardopen.js";
import { couldNotRun, exitCode, judgeTimed, median, openDetail, table, type Row } from "./exercise-report.js";

const chosen = (process.env.WALK_DESIGN ?? "cut") as keyof typeof designs;
if (!(chosen in designs)) throw new Error(`WALK_DESIGN=${chosen} names no design; use one of ${Object.keys(designs).join(", ")}`);
const design = designs[chosen];
// Only Jetson is judged. The cut is too small for its times to say anything about the mission.
const judged = chosen === "jetson";
const runs = Math.max(1, Number(process.env.RUNS ?? "1"));

const COLD_MS = 1500;
const RELOAD_MS = 500;
type Kind = "server, ingest" | "server, cold" | "server, reload" | "server, new browser" | "wasm, cold" | "wasm, reload";
const KINDS: Kind[] = ["server, ingest", "server, cold", "server, reload", "server, new browser", "wasm, cold", "wasm, reload"];
// Only a design already ingested is held to the targets. Ingesting one pays a build of its parts once,
// about 1 s on Jetson (agni issue 2509), and the row says what that costs.
const measuredOnly = (k: Kind): boolean => k === "server, ingest";
const target = (k: Kind): number => (k.endsWith("reload") ? RELOAD_MS : COLD_MS);


let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 180_000);
afterAll(async () => {
  await browser?.close();
});

it(
  `opens ${design.about}'s board cold and reloaded, against a server and in the browser engine`,
  async () => {
    const seen = new Map<Kind, Open[]>(KINDS.map((k) => [k, []]));
    for (let i = 0; i < runs; i++) {
      const store = mkdtempSync(join(tmpdir(), "agni-board-open-answers-"));
      const answers = pathToFileURL(store).href;
      const ingest = await serve(answers);
      const first = await freshPage(browser);
      try {
        const url = `${ingest.base}/mounts/${design.mount}/${design.path}/view?mode=webgl&sheet=board&timing=1`;
        seen.get("server, ingest")!.push(await timed(first.page, () => first.page.goto(url, { waitUntil: "commit" })));
        ingest.assertAlive();
      } finally {
        await first.context.close();
        await ingest.stop();
      }
      const server = await serve(answers);
      const contexts: BrowserContext[] = [];
      try {
        const url = `${server.base}/mounts/${design.mount}/${design.path}/view?mode=webgl&sheet=board&timing=1`;
        const a = await freshPage(browser);
        contexts.push(a.context);
        seen.get("server, cold")!.push(await timed(a.page, () => a.page.goto(url, { waitUntil: "commit" })));
        seen.get("server, reload")!.push(await timed(a.page, () => a.page.reload({ waitUntil: "commit" })));
        const b = await freshPage(browser);
        contexts.push(b.context);
        seen.get("server, new browser")!.push(await timed(b.page, () => b.page.goto(url, { waitUntil: "commit" })));
        const c = await freshPage(browser);
        contexts.push(c.context);
        seen.get("wasm, cold")!.push(await timed(c.page, () => c.page.goto(`${url}&engine=wasm`, { waitUntil: "commit" })));
        seen.get("wasm, reload")!.push(await timed(c.page, () => c.page.reload({ waitUntil: "commit" })));
        server.assertAlive();
      } finally {
        for (const ctx of contexts) await ctx.close();
        await server.stop();
        rmSync(store, { recursive: true, force: true });
      }
    }

    const load = loadavg()[0].toFixed(1);
    const rows: Row[] = KINDS.map((k) => {
      const opens = seen.get(k)!;
      const ms = median(opens.map((o) => o.ms));
      // The detail comes from the run nearest the median, so its stages add up to the time shown.
      const nearest = [...opens].sort((x, y) => Math.abs(x.ms - ms) - Math.abs(y.ms - ms))[0];
      const all = opens.length > 1 ? `median of ${opens.map((o) => `${(o.ms / 1000).toFixed(2)} s`).join(", ")}; ` : "";
      const verdict = judgeTimed(ms, target(k), opens.flatMap((o) => o.loads));
      const judge = measuredOnly(k)
        ? "not judged: the first open on an empty answers store builds the design's parts; "
        : !judged
          ? "not judged on the cut; "
          : verdict.note
            ? `${verdict.note}; `
            : `target ${(target(k) / 1000).toFixed(1)} s; `;
      return {
        step: k,
        design: chosen,
        status: measuredOnly(k) ? "not judged" : judged ? verdict.status : "ok",
        ms,
        detail: `${judge}${all}${openDetail(nearest.lines, nearest.drawnMs)}; ${(nearest.rawBytes / 1e6).toFixed(1)} MB of files over the network; load average ${load}`,
      };
    });
    const report = `## Board open, ${design.about}\n\n${table(rows)}\n`;
    console.log(`\n${report}`);
    const out = process.env.EXERCISE_OUT;
    if (out) {
      mkdirSync(out, { recursive: true });
      writeFileSync(join(out, "board-open.md"), report);
      // Every open's timing lines, for reading a row's stages in full.
      writeFileSync(join(out, "board-open-lines.json"), JSON.stringify(Object.fromEntries([...seen].map(([k, opens]) => [k, opens])), null, 1));
    }
    // Every open drew, or timed() threw. Each row also names at least one timed request, so a page
    // that stopped logging under ?timing fails here rather than reporting a bare time.
    expect(rows.filter((r) => r.detail.includes("no timed requests")).map((r) => r.step)).toEqual([]);
    // Every page logs its startup timeline, and a page in the browser engine names its workers.
    expect(rows.filter((r) => !r.detail.includes("viewer page: scripts")).map((r) => r.step)).toEqual([]);
    expect(rows.filter((r) => r.step.startsWith("wasm") && !/viewer page: [^;]*serve worker [^;]*engine /.test(r.detail)).map((r) => r.step)).toEqual([]);
    expect(rows).toHaveLength(KINDS.length);
    expect(couldNotRun(rows)).toBe("");
    expect(exitCode(rows)).toBe(0);
  },
  1_800_000,
);
