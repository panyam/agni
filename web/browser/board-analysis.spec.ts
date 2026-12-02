// The board analysis mission's exercise (agni issue 2034, mission #2032). On Jetson's board it times
// the open, then finds things by typing and reads what the copper holds:
//
//   open      server cold and reloaded, browser engine cold and reloaded, as make exercise-board-open
//             times them, with the browser engine's start split into fetching agni.wasm and the
//             rest, and the server's first read split into the netlist and the board (agni issue
//             2040)
//   find      a part, a net and a pattern in the find box (agni issue 2035), timed from the first
//             keystroke to the list, and from Enter to the match lit on the board
//   measure   a trace's width (#2027), a net's routed length and vias (#2028) and the net names on
//             the copper (#2029). These wait on their tickets and say so.
//
// `make exercise-board-analysis` walks Jetson, headed, and judges each time against its target. The
// gate walks the cut once and judges nothing, so the walk itself cannot rot. The table goes to
// EXERCISE_OUT/board-analysis.md for the mission log.

import { afterAll, beforeAll, expect, it } from "vitest";
import type { Browser, BrowserContext, Page, Request } from "playwright-core";
import { mkdirSync, writeFileSync } from "node:fs";
import { loadavg } from "node:os";
import { join } from "node:path";
import { launch } from "./browser.js";
import { designs, freshPage, serve, timed, waitIdle, type DesignName, type Open } from "./boardopen.js";
import { couldNotRun, exitCode, judgeTimed, loadNote, median, openDetail, stageMs, table, waitedOn, type Row } from "./exercise-report.js";

const chosen = (process.env.WALK_DESIGN ?? "cut") as DesignName;
if (!(chosen in designs)) throw new Error(`WALK_DESIGN=${chosen} names no design; use one of ${Object.keys(designs).join(", ")}`);
const design = designs[chosen];
const judged = chosen === "jetson";
const runs = Math.max(1, Number(process.env.RUNS ?? "1"));

const COLD_MS = 1500;
const RELOAD_MS = 500;
// LIST_MS is the target from a keystroke to the list of matches, and GO_MS from Enter to the match
// lit. Both are about what a reader feels as at once.
const LIST_MS = 100;
const GO_MS = 500;

// What each design is searched for. Jetson's come from its board file: J14 is the M.2 connector,
// and USBC4_D+ is one leg of a USB-C pair.
const SEARCH: Record<DesignName, { part: string; net: string; netQuery: string; pattern: string; patternAtLeast: number }> = {
  jetson: { part: "J14", net: "/USB Hub/USBC4_D+", netQuery: "usbc4_d+", pattern: "*USBC*_D*", patternAtLeast: 4 },
  cut: { part: "U6", net: "/USB Debug, PD/FTDI_3V3", netQuery: "ftdi_3v3", pattern: "*UART3_DEBUG*", patternAtLeast: 2 },
};

// What the measure steps hold the viewer to, read from Jetson's board file. USBC4_D+ (net 505) runs
// 0.17 mm wide on F.Cu and B.Cu and 0.125 mm on In7.Cu, through 5 vias. Its longest F.Cu segment runs
// from (211.8275, 128.875) to (212.7275, 129.775) in the file's millimetres.
const MEASURE = {
  traceWidthMm: 0.17,
  viaCount: 5,
};

type OpenKind = "server, cold" | "server, reload" | "wasm, cold" | "wasm, reload";
const OPENS: OpenKind[] = ["server, cold", "server, reload", "wasm, cold", "wasm, reload"];
const openTarget = (k: OpenKind): number => (k.endsWith("reload") ? RELOAD_MS : COLD_MS);

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 180_000);
afterAll(async () => {
  await browser?.close();
});

// wasmFetch records how long each agni.wasm download took, as the browser engine's workers asked for
// it, so the open's row can split the engine's start into the download and the rest.
function wasmFetch(page: Page): { ms: number[]; bytes: number[]; stop(): void } {
  const out = { ms: [] as number[], bytes: [] as number[], stop: () => {} };
  const on = (req: Request) => {
    if (!new URL(req.url()).pathname.endsWith("/agni.wasm")) return;
    const t = req.timing();
    if (t.responseEnd > 0) out.ms.push(t.responseEnd);
    void req
      .sizes()
      .then((z) => out.bytes.push(z.responseBodySize))
      .catch(() => {});
  };
  page.on("requestfinished", on);
  out.stop = () => page.off("requestfinished", on);
  return out;
}

interface Opened extends Open {
  extra: string;
}

async function timedOpen(page: Page, kind: OpenKind, navigate: () => Promise<unknown>): Promise<Opened> {
  const wasm = kind.startsWith("wasm") ? wasmFetch(page) : null;
  const o = await timed(page, navigate);
  wasm?.stop();
  const parts: string[] = [];
  if (wasm && wasm.ms.length) {
    const mb = wasm.bytes.length ? `, ${(Math.max(...wasm.bytes) / 1e6).toFixed(1)} MB each` : "";
    parts.push(`agni.wasm fetched in ${wasm.ms.map((m) => `${Math.round(m)} ms`).join(" and ")}${mb}`);
  }
  const netlist = stageMs(o.lines, "Ingest", "read.netlist");
  const board = stageMs(o.lines, "Ingest", "read.board");
  if (netlist !== undefined || board !== undefined) parts.push(`Ingest read the netlist in ${Math.round(netlist ?? 0)} ms and the board in ${Math.round(board ?? 0)} ms`);
  return { ...o, extra: parts.join("; ") };
}

// lit is what the page last asked the drawing to light.
const lit = (page: Page) => page.evaluate(() => (document.querySelector("[data-highlight]") as HTMLElement | null)?.dataset.highlight ?? "");

interface Found {
  loads: number[];
  listMs: number;
  goMs: number;
  count: number;
  ok: boolean;
  detail: string;
}

// findOnce types a query into the find box and goes to it. It times the first keystroke to the list
// and Enter to the page lighting every subject in want.
async function findOnce(page: Page, query: string, want: (shown: string[]) => string[], atLeast = 1): Promise<Found> {
  await waitIdle();
  const loadBefore = loadavg()[0];
  await page.keyboard.press("Escape");
  await page.locator("#view, #svg-view").first().click({ position: { x: 5, y: 5 } });
  await page.keyboard.press("/");
  const t0 = Date.now();
  await page.keyboard.type(query);
  await page.waitForFunction((n) => Number(document.querySelector<HTMLElement>(".find-box")?.dataset.findCount ?? 0) >= n, atLeast, { timeout: 30_000 });
  const listMs = Date.now() - t0;
  const count = Number(await page.locator(".find-box").getAttribute("data-find-count"));
  const subjects = want(await page.locator(".find-row .find-label").allInnerTexts());
  const before = await lit(page);
  const t1 = Date.now();
  await page.keyboard.press("Enter");
  let ok = true;
  try {
    await page.waitForFunction(
      ({ s, b }) => {
        const h = (document.querySelector("[data-highlight]") as HTMLElement | null)?.dataset.highlight ?? "";
        return h !== b && s.every((x) => h.includes(JSON.stringify(x)));
      },
      { s: subjects, b: before },
      { timeout: 30_000 },
    );
  } catch {
    ok = false;
  }
  const goMs = Date.now() - t1;
  return { loads: [loadBefore, loadavg()[0]], listMs, goMs, count, ok, detail: ok ? `${count} listed; lit ${subjects.length}` : `${count} listed; the page did not light ${subjects.join(", ")}` };
}

function findRow(step: string, f: Found): Row {
  const busy = loadNote(f.loads);
  const slow = f.listMs > LIST_MS || f.goMs > GO_MS;
  const judge = !judged ? "not judged on the cut; " : busy ? `${busy}; ` : `targets ${LIST_MS} ms to the list and ${GO_MS} ms to lit; `;
  return {
    step,
    design: chosen,
    // A find that lit nothing fails however busy the machine was. Only its times go unjudged.
    status: !f.ok ? "fail" : !judged ? "ok" : busy ? "not judged" : slow ? "fail" : "ok",
    ms: f.listMs + f.goMs,
    detail: `${judge}list ${f.listMs} ms, lit ${f.goMs} ms; ${f.detail}`,
  };
}

it(
  `opens ${design.about}'s board, finds things on it by typing and reads its copper`,
  async () => {
    const seen = new Map<OpenKind, Opened[]>(OPENS.map((k) => [k, []]));
    const rows: Row[] = [];
    const s = SEARCH[chosen];
    for (let i = 0; i < runs; i++) {
      const server = await serve();
      const contexts: BrowserContext[] = [];
      try {
        const url = `${server.base}/mounts/${design.mount}/${design.path}/view?mode=webgl&sheet=board&timing=1`;
        const a = await freshPage(browser);
        contexts.push(a.context);
        seen.get("server, cold")!.push(await timedOpen(a.page, "server, cold", () => a.page.goto(url, { waitUntil: "commit" })));
        seen.get("server, reload")!.push(await timedOpen(a.page, "server, reload", () => a.page.reload({ waitUntil: "commit" })));
        // The find steps run once, on the warm page of the first run.
        if (i === 0) {
          await a.page.waitForFunction(() => document.querySelector(".find-box") !== null, null, { timeout: 30_000 });
          rows.push(findRow("find a part", await findOnce(a.page, s.part, () => [s.part])));
          rows.push(findRow("find a net", await findOnce(a.page, s.netQuery, () => [s.net])));
          rows.push(findRow("find a pattern", await findOnce(a.page, s.pattern, (shown) => shown, s.patternAtLeast)));
        }
        const c = await freshPage(browser);
        contexts.push(c.context);
        seen.get("wasm, cold")!.push(await timedOpen(c.page, "wasm, cold", () => c.page.goto(`${url}&engine=wasm`, { waitUntil: "commit" })));
        seen.get("wasm, reload")!.push(await timedOpen(c.page, "wasm, reload", () => c.page.reload({ waitUntil: "commit" })));
        server.assertAlive();
      } finally {
        for (const ctx of contexts) await ctx.close();
        await server.stop();
      }
    }

    const load = loadavg()[0].toFixed(1);
    const openRows: Row[] = OPENS.map((k) => {
      const opens = seen.get(k)!;
      const ms = median(opens.map((o) => o.ms));
      const nearest = [...opens].sort((x, y) => Math.abs(x.ms - ms) - Math.abs(y.ms - ms))[0];
      const all = opens.length > 1 ? `median of ${opens.map((o) => `${(o.ms / 1000).toFixed(2)} s`).join(", ")}; ` : "";
      const verdict = judgeTimed(ms, openTarget(k), opens.flatMap((o) => o.loads));
      const judge = !judged ? "not judged on the cut; " : verdict.note ? `${verdict.note}; ` : `target ${(openTarget(k) / 1000).toFixed(1)} s; `;
      const extra = nearest.extra ? `; ${nearest.extra}` : "";
      return {
        step: `open, ${k}`,
        design: chosen,
        status: judged ? verdict.status : "ok",
        ms,
        detail: `${judge}${all}${openDetail(nearest.lines, nearest.drawnMs)}${extra}; load average ${load}`,
      };
    });
    // The measure steps wait on the tickets that build them. Each PR that lands one replaces its
    // row here with the real reading, held to MEASURE.
    const waiting = (step: string, ticket: string, what: string): Row => ({ step, design: chosen, ...waitedOn(false, [ticket], what) });
    const measureRows: Row[] = [
      waiting("measure a trace's width", "#2027", `USBC4_D+ on F.Cu should read ${MEASURE.traceWidthMm} mm`),
      waiting("measure a net's length and vias", "#2028", `USBC4_D+ should report its routed length and ${MEASURE.viaCount} vias`),
      waiting("net names on the copper", "#2029", "a USBC4_D+ track should carry its name"),
    ];
    const all = [...openRows, ...rows, ...measureRows];
    const report = `## Board analysis, ${design.about}\n\n${table(all)}\n`;
    console.log(`\n${report}`);
    const out = process.env.EXERCISE_OUT;
    if (out) {
      mkdirSync(out, { recursive: true });
      writeFileSync(join(out, "board-analysis.md"), report);
      writeFileSync(join(out, "board-analysis-lines.json"), JSON.stringify(Object.fromEntries(seen), null, 1));
    }
    // The positive controls: every open names a timed request, a browser engine's open names its
    // agni.wasm download, and each find listed what it typed.
    expect(openRows.filter((r) => r.detail.includes("no timed requests")).map((r) => r.step)).toEqual([]);
    expect(openRows.filter((r) => r.step.includes("wasm, cold") && !r.detail.includes("agni.wasm fetched")).map((r) => r.step)).toEqual([]);
    expect(rows).toHaveLength(3);
    expect(couldNotRun(all)).toBe("");
    expect(exitCode(all)).toBe(0);
  },
  1_800_000,
);
