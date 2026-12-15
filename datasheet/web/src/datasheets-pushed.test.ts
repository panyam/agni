// @vitest-environment jsdom
import { describe, it, expect, vi, beforeAll } from "vitest";

// The datasheets page booted at a pushed datasheet's URL, /datasheets/<sha256> (agni issue 2578). The
// URL `agnids datasheets create` prints opens the datasheet's page, not the landing page and not the
// workbench. The islands are mocked as in datasheets.test.ts.
const ID = "e".repeat(64);
const calls = vi.hoisted(() => ({ opened: [] as string[], loaded: [] as string[] }));
const stubIsland = () => ({
  performLocalInit: () => [],
  setupDependencies: () => {},
  activate: () => {},
  deactivate: () => {},
});
vi.mock("./pushedview.js", () => ({
  pushedViewIsland: () => ({ island: stubIsland(), view: { open: (id: string) => calls.opened.push(id) } }),
}));
vi.mock("./regionview.js", () => ({
  workbenchIsland: () => ({ island: stubIsland(), view: { load: (m: string, p: string) => calls.loaded.push(`${m}/${p}`), locate: () => {} } }),
}));
vi.mock("./dstree.js", () => ({
  dsTreeIsland: () => ({ island: stubIsland(), view: { setState: () => {} } }),
}));
vi.mock("./pdfrender.js", () => ({
  realPdfSource: { loadPdf: async () => ({}), renderPage: async () => ({}), rawDatasheetUrl: () => "" },
}));
vi.mock("./paramspanel.js", () => ({
  paramsPanelIsland: () => ({ island: stubIsland(), view: { setState: () => {} } }),
}));
vi.mock("./landing.js", () => ({
  landingIsland: () => ({ island: stubIsland() }),
}));

beforeAll(async () => {
  document.body.innerHTML = `<div id="ds-tree"></div><div id="ds-params"></div><div id="ds-landing"></div><div id="ds-pushed"></div><div id="ds-view"></div>`;
  window.history.replaceState(null, "", `/datasheets/${ID}`);
  await import("./datasheets.js");
  await vi.waitFor(() => expect(calls.opened.length).toBeGreaterThan(0), 3000);
});

describe("the datasheets page booted at a pushed datasheet's URL", () => {
  it("opens the datasheet's page", () => {
    expect(calls.opened).toEqual([ID]);
    expect(document.body.dataset.dsView).toBe("pushed");
    expect(calls.loaded).toEqual([]);
  });

  it("keeps the URL", () => {
    expect(window.location.pathname).toBe(`/datasheets/${ID}`);
  });
});
