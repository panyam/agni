// @vitest-environment jsdom
import { describe, it, expect, vi, beforeAll } from "vitest";

// The datasheets page booted at bare /datasheets/ (agni issue 2578). A new user on a team install
// used to land on "Select a datasheet to scan." with nothing to select. The page now opens on the
// landing page, which asks which part. The workbench itself is real here, so its empty state is the
// one a person would see. The tree and pdf.js are mocked as in datasheets.test.ts.
const stubIsland = () => ({
  performLocalInit: () => [],
  setupDependencies: () => {},
  activate: () => {},
  deactivate: () => {},
});
vi.mock("./dstree.js", () => ({
  dsTreeIsland: () => ({ island: stubIsland(), view: { setState: () => {} } }),
}));
vi.mock("./pdfrender.js", () => ({
  realPdfSource: { loadPdf: async () => ({}), renderPage: async () => ({}), rawDatasheetUrl: () => "" },
}));
vi.mock("./paramspanel.js", () => ({
  paramsPanelIsland: () => ({ island: stubIsland(), view: { setState: () => {} } }),
}));

// The landing page's sources answer nothing here. landing.test.tsx drives them.
vi.mock("./api.js", async (orig) => ({
  ...(await orig<typeof import("./api.js")>()),
  catalogClients: () => ({
    store: { listDatasheets: async () => ({ datasheets: [], nextPageToken: "" }) },
    listing: { listDatasheets: async () => ({ datasheets: [] }) },
    specs: { listPartSpecs: async () => ({ specs: [], nextPageToken: "" }) },
    drafts: { listDrafts: async () => ({ drafts: [] }) },
  }),
}));

beforeAll(async () => {
  localStorage.clear();
  document.body.innerHTML = `<details id="ds-browse"><div id="ds-tree"></div></details><div id="ds-params"></div><div id="ds-landing"></div><div id="ds-view"></div>`;
  window.history.replaceState(null, "", "/datasheets/");
  await import("./datasheets.js");
  await vi.waitFor(() => expect(document.querySelector("#ds-landing .ld-title")).toBeTruthy(), 3000);
});

describe("the datasheets page with no document open", () => {
  it("shows the landing page, which asks which part", () => {
    expect(document.body.dataset.dsView).toBe("landing");
    expect(document.querySelector("#ds-landing .ld-title")?.textContent).toBe("Which part?");
  });

  it("no longer says to select a datasheet to scan", () => {
    expect(document.body.textContent).not.toContain("Select a datasheet to scan.");
  });

  // The mounted folders' tree still works, behind Browse files.
  it("opens the tree from Browse files", () => {
    const browse = document.getElementById("ds-browse") as HTMLDetailsElement;
    expect(browse.open).toBe(false);
    (document.querySelector(".ld-browse") as HTMLButtonElement).click();
    expect(browse.open).toBe(true);
  });
});
