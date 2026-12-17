// @vitest-environment jsdom
import { bodyText, reply } from "./testconnect.js";
import { describe, it, expect, beforeAll, vi } from "vitest";
import { readFileSync } from "node:fs";
import { join } from "node:path";

// The viewer reads a design this browser has not read itself, on the engine it then keeps, rather
// than sending the page to /load and starting the engine again there (agni issue 2080). This boots
// the real main.ts on the real ViewerPage template, on the server engine, at an address with no
// record of a read.

const servedFields: Record<string, string> = {
  // A server of the default role offers Files (agni issue 2621). This entry goes before .Base, which
  // it holds.
  '{{ if .Files }} / <a class="ld-home" href="{{ .Base }}mounts/">Files</a>{{ end }}': ' / <a class="ld-home" href="/mounts/">Files</a>',
  "{{ .Engine }}": "server",
  "{{ .WasmMaxBytes }}": "134217728",
  "{{ .Base }}": "/",
  "{{ .Host }}": "",
  "{{ .Build }}": "v-test",
  "{{ .EmbedOrigins }}": "",
  "{{ .ViewerRooms }}": "",
  "{{ .BoardLayers }}": "",
  "{{ .Person }}": "",
  "{{ .Groups }}": "",
  "{{ .DesignKey }}": "",
  "{{ .DatasheetsURL }}": "",
  '{{ if .BrandLogo }}<img class="brand-logo" src="{{ .BrandLogo }}" alt="" />{{ end }}': "",
  "{{ .BrandName }}": "Agni",
};

function pageBody(): string {
  const src = readFileSync(join(process.cwd(), "templates/ViewerPage.html"), "utf8");
  const m = /\{\{ define "Body" \}\}([\s\S]*?)\n\{\{ end \}\}/.exec(src);
  if (!m) throw new Error("ViewerPage.html has no Body block");
  let body = m[1];
  for (const [field, value] of Object.entries(servedFields)) body = body.split(field).join(value);
  const left = /\{\{[^}]*\}\}/.exec(body);
  if (left) throw new Error(`ViewerPage.html's Body has a field this test does not fill: ${left[0]}`);
  return body;
}

class ResizeObserverStub {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
}

const REPLIES: Record<string, unknown> = {
  ListMounts: { mounts: [{ name: "m" }] },
  ListDesignFiles: { mount: "m", files: [{ path: "d/b.edn", sha256: "sha256:1" }], totalSize: "10" },
  Ingest: { name: "snapshots/abc", tiers: { boardRead: true, boardPersisted: false } },
  GetSummary: { layout: "grid", sheets: [{ id: "s1", name: "Top" }], availableLayouts: ["grid"], nativeAvailable: false },
  GetSheet: { content: { case: "svg", value: "<svg/>" } },
  ListRules: { rules: [] },
};

const called: { method: string; body: string }[] = [];

beforeAll(async () => {
  (globalThis as unknown as { ResizeObserver: unknown }).ResizeObserver = ResizeObserverStub;
  HTMLCanvasElement.prototype.getContext = (() => null) as unknown as HTMLCanvasElement["getContext"];
  vi.spyOn(console, "error").mockImplementation(() => {});
  vi.spyOn(console, "info").mockImplementation(() => {});
  (globalThis as unknown as { fetch: unknown }).fetch = async (input: unknown, init?: RequestInit) => {
    const req = input instanceof Request ? input : new Request(String(input), init);
    const method = req.url.split("/").pop() ?? "";
    called.push({ method, body: await bodyText(req) });
    return reply(req, REPLIES[method]);
  };
  window.localStorage.clear();
  window.history.replaceState(null, "", "/mounts/m/d/b.edn/view?verdict=v");
  document.body.innerHTML = pageBody();
  await import("./main.js");
});

describe("a viewer address this browser has not read", () => {
  it("reads the design in the page, records the read, and opens the viewer without leaving", async () => {
    // ListRules is the viewer's own request, sent once the design is open.
    await vi.waitFor(() => expect(called.map((c) => c.method)).toContain("ListRules"), 5000);
    expect(called.some((c) => c.method === "Ingest" && c.body.includes('"readBoard":true'))).toBe(true);
    const record = JSON.parse(window.localStorage.getItem("agni.loaded") ?? "[]") as { key: string; stamp: string }[];
    expect(record).toEqual([{ key: "server v-test mount://m/d/b.edn", stamp: "d/b.edn sha256:1" }]);
    expect(window.location.pathname).toBe("/mounts/m/d/b.edn/view");
    expect(new URLSearchParams(window.location.search).get("verdict")).toBe("v");
    // The read happens before the viewer opens, so the board is read before any rule is listed.
    const ingest = called.findIndex((c) => c.method === "Ingest" && c.body.includes('"readBoard":true'));
    expect(ingest).toBeLessThan(called.findIndex((c) => c.method === "ListRules"));
  });
});
