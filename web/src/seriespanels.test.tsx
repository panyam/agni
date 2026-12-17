// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { DesignSchema, SeriesSchema } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { ImportDesignFilesResponseSchema, ShipDeltaSchema } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { byRevision, seriesIsland } from "./seriespanels.jsx";

const fake = vi.hoisted(() => ({
  series: undefined as unknown,
  designs: [] as unknown[],
  lists: [] as { filter: string; showArchived: boolean }[],
  seriesUpdates: [] as unknown[],
  created: [] as unknown[],
  resolved: {} as Record<string, string>,
  deltas: [] as string[],
}));
vi.mock("./api.js", () => ({
  designClient: () => ({
    listDesigns: async (req: { filter?: string; showArchived?: boolean }) => {
      fake.lists.push({ filter: req.filter ?? "", showArchived: req.showArchived ?? false });
      const all = fake.designs as { archived: boolean }[];
      return { designs: req.showArchived ? all : all.filter((d) => !d.archived), unreachable: [], nextPageToken: "" };
    },
    getDesign: async (req: { name: string }) => create(DesignSchema, { name: fake.resolved[req.name] }),
    createDesign: async (req: unknown) => {
      fake.created.push(req);
      return create(DesignSchema, { name: "designs/dnew" });
    },
    importDesignFiles: async () => create(ImportDesignFilesResponseSchema, {}),
    deleteDesign: async () => undefined,
    updateArtifact: async () => ({}),
    getShipDelta: async (req: { name: string }) => {
      fake.deltas.push(req.name);
      return create(ShipDeltaSchema, {
        shipReport: "designs/d2/reports/r1",
        summary: "ship report under rulesets/team@3f2a9c1b7d0e, 1 new finding since, from rulesets/team changes",
        newFindings: [{ finding: { rule: "team/esd", subject: { kind: "net", ref: "USB_DP" }, message: "no clamp" }, ruleSets: ["rulesets/team"] }],
      });
    },
  }),
  projectClient: () => ({
    getSeries: async () => fake.series,
    updateSeries: async (req: { series: object; updateMask: { paths: string[] } }) => {
      fake.seriesUpdates.push(req);
      fake.series = create(SeriesSchema, { ...(fake.series as object), ...req.series });
      return fake.series;
    },
  }),
  uploadsClient: () => ({ uploadBlobs: async () => undefined }),
}));

function mount(island: (el: HTMLElement) => { activate: () => void }) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  island(el).activate();
  return el;
}

beforeEach(() => {
  document.body.replaceChildren();
  fake.lists = [];
  fake.seriesUpdates = [];
  fake.created = [];
  fake.deltas = [];
  fake.series = create(SeriesSchema, { name: "series/sdv0", title: "DV0", project: "projects/pmb", latestRevision: 3 });
  fake.designs = [
    create(DesignSchema, {
      name: "designs/d2",
      title: "r2",
      series: "series/sdv0",
      revision: 2,
      predecessor: "designs/d1",
      shipReport: "designs/d2/reports/r1",
      freezeTime: { seconds: 1797000000n },
      readConfig: { lexicon: "lexicons/mb@0a1b2c3d4e5f" },
    }),
    create(DesignSchema, { name: "designs/d1", title: "r1", series: "series/sdv0", revision: 1 }),
    create(DesignSchema, { name: "designs/d3", series: "series/sdv0", revision: 3, predecessor: "designs/d2", archived: true }),
  ];
});

describe("byRevision", () => {
  it("orders a series' designs by number", () => {
    expect(byRevision(fake.designs as never).map((d) => d.revision)).toEqual([1, 2, 3]);
  });
});

describe("a series' page", () => {
  it("lists its revisions in order, each after its predecessor, and shows archived ones on request", async () => {
    const el = mount((e) => seriesIsland(e, null, "sdv0"));
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=revisions] tbody tr").length).toBe(2));
    expect(fake.lists[0]).toEqual({ filter: 'series = "series/sdv0"', showArchived: false });
    const rows = [...el.querySelectorAll("[data-testid=revisions] tbody tr")] as HTMLElement[];
    expect(rows.map((r) => r.dataset.revision)).toEqual(["1", "2"]);
    expect(rows[1].querySelector(".lb-after a")?.getAttribute("href")).toBe("/designs/d1");
    // agni issue 2660: a revision after another opens the viewer comparing the two.
    expect(rows[0].querySelector("[data-action=compare]")).toBeNull();
    expect([...el.querySelectorAll(".lb-meta a")].map((a) => a.getAttribute("href"))).toContain("/projects/pmb");
    (el.querySelector("[data-testid=show-archived]") as HTMLInputElement).click();
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=revisions] tbody tr").length).toBe(3));
    expect(el.querySelector('[data-design="designs/d3"] .lb-archived')?.textContent).toBe("archived");
  });

  it("renames and archives the series through UpdateSeries", async () => {
    const el = mount((e) => seriesIsland(e, null, "sdv0"));
    // agni issue 2660: Rename opens a modal, and the page holds no form until then.
    await vi.waitFor(() => expect(el.querySelector("[data-action=rename]")).not.toBeNull());
    expect(el.querySelector("[data-testid=series-info]")).toBeNull();
    (el.querySelector("[data-action=rename]") as HTMLButtonElement).click();
    const input = el.querySelector("[data-testid=series-info] input[name=title]") as HTMLInputElement;
    input.value = "DV0 EVT";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    (el.querySelector("[data-testid=series-info]") as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.seriesUpdates.length).toBe(1));
    expect(fake.seriesUpdates[0]).toEqual({ series: { name: "series/sdv0", title: "DV0 EVT" }, updateMask: { paths: ["title"] } });
    (el.querySelector("[data-testid=series-archive]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.seriesUpdates.length).toBe(2));
    expect(fake.seriesUpdates[1]).toEqual({ series: { name: "series/sdv0", archived: true }, updateMask: { paths: ["archived"] } });
    await vi.waitFor(() => expect(el.querySelector("[data-action=new-revision]")).toBeNull());
  });

  it("uploads a folder as the next revision, after a predecessor named by its series revision", async () => {
    fake.resolved = { "series/sdv1@1": "designs/e1" };
    const el = mount((e) => seriesIsland(e, null, "sdv0"));
    // agni issue 2660: New revision opens a modal holding the upload.
    await vi.waitFor(() => expect(el.querySelector("[data-action=new-revision]")).not.toBeNull());
    expect(el.querySelector("[data-testid=next-revision]")).toBeNull();
    (el.querySelector("[data-action=new-revision]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector("[data-testid=new-revision] [data-testid=next-revision]")).not.toBeNull());
    const after = el.querySelector("[data-testid=next-revision] input[name=predecessor]") as HTMLInputElement;
    after.value = "series/sdv1@1";
    after.dispatchEvent(new Event("input", { bubbles: true }));
    const input = el.querySelector('[data-testid="next-files-files"]') as HTMLInputElement;
    Object.defineProperty(input, "files", { value: [new File(["(edif mb)"], "mb.edn")], configurable: true });
    input.dispatchEvent(new Event("change"));
    await vi.waitFor(() => expect((el.querySelector("[data-testid=next-revision] button[type=submit]") as HTMLButtonElement).disabled).toBe(false));
    (el.querySelector("[data-testid=next-revision] button[type=submit]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.created.length).toBe(1));
    expect(fake.created[0]).toEqual({ designId: "", design: { title: "", series: "series/sdv0", predecessor: "designs/e1" } });
  });

  // agni issue 2660: Compare with previous opens the viewer on a revision against the one it follows,
  // and a new series' Upload files choice lands here with New revision open.
  it("compares a revision with its predecessor, and opens New revision from ?new=revision", async () => {
    fake.designs = (fake.designs as { name: string }[]).map((d) => create(DesignSchema, { ...(d as object), entryUri: `mount://uploads/${d.name}/a.kicad_sch` }));
    vi.stubGlobal("location", { ...window.location, search: "?new=revision" });
    const el = mount((e) => seriesIsland(e, null, "sdv0"));
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=revisions] tbody tr").length).toBe(2));
    const compare = el.querySelector('tr[data-design="designs/d2"] [data-action=compare]') as HTMLAnchorElement;
    expect(compare.getAttribute("href")).toBe("/designs/d2/view?against=designs%2Fd1");
    expect(el.querySelector("[data-testid=new-revision] [data-testid=next-revision]")).not.toBeNull();
    vi.unstubAllGlobals();
  });

  it("marks a shipped revision, and shows what changed since it shipped when asked (agni issue 2434)", async () => {
    const el = mount((e) => seriesIsland(e, null, "sdv0"));
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=revisions] tbody tr").length).toBe(2));
    expect(el.querySelector('[data-design="designs/d1"] .lb-shipped')).toBeNull();
    expect(el.querySelector('[data-design="designs/d1"] [data-testid=ship-panel]')).toBeNull();
    const shipped = el.querySelector('tr[data-design="designs/d2"]') as HTMLElement;
    expect(shipped.querySelector(".lb-shipped")?.textContent).toBe("shipped");
    const panel = shipped.querySelector("[data-testid=ship-panel]") as HTMLElement;
    expect(panel.textContent).toContain("ship report r1");
    expect(panel.textContent).toContain("lexicons/mb@0a1b2c3d4e5f");
    expect(fake.deltas).toEqual([]);
    (panel.querySelector("[data-testid=ship-delta]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(panel.querySelector("[data-testid=ship-summary]")).not.toBeNull());
    expect(fake.deltas).toEqual(["designs/d2"]);
    expect(panel.querySelector("[data-testid=ship-summary]")?.textContent).toContain("1 new finding since, from rulesets/team changes");
    const cells = [...panel.querySelectorAll("[data-testid=ship-new] tbody td")].map((c) => c.textContent);
    expect(cells).toEqual(["team/esd", "USB_DP", "no clamp", "rulesets/team"]);
  });
});
