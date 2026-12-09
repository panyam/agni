// A reopened board reads the parts it fetched before from the page's part cache, after the server
// restarts (agni issue 2278). A restarted server with no --diagnostics-key-file signs tokens with a new
// key, so every part URL changes and the browser's HTTP cache misses. The spec serves the Jetson cut
// from a server of its own, opens it with ?parts=1, restarts the server on the same port so the page
// keeps its origin and its Cache Storage, and opens the board again.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { fileURLToPath } from "node:url";
import { launch } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";
import { BOARD_ON_CANVAS } from "./picks.js";

const repoRoot = fileURLToPath(new URL("../..", import.meta.url));

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

async function serve(port: number): Promise<Server> {
  const base = `http://127.0.0.1:${port}`;
  return start({
    what: "agni serve (part cache)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `127.0.0.1:${port}`, "--mount", "probe=examples/cross-probe-project", "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
}

// openBoard opens the cut's board from its parts and waits for it to draw. It answers the parts the
// page fetched from the network and how many GetParts it sent.
async function openBoard(page: Page, base: string): Promise<{ parts: string[]; getParts: number }> {
  const parts: string[] = [];
  let getParts = 0;
  page.on("request", (r) => {
    const p = new URL(r.url()).pathname;
    if (p.startsWith("/parts/")) parts.push(p.slice("/parts/".length));
    if (p.endsWith("/GetParts")) getParts++;
  });
  await page.goto(`${base}/mounts/probe/boards/jetson-cut/jetson-cut.kicad_pcb/view?mode=webgl&sheet=board&parts=1`, { waitUntil: "commit" });
  await page.waitForSelector(BOARD_ON_CANVAS, { timeout: 60_000 });
  await page.waitForLoadState("networkidle", { timeout: 30_000 });
  return { parts, getParts };
}

describe("the part cache", () => {
  it("draws a reopened board with no part fetched again, after the server restarts", async () => {
    const port = await freePort();
    const base = `http://127.0.0.1:${port}`;
    let server = await serve(port);
    const context = await browser.newContext();
    try {
      const first = await openBoard(await context.newPage(), base);
      expect(first.parts.length, "the first open fetched no part, so the board did not read parts").toBeGreaterThan(0);
      // The page writes each part to the cache after it draws, so wait for every one, and the index.
      const page = context.pages()[0];
      const want = new Set(first.parts).size + 1;
      const held = () => page.evaluate(async () => (await (await caches.open("agni-parts-v1")).keys()).length);
      for (const until = Date.now() + 30_000; (await held()) < want && Date.now() < until; ) await page.waitForTimeout(200);
      expect(await held(), "the page's part cache holds every part it fetched, and its index").toBe(want);

      await server.stop();
      server = await serve(port);
      const again = await openBoard(await context.newPage(), base);
      expect(again.getParts, "the second open sent no GetParts, so it did not read the board from parts").toBeGreaterThan(0);
      expect(again.parts.filter((h) => first.parts.includes(h)), `refetched after the restart, of ${first.parts.length} fetched first`).toEqual([]);
    } finally {
      await context.close();
      await server.stop();
    }
  }, 240_000);
});
