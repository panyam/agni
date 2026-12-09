// A board's layers and keys come by their content keys over GETs the server marks immutable (agni
// issues 2044 and 2048), so a reload reads them from the browser's cache. jsdom has no HTTP cache, so
// only a browser shows the second open sending nothing for them. The design is the gate's cut of Jetson in WebGL.

import { afterAll, beforeAll, describe, expect, inject, it } from "vitest";
import type { Browser, Page } from "playwright-core";
import { fromBinary } from "@bufbuild/protobuf";
import { GetBoardLayersRequestSchema } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { launch, withPage } from "./browser.js";

const base = (): string => inject("baseUrl");

let browser: Browser;
beforeAll(async () => {
  browser = await launch();
}, 120_000);
afterAll(async () => {
  await browser?.close();
});

// layerFetches lists the page's GetBoardLayers and GetBoardKeys requests with the bytes each took off
// the network, 0 for one the browser answered from its cache, and the layers each GetBoardLayers GET
// named. It waits for the network to go quiet, since the back's copper comes after the first frame
// (agni issue 2185).
async function layerFetches(page: Page): Promise<{ method: string; transferred: number; layers?: string[] }[]> {
  await page.waitForFunction(() => performance.getEntriesByName("agni:sheet-drawn").length > 0, null, { timeout: 60_000 });
  await page.waitForLoadState("networkidle", { timeout: 60_000 });
  const got = await page.evaluate(() =>
    performance
      .getEntriesByType("resource")
      .filter((e) => e.name.includes("/GetBoardLayers") || e.name.includes("/GetBoardKeys"))
      .map((e) => ({ url: e.name, transferred: (e as PerformanceResourceTiming).transferSize })),
  );
  return got.map(({ url, transferred }) => {
    const u = new URL(url);
    const message = u.searchParams.get("message");
    const layers =
      message && u.pathname.endsWith("/GetBoardLayers")
        ? fromBinary(GetBoardLayersRequestSchema, new Uint8Array(Buffer.from(message, u.searchParams.get("base64") === "1" ? "base64url" : "utf8"))).layers
        : undefined;
    return { method: message ? "GET" : "POST", transferred, layers };
  });
}

describe("a board's layers", () => {
  it("come over a cacheable GET, and a reload reads them from the browser's cache", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base()}/mounts/probe/boards/jetson-cut/view?mode=webgl&sheet=board&parts=0`, { waitUntil: "commit" });
      const first = await layerFetches(page);
      expect(first.length, "the first open asked for no layers").toBeGreaterThan(0);
      expect(first.every((f) => f.method === "GET")).toBe(true);
      expect(first.some((f) => f.transferred > 0), "the first open fetched its layers").toBe(true);
      // The board opens with the front, and the back's outer copper comes after the first frame.
      expect(first.filter((f) => f.layers).map((f) => f.layers)).toEqual([expect.not.arrayContaining(["B.Cu"]), ["B.Cu"]]);
      await page.reload({ waitUntil: "commit" });
      const again = await layerFetches(page);
      expect(again.length).toBe(first.length);
      expect(again.map((f) => f.transferred)).toEqual(again.map(() => 0));
    });
  }, 120_000);
});
