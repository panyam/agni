import { describe, it, expect, vi } from "vitest";
import { ViewerPresenter } from "./viewer.js";
import { artifactUri } from "@agni/web-shared/uri.js";
import type { OverlayConfig } from "@panyam/agni-client/gen/agni/v1/webapi/config_pb";
import { fakeSnapshots, snapName } from "./testsnaps.js";
import { NO_PROJECT_LABEL, PLAIN_LABEL, projectLabel, type ProjectState } from "./project.js";
import { emptyLocation } from "./router.js";

// A viewer harness wired with a ProjectService. The test controls how it resolves. Everything else
// is stubbed to the minimum the presenter touches on open.
function harness(
  resolve: unknown,
  dirEntries: { name: string; uri: string; isDir: boolean }[] = [],
  listed?: { project: string; checklists: { name: string; manifest?: { name: string } }[] },
) {
  const onProject = vi.fn();
  const onConvention = vi.fn();
  const onReview = vi.fn();
  const listReviews = vi.fn(async () => ({ reviews: [] }));
  const createReview = vi.fn(async (_req: unknown) => ({ name: "reviews/r1" }));
  const getReviewManifest = vi.fn(async (_req: unknown) => ({ manifest: { name: "from a file" } }));
  // ListChecklists answers from the project's COMPOSED config. By default that config holds only
  // what the resolved project declares itself. A test passes `listed` for a project that inherits
  // more.
  const declared = (resolve as { project?: { name?: string; config?: { checklists?: unknown[] } } })?.project;
  const listChecklists = vi.fn(async (_req: unknown) =>
    listed ?? { project: declared?.name ?? "", checklists: declared?.config?.checklists ?? [] });
  const resolveDesign = vi.fn(async () => resolve);
  const listRules = vi.fn(async () => ({ rules: [{ name: "bulk-cap", severity: "warning", summary: "", available: true }] }));
  const checkDesign = vi.fn(async () => ({ findings: [] }));
  const getSummary = vi.fn(async () => ({ layout: "grid", sheets: [{ id: "s1", name: "Top" }], availableLayouts: ["grid"] }));
  const getSheet = vi.fn(async () => ({ content: { case: "svg" as const, value: "<svg/>" } }));
  // The load path walks past resolution into the report and parts reads before it fills the pickers,
  // so both are stubbed, because a throw there aborts the load and the pickers are never pushed at all.
  const getLayoutReport = vi.fn(async () => ({ report: undefined }));
  const getComponentParams = vi.fn(async () => ({ components: [] }));
  const listDir = vi.fn(async () => ({ entries: dirEntries }));

  const presenter = new ViewerPresenter(
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    { getSummary, getSheet, getLayoutReport } as any,
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    { listRules, checkDesign, getComponentParams, getExpectations: async () => ({ expectations: [] }) } as any,
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    { showSheet: vi.fn(), setHighlights: vi.fn() } as any,
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    {
      showWebgl: vi.fn(), showSvg: vi.fn(), setSvgOverlay: vi.fn(), setBusy: vi.fn(),
      getView: vi.fn(), setView: vi.fn(), setBoardLayers: vi.fn(),
    } as any,
    {
      sheetNavs: [],
      summary: vi.fn(),
      controls: { setState: vi.fn() },
      findings: { setState: vi.fn(), setFindingLocateNote: vi.fn() },
      expectationCaption: vi.fn(),
      undrawnNote: vi.fn(),
      staleLinkNote: vi.fn(),
      hierarchyNote: vi.fn(),
      drawingNote: vi.fn(),
      rules: { setState: vi.fn() },
      report: vi.fn(),
      projectBar: { setState: onProject },
      conventionBar: { setState: onConvention },
      review: { setState: onReview },
    },
    undefined,
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    { listReviews, createReview, getReviewManifest, listChecklists } as any,
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    { listDir } as any,
    // eslint-disable-next-line @typescript-eslint/no-explicit-any
    { resolveDesign } as any,
    fakeSnapshots(),
  );
  return { presenter, onProject, onConvention, onReview, resolveDesign, listRules, checkDesign, listDir, createReview, getReviewManifest, listChecklists };
}

// last returns the most recent state pushed to the bar. A user is actually looking at that state.
function last(onProject: ReturnType<typeof vi.fn>): ProjectState {
  const calls = onProject.mock.calls;
  if (calls.length === 0) throw new Error("the project bar was never pushed");
  return calls[calls.length - 1][0] as ProjectState;
}

const inProject = {
  design: { name: "projects/gateway/designs/gateway", entryUri: "mount://m/d/gateway.edn" },
  project: {
    name: "projects/gateway",
    title: "Sample Board",
    config: {
      conventions: { name: "gateway" },
      checklists: [
        { name: "review", manifest: { name: "Sample Board design review" } },
        { name: "house", manifest: { name: "Gateway house checklist" } },
      ],
      profileUris: ["mount://m/profiles"],
    },
  },
};

// refs returns what a picker was last offered. A user can actually choose only those.
function refs(push: ReturnType<typeof vi.fn>, key: "choices" | "checklists"): string[] {
  const calls = push.mock.calls;
  for (let i = calls.length - 1; i >= 0; i--) {
    const state = calls[i][0] as Record<string, { ref: string }[] | undefined>;
    const list = state[key];
    if (list) return list.map((c) => c.ref);
  }
  return [];
}

describe("project resolution is visible", () => {
  it("names the project whose config produced the answers", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    expect(projectLabel(last(h.onProject))).toBe("Sample Board");
  });

  // The ordinary case on a mounted folder, and it has to look like an answer rather than a blank.
  it("states no-project for a design that belongs to none", async () => {
    const h = harness({});
    await h.presenter.openFile("m", "loose/board.edn");
    expect(projectLabel(last(h.onProject))).toBe(NO_PROJECT_LABEL);
  });

  // The served viewer shows the file it was asked for; a silent swap has no browser equivalent. So
  // the resolution is surfaced and acting on it is left to the user.
  it("surfaces that the open file is a companion rather than the entry", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.kicad_pcb");
    expect(last(h.onProject).namedIsEntry).toBe(false);
  });

  it("treats the entry itself as the entry", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    expect(last(h.onProject).namedIsEntry).toBe(true);
  });

  // A failure must not read as "this design has no project". One is not knowing, the other is knowing
  // there is none, and they lead a reviewer to opposite conclusions about the findings on screen.
  it("reports a resolution failure rather than showing no-project", async () => {
    const h = harness({});
    h.resolveDesign.mockImplementation(async () => {
      throw new Error("mount unreachable");
    });
    await h.presenter.openFile("m", "d/gateway.edn");
    expect(last(h.onProject).error).toContain("mount unreachable");
  });
});

describe("the built-in catalog toggle", () => {
  it("re-runs both the rule list and the findings", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    const rulesBefore = h.listRules.mock.calls.length;
    const checksBefore = h.checkDesign.mock.calls.length;

    await h.presenter.setPlainCatalog(true);

    // The toggle exists to make one drift visible, findings from one catalog shown beside the
    // rule set of another. So both are recomposed.
    expect(h.listRules.mock.calls.length).toBeGreaterThan(rulesBefore);
    expect(h.checkDesign.mock.calls.length).toBeGreaterThan(checksBefore);
  });

  it("sends ignore_project on the rule-running requests", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    await h.presenter.setPlainCatalog(true);
    const calls = h.checkDesign.mock.calls as unknown as Array<[{ snapshot: string }]>;
    const req = calls[calls.length - 1][0];
    expect(req.snapshot).toBe(snapName(artifactUri("m", "d/gateway.edn"), { ignoreProject: true } as OverlayConfig));
  });

  it("says the built-in catalog is in effect, distinctly from having no project", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    await h.presenter.setPlainCatalog(true);
    expect(projectLabel(last(h.onProject))).toBe(PLAIN_LABEL);
  });

  it("is a no-op when already in the requested state", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    const before = h.checkDesign.mock.calls.length;
    await h.presenter.setPlainCatalog(false);
    expect(h.checkDesign.mock.calls.length).toBe(before);
  });
});

// The pickers offer what the project DECLARES, and each offers only its own kind. A shared list was
// the first shape and it moved the bug rather than fixing it. A checklist chosen as a vocabulary
// fails on a field the naming schema has never heard of, the same way an intent file did.
describe("the config pickers offer one kind each", () => {
  // The project's conventions are a section of project.yaml that every run already composes (agni
  // issue 828), so there is no convention FILE to offer, and offering the design's siblings would
  // offer descriptors that are not conventions.
  it("offers no convention file for a project that declares its conventions", async () => {
    const h = harness(inProject, [{ name: "design.yaml", uri: "mount://m/d/design.yaml", isDir: false }]);
    await h.presenter.openFile("m", "d/gateway.edn");
    expect(refs(h.onConvention, "choices")).toEqual([]);
  });

  // Declared order, not sorted, because the first is the project's default.
  it("offers the project's checklists by name, in the order declared", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    expect(refs(h.onReview, "checklists")).toEqual(["review", "house"]);
  });

  // A project's own descriptor does not hold what it inherits through extends, so the picker missed
  // a shared checklist the CLI ran (agni issue 829). It now lists through ListChecklists, which
  // answers from the composed config, and a checklist that only arrives by inheritance is offered.
  it("offers the checklists a project inherits through extends", async () => {
    const bare = { ...inProject, project: { ...inProject.project, config: { profileUris: ["mount://m/profiles"] } } };
    const h = harness(bare, [{ name: "stray.yaml", uri: "mount://m/d/stray.yaml", isDir: false }], {
      project: "projects/gateway",
      checklists: [{ name: "shared", manifest: { name: "Team checklist" } }, { name: "review", manifest: { name: "Sample Board design review" } }],
    });
    await h.presenter.openFile("m", "d/gateway.edn");
    expect(h.listChecklists).toHaveBeenCalledWith({ snapshot: snapName(artifactUri("m", "d/gateway.edn")) });
    expect(refs(h.onReview, "checklists")).toEqual(["shared", "review"]);
  });

  // A stored design opened under a rule set, as /designs/jetson/view?ruleset=house does, belongs to no
  // project. ListChecklists answers the rule set's checklists for the snapshot the page read under it,
  // so the Review panel offers them rather than "no checklist beside this design" (agni issue 1851).
  it("offers the checklists of the rule sets the page checks under", async () => {
    const h = harness({}, [], {
      project: "",
      checklists: [{ name: "release", manifest: { name: "House release checklist" } }],
    });
    await h.presenter.restore({ ...emptyLocation(), mount: "m", path: "d/gateway.edn", design: "designs/gateway", ruleSets: ["rulesets/house"] });
    expect(h.listChecklists).toHaveBeenCalled();
    expect(refs(h.onReview, "checklists")).toEqual(["release"]);
  });

  // A project checklist is already a value, so running it reads nothing.
  it("runs a project checklist as the value it already holds", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    h.presenter.setChecklist("house");
    await h.presenter.createReview();
    expect(h.getReviewManifest).not.toHaveBeenCalled();
    expect(h.createReview).toHaveBeenCalledTimes(1);
    const req = h.createReview.mock.calls[0][0] as unknown as { manifest: { name: string } };
    expect(req.manifest.name).toBe("Gateway house checklist");
  });

  // A profile is composed into the catalog, never selected as a vocabulary or run as a checklist,
  // so no picker offers it.
  it("offers profiles to neither picker", async () => {
    const h = harness(inProject);
    await h.presenter.openFile("m", "d/gateway.edn");
    expect(refs(h.onConvention, "choices")).not.toContain("profiles");
    expect(refs(h.onReview, "checklists")).not.toContain("profiles");
  });

  // Nothing declared anything, so the picker cannot know what kind a file is. Listing the siblings
  // is the safer fallback, because offering one that turns out to be the wrong kind costs a clear
  // error, where hiding a real one costs a user their own file.
  it("falls back to the design's YAML siblings when there is no project", async () => {
    const h = harness({}, [
      { name: "house.yaml", uri: "mount://m/d/house.yaml", isDir: false },
      { name: "gateway.edn", uri: "mount://m/d/gateway.edn", isDir: false },
    ]);
    await h.presenter.openFile("m", "d/gateway.edn");
    expect(refs(h.onConvention, "choices")).toEqual(["d/house.yaml"]);
    expect(refs(h.onReview, "checklists")).toEqual(["d/house.yaml"]);
  });

  // A file found beside a loose design carries no manifest, so running it resolves it first.
  it("resolves a sibling checklist file before running it", async () => {
    const h = harness({}, [{ name: "house.yaml", uri: "mount://m/d/house.yaml", isDir: false }]);
    await h.presenter.openFile("m", "d/gateway.edn");
    h.presenter.setChecklist("d/house.yaml");
    await h.presenter.createReview();
    expect(h.getReviewManifest).toHaveBeenCalledWith({ uri: artifactUri("m", "d/house.yaml") });
    const req = h.createReview.mock.calls[0][0] as unknown as { manifest: { name: string } };
    expect(req.manifest.name).toBe("from a file");
  });
});
