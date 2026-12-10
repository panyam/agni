// Measures a board's open with the server's board parts off and on, in one build (agni issue 2237).
// Each run starts a fresh server over the pour board, once as `agni serve --parts=false` and
// once as `agni serve`, alternating, so the two paths share the build, the machine and its load. A page
// opens the board in WebGL, then shows every layer, then reloads. The spec reads, per open:
//
// - the first draw's time, and the board requests and bytes before it,
// - the page's JS heap after the first draw and after every layer, through the DevTools protocol,
// - on the reload, how many board requests the browser's cache answered,
// - the server's peak and live heap, its design cache's held bytes and what its part store holds in
//   memory, from its --diagnostics lines, and the CPU time it used across them.
//
// It prints the median of each over RUNS runs per mode. The gate runs it once on a small pour board,
// where it checks that both modes draw and ask for the same layers, and that parts on hold less. `make measure-board-parts`
// runs it on the full pour board and writes board-parts-ab.json and .md to EXERCISE_OUT.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page, Request, Response } from "playwright-core";
import { fromBinary } from "@bufbuild/protobuf";
import { GetBoardLayersRequestSchema, GetPartsResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { launch, viewportFor } from "./browser.js";
import { timed } from "./boardopen.js";
import { freePort, start } from "./childserver.js";

const repoRoot = fileURLToPath(new URL("../..", import.meta.url));
const RUNS = Math.max(1, Number(process.env.RUNS ?? "1"));
// off answers from the packed board, on from the parts on disk through the board rpcs, and parts has
// the page fetch the parts itself (?parts=1).
const MODES = ["off", "on", "parts"] as const;
type Mode = (typeof MODES)[number];

// BOARD_RPCS are the requests that carry a board's geometry, keys or features, and the part fetch.
const BOARD_RPCS = ["/GetBoardCatalog", "/GetBoardLayers", "/GetBoardKeys", "/GetBoardFeatures", "/GetParts"];
const isBoard = (url: string): boolean => {
  const path = new URL(url).pathname;
  return path.startsWith("/parts/") || BOARD_RPCS.some((r) => path.endsWith(r));
};

const mb = (n: number) => `${(n / (1 << 20)).toFixed(1)} MB`;

function pourBoardDir(): string {
  if (process.env.POURBOARD_DIR) return process.env.POURBOARD_DIR;
  const dir = mkdtempSync(join(tmpdir(), "agni-parts-pourboard-"));
  execFileSync("go", ["run", "./tools/pourboard", "-cols", "12", "-rows", "10", "-meander", "4", "-parts", "-o", join(dir, "pourboard.xml")], { cwd: repoRoot, stdio: "inherit" });
  return dir;
}

// Sample is one open of the board in one mode.
interface Sample {
  firstDrawMs: number;
  requestsBeforeDraw: number;
  bytesBeforeDraw: number;
  layersBeforeDraw: string[];
  heapAfterDraw: number;
  heapAfterEveryLayer: number;
  bytesEveryLayer: number;
  reloadRequests: number;
  reloadFromCache: number;
  serverPeak: number;
  serverLive: number;
  cacheHeld: number;
  partsHeld: number;
  serverCpuMs: number;
}

// BoardWatch counts the board's requests and their bytes on the wire, and the layers GetBoardLayers
// asked for, from when it starts. A page that fetches parts asks for a layer's geometry part, which
// the watch names by the GetParts answer that listed it.
interface BoardWatch {
  requests: { at: number; bytes: number }[];
  layers: { at: number; layer: string }[];
  // parts are the part fetches, by hash, which layersBefore names once the catalogs are read.
  parts: { at: number; hash: string }[];
  // catalogs are the GetParts answers being read.
  catalogs: Promise<void>[];
  stop(): void;
}

// layersBefore is the layers a watch asked for up to at: those GetBoardLayers named, and those whose
// geometry part the page fetched.
async function layersBefore(w: BoardWatch, at: number): Promise<string[]> {
  await Promise.all(w.catalogs);
  const named = w.layers.filter((l) => l.at <= at).map((l) => l.layer);
  const fetched = w.parts.filter((p) => p.at <= at).flatMap((p) => geometryLayers.get(p.hash) ?? []);
  return [...new Set([...named, ...fetched])].sort();
}

// geometryLayers maps each geometry part's hash to its layer, from every GetParts answer a page
// got.
const geometryLayers = new Map<string, string>();

function watchBoard(page: Page): BoardWatch {
  const w: BoardWatch = { requests: [], layers: [], parts: [], catalogs: [], stop: () => {} };
  const onRequest = (req: Request) => {
    const url = new URL(req.url());
    if (url.pathname.startsWith("/parts/")) {
      w.parts.push({ at: Date.now(), hash: decodeURIComponent(url.pathname.slice("/parts/".length)) });
      return;
    }
    if (!url.pathname.endsWith("/GetBoardLayers")) return;
    const message = url.searchParams.get("message");
    const bytes = message ? new Uint8Array(Buffer.from(message, url.searchParams.get("base64") === "1" ? "base64url" : "utf8")) : req.postDataBuffer();
    if (!bytes) return;
    const at = Date.now();
    for (const layer of fromBinary(GetBoardLayersRequestSchema, new Uint8Array(bytes)).layers) w.layers.push({ at, layer });
  };
  const onFinished = (req: Request) => {
    if (!isBoard(req.url())) return;
    const at = Date.now();
    void req
      .sizes()
      .then((z) => w.requests.push({ at, bytes: z.responseBodySize }))
      .catch(() => {});
  };
  const onResponse = (res: Response) => {
    if (!new URL(res.url()).pathname.endsWith("/GetParts") || !res.ok()) return;
    w.catalogs.push(
      res
        .body()
        .then((b) => {
          const cat = fromBinary(GetPartsResponseSchema, new Uint8Array(b)).catalog;
          for (const lp of cat.case === "board" ? cat.value.layers : []) if (lp.geometry) geometryLayers.set(lp.geometry.hash, lp.layer);
        })
        .catch(() => {}),
    );
  };
  page.on("request", onRequest);
  page.on("requestfinished", onFinished);
  page.on("response", onResponse);
  w.stop = () => {
    page.off("request", onRequest);
    page.off("requestfinished", onFinished);
    page.off("response", onResponse);
  };
  return w;
}

// jsHeap is the page's used JS heap after a collection, through the DevTools protocol.
async function jsHeap(page: Page): Promise<number> {
  const cdp = await page.context().newCDPSession(page);
  try {
    await cdp.send("HeapProfiler.collectGarbage");
    await cdp.send("Performance.enable");
    const { metrics } = await cdp.send("Performance.getMetrics");
    return metrics.find((m) => m.name === "JSHeapUsedSize")?.value ?? 0;
  } finally {
    await cdp.detach().catch(() => {});
  }
}

// serverMemory is the most a server held through its run, from its --diagnostics interval lines, and
// what its design cache held at the end, once the board was open. It also sums the CPU time the
// interval lines count, from the server's start to its stop.
function serverMemory(diag: string): Pick<Sample, "serverPeak" | "serverLive" | "cacheHeld" | "partsHeld" | "serverCpuMs"> {
  const m = { serverPeak: 0, serverLive: 0, cacheHeld: 0, partsHeld: 0, serverCpuMs: 0 };
  if (!existsSync(diag)) return m;
  for (const line of readFileSync(diag, "utf8").split("\n")) {
    if (!line.trim()) continue;
    const v = JSON.parse(line) as { kind?: string; peak_bytes?: number; live_bytes?: number; cache_held_bytes?: number; parts_held_bytes?: number; cpu_ns?: number };
    if (v.kind !== "interval") continue;
    m.serverPeak = Math.max(m.serverPeak, v.peak_bytes ?? 0);
    m.serverLive = Math.max(m.serverLive, v.live_bytes ?? 0);
    m.cacheHeld = v.cache_held_bytes ?? 0;
    m.partsHeld = Math.max(m.partsHeld, v.parts_held_bytes ?? 0);
    m.serverCpuMs += (v.cpu_ns ?? 0) / 1e6;
  }
  return m;
}

// openOnce serves the pour board in one mode on a fresh server and measures one viewer's open.
async function openOnce(browser: Browser, dir: string, mode: Mode): Promise<Sample> {
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const diag = join(mkdtempSync(join(tmpdir(), "agni-parts-diag-")), "diag.jsonl");
  const server = await start({
    what: `agni serve (board parts ${mode})`,
    command: inject("agniBin"),
    args: ["serve", "--addr", `:${port}`, "--mount", `pb=${dir}`, "--web-dir", "web", "--diagnostics", diag, "--diagnostics-interval", "1s", `--parts=${mode !== "off"}`],
    cwd: repoRoot,
    base,
    health: base,
  });
  const context = await browser.newContext({ viewport: viewportFor({ width: 1400, height: 1000 }) });
  try {
    const page = await context.newPage();
    const url = `${base}/mounts/pb/pourboard.xml/view?mode=webgl&sheet=board${mode === "parts" ? "" : "&parts=0"}`;

    const first = watchBoard(page);
    const t0 = Date.now();
    const open = await timed(page, () => page.goto(url, { waitUntil: "commit" }));
    const drawnAt = t0 + open.ms;
    first.stop();
    const before = first.requests.filter((r) => r.at <= drawnAt);
    const heapAfterDraw = await jsHeap(page);

    // Every layer, as a reader who shows them all would fetch them.
    const every = watchBoard(page);
    await timed(page, () => page.goto(`${url}&layers=all`, { waitUntil: "commit" }));
    every.stop();
    const heapAfterEveryLayer = await jsHeap(page);

    // A reload of the same page, which the browser's cache should answer.
    await timed(page, () => page.reload({ waitUntil: "commit" }));
    const reload = await page.evaluate(
      (rpcs) =>
        performance
          .getEntriesByType("resource")
          .map((e) => e as PerformanceResourceTiming)
          .filter((e) => {
            const path = new URL(e.name).pathname;
            return path.startsWith("/parts/") || rpcs.some((r) => path.endsWith(r));
          })
          .map((e) => e.transferSize),
      BOARD_RPCS,
    );

    // Let the server write an interval line after the last request, so its peak covers the reload.
    await new Promise((r) => setTimeout(r, 1500));
    return {
      firstDrawMs: open.ms,
      requestsBeforeDraw: before.length,
      bytesBeforeDraw: before.reduce((n, r) => n + r.bytes, 0),
      layersBeforeDraw: await layersBefore(first, drawnAt),
      heapAfterDraw,
      heapAfterEveryLayer,
      bytesEveryLayer: every.requests.reduce((n, r) => n + r.bytes, 0),
      reloadRequests: reload.length,
      reloadFromCache: reload.filter((t) => t === 0).length,
      ...serverMemory(diag),
    };
  } finally {
    await context.close().catch(() => {});
    server.assertAlive();
    await server.stop();
  }
}

const median = (xs: number[]): number => {
  const s = [...xs].sort((a, b) => a - b);
  return s.length === 0 ? 0 : s[s.length >> 1];
};

// ROWS are the report's rows: a label, how to read a sample, and how to print the median.
const ROWS: { label: string; of: (s: Sample) => number; show: (n: number) => string }[] = [
  { label: "first draw", of: (s) => s.firstDrawMs, show: (n) => `${Math.round(n)} ms` },
  { label: "board requests before the draw", of: (s) => s.requestsBeforeDraw, show: String },
  { label: "board bytes before the draw", of: (s) => s.bytesBeforeDraw, show: mb },
  { label: "page JS heap after the draw", of: (s) => s.heapAfterDraw, show: mb },
  { label: "board bytes for every layer", of: (s) => s.bytesEveryLayer, show: mb },
  { label: "page JS heap with every layer", of: (s) => s.heapAfterEveryLayer, show: mb },
  { label: "board requests on a reload", of: (s) => s.reloadRequests, show: String },
  { label: "of those, from the browser's cache", of: (s) => s.reloadFromCache, show: String },
  { label: "server peak", of: (s) => s.serverPeak, show: mb },
  { label: "server live", of: (s) => s.serverLive, show: mb },
  { label: "server CPU", of: (s) => s.serverCpuMs, show: (n) => `${(n / 1000).toFixed(2)} s` },
  { label: "design cache held at the end", of: (s) => s.cacheHeld, show: mb },
  { label: "part store held", of: (s) => s.partsHeld, show: mb },
];

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 180_000);
afterAll(async () => {
  await browser?.close();
});

describe("a board's open with board parts off and on", () => {
  it("draws the same layers either way, and reports what each costs", async () => {
    const dir = pourBoardDir();
    const samples: Record<Mode, Sample[]> = { off: [], on: [], parts: [] };
    for (let run = 0; run < RUNS; run++) {
      // Alternating the order spreads any drift in the machine's load across both modes.
      const order = run % 2 === 0 ? MODES : ([...MODES].reverse() as Mode[]);
      for (const mode of order) samples[mode].push(await openOnce(browser, dir, mode));
    }

    const lines = ROWS.map((r) => `| ${r.label} | ${MODES.map((m) => r.show(median(samples[m].map(r.of)))).join(" | ")} |`);
    const report = `## Board parts off and on (agni issue 2237)\n\nMedians over ${RUNS} run${RUNS === 1 ? "" : "s"} per mode. off answers from the packed board, on from the parts through the board rpcs, and parts has the page fetch the parts, which it does by default (?parts=0 asks for the rpcs, agni issue 2320).\n\n| measure | off | on | parts |\n|---|---|---|---|\n${lines.join("\n")}\n`;
    console.log(`\n${report}`);
    const out = process.env.EXERCISE_OUT;
    if (out) {
      mkdirSync(out, { recursive: true });
      writeFileSync(join(out, "board-parts-ab.md"), report);
      writeFileSync(join(out, "board-parts-ab.json"), `${JSON.stringify(samples, null, 2)}\n`);
    }

    for (const mode of MODES) {
      for (const s of samples[mode]) {
        expect(s.requestsBeforeDraw, `${mode}: board requests before the first draw`).toBeGreaterThan(0);
        expect(s.serverPeak, `${mode}: the server wrote no --diagnostics interval line`).toBeGreaterThan(0);
        expect(s.serverCpuMs, `${mode}: the server's interval lines counted no CPU`).toBeGreaterThan(0);
      }
    }
    // The paths answer the same bytes, so the viewer asks for the same layers before its draw.
    expect(samples.on.map((s) => s.layersBeforeDraw)).toEqual(samples.off.map((s) => s.layersBeforeDraw));
    expect(samples.parts.map((s) => s.layersBeforeDraw)).toEqual(samples.off.map((s) => s.layersBeforeDraw));
    expect(samples.off[0].layersBeforeDraw.length).toBeGreaterThan(0);
    // With parts on, the parts sit on disk and the server drops the packed board, so once the board
    // is open its design cache holds less than with them off, in every run. No mode holds parts in
    // memory.
    for (const mode of ["on", "parts"] as const) {
      expect(Math.max(...samples[mode].map((s) => s.cacheHeld)), `${mode}: design cache held at the end`).toBeLessThan(Math.min(...samples.off.map((s) => s.cacheHeld)));
    }
    expect(Math.max(...MODES.flatMap((m) => samples[m].map((s) => s.partsHeld)))).toBe(0);
  }, 900_000);
});
