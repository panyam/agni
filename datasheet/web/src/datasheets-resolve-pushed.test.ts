// @vitest-environment jsdom
import { describe, it, expect, vi, beforeAll } from "vitest";

// The datasheets page booted at a resolve URL on a team install with no mounted folder (agni issue
// 2595). The listing names no document, a pushed datasheet names the part, and the workbench opens
// it for that part. This file boots its own copy of the page, since the page's boot runs once.
const ID = "b".repeat(64);
const calls = vi.hoisted(() => ({ pushed: [] as unknown[][], filters: [] as string[] }));

const stubIsland = () => ({ performLocalInit: () => [], setupDependencies: () => {}, activate: () => {}, deactivate: () => {} });
vi.mock("./regionview.js", () => ({
  workbenchIsland: () => ({
    island: stubIsland(),
    view: { load: () => {}, loadPushed: (...args: unknown[]) => calls.pushed.push(args), locate: () => {} },
  }),
}));
vi.mock("./dstree.js", () => ({ dsTreeIsland: () => ({ island: stubIsland(), view: { setState: () => {} } }) }));
vi.mock("./pdfrender.js", () => ({ realPdfSource: { loadPdf: async () => ({}), renderPage: async () => ({}), rawDatasheetUrl: () => "" } }));
vi.mock("./paramspanel.js", () => ({ paramsPanelIsland: () => ({ island: stubIsland(), view: { setState: () => {} } }) }));
vi.mock("./api.js", () => ({
  datasheetClient: () => ({}),
  listingClient: () => ({ listDatasheets: async () => ({ datasheets: [] }) }),
  datasheetStoreClient: () => ({
    listDatasheets: async (r: { filter: string }) => {
      calls.filters.push(r.filter);
      return { datasheets: [{ name: `datasheets/${"b".repeat(64)}`, title: "FUSB302B", fileName: "FUSB302B-D.PDF", pdfUri: "" }] };
    },
  }),
  workspaceClient: () => ({ listMounts: async () => ({ mounts: [] }) }),
}));

beforeAll(async () => {
  localStorage.clear();
  document.body.innerHTML = `<div id="ds-resolve"></div><div id="ds-tree"></div><div id="ds-view"></div><div id="ds-params"></div>`;
  window.history.replaceState(null, "", "/datasheets/resolve/FUSB302BMPX/VBUS");
  await import("./datasheets.js");
  await vi.waitFor(() => expect(calls.pushed.length).toBeGreaterThan(0), 3000);
});

describe("the datasheets page resolves a part to a pushed datasheet", () => {
  it("asks the pushed datasheets by part and opens the one found for that part", () => {
    expect(calls.filters).toEqual(['part = "FUSB302BMPX"']);
    expect(calls.pushed).toEqual([[ID, "FUSB302B-D.PDF", "", { mpn: "FUSB302BMPX", symbol: "VBUS" }]]);
  });

  it("keeps the resolve URL and drops the tree, since nothing is mounted", () => {
    expect(window.location.pathname).toBe("/datasheets/resolve/FUSB302BMPX/VBUS");
    expect(document.querySelector(".rs-note")?.textContent).toBe("Opened FUSB302B, a datasheet pushed to this server.");
  });
});
