// The slow-link exercise of the board-open mission (agni issue 2159, mission #1499). It opens a
// synthetic ten-layer board with six full inner planes over a link throttled to 10 Mbit/s, on the
// server engine, twice:
//
//   cold server     a fresh `agni serve` and a fresh browser, the first open anyone makes
//   new browser     a second fresh browser on the same server, as a teammate's first visit is
//
// Each open records when the board first draws, when its last GetBoardLayers answer arrives, and the
// bytes those answers took on the wire. It passes when the board draws before its last layer answer
// arrives, so the draw waits on no inner layer, and when the second open takes fewer bytes than the
// first, from the brotli copies the server made after the first open. Both times run from the
// navigation, so they include the viewer's own scripts loading over the same link.
//
// `make exercise-board-slowlink` generates the board with tools/pourboard and runs this. POURBOARD_DIR
// names the folder holding pourboard.xml. With none, as in the gate's browser suite, the spec
// generates a small board of its own, as board-open.spec.ts walks the Jetson cut there.

import { afterAll, beforeAll, expect, inject, it } from "vitest";
import type { Browser, CDPSession, Page } from "playwright-core";
import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { launch } from "./browser.js";
import { freshPage, timed } from "./boardopen.js";
import { freePort, start, type Server } from "./childserver.js";
import { exitCode, table, type Row } from "./exercise-report.js";

const repoRoot = fileURLToPath(new URL("../..", import.meta.url));
const MBIT = 10;

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 180_000);
afterAll(async () => {
  await browser?.close();
});

// smallBoard writes a twelve by ten via version of the board into a folder of its own, and names the
// folder.
function smallBoard(): string {
  const dir = mkdtempSync(join(tmpdir(), "agni-pourboard-"));
  execFileSync("go", ["run", "./tools/pourboard", "-cols", "12", "-rows", "10", "-o", join(dir, "pourboard.xml")], { cwd: repoRoot, stdio: "inherit" });
  return dir;
}

async function serve(dir: string): Promise<Server> {
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  return start({
    what: "agni serve (board-slowlink)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `:${port}`, "--mount", `pb=${dir}`, "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
}

interface Layers {
  // lastMs is when the last GetBoardLayers answer finished, after the navigation began.
  lastMs: number;
  bytes: number;
  encodings: string[];
  answers: number;
}

// watchLayers throttles page's network to MBIT Mbit/s and records each GetBoardLayers answer's bytes
// on the wire, its encoding, and when it finished.
async function watchLayers(page: Page): Promise<{ cdp: CDPSession; read: (t0: number) => Layers }> {
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("Network.enable");
  await cdp.send("Network.emulateNetworkConditions", {
    offline: false,
    latency: 20,
    downloadThroughput: (MBIT * 1e6) / 8,
    uploadThroughput: (MBIT * 1e6) / 8,
  });
  const layers = new Map<string, string>();
  const done: { at: number; bytes: number; encoding: string }[] = [];
  cdp.on("Network.responseReceived", (e) => {
    if (e.response.url.includes("/GetBoardLayers")) {
      const h = e.response.headers as Record<string, string>;
      layers.set(e.requestId, h["content-encoding"] ?? h["Content-Encoding"] ?? "identity");
    }
  });
  cdp.on("Network.loadingFinished", (e) => {
    const encoding = layers.get(e.requestId);
    if (encoding !== undefined) done.push({ at: Date.now(), bytes: e.encodedDataLength, encoding });
  });
  return {
    cdp,
    read: (t0) => ({
      lastMs: Math.max(0, ...done.map((d) => d.at - t0)),
      bytes: done.reduce((n, d) => n + d.bytes, 0),
      encodings: done.map((d) => d.encoding),
      answers: done.length,
    }),
  };
}

// openThrottled opens the board on a throttled fresh page and waits until its layer answers stop
// arriving, two of them at least, as the first draw and the inner layers take.
async function openThrottled(url: string): Promise<{ drawnMs: number; layers: Layers; lines: string[] }> {
  const { context, page } = await freshPage(browser);
  try {
    const watch = await watchLayers(page);
    const t0 = Date.now();
    const open = await timed(page, () => page.goto(url, { waitUntil: "commit" }));
    let layers = watch.read(t0);
    const deadline = Date.now() + 120_000;
    for (let quiet = 0; quiet < 3 && Date.now() < deadline; ) {
      await new Promise((r) => setTimeout(r, 500));
      const now = watch.read(t0);
      quiet = now.answers >= 2 && now.answers === layers.answers ? quiet + 1 : 0;
      layers = now;
    }
    return { drawnMs: open.ms, layers, lines: open.lines.filter((l) => l.startsWith("agni drew board")) };
  } finally {
    await context.close();
  }
}

it(
  `draws a ten-layer board with full inner planes before its planes arrive, over ${MBIT} Mbit/s`,
  async () => {
    const dir = process.env.POURBOARD_DIR ?? smallBoard();
    const server = await serve(dir);
    const seen: { step: string; got: Awaited<ReturnType<typeof openThrottled>> }[] = [];
    try {
      const url = `${server.base}/mounts/pb/pourboard.xml/view?mode=webgl&sheet=board&timing=1&parts=0`;
      seen.push({ step: "cold server", got: await openThrottled(url) });
      // The server compresses its brotli copies in the background, in well under a second here.
      await new Promise((r) => setTimeout(r, 2000));
      seen.push({ step: "new browser", got: await openThrottled(url) });
      server.assertAlive();
    } finally {
      await server.stop();
    }

    const cold = seen[0].got.layers.bytes;
    const rows: Row[] = seen.map(({ step, got }) => {
      const early = got.drawnMs < got.layers.lastMs;
      const smaller = step === "cold server" || got.layers.bytes < cold;
      return {
        step,
        design: "pourboard",
        status: early && smaller ? "ok" : "fail",
        ms: got.drawnMs,
        detail:
          `first draw at ${(got.drawnMs / 1000).toFixed(2)} s, last layers at ${(got.layers.lastMs / 1000).toFixed(2)} s; ` +
          `${got.layers.answers} layer answers, ${(got.layers.bytes / 1e6).toFixed(2)} MB on the wire as ${[...new Set(got.layers.encodings)].join(", ")}` +
          (early ? "" : "; the board drew only once every layer had arrived") +
          (smaller ? "" : `; no fewer bytes than the cold open's ${(cold / 1e6).toFixed(2)} MB`) +
          (got.lines.length ? `; ${got.lines[0]}` : ""),
      };
    });
    const report = `## Board open over ${MBIT} Mbit/s, a ten-layer board with full inner planes\n\n${table(rows)}\n`;
    console.log(`\n${report}`);
    const out = process.env.EXERCISE_OUT;
    if (out) {
      mkdirSync(out, { recursive: true });
      writeFileSync(join(out, "board-slowlink.md"), report);
    }
    // Each open saw its first-frame answer and its inner layers' answer.
    expect(seen.map((s) => s.got.layers.answers >= 2)).toEqual([true, true]);
    expect(exitCode(rows)).toBe(0);
  },
  600_000,
);
