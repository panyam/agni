// @vitest-environment jsdom
import { describe, it, expect, vi, beforeAll } from "vitest";

// The datasheets page booted at a resolve URL (agni issue 261). It asks the corpus listing for the
// part's document and opens it for that part, and the address bar keeps the resolve URL. The
// islands are mocked as in datasheets.test.ts. This file boots its own copy of the page, since the
// page's boot runs once per module.
const calls = vi.hoisted(() => ({ loaded: [] as { at: string; want?: { mpn: string; symbol: string } }[], asked: [] as string[] }));

const stubIsland = () => ({
  performLocalInit: () => [],
  setupDependencies: () => {},
  activate: () => {},
  deactivate: () => {},
});
vi.mock("./regionview.js", () => ({
  workbenchIsland: () => ({
    island: stubIsland(),
    view: {
      load: (mount: string, path: string, want?: { mpn: string; symbol: string }) => calls.loaded.push({ at: `${mount}/${path}`, want }),
      locate: () => {},
    },
  }),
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
vi.mock("./api.js", () => ({
  datasheetClient: () => ({}),
  // The listing opens the document, so the pushed datasheets are never asked.
  datasheetStoreClient: () => ({
    listDatasheets: async () => {
      throw new Error("the pushed datasheets were asked though the listing opened one");
    },
  }),
  workspaceClient: () => ({ listMounts: async () => ({ mounts: [{ name: "ds" }] }) }),
  listingClient: () => ({
    listDatasheets: async (r: { variant: string }) => {
      calls.asked.push(r.variant);
      return { datasheets: [{ pdf: "rp2040/ds.pdf", document: "mount://ds/rp2040/ds.pdf", kind: "datasheet", title: "RP2040 Datasheet", sourceUrl: "" }] };
    },
  }),
}));

beforeAll(async () => {
  localStorage.clear();
  document.body.innerHTML = `<div id="ds-resolve"></div><div id="ds-tree"></div><div id="ds-view"></div><div id="ds-params"></div>`;
  window.history.replaceState(null, "", "/datasheets/resolve/RP2040/IOVDD");
  await import("./datasheets.js");
  await vi.waitFor(() => expect(calls.loaded.length).toBeGreaterThan(0), 3000);
});

describe("the datasheets page boots from a resolve link", () => {
  it("asks the listing for the part and opens its document for that part", () => {
    expect(calls.asked).toEqual(["RP2040"]);
    expect(calls.loaded).toEqual([{ at: "ds/rp2040/ds.pdf", want: { mpn: "RP2040", symbol: "IOVDD" } }]);
  });

  it("keeps the resolve URL, so a refresh asks the listing again", () => {
    expect(window.location.pathname).toBe("/datasheets/resolve/RP2040/IOVDD");
  });

  it("shows the part and parameter it resolves", async () => {
    await vi.waitFor(() => expect(document.querySelector(".rs-mpn")?.textContent).toBe("RP2040"));
    expect(document.querySelector(".rs-symbol")?.textContent).toBe("IOVDD");
  });
});
