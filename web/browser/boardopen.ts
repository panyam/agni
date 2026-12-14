// The board-open timing that make exercise-board-open and make exercise-board-analysis share (agni
// issues 1500 and 2034): an agni server of the exercise's own, a fresh browser context, and timed(),
// which runs a navigation and waits for the canvas's first WebGL draw of the board.

import { inject } from "vitest";
import type { Browser, BrowserContext, Page } from "playwright-core";
import { fileURLToPath } from "node:url";
import { loadavg } from "node:os";
import { LOAD_CAP } from "./exercise-report.js";
import { viewportFor } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = fileURLToPath(new URL("../..", import.meta.url));

export const DRAWN = "agni:sheet-drawn";

export const designs = {
  // The cross-probe walk's nineteen-part cut of Jetson, with its copper.
  cut: { mount: "probe", path: "boards/jetson-cut", about: "the nineteen-part cut of Jetson" },
  // Jetson itself. `make -C examples/jetson-project board` copies it in.
  jetson: { mount: "jetson", path: "boards/jetson", about: "Antmicro's Jetson AGX Thor baseboard" },
};
export type DesignName = keyof typeof designs;

// serve starts an agni server of its own, so the first open on it is cold.
export async function serve(answers?: string): Promise<Server> {
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  return start({
    what: "agni serve (board-open)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `:${port}`, "--mount", "jetson=examples/jetson-project", "--mount", "probe=examples/cross-probe-project", "--web-dir", "web", ...answersStore(answers)],
    cwd: repoRoot,
    base,
    health: base,
  });
}

// answersStore passes the server an --answers-store (agni issue 2045): ANSWERS_STORE when it is set,
// for every server the exercise starts, and otherwise the store the caller names. A server over a
// store an earlier one filled restores the design's parts rather than building them. With neither,
// the server keeps its answers in a temp folder of its own.
function answersStore(answers?: string): string[] {
  const store = process.env.ANSWERS_STORE ?? answers;
  return store ? ["--answers-store", store] : [];
}

export interface Open {
  ms: number;
  lines: string[];
  // rawBytes is what the design's files cost over the network before the draw. A file the browser
  // revalidated arrives as a 304 with no body (agni issue 1502).
  rawBytes: number;
  // drawnMs is the draw on the drawing page's own clock, for its startup timeline (agni issue 1524).
  drawnMs: number;
  // loads are the one-minute load averages before and after the open, for judgeTimed (agni issue 2053).
  loads: number[];
}

// waitIdle waits, under WAIT_IDLE=1, until the one-minute load average falls to cap, for at most
// thirty minutes, so a judged step runs on a quiet machine (agni issue 2053). It returns at once
// without WAIT_IDLE, and after the thirty minutes judgeTimed leaves a loaded step unjudged.
export async function waitIdle(cap: number = LOAD_CAP): Promise<void> {
  if (process.env.WAIT_IDLE !== "1") return;
  const deadline = Date.now() + 30 * 60_000;
  while (loadavg()[0] > cap && Date.now() < deadline) await new Promise((r) => setTimeout(r, 15_000));
}

// timed runs a navigation and waits for the canvas's first WebGL draw in the document it lands on.
// It reads the mark's time on the wall clock, so a redirect through /load counts.
// Only the lines of work that started before the draw are kept, since the panels' requests that follow
// it never held the board up. A line is logged when its request answers, so its start on the wall
// clock is its arrival less its page.wallMs. The page's own clock restarts at the /load redirect, so
// it can't place a line.
export async function timed(page: Page, navigate: () => Promise<unknown>): Promise<Open> {
  const got: { at: number; text: string }[] = [];
  const onConsole = (m: { text(): string }) => {
    const text = m.text();
    if (text.startsWith("agni ")) got.push({ at: Date.now(), text });
  };
  const before = (drawn: number): string[] =>
    got
      .filter((l) => {
        const m = /^agni timing \w+: (.*)$/s.exec(l.text);
        if (!m) return l.at <= drawn;
        try {
          return l.at - Number(JSON.parse(m[1])?.page?.wallMs ?? 0) <= drawn;
        } catch {
          return false;
        }
      })
      .map((l) => l.text);
  page.on("console", onConsole);
  let rawBytes = 0;
  const onFinished = (req: { url(): string; sizes(): Promise<{ responseBodySize: number }> }) => {
    if (!new URL(req.url()).pathname.includes("/raw/")) return;
    void req
      .sizes()
      .then((z) => (rawBytes += z.responseBodySize))
      .catch(() => {});
  };
  page.on("requestfinished", onFinished);
  await waitIdle();
  const loadBefore = loadavg()[0];
  const t0 = Date.now();
  await navigate();
  const deadline = t0 + 300_000;
  try {
    for (;;) {
      if (Date.now() > deadline) throw new Error(`the board did not draw within ${(deadline - t0) / 1000} s at ${page.url()}`);
      // A redirect destroys the document under an evaluate, which then throws. The loop asks again.
      const at = await page
        .evaluate((name) => {
          const m = performance.getEntriesByName(name).find((e) => {
            const d = (e as PerformanceMark).detail as { mode?: string; view?: string } | null;
            return d?.mode === "webgl" && (d.view ?? "canvas") === "canvas";
          });
          return m ? { wall: performance.timeOrigin + m.startTime, page: m.startTime } : null;
        }, DRAWN)
        .catch(() => null);
      if (at !== null) {
        // A request that started before the draw may answer after it. Give those a moment to log.
        await new Promise((r) => setTimeout(r, 1000));
        return { ms: at.wall - t0, lines: before(at.wall), rawBytes, drawnMs: at.page, loads: [loadBefore, loadavg()[0]] };
      }
      await new Promise((r) => setTimeout(r, 25));
    }
  } finally {
    page.off("console", onConsole);
    page.off("requestfinished", onFinished);
  }
}

export async function freshPage(browser: Browser): Promise<{ context: BrowserContext; page: Page }> {
  const context = await browser.newContext({ viewport: viewportFor({ width: 1400, height: 1000 }) });
  return { context, page: await context.newPage() };
}

