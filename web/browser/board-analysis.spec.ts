// The board analysis mission's exercise (agni issue 2034, mission #2032). On Jetson's board it times
// the open, then finds things by typing and reads what the copper holds:
//
//   open      server cold and reloaded, browser engine cold and reloaded, as make exercise-board-open
//             times them, with the browser engine's start split into fetching agni.wasm and the
//             rest, and the server's first read split into the netlist and the board (agni issue
//             2040)
//   find      a part, a net and a pattern in the find box (agni issue 2035), timed from the first
//             keystroke to the list, and from Enter to the match lit on the board, on the server's
//             page and again in the browser engine
//   measure   a trace's width under the cursor (#2027) and a net's routed length, vias and skew in
//             the Tables panel's Lengths source (#2028), each held to the board file, in both engines,
//             and the found net's name drawn on its copper once N turns names on (#2029)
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
import { screenOf } from "./boardscreen.js";
import { BOARD_ON_CANVAS, pressOver } from "./picks.js";
import { designs, freshPage, serve, timed, waitIdle, type DesignName, type Open } from "./boardopen.js";
import { couldNotRun, exitCode, judgeTimed, loadNote, median, openDetail, stageMs, table, type Row } from "./exercise-report.js";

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

// What the measure steps hold the viewer to, read from each board's file. On Jetson, USBC4_D+ (net
// 505) runs through 5 vias. The trace the width step reads is the longest F.Cu track whose middle has
// no pad, via or other track within half a millimetre, so the cursor lands on it alone: on Jetson a
// 1.0 mm +12V run, and on the cut a 0.1 mm stub. Its middle is in the tool's millimetres, Y up, so a
// point's file Y comes negated.
// What the lengths step measures (agni issue 2028), worked out from each board file. On Jetson the
// USB-C 4 pair: D+ runs 40.768 mm with 5 vias and D- 4.371 mm shorter. On the cut the debug UART's
// TX, which continues through R123.
const LENGTHS: Record<DesignName, { nets: string; ref: string; net: string; length: string; vias: string; through: string; skewOf?: { net: string; skew: string } }> = {
  jetson: {
    nets: "*USBC4_D*",
    ref: "/USB Hub/USBC4_D+",
    net: "/USB Hub/USBC4_D+",
    length: "40.768",
    vias: "5",
    through: "",
    skewOf: { net: "/USB Hub/USBC4_D-", skew: "-4.371" },
  },
  cut: { nets: "*UART3_DEBUG.TX", ref: "", net: "/USB Debug, PD/UART3_DEBUG.TX", length: "34.734", vias: "2", through: "R123" },
};
const TRACE: Record<DesignName, { at: { x: number; y: number }; width: number; net: string }> = {
  jetson: { at: { x: 111.625, y: -152.026 }, width: 1.0, net: "+12V" },
  cut: { at: { x: 219.65, y: -79.825 }, width: 0.1, net: "unconnected-(D21-C-Pad1)" },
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

// measureTrace turns Measure on, zooms in on a known track, and reads its width under the cursor
// (agni issue 2027). The width comes from the board file, so a wrong reading fails on any machine,
// and the time it reports, from Measure on to the features loaded, is not judged.
async function measureTrace(page: Page, step = "measure a trace's width"): Promise<Row> {
  const t = TRACE[chosen];
  const stage = ".canvas-wrap";
  const t0 = Date.now();
  await page.waitForSelector(BOARD_ON_CANVAS, { timeout: 60_000 });
  await pressOver(page, stage, "m");
  await page.waitForFunction(() => Number(document.querySelector<HTMLElement>(".canvas-wrap [data-measure]")?.dataset.measureFeatures ?? 0) > 0, null, { timeout: 60_000 });
  const loadMs = Date.now() - t0;
  // Zoom in about the track, so the cursor lands on it to well under its width.
  let at = await screenOf(page, stage);
  const p = at(t.at);
  await page.mouse.move(p.x, p.y);
  for (let i = 0; i < 6; i++) {
    await page.mouse.wheel(0, -400);
    await page.waitForTimeout(150);
  }
  at = await screenOf(page, stage);
  const q = at(t.at);
  await page.mouse.move(q.x, q.y);
  const facts = JSON.parse((await page.locator(`${stage} [data-measure-feature]`).getAttribute("data-measure-feature")) || "{}") as { kind?: string; width?: number; net?: string };
  const text = (await page.locator(`${stage} [data-measure-feature]`).textContent()) ?? "";
  await page.keyboard.press("Escape");
  const ok = (facts.kind === "track" || facts.kind === "arc") && Math.abs((facts.width ?? 0) - t.width) < 1e-6 && facts.net === t.net;
  return {
    step,
    design: chosen,
    status: ok ? "ok" : "fail",
    ms: loadMs,
    detail: ok ? `${text}; features loaded in ${loadMs} ms, not judged` : `read ${JSON.stringify(facts)} (${text}), want a ${t.width} mm track on ${t.net}`,
  };
}

// measureLengths asks the Tables panel's Lengths source for LENGTHS' nets and reads its rows. The
// time from Measure to the rows is shown and not judged.
async function measureLengths(page: Page, step = "measure a net's length and vias"): Promise<Row> {
  const want = LENGTHS[chosen];
  await page.locator(".dv-default-tab-content", { hasText: /^Tables$/ }).first().click();
  await page.click('.tables-source[data-source="lengths"]', { timeout: 30_000 });
  await page.fill(".tables-lengths-nets", want.nets);
  await page.fill(".tables-lengths-ref", want.ref);
  const t0 = Date.now();
  await page.click(".tables-lengths-measure");
  await page.waitForSelector('.tables-tab[data-table="lengths"]', { timeout: 60_000 });
  const ms = Date.now() - t0;
  const columns = await page.locator(".tables-table th").evaluateAll((ths) => ths.map((th) => th.getAttribute("data-column") ?? ""));
  const rows = await page.locator(".tables-row").evaluateAll((trs) => trs.map((tr) => [...tr.querySelectorAll("td")].map((td) => td.textContent ?? "")));
  const cell = (row: string[] | undefined, col: string) => row?.[columns.indexOf(col)] ?? "";
  const row = rows.find((r) => cell(r, "net") === want.net);
  const other = want.skewOf ? rows.find((r) => cell(r, "net") === want.skewOf!.net) : undefined;
  const got = `${cell(row, "length_mm")} mm, ${cell(row, "vias")} vias${cell(row, "through") ? ` through ${cell(row, "through")}` : ""}, delay ${cell(row, "delay_ps") || "unknown"} ps`;
  const ok =
    !!row &&
    cell(row, "length_mm") === want.length &&
    cell(row, "vias") === want.vias &&
    cell(row, "through") === want.through &&
    (!want.skewOf || cell(other, "skew_mm") === want.skewOf.skew);
  const skew = want.skewOf ? `; ${want.skewOf.net} skew ${cell(other, "skew_mm")} mm` : "";
  return {
    step,
    design: chosen,
    status: ok ? "ok" : "fail",
    ms,
    detail: ok
      ? `${want.net} ${got}${skew}; ${rows.length} rows in ${ms} ms, not judged`
      : `read ${row ? got : "no row"}${skew}, want ${want.length} mm and ${want.vias} vias${want.through ? ` through ${want.through}` : ""}`,
  };
}

// netNamesOnCopper frames SEARCH's net with the find box, turns net names on with N, and zooms in about
// the middle of the view until a track of that net carries its name (agni issue 2029). The time from N
// to the first names drawn, which loads the board's features, is shown and not judged.
async function netNamesOnCopper(page: Page, step = "net names on the copper"): Promise<Row> {
  const s = SEARCH[chosen];
  const found = await findOnce(page, s.netQuery, () => [s.net]);
  await page.keyboard.press("Escape");
  await page.evaluate(() => (document.activeElement as HTMLElement | null)?.blur());
  const t0 = Date.now();
  await page.keyboard.press("n");
  await page.waitForFunction(() => document.querySelector<HTMLElement>(".canvas-wrap .net-labels")?.dataset.netLabelsMs !== undefined, null, { timeout: 60_000 });
  const loadMs = Date.now() - t0;
  const box = (await page.locator(".canvas-wrap").boundingBox())!;
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  const named = () =>
    page.evaluate((net) => [...document.querySelectorAll<SVGTextElement>(".canvas-wrap .net-labels text")].filter((t) => t.dataset.net === net && t.dataset.kind === "track").length, s.net);
  let wheels = 0;
  let tracks = await named();
  while (tracks === 0 && wheels < 12) {
    await page.mouse.wheel(0, -240);
    await page.waitForTimeout(300);
    wheels++;
    tracks = await named();
  }
  const drawn = await page.locator(".canvas-wrap .net-labels").getAttribute("data-net-labels");
  const placeMs = await page.locator(".canvas-wrap .net-labels").getAttribute("data-net-labels-ms");
  await page.keyboard.press("n");
  const ok = found.ok && tracks > 0;
  return {
    step,
    design: chosen,
    status: ok ? "ok" : "fail",
    ms: loadMs,
    detail: ok
      ? `${tracks} ${s.net} track names among ${drawn} after ${wheels} zoom steps; names in ${loadMs} ms, placed in ${placeMs} ms, not judged`
      : `${found.ok ? "" : "the find box did not frame the net; "}no ${s.net} track carried its name after ${wheels} zoom steps, ${drawn} names drawn`,
  };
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
          rows.push(await measureTrace(a.page));
          rows.push(await measureLengths(a.page));
          rows.push(await netNamesOnCopper(a.page));
        }
        const c = await freshPage(browser);
        contexts.push(c.context);
        seen.get("wasm, cold")!.push(await timedOpen(c.page, "wasm, cold", () => c.page.goto(`${url}&engine=wasm`, { waitUntil: "commit" })));
        seen.get("wasm, reload")!.push(await timedOpen(c.page, "wasm, reload", () => c.page.reload({ waitUntil: "commit" })));
        // The same finds and the same reading in the browser engine, whose worker answers the
        // inventory and GetBoardFeatures itself (agni issue 2027).
        if (i === 0) {
          await c.page.waitForFunction(() => document.querySelector(".find-box") !== null, null, { timeout: 30_000 });
          rows.push(findRow("find a part (wasm)", await findOnce(c.page, s.part, () => [s.part])));
          rows.push(findRow("find a net (wasm)", await findOnce(c.page, s.netQuery, () => [s.net])));
          rows.push(findRow("find a pattern (wasm)", await findOnce(c.page, s.pattern, (shown) => shown, s.patternAtLeast)));
          rows.push(await measureTrace(c.page, "measure a trace's width (wasm)"));
          rows.push(await measureLengths(c.page, "measure a net's length and vias (wasm)"));
          rows.push(await netNamesOnCopper(c.page, "net names on the copper (wasm)"));
        }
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
    const all = [...openRows, ...rows];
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
    expect(rows).toHaveLength(12);
    expect(couldNotRun(all)).toBe("");
    expect(exitCode(all)).toBe(0);
  },
  1_800_000,
);
