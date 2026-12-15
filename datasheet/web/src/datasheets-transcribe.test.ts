// @vitest-environment jsdom
import { describe, it, expect, vi, beforeAll } from "vitest";

// The datasheets page booted at /datasheets/<sha256>/transcribe opens the workbench over that pushed
// datasheet, named and fetched as its record says (agni issue 2595).
const ID = "c".repeat(64);
const calls = vi.hoisted(() => ({ pushed: [] as unknown[][], asked: [] as string[] }));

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
  datasheetStoreClient: () => ({
    getDatasheet: async (r: { name: string }) => {
      calls.asked.push(r.name);
      return { name: r.name, title: "TXB0104", fileName: "", pdfUri: `/datasheets/pushed/${"c".repeat(64)}/pdf` };
    },
  }),
}));

beforeAll(async () => {
  localStorage.clear();
  document.body.innerHTML = `<div id="ds-tree"></div><div id="ds-view"></div><div id="ds-params"></div>`;
  window.history.replaceState(null, "", `/datasheets/${ID}/transcribe`);
  await import("./datasheets.js");
  await vi.waitFor(() => expect(calls.pushed.length).toBeGreaterThan(0), 3000);
});

describe("the datasheets page boots at a transcribe URL", () => {
  it("opens the workbench over the pushed datasheet, keeping the URL", () => {
    expect(calls.asked).toEqual([`datasheets/${ID}`]);
    expect(calls.pushed).toEqual([[ID, "TXB0104", `/datasheets/pushed/${ID}/pdf`, undefined]]);
    expect(document.body.dataset.dsView).toBe("document");
    expect(window.location.pathname).toBe(`/datasheets/${ID}/transcribe`);
  });
});
