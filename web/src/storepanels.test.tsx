// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { DesignSchema, ProjectSchema, SeriesSchema } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { RuleSetSchema } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import { LibrarySchema } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { MountKind, MountSchema } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import { keptIsland, keptListIsland, LIBRARIES, projectIsland, projectsIsland, RULE_SETS } from "./storepanels.jsx";

const fake = vi.hoisted(() => ({
  project: undefined as unknown,
  designs: [] as unknown[],
  filters: [] as string[],
  packs: [] as unknown[],
  libs: [] as unknown[],
  updates: [] as unknown[],
  pack: undefined as unknown,
  library: undefined as unknown,
  links: [] as unknown[],
  syncs: [] as string[],
  mounts: [] as unknown[],
  series: [] as unknown[],
  seriesFilters: [] as string[],
  madeSeries: [] as unknown[],
  madeProjects: [] as unknown[],
  // inProject, when set, is what a filtered listDesigns answers.
  inProject: null as unknown[] | null,
}));
vi.mock("./api.js", () => ({
  designClient: () => ({
    listDesigns: async (req: { filter?: string }) => {
      fake.filters.push(req.filter ?? "");
      return { designs: req.filter ? (fake.inProject ?? fake.designs.slice(0, 1)) : fake.designs, unreachable: [], nextPageToken: "" };
    },
  }),
  projectClient: () => ({
    listSeries: async (req: { filter?: string }) => {
      fake.seriesFilters.push(req.filter ?? "");
      return { series: fake.series, nextPageToken: "" };
    },
    createSeries: async (req: { series: unknown }) => {
      fake.madeSeries.push(req);
      fake.series = [...fake.series, create(SeriesSchema, req.series as object)];
      return fake.series[fake.series.length - 1];
    },
    getProject: async () => fake.project,
    listProjects: async () => ({ projects: [], nextPageToken: "" }),
    createProject: async (req: unknown) => {
      fake.madeProjects.push(req);
      return create(ProjectSchema, { name: "projects/pk7m2qd9" });
    },
    updateProject: async (req: { project: { defaultRuleSets?: string[] } }) => {
      fake.updates.push(req);
      const p = fake.project as { defaultRuleSets: string[] };
      fake.project = create(ProjectSchema, { ...p, ...req.project });
      return fake.project;
    },
  }),
  ruleSetClient: () => ({
    listRuleSets: async () => ({ ruleSets: fake.packs, nextPageToken: "" }),
    getRuleSet: async () => fake.pack,
    linkRuleSet: async (req: unknown) => {
      fake.links.push(req);
      return create(RuleSetSchema, { name: "rulesets/house" });
    },
    syncRuleSet: async (req: { name: string }) => {
      fake.syncs.push(req.name);
      return { ruleSet: fake.pack, changed: true, fromVersion: "c1", toVersion: "c2c2c2c2c2c2c2c2" };
    },
  }),
  libraryClient: () => ({
    listLibraries: async () => ({ libraries: fake.libs, nextPageToken: "" }),
    getLibrary: async () => fake.library,
  }),
  workspaceClient: () => ({
    listMounts: async () => ({ mounts: fake.mounts, canCreateMounts: false, signInUrl: "" }),
  }),
  uploadsClient: () => ({}),
}));

function mount(island: (el: HTMLElement) => { activate: () => void }) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  island(el).activate();
  return el;
}

beforeEach(() => {
  document.body.replaceChildren();
  fake.filters = [];
  fake.updates = [];
  fake.links = [];
  fake.syncs = [];
  fake.series = [];
  fake.seriesFilters = [];
  fake.madeSeries = [];
  fake.inProject = null;
  fake.libs = [];
});

describe("a project's page", () => {
  it("lists the project's series and makes one in the project", async () => {
    fake.project = create(ProjectSchema, { name: "projects/pmb", title: "MotherBoard" });
    fake.designs = [];
    fake.series = [create(SeriesSchema, { name: "series/sdv0", title: "DV0", project: "projects/pmb", latestRevision: 3 })];
    const el = mount((e) => projectIsland(e, null, "pmb"));
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=project-series] li").length).toBe(1));
    expect(fake.seriesFilters).toContain('project = "projects/pmb"');
    const row = el.querySelector("[data-testid=project-series] li") as HTMLElement;
    expect(row.querySelector("a")?.getAttribute("href")).toBe("/series/sdv0");
    expect(row.querySelector(".lb-revision")?.textContent).toBe("@3");
    // A series with no revision listed has nothing to open.
    expect(row.querySelector("a.lb-open")).toBeNull();
    const input = el.querySelector("[data-testid=new-series] input[name=title]") as HTMLInputElement;
    input.value = "DV1";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    (el.querySelector("[data-testid=new-series] button") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=project-series] li").length).toBe(2));
    expect(fake.madeSeries).toEqual([{ series: { title: "DV1", project: "projects/pmb" } }]);
  });

  it("lists the project's designs through the design list's filter, and orders its default rule sets", async () => {
    fake.project = create(ProjectSchema, { name: "projects/bench", title: "Bench", defaultRuleSets: ["rulesets/a", "rulesets/b"] });
    fake.designs = [create(DesignSchema, { name: "designs/bb-1.1.3", title: "Rev 1.1.3" }), create(DesignSchema, { name: "designs/other" })];
    fake.packs = [create(RuleSetSchema, { name: "rulesets/a" }), create(RuleSetSchema, { name: "rulesets/b" }), create(RuleSetSchema, { name: "rulesets/c" })];
    const el = mount((e) => projectIsland(e, null, "bench"));
    await vi.waitFor(() => expect(fake.filters).toContain('project = "projects/bench"'));
    expect([...el.querySelectorAll("[data-testid=project-rulesets] li")].map((li) => (li as HTMLElement).dataset.ruleset)).toEqual(["rulesets/a", "rulesets/b"]);
    const up = [...el.querySelectorAll("[data-testid=project-rulesets] li[data-ruleset='rulesets/b'] button")].find((b) => b.textContent === "Up") as HTMLButtonElement;
    up.click();
    await vi.waitFor(() => expect(fake.updates.length).toBe(1));
    expect(fake.updates[0]).toEqual({ project: { name: "projects/bench", defaultRuleSets: ["rulesets/b", "rulesets/a"] }, updateMask: { paths: ["default_rule_sets"] } });
    await vi.waitFor(() => expect([...el.querySelectorAll("[data-testid=project-rulesets] li")].map((li) => (li as HTMLElement).dataset.ruleset)).toEqual(["rulesets/b", "rulesets/a"]));
    expect([...el.querySelectorAll("[data-testid=add-ruleset] option")].map((o) => o.textContent)).toContain("c");
  });
});

// agni issue 2607: a project names the libraries every one of its designs reads under, and says
// that a project naming none reads under the server's.
describe("a project's default libraries", () => {
  it("says the server's apply while it names none, adds one, and removes it", async () => {
    fake.project = create(ProjectSchema, { name: "projects/bench", title: "Bench", defaultRuleSets: ["rulesets/a"] });
    fake.designs = [];
    fake.packs = [create(RuleSetSchema, { name: "rulesets/a" })];
    fake.libs = [create(LibrarySchema, { name: "libraries/team", title: "Team lexicon" }), create(LibrarySchema, { name: "libraries/esd" })];
    const el = mount((e) => projectIsland(e, null, "bench"));
    const listed = () => [...el.querySelectorAll("[data-testid=project-libraries] li")].map((li) => (li as HTMLElement).dataset.library);
    await vi.waitFor(() => expect(el.querySelector("[data-testid=project-libraries-empty]")?.textContent).toContain("server's default libraries"));
    expect(listed()).toEqual([]);
    expect(el.querySelector("[data-testid=project-rulesets-empty]"), "the rule sets list says the server's libraries apply").toBeNull();
    await vi.waitFor(() => expect([...el.querySelectorAll("[data-testid=add-library] option")].map((o) => o.textContent)).toEqual(["add a library…", "Team lexicon", "esd"]));

    const select = el.querySelector("[data-testid=add-library] select") as HTMLSelectElement;
    select.value = "libraries/team";
    select.dispatchEvent(new Event("change"));
    (el.querySelector("[data-testid=add-library] button") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.updates.length).toBe(1));
    expect(fake.updates[0]).toEqual({ project: { name: "projects/bench", defaultLibraries: ["libraries/team"] }, updateMask: { paths: ["default_libraries"] } });
    await vi.waitFor(() => expect(listed()).toEqual(["libraries/team"]));
    expect(el.querySelector("[data-testid=project-libraries-empty]")).toBeNull();
    expect([...el.querySelectorAll("[data-testid=project-rulesets] li")].map((li) => (li as HTMLElement).dataset.ruleset), "adding a library moved the rule sets").toEqual(["rulesets/a"]);

    (el.querySelector("[data-testid=project-libraries] li[data-library='libraries/team'] .lb-delete") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.updates.length).toBe(2));
    expect(fake.updates[1]).toEqual({ project: { name: "projects/bench", defaultLibraries: [] }, updateMask: { paths: ["default_libraries"] } });
    await vi.waitFor(() => expect(listed()).toEqual([]));
  });
});

// agni issue 2568: the project's page lists each series once, with its latest revision one click from
// the viewer and the earlier ones folded under it.
describe("a project's series list", () => {
  const rev = (id: string, n: number, extra: object = {}) => create(DesignSchema, { name: `designs/${id}`, title: `DV0 r${n}`, series: "series/sdv0", revision: n, entryUri: `mount://uploads/${id}/x/schematic/a.kicad_sch`, ...extra });

  it("opens each series' latest revision in the viewer, and folds the earlier ones with their own", async () => {
    fake.project = create(ProjectSchema, { name: "projects/pmb", title: "MotherBoard" });
    fake.series = [create(SeriesSchema, { name: "series/sdv0", title: "DV0", project: "projects/pmb", latestRevision: 3 }), create(SeriesSchema, { name: "series/sdv1", title: "DV1", project: "projects/pmb" })];
    fake.inProject = [rev("d1", 1), rev("d3", 3), rev("d2", 2)];
    const el = mount((e) => projectIsland(e, null, "pmb"));
    const row = () => el.querySelector('[data-testid=project-series] li[data-series="series/sdv0"]') as HTMLElement;
    await vi.waitFor(() => expect(row()?.querySelector(":scope > a.lb-open")?.getAttribute("href")).toBe("/designs/d3/view"));
    expect(row().dataset.design).toBe("designs/d3");
    const older = row().querySelector("details.lb-older") as HTMLDetailsElement;
    expect(older.open).toBe(false);
    expect(older.querySelector("summary")?.textContent).toBe("2 earlier revisions");
    expect([...older.querySelectorAll("li[data-design]")].map((li) => [(li as HTMLElement).dataset.design, li.querySelector(".lb-revision")?.textContent, li.querySelector("a.lb-open")?.getAttribute("href")])).toEqual([
      ["designs/d2", "@2", "/designs/d2/view"],
      ["designs/d1", "@1", "/designs/d1/view"],
    ]);
    // The designs are not listed a second time.
    expect(el.querySelectorAll(".lb-series").length).toBe(0);
    const empty = el.querySelector('[data-testid=project-series] li[data-series="series/sdv1"]') as HTMLElement;
    expect(empty.querySelector("details.lb-older")).toBeNull();
    expect(empty.querySelector("a.lb-open")).toBeNull();
  });

  it("says when the project has no designs yet", async () => {
    fake.project = create(ProjectSchema, { name: "projects/pmb", title: "MotherBoard" });
    fake.series = [create(SeriesSchema, { name: "series/sdv0", title: "DV0", project: "projects/pmb" })];
    fake.inProject = [];
    const el = mount((e) => projectIsland(e, null, "pmb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="project-no-designs"]')?.textContent).toBe("No designs in this project yet."));
  });
});

describe("a rule set's page", () => {
  it("shows the rule set's naming rules, checklists and file sections", async () => {
    fake.pack = create(RuleSetSchema, {
      name: "rulesets/jetson",
      title: "Jetson rules",
      hash: "sha256:4f95adf4462d5de5d1c7724a21037260cff7b1e5",
      config: { namingNamespace: "jetson", namingRules: [{ name: "r" }], checklists: [{ name: "review" }, { name: "drc" }], profileUris: ["profiles"], paramUris: ["params"] },
      files: [{ path: "profiles/can.yaml" }, { path: "params/a.textproto" }],
    });
    const el = mount((e) => keptIsland(e, null, RULE_SETS, "jetson"));
    await vi.waitFor(() => expect(el.querySelector(".lb-title")?.textContent).toBe("Jetson rules"));
    const rows = [...el.querySelectorAll("[data-testid=kept-sections] tr")].map((tr) => [tr.querySelector("th")?.textContent, tr.querySelector("td")?.textContent]);
    expect(rows).toEqual([
      ["Naming rules", "jetson (1 rule)"],
      ["Checklists", "review, drc"],
      ["Profiles", "profiles"],
      ["Params", "params"],
    ]);
  });
});

describe("a library's page", () => {
  it("shows the library's lexicon, BOM mapping and symbols", async () => {
    fake.library = create(LibrarySchema, {
      name: "libraries/mb",
      title: "MotherBoard libraries",
      hash: "sha256:4f95adf4462d5de5d1c7724a21037260cff7b1e5",
      config: { lexicon: { assign: [{}] }, bom: {}, symbolPathUris: ["symbols"] },
      files: [{ path: "symbols/a.kicad_sym" }],
    });
    const el = mount((e) => keptIsland(e, null, LIBRARIES, "mb"));
    await vi.waitFor(() => expect(el.querySelector(".lb-title")?.textContent).toBe("MotherBoard libraries"));
    const rows = [...el.querySelectorAll("[data-testid=kept-sections] tr")].map((tr) => [tr.querySelector("th")?.textContent, tr.querySelector("td")?.textContent]);
    expect(rows).toEqual([
      ["Lexicon", "declared, 1 assignments"],
      ["BOM mapping", "declared"],
      ["Symbols", "symbols"],
    ]);
  });
});

describe("a linked rule set", () => {
  it("shows where it came from, syncs it, and offers no upload over it", async () => {
    fake.pack = create(RuleSetSchema, {
      name: "rulesets/house",
      title: "House rules",
      hash: "sha256:4f95adf4462d5de5d1c7724a21037260cff7b1e5",
      source: { mount: "rules", ref: "main", follow: true, version: "0b3cf5c09bee7fe29d6b", readHash: "sha256:ab" },
    });
    const el = mount((e) => keptIsland(e, null, RULE_SETS, "house"));
    await vi.waitFor(() => expect(el.querySelector("[data-testid=kept-source]")?.textContent).toContain("From rules@main at 0b3cf5c09bee, followed"));
    expect(el.querySelector("[data-testid=kept-upload]")).toBeNull();
    const sync = [...el.querySelectorAll("[data-testid=kept-source] button")].find((b) => b.textContent === "Sync") as HTMLButtonElement;
    sync.click();
    await vi.waitFor(() => expect(el.querySelector("[data-testid=kept-status]")?.textContent).toBe("Moved to c2c2c2c2c2c2."));
    expect(fake.syncs).toEqual(["rulesets/house"]);
  });

  it("links a rule set from a mount's folder at the ref the person names", async () => {
    fake.packs = [];
    fake.mounts = [create(MountSchema, { name: "rules", source: "github://hw/agni-packs", ref: "main", kind: MountKind.GITHUB }), create(MountSchema, { name: "uploads", kind: MountKind.UPLOADS })];
    const assign = vi.fn();
    vi.stubGlobal("location", { ...window.location, assign });
    const el = mount((e) => keptListIsland(e, null, RULE_SETS));
    const form = await vi.waitFor(() => {
      const f = el.querySelector("[data-testid=kept-link]") as HTMLFormElement;
      expect(f.querySelectorAll("select[name=mount] option").length).toBe(2);
      return f;
    });
    const select = form.querySelector("select[name=mount]") as HTMLSelectElement;
    select.value = "rules";
    select.dispatchEvent(new Event("change"));
    expect((form.querySelector("input[name=ref]") as HTMLInputElement).value).toBe("main");
    // agni issue 2568: the form asks for no id, and the server takes project.yaml's name.
    expect(form.querySelector("input[name=id]")).toBeNull();
    const path = form.querySelector("input[name=path]") as HTMLInputElement;
    path.value = "/rules/";
    path.dispatchEvent(new Event("input", { bubbles: true }));
    form.requestSubmit();
    await vi.waitFor(() => expect(fake.links.length).toBe(1));
    expect(fake.links[0]).toEqual({ ruleSetId: "", title: "", source: { mount: "rules", path: "rules", ref: "main" } });
    await vi.waitFor(() => expect(assign).toHaveBeenCalledWith("/rulesets/house"));
    vi.unstubAllGlobals();
  });
});

describe("the projects page", () => {
  it("makes a project from a title alone, and the server picks its id", async () => {
    const el = mount((e) => projectsIsland(e, null));
    const form = el.querySelector("[data-testid=new-project]") as HTMLElement;
    // agni issue 2568: the form asks for no id.
    expect(form.querySelector('input[name="id"]')).toBeNull();
    const submit = form.querySelector("button.lb-submit") as HTMLButtonElement;
    expect(submit.disabled).toBe(true);
    const title = form.querySelector('input[name="title"]') as HTMLInputElement;
    title.value = "MotherBoard";
    title.dispatchEvent(new Event("input", { bubbles: true }));
    await vi.waitFor(() => expect(submit.disabled).toBe(false));
    submit.click();
    await vi.waitFor(() => expect(fake.madeProjects).toEqual([{ projectId: "", project: { title: "MotherBoard" } }]));
  });
});

// agni issue 2568: a new rule set or library asks for its folder alone, and takes project.yaml's name.
describe("keeping a rule set from a project folder", () => {
  it("asks for the folder alone, with no id", async () => {
    fake.packs = [];
    fake.mounts = [];
    const el = mount((e) => keptListIsland(e, null, RULE_SETS));
    const form = el.querySelector("[data-testid=kept-upload]") as HTMLElement;
    expect(form.querySelector("input[name=id]")).toBeNull();
    expect(form.querySelector("[data-testid=kept-files]")).not.toBeNull();
  });
});
