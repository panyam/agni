// A board open over a slow link spends most of its time downloading layers, and the loader says so
// with a byte count that grows (agni issue 2158). The spec throttles the page's network the way
// DevTools does and records every label the page loader shows. jsdom has no network to throttle, so
// only a browser shows the count growing as the bytes arrive. The design is the gate's cut of Jetson.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser } from "playwright-core";
import { launch, withPage } from "./browser.js";

const base = (): string => inject("baseUrl");

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

// recordLabels keeps each text the page loader's label takes, in order, on window.__labels.
function recordLabels(): void {
  const seen: string[] = [];
  (window as unknown as { __labels: string[] }).__labels = seen;
  const note = () => {
    const t = document.querySelector("#render-busy .render-busy-label")?.textContent ?? "";
    if (t && seen[seen.length - 1] !== t) seen.push(t);
  };
  new MutationObserver(note).observe(document, { subtree: true, childList: true, characterData: true });
}

// THROTTLE is a slow link, about 4 Mbit/s with 40 ms of latency. The cut's layers then take a second
// or more to arrive, long enough for several counts.
const THROTTLE = { offline: false, latency: 40, downloadThroughput: 500_000, uploadThroughput: 500_000 };

describe("a board open over a slow link", () => {
  it("names each phase on the loader, counts the download's bytes as they arrive, and logs each phase's time", async () => {
    await withPage(browser, async (page) => {
      const lines: string[] = [];
      page.on("console", (m) => lines.push(m.text()));
      await page.addInitScript(recordLabels);
      const cdp = await page.context().newCDPSession(page);
      await cdp.send("Network.enable");
      await cdp.send("Network.emulateNetworkConditions", THROTTLE);
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=webgl&sheet=board`, { waitUntil: "commit" });
      await page.waitForFunction(() => performance.getEntriesByName("agni:sheet-drawn").length > 0, null, { timeout: 80_000 });
      const labels = await page.evaluate(() => (window as unknown as { __labels: string[] }).__labels);
      const phases = labels.filter((l) => !l.startsWith("downloading board…"));
      expect(phases, labels.join(" | ")).toEqual(expect.arrayContaining(["reading design…", "preparing board…", "decoding…", "drawing…"]));
      // The count grows: two or more distinct counts, each against the same total, none going back.
      const counts = labels.map((l) => /^downloading board… ([\d.]+) of ([\d.]+) MB$/.exec(l)).filter((m) => m !== null);
      expect(counts.length, labels.join(" | ")).toBeGreaterThanOrEqual(3);
      expect(new Set(counts.map((m) => m[2])).size).toBe(1);
      const got = counts.map((m) => Number(m[1]));
      expect(got).toEqual([...got].sort((a, b) => a - b));
      expect(got[got.length - 1]).toBeGreaterThan(got[0]);
      // The phases come in order, the download between preparing and decoding.
      const at = (l: string) => labels.indexOf(l);
      const firstCount = labels.findIndex((l) => l.startsWith("downloading board…"));
      expect(at("reading design…")).toBeLessThan(at("preparing board…"));
      expect(at("preparing board…")).toBeLessThan(firstCount);
      expect(firstCount).toBeLessThan(at("decoding…"));
      expect(at("decoding…")).toBeLessThan(at("drawing…"));
      const drew = lines.filter((l) => l.startsWith("agni drew board"));
      expect(drew, lines.join("\n")).toHaveLength(1);
      expect(drew[0]).toMatch(/: reading design \d+, preparing board \d+, downloading board \d+ \([\d.]+ MB\), decoding \d+, drawing \d+ ms$/);
    });
  }, 120_000);
});
