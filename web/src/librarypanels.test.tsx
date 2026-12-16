// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { SeriesSchema, DesignSchema, RelatedKind } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { ArtifactSchema, ArtifactType, DesignRevisionSchema, ImportDesignFilesResponseSchema, ReportSchema } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { FileKind, MountKind, MountSchema } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import { artifactUri } from "@agni/web-shared/uri.js";
import { artifactFor } from "./linkform.jsx";
import { RuleSetSchema } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import { LibrarySchema } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { OperationSchema, OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { createAndUpload, designIsland, explain, findingsByRule, forgetFeatures, libraryIsland, noFiles, noImport, noStore, offersFiles } from "./librarypanels.jsx";

const fake = vi.hoisted(() => ({
  designs: [] as unknown[],
  artifacts: [] as unknown[],
  design: undefined as unknown,
  // byName answers getDesign for a name it holds, ahead of design.
  byName: {} as Record<string, unknown>,
  listError: undefined as unknown,
  reports: [] as unknown[],
  packs: [] as unknown[],
  created: [] as unknown[],
  synced: [] as unknown[],
  linked: [] as unknown[],
  unlinked: [] as unknown[],
  madeDesigns: [] as unknown[],
  deletedDesigns: [] as unknown[],
  linkError: undefined as unknown,
  revisions: [] as unknown[],
  tags: [] as unknown[],
  tagLists: [] as unknown[],
  mounts: [] as unknown[],
  dirs: {} as Record<string, unknown[]>,
  features: [] as string[],
  updated: [] as unknown[],
  // operation is the design's newest operation, and finish ends the wait on it.
  operation: undefined as unknown,
  finish: undefined as undefined | ((op: unknown) => void),
  series: [] as unknown[],
  listedArchived: [] as boolean[],
  refuseDelete: "",
  archivedUpdates: [] as unknown[],
  libs: [] as unknown[],
  removedArtifacts: [] as string[],
  seriesProject: "",
  project: undefined as unknown,
}));
vi.mock("./api.js", () => ({
  designClient: () => ({
    listDesigns: async (req: { showArchived?: boolean }) => {
      if (fake.listError) throw fake.listError;
      fake.listedArchived.push(req?.showArchived ?? false);
      const all = fake.designs as { archived?: boolean }[];
      return { designs: req?.showArchived ? all : all.filter((d) => !d.archived), unreachable: [], nextPageToken: "" };
    },
    getDesign: async (req: { name: string }) => fake.byName[req.name] ?? fake.design,
    syncDesign: async (req: unknown) => {
      fake.synced.push(req);
      return { artifacts: [] };
    },
    listArtifacts: async () => ({ artifacts: fake.artifacts, nextPageToken: "" }),
    deleteArtifact: async (req: { name: string }) => {
      fake.removedArtifacts.push(req.name);
      return {};
    },
    listDesignRevisions: async (req: { source?: number }) => {
      if (req.source) fake.tagLists.push(req);
      return { revisions: req.source ? fake.tags : fake.revisions, nextPageToken: "" };
    },
    createDesign: async (req: { designId: string }) => {
      fake.madeDesigns.push(req);
      return create(DesignSchema, { name: `designs/${req.designId || "dnew"}` });
    },
    importDesignFiles: async () => ({ unread: [] }),
    deleteDesign: async (req: { force?: boolean }) => {
      if (fake.refuseDelete && !req.force) throw new ConnectError(fake.refuseDelete, Code.FailedPrecondition);
      fake.deletedDesigns.push(req);
      return {};
    },
    updateDesign: async (req: { design: { archived?: boolean } }) => {
      fake.archivedUpdates.push(req);
      return create(DesignSchema, { ...(fake.design as object), ...req.design });
    },
    linkArtifact: async (req: { name: string; source: { mount: string; path: string; ref: string }; allowMissing: boolean }) => {
      if (fake.linkError) throw fake.linkError;
      fake.linked.push({ name: req.name, mount: req.source.mount, path: req.source.path, ref: req.source.ref, allowMissing: req.allowMissing });
      return create(ArtifactSchema, { name: req.name });
    },
    updateArtifact: async (req: { artifact: { name: string; files: { path: string }[] }; allowMissing: boolean; expectType?: number }) => {
      fake.updated.push({ name: req.artifact.name, paths: req.artifact.files.map((f) => f.path), allowMissing: req.allowMissing, expectType: req.expectType });
      return create(ArtifactSchema, { name: req.artifact.name });
    },
    unlinkArtifact: async (req: unknown) => {
      fake.unlinked.push(req);
      return create(ArtifactSchema, {});
    },
    listReports: async () => ({ reports: (fake.reports as { results?: unknown }[]).map((r) => ({ ...r, results: undefined })), nextPageToken: "" }),
    getReport: async (req: { name: string }) => (fake.reports as { name: string }[]).find((r) => r.name === req.name),
    createReport: async (req: unknown) => {
      fake.created.push(req);
      const made = create(ReportSchema, { name: "designs/bb/reports/new", ruleSets: ["rulesets/house"] });
      fake.reports = [made, ...fake.reports];
      return made;
    },
  }),
  ruleSetClient: () => ({ listRuleSets: async () => ({ ruleSets: fake.packs, nextPageToken: "" }) }),
  libraryClient: () => ({ listLibraries: async () => ({ libraries: fake.libs, nextPageToken: "" }) }),
  projectClient: () => ({
    listProjects: async () => ({ projects: [], nextPageToken: "" }),
    listSeries: async () => ({ series: fake.series, nextPageToken: "" }),
    getSeries: async (req: { name: string }) => ({ name: req.name, project: fake.seriesProject }),
    getProject: async () => {
      if (!fake.project) throw new Error("no project");
      return fake.project;
    },
  }),
  uploadsClient: () => ({}),
  operationsClient: () => ({
    listOperations: async () => ({ operations: fake.operation ? [fake.operation] : [] }),
    waitOperation: () => new Promise((resolve) => (fake.finish = resolve)),
  }),
  serverClient: () => ({ getServerInfo: async () => ({ features: fake.features }) }),
  workspaceClient: () => ({
    listMounts: async () => ({ mounts: fake.mounts, prunedMounts: 0, canCreateMounts: false, signInUrl: "" }),
    listDir: async (req: { uri: string }) => ({ entries: fake.dirs[req.uri] ?? [] }),
  }),
  connectionClient: () => ({ listConnections: async () => ({ connections: [] }) }),
}));

function mount(island: (el: HTMLElement) => { activate: () => void }) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  island(el).activate();
  return el;
}

beforeEach(() => {
  document.body.replaceChildren();
  fake.designs = [];
  fake.series = [];
  fake.listedArchived = [];
  fake.refuseDelete = "";
  fake.archivedUpdates = [];
  fake.artifacts = [];
  fake.design = undefined;
  fake.byName = {};
  fake.listError = undefined;
  fake.operation = undefined;
  fake.finish = undefined;
  fake.reports = [];
  fake.packs = [];
  fake.created = [];
  fake.synced = [];
  fake.linked = [];
  fake.unlinked = [];
  fake.madeDesigns = [];
  fake.deletedDesigns = [];
  fake.linkError = undefined;
  fake.revisions = [];
  fake.tags = [];
  fake.tagLists = [];
  fake.mounts = [];
  fake.dirs = {};
  fake.features = ["design_files", "design_import", "design_store", "grpc"];
  fake.updated = [];
  fake.libs = [];
  fake.removedArtifacts = [];
  fake.seriesProject = "";
  fake.project = undefined;
  forgetFeatures();
});

describe("the library list", () => {
  it("heads each series with its title, and shows archived designs on request", async () => {
    fake.series = [create(SeriesSchema, { name: "series/sdv0", title: "DV0" })];
    fake.designs = [
      create(DesignSchema, { name: "designs/d1", series: "series/sdv0", revision: 1 }),
      create(DesignSchema, { name: "designs/d2", series: "series/sdv0", revision: 2, archived: true }),
    ];
    const el = mount((e) => libraryIsland(e, null));
    await vi.waitFor(() => expect(el.querySelector(".lb-series h2 a")?.textContent).toBe("DV0"));
    expect(el.querySelector(".lb-series h2 a")?.getAttribute("href")).toBe("/series/sdv0");
    expect(el.querySelectorAll(".lb-row").length).toBe(1);
    (el.querySelector("[data-testid=show-archived]") as HTMLInputElement).click();
    await vi.waitFor(() => expect(el.querySelectorAll(".lb-row").length).toBe(2));
    expect(fake.listedArchived).toContain(true);
    expect(el.querySelector('[data-design="designs/d2"] .lb-archived')?.textContent).toBe("archived");
  });

  it("groups designs by series, shows each one's revision under its title, and offers View and Details", async () => {
    fake.designs = [
      create(DesignSchema, { name: "designs/bb-1.1.2", title: "Rev 1.1.2", series: "series/sbb", revision: 1, entryUri: "mount://store/bb-1.1.2/schematic/bb.kicad_sch" }),
      create(DesignSchema, { name: "designs/bb-1.1.3", title: "Rev 1.1.3", series: "series/sbb", revision: 2, entryUri: "mount://store/bb-1.1.3/schematic/bb.kicad_sch" }),
      create(DesignSchema, { name: "designs/draft", title: "" }),
    ];
    const el = mount((e) => libraryIsland(e, null));
    await vi.waitFor(() => expect(el.querySelectorAll(".lb-row").length).toBe(3));
    const series = [...el.querySelectorAll(".lb-series")].map((s) => (s as HTMLElement).dataset.series);
    expect(series).toEqual(["series/sbb", ""]);
    // agni issue 2568: the revision sits in the small line under the title, after the design's id.
    const revisions = [...el.querySelectorAll(".lb-row")].map((r) => r.querySelector(".lb-rev")?.textContent ?? "");
    expect(revisions).toEqual(["@1", "@2", ""]);
    expect(el.querySelector('[data-design="designs/bb-1.1.3"] .lb-id')?.textContent).toBe("bb-1.1.3 · @2");
    expect(el.querySelector('[data-design="designs/bb-1.1.3"] .lb-revision')).toBeNull();
    // agni issue 2568: each row has a View and a Details button, and the title is plain text.
    const view = el.querySelector('[data-design="designs/bb-1.1.3"] a.lb-view') as HTMLAnchorElement;
    expect(view.textContent).toBe("View");
    expect(view.getAttribute("href")).toBe("/designs/bb-1.1.3/view");
    const details = el.querySelector('[data-design="designs/bb-1.1.3"] a.lb-details') as HTMLAnchorElement;
    expect(details.textContent).toBe("Details");
    expect(details.getAttribute("href")).toBe("/designs/bb-1.1.3");
    expect(el.querySelector('[data-design="designs/bb-1.1.3"] .lb-label')?.closest("a")).toBeNull();
    expect(el.querySelector('[data-design="designs/draft"] a.lb-open')).toBeNull();
    // A design with nothing to open offers Details, and a View turned off that says why.
    const off = el.querySelector('[data-design="designs/draft"] button.lb-view') as HTMLButtonElement;
    expect(off.disabled).toBe(true);
    expect(off.title).toBe("Nothing to open yet. Add the design's files on its page.");
    expect(el.querySelector('[data-design="designs/draft"] a.lb-view')).toBeNull();
    expect(el.querySelector('[data-design="designs/draft"] a.lb-details')?.getAttribute("href")).toBe("/designs/draft");
  });

  // agni issue 2186: the list leads, and a New button opens the forms in a dialog.
  // agni issue 2568: the dialog opens on the new-design form itself, and GitHub is one button away.
  it("shows no form until New opens a dialog on the new-design form, with GitHub one button away", async () => {
    fake.designs = [];
    const el = mount((e) => libraryIsland(e, null));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="library-status"]')?.textContent).toBe("No designs yet. Press New to add one."));
    const q = (sel: string) => el.querySelector(sel) as HTMLElement | null;
    expect(q('[data-testid="new-design"]')).toBeNull();
    expect(q('[data-testid="import-design"]')).toBeNull();
    expect(q('[data-testid="new-dialog"]')).toBeNull();

    await vi.waitFor(() => expect((q('[data-testid="new-btn"]') as HTMLButtonElement).disabled).toBe(false));
    q('[data-testid="new-btn"]')!.click();
    expect(q('[data-testid="new-dialog"]')?.getAttribute("role")).toBe("dialog");
    expect(q('[data-testid="new-design"] h2')?.textContent).toBe("New design");
    expect(q('[data-testid="new-design"] [data-testid="new-files"]')).not.toBeNull();
    expect(q('[data-testid="new-design"] button.lb-submit')?.textContent).toBe("Create");
    expect([...el.querySelectorAll<HTMLElement>("[data-source]")].map((b) => b.dataset.source)).toEqual(["github"]);

    q('[data-source="github"]')!.click();
    expect(q('[data-testid="import-design"]')).not.toBeNull();
    expect(q('[data-testid="new-design"]')).toBeNull();
    q('[data-action="back"]')!.click();
    expect(q('[data-testid="new-design"]')).not.toBeNull();
    expect(q('[data-action="back"]'), "the form itself has nowhere to go back to").toBeNull();

    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" }));
    expect(q('[data-testid="new-dialog"]'), "Escape closes it").toBeNull();

    q('[data-testid="new-btn"]')!.click();
    q('[data-testid="new-dialog"]')!.click();
    expect(q('[data-testid="new-dialog"]'), "a click inside leaves it open").not.toBeNull();
    q('[data-testid="new-backdrop"]')!.click();
    expect(q('[data-testid="new-dialog"]'), "a click on the backdrop closes it").toBeNull();

    q('[data-testid="new-btn"]')!.click();
    q('[data-action="cancel"]')!.click();
    expect(q('[data-testid="new-dialog"]'), "Cancel closes it").toBeNull();
  });

  // agni issue 2202: the page asks the server what it keeps as it loads.
  it("says up front when the server keeps no designs, and turns New off", async () => {
    fake.features = ["grpc", "snapshot_recovery"];
    const el = mount((e) => libraryIsland(e, null));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="library-status"]')?.textContent).toBe(noStore));
    const nb = el.querySelector('[data-testid="new-btn"]') as HTMLButtonElement;
    expect(nb.disabled).toBe(true);
    expect(nb.title).toBe(noStore);
  });

  it("turns off the choices a store with no uploads can't make, and keeps an empty design", async () => {
    fake.features = ["design_store"];
    const el = mount((e) => libraryIsland(e, null));
    const nb = () => el.querySelector('[data-testid="new-btn"]') as HTMLButtonElement;
    await vi.waitFor(() => expect(nb().disabled).toBe(false));
    expect(el.querySelector('[data-testid="library-status"]')?.textContent).toBe("No designs yet. Press New to add one.");
    nb().click();
    const form = el.querySelector('[data-testid="new-design"]') as HTMLElement;
    expect(form.querySelector('[data-testid="new-files"]')).toBeNull();
    expect(form.querySelector('[data-testid="new-no-files"]')?.textContent).toBe(noFiles);
    expect((form.querySelector("button.lb-submit") as HTMLButtonElement).disabled).toBe(false);
    const github = el.querySelector('[data-source="github"]') as HTMLButtonElement;
    expect(github.disabled).toBe(true);
    expect(github.title).toBe(noImport);
  });

  // agni issue 2203: New asks for the design's names alone, and its page adds the artifacts.
  // agni issue 2568: it asks for no id, and series and predecessor wait under More.
  it("makes an empty design with no id, from a title, and a series and predecessor under More", async () => {
    fake.series = [create(SeriesSchema, { name: "series/sdv0", title: "DV0", latestRevision: 2 }), create(SeriesSchema, { name: "series/sram", title: "RAM controller" })];
    fake.design = create(DesignSchema, { name: "designs/d2" });
    const el = mount((e) => libraryIsland(e, null));
    const q = (sel: string) => el.querySelector(sel) as HTMLElement | null;
    await vi.waitFor(() => expect((q('[data-testid="new-btn"]') as HTMLButtonElement).disabled).toBe(false));
    q('[data-testid="new-btn"]')!.click();
    const form = q('[data-testid="new-design"]')!;
    expect(form.querySelector('input[name="id"]')).toBeNull();
    const more = form.querySelector('details[data-testid="new-more"]') as HTMLDetailsElement;
    expect(more.open).toBe(false);
    expect(more.querySelector('select[name="series"]')).not.toBeNull();
    expect(more.querySelector('input[name="predecessor"]')).not.toBeNull();
    const submit = form.querySelector("button.lb-submit") as HTMLButtonElement;
    expect(submit.textContent).toBe("Create");
    set(form.querySelector('input[name="title"]'), "Bring-up board");
    await vi.waitFor(() => expect(form.querySelectorAll('select[name="series"] option').length).toBe(3));
    set(form.querySelector('input[name="find-series"]'), "dv");
    await vi.waitFor(() => expect([...form.querySelectorAll('select[name="series"] option')].map((o) => (o as HTMLOptionElement).value)).toEqual(["", "series/sdv0"]));
    set(form.querySelector('select[name="series"]'), "series/sdv0", "change");
    set(form.querySelector('input[name="predecessor"]'), "series/sdv0@2");
    await vi.waitFor(() => expect(submit.disabled).toBe(false));
    submit.click();
    await vi.waitFor(() => expect(fake.madeDesigns).toHaveLength(1));
    expect(fake.madeDesigns).toEqual([{ designId: "", design: { title: "Bring-up board", series: "series/sdv0", predecessor: "designs/d2" } }]);
  });

  // agni issue 2568: a picked folder fills the title a person left empty.
  it("titles a design from its folder's name when the title is left empty", async () => {
    const el = mount((e) => libraryIsland(e, null));
    const q = (sel: string) => el.querySelector(sel) as HTMLElement | null;
    await vi.waitFor(() => expect((q('[data-testid="new-btn"]') as HTMLButtonElement).disabled).toBe(false));
    q('[data-testid="new-btn"]')!.click();
    const form = q('[data-testid="new-design"]')!;
    const input = form.querySelector('[data-testid="new-files-folder"]') as HTMLInputElement;
    const file = new File(["x"], "jetson-cut.kicad_sch");
    Object.defineProperty(file, "webkitRelativePath", { value: "jetson-cut/jetson-cut.kicad_sch" });
    Object.defineProperty(input, "files", { value: [file], configurable: true });
    input.dispatchEvent(new Event("change"));
    await vi.waitFor(() => expect(form.querySelector('[data-testid="new-picked"]')).not.toBeNull());
    expect((form.querySelector('input[name="title"]') as HTMLInputElement).placeholder).toBe("jetson-cut");
    const submit = form.querySelector("button.lb-submit") as HTMLButtonElement;
    expect(submit.textContent).toBe("Create and upload");
    submit.click();
    await vi.waitFor(() => expect(fake.madeDesigns).toHaveLength(1));
    expect(fake.madeDesigns).toEqual([{ designId: "", design: { title: "jetson-cut", series: "", predecessor: "" } }]);
  });

  it("says when the server keeps no designs", () => {
    const err = new ConnectError("this server keeps no designs; start it with --store", Code.FailedPrecondition);
    expect(explain(err)).toMatch(/Start it with --store and --uploads/);
    expect(explain(new ConnectError("no design designs/x", Code.NotFound))).toBe("no design designs/x");
  });
});

describe("a design's page", () => {
  it("lists a stored design's artifacts with their types", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb", title: "Baseboard", entryUri: "mount://store/bb/schematic/bb.kicad_sch", artifacts: ["designs/bb/artifacts/board", "designs/bb/artifacts/schematic"] });
    fake.artifacts = [
      create(ArtifactSchema, { name: "designs/bb/artifacts/board", type: ArtifactType.BOARD, entry: "bb.kicad_pcb", files: [{ path: "bb.kicad_pcb" }] }),
      create(ArtifactSchema, { name: "designs/bb/artifacts/schematic", type: ArtifactType.SCHEMATIC, entry: "bb.kicad_sch", files: [{ path: "bb.kicad_sch" }, { path: "power.kicad_sch" }] }),
    ];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelectorAll("tr[data-artifact]").length).toBe(2));
    const rows = [...el.querySelectorAll("tr[data-artifact]")].map((r) => [...r.querySelectorAll("td")].slice(0, 4).map((td) => td.textContent));
    expect(rows).toEqual([
      ["board", "board", "bb.kicad_pcb", "1"],
      ["schematic", "schematic", "bb.kicad_sch", "2"],
    ]);
    expect(el.querySelector(".lb-title")?.textContent).toBe("Baseboard");
  });

  it("names each artifact's source, and offers a sync when a newer version waits at it", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb", artifacts: ["designs/bb/artifacts/notes", "designs/bb/artifacts/schematic"] });
    fake.artifacts = [
      create(ArtifactSchema, { name: "designs/bb/artifacts/notes", type: ArtifactType.OTHER, files: [{ path: "notes.md" }], source: { mount: "uploads" } }),
      create(ArtifactSchema, {
        name: "designs/bb/artifacts/schematic",
        type: ArtifactType.SCHEMATIC,
        entry: "bb.kicad_sch",
        files: [{ path: "bb.kicad_sch" }],
        source: { mount: "board", path: "hw/bb.kicad_sch", ref: "main", follow: true, version: "3411086e6d6ad2384d0609c53cd6b96323f97c24", readHash: "sha256:ab", newerVersion: "8e087f4f946a925041380699dcde51ae8519f621" },
      }),
    ];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelectorAll("tr[data-artifact]").length).toBe(2));
    const source = (id: string) => el.querySelector(`tr[data-artifact="${id}"] .lb-source`)?.textContent;
    expect(source("notes")).toBe("uploaded");
    expect(source("schematic")).toBe("board/hw/bb.kicad_sch@main at 3411086e6d6a, followed newer at the source: 8e087f4f946a Sync Move Unlink");
    expect(el.querySelector('[data-testid="sync-notes"]')).toBeNull();
    (el.querySelector('[data-testid="sync-schematic"]') as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.synced).toEqual([{ name: "designs/bb", artifacts: ["schematic"] }]));
  });

  it("offers to add an artifact to an empty design, from an upload or a link", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb" });
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="no-artifacts"]')?.textContent).toMatch(/No artifacts yet/));
    const add = el.querySelector('[data-testid="add-artifact"]')!;
    expect(add.querySelector('[data-testid="import-files"]')).not.toBeNull();
    expect(add.querySelector('[data-testid="link-artifact"]')).not.toBeNull();
    // agni issue 2568: an empty design has nothing else to do, so Add files starts open.
    expect((add as HTMLDetailsElement).open).toBe(true);
  });

  // agni issue 2568: the page leads with Open in viewer. Add files is one closed control, and each
  // artifact's row replaces or deletes it with two small controls.
  it("leads with Open in viewer, keeps Add files closed, and replaces an artifact from its row", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb", title: "Baseboard", entryUri: "mount://store/bb/schematic/bb.kicad_sch" });
    fake.artifacts = [create(ArtifactSchema, { name: "designs/bb/artifacts/schematic", type: ArtifactType.SCHEMATIC, entry: "bb.kicad_sch", files: [{ path: "bb.kicad_sch" }] })];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelectorAll("tr[data-artifact]").length).toBe(1));
    const open = el.querySelector(".lb-title + .lb-head .lb-open-main") as HTMLAnchorElement;
    expect(open?.textContent).toBe("Open in viewer");
    expect(open.getAttribute("href")).toBe("/designs/bb/view");
    expect(el.querySelector('[data-testid="slots"]')).toBeNull();
    const add = el.querySelector('details[data-testid="add-artifact"]') as HTMLDetailsElement;
    expect(add.open).toBe(false);
    expect(add.querySelector("summary")?.textContent).toBe("Add files…");
    const replace = el.querySelector('tr[data-artifact="schematic"] details.lb-replace') as HTMLDetailsElement;
    expect(replace.open).toBe(false);
    expect(replace.querySelector("summary")?.textContent).toBe("Replace…");
    const input = replace.querySelector('[data-testid="replace-schematic-files"]') as HTMLInputElement;
    Object.defineProperty(input, "files", { value: [new File(["x"], "bb2.kicad_sch")], configurable: true });
    input.dispatchEvent(new Event("change"));
    await vi.waitFor(() => expect(fake.updated).toEqual([{ name: "designs/bb/artifacts/schematic", paths: ["bb2.kicad_sch"], allowMissing: true, expectType: undefined }]));
  });

  // agni issues 2205 and 2218: a design reads one netlist, schematic and board, so each is a slot. An
  // empty slot adds an artifact named for it, and a full one replaces the artifact it holds.
  // agni issue 2318: a page opened while the design is prepared, as after a refresh mid-upload, says
  // how it stands until the preparation is done.
  it("picks up a preparation still running when the page opens", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb" });
    fake.operation = create(OperationSchema, { name: "operations/1-a", design: "designs/bb", state: OperationState.RUNNING, producers: 2, producersDone: 1 });
    const el = mount((e) => designIsland(e, null, "bb"));
    const line = () => el.querySelector('[data-testid="preparing"]')?.textContent;
    await vi.waitFor(() => expect(line()).toBe("Preparing the design, 1 of 2 kinds of parts made…"));
    await vi.waitFor(() => expect(fake.finish).toBeDefined());
    fake.finish!(create(OperationSchema, { name: "operations/1-a", design: "designs/bb", state: OperationState.DONE, producers: 2, producersDone: 2 }));
    await vi.waitFor(() => expect(line()).toBeUndefined());
  });

  it("says nothing of a preparation that finished before the page opened", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb" });
    fake.operation = create(OperationSchema, { name: "operations/1-a", design: "designs/bb", state: OperationState.FAILED, error: "old" });
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="design-page"]')).not.toBeNull());
    await new Promise((r) => setTimeout(r, 20));
    expect(el.querySelector('[data-testid="preparing"]')).toBeNull();
  });

  // agni issues 2205 and 2218: a design reads one netlist, schematic and board. Add files into a kind
  // the design holds replaces that artifact, and into one it lacks adds an artifact named for it.
  it("adds a kind the design lacks, and replaces in place a kind it holds", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb", artifacts: ["designs/bb/artifacts/pcb"] });
    fake.artifacts = [create(ArtifactSchema, { name: "designs/bb/artifacts/pcb", type: ArtifactType.BOARD, entry: "bb.kicad_pcb", files: [{ path: "bb.kicad_pcb" }] })];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelectorAll("tr[data-artifact]").length).toBe(1));
    const hint = () => el.querySelector('[data-testid="artifact-kind-hint"]')?.textContent;
    const pick = (k: string, name: string) => {
      set(el.querySelector('[data-testid="artifact-kind"]'), k, "change");
      const input = el.querySelector('[data-testid="add-files-files"]') as HTMLInputElement;
      Object.defineProperty(input, "files", { value: [new File(["x"], name)], configurable: true });
      input.dispatchEvent(new Event("change"));
    };
    set(el.querySelector('[data-testid="artifact-kind"]'), "board", "change");
    await vi.waitFor(() => expect(hint()).toMatch(/It replaces pcb\.$/));
    pick("board", "glasgow.kicad_pcb");
    await vi.waitFor(() => expect(fake.updated).toEqual([{ name: "designs/bb/artifacts/pcb", paths: ["glasgow.kicad_pcb"], allowMissing: true, expectType: ArtifactType.BOARD }]));
    set(el.querySelector('[data-testid="artifact-kind"]'), "schematic", "change");
    await vi.waitFor(() => expect(hint()).toMatch(/It is added as schematic\.$/));
    pick("schematic", "glasgow.kicad_sch");
    await vi.waitFor(() => expect(fake.updated[1]).toEqual({ name: "designs/bb/artifacts/schematic", paths: ["glasgow.kicad_sch"], allowMissing: true, expectType: ArtifactType.SCHEMATIC }));
  });

  it("offers a folder only for a kind that can be one", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb" });
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="artifact-kind"]')).not.toBeNull());
    const kinds = [...el.querySelectorAll('[data-testid="artifact-kind"] option')].map((o) => (o as HTMLOptionElement).value);
    expect(kinds).toEqual(["folder", "schematic", "board", "netlist", "symbols", "other"]);
    const folder = () => el.querySelector('[data-testid="add-files-choose-folder"]');
    expect(folder()).not.toBeNull();
    set(el.querySelector('[data-testid="artifact-kind"]'), "netlist", "change");
    await vi.waitFor(() => expect(folder()).toBeNull());
    set(el.querySelector('[data-testid="artifact-kind"]'), "other", "change");
    await vi.waitFor(() => expect(folder()).toBeNull());
    set(el.querySelector('[data-testid="artifact-kind"]'), "board", "change");
    await vi.waitFor(() => expect(folder()).not.toBeNull());
  });

  it("offers no picker for a kind the design holds as a linked artifact", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb", artifacts: ["designs/bb/artifacts/schematic"] });
    fake.artifacts = [create(ArtifactSchema, { name: "designs/bb/artifacts/schematic", type: ArtifactType.SCHEMATIC, entry: "bb.kicad_sch", files: [{ path: "bb.kicad_sch" }], source: { mount: "board", path: "hw", readHash: "sha256:ab" } })];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="artifact-kind"]')).not.toBeNull());
    set(el.querySelector('[data-testid="artifact-kind"]'), "schematic", "change");
    await vi.waitFor(() => expect(el.querySelector('[data-testid="import-files"]')?.textContent).toContain("Unlink it"));
    expect(el.querySelector('[data-testid="add-files-files"]')).toBeNull();
    expect(el.querySelector('tr[data-artifact="schematic"] [data-testid="replace-schematic-files"]')).toBeNull();
  });

  it("says a store with no uploads adds no artifacts, and offers no replace", async () => {
    fake.features = ["design_store"];
    fake.design = create(DesignSchema, { name: "designs/bb", artifacts: ["designs/bb/artifacts/board"] });
    fake.artifacts = [create(ArtifactSchema, { name: "designs/bb/artifacts/board", type: ArtifactType.BOARD, entry: "bb.kicad_pcb", files: [{ path: "bb.kicad_pcb" }] })];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="add-artifact"]')?.textContent).toContain(noFiles));
    expect(el.querySelector('[data-testid="import-files"]')).toBeNull();
    expect(el.querySelector('[data-testid="link-artifact"]')).toBeNull();
    expect(el.querySelector('[data-testid="replace-board"]')).toBeNull();
  });

  it("shows a mounted design as read-only", async () => {
    fake.design = create(DesignSchema, { name: "designs/gateway", entryUri: "mount://tut/designs/gateway/gateway.edn", readOnly: true });
    const el = mount((e) => designIsland(e, null, "gateway"));
    await vi.waitFor(() => expect(el.textContent).toMatch(/declared in a mounted folder/));
    expect(el.querySelector('[data-testid="artifacts"]')).toBeNull();
    expect(el.querySelector('[data-testid="import-files"]')).toBeNull();
  });
});

// agni issue 2568: a design's page picks among its series' revisions in place, so the viewer is one
// click from the list and no revision needs a page of its own to reach it.
describe("a design's revisions on its page", () => {
  const rev = (id: string, n: number, title: string) => create(DesignSchema, { name: `designs/${id}`, title, series: "series/sdv0", revision: n, entryUri: `mount://uploads/${id}/x/schematic/a.kicad_sch` });

  it("picks another revision of the series in place, and opens that one in the viewer", async () => {
    fake.designs = [rev("d1", 1, "DV0 r1"), rev("d2", 2, "DV0 r2")];
    fake.byName = { "designs/d1": fake.designs[0], "designs/d2": fake.designs[1] };
    window.history.replaceState(null, "", "/designs/d2");
    const el = mount((e) => designIsland(e, null, "d2"));
    const picker = () => el.querySelector('select[data-testid="revision-picker"]') as HTMLSelectElement;
    await vi.waitFor(() => expect(picker()?.options.length).toBe(2));
    expect([...picker().options].map((o) => [o.value, o.textContent])).toEqual([
      ["d2", "@2 DV0 r2"],
      ["d1", "@1 DV0 r1"],
    ]);
    expect(picker().value).toBe("d2");
    expect(el.querySelector('[data-testid="open-viewer"]')?.getAttribute("href")).toBe("/designs/d2/view");
    set(picker(), "d1", "change");
    await vi.waitFor(() => expect(el.querySelector(".lb-title")?.textContent).toBe("DV0 r1"));
    expect(el.querySelector('[data-testid="open-viewer"]')?.getAttribute("href")).toBe("/designs/d1/view");
    expect(window.location.pathname).toBe("/designs/d1");
    expect(picker().value).toBe("d1");
  });

  it("uploads the series' next revision from the page, and picks it", async () => {
    fake.designs = [rev("d1", 1, "DV0 r1")];
    fake.byName = { "designs/d1": fake.designs[0], "designs/dnew": rev("dnew", 2, "r2") };
    const el = mount((e) => designIsland(e, null, "d1"));
    const form = () => el.querySelector('[data-testid="next-revision"]') as HTMLElement;
    // agni issue 2660: New revision opens a modal holding the upload.
    await vi.waitFor(() => expect(el.querySelector("[data-action=new-revision]")).not.toBeNull());
    expect(form()).toBeNull();
    (el.querySelector("[data-action=new-revision]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector('[data-testid="new-revision"] [data-testid="next-revision"]')).not.toBeNull());
    const input = form().querySelector('[data-testid="next-files-files"]') as HTMLInputElement;
    Object.defineProperty(input, "files", { value: [new File(["x"], "a.kicad_sch")], configurable: true });
    input.dispatchEvent(new Event("change"));
    await vi.waitFor(() => expect(form().querySelector('[data-testid="next-picked"]')).not.toBeNull());
    (form().querySelector("button[type=submit]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.madeDesigns).toEqual([{ designId: "", design: { title: "", series: "series/sdv0", predecessor: "" } }]));
    await vi.waitFor(() => expect(el.querySelector(".lb-title")?.textContent).toBe("r2"));
    expect(window.location.pathname).toBe("/designs/dnew");
  });
});

// agni issue 2660: a design's page shows what it reads under, and edits its title and libraries in a
// modal. A file's Remove asks first.
describe("a design's page, read-only with Edit design", () => {
  it("says which libraries it reads under, its project's defaults first", async () => {
    fake.seriesProject = "projects/jetson";
    fake.design = create(DesignSchema, { name: "designs/d1", title: "DV0 r1", series: "series/sdv0", revision: 1, libraries: ["libraries/house"] });
    const el = mount((e) => designIsland(e, null, "d1"));
    await vi.waitFor(() => expect(el.querySelector("[data-testid=reads-under] a[href='/projects/jetson']")).not.toBeNull());
    expect([...el.querySelectorAll("[data-testid=reads-under-own] li")].map((li) => (li as HTMLElement).dataset.library)).toEqual(["libraries/house"]);
  });

  // agni issue 2678: it lists what the design reads under by kind, each from the design or its project.
  it("lists each kind it reads under, from the design or its project", async () => {
    fake.seriesProject = "projects/jetson";
    fake.project = { name: "projects/jetson", readConfig: { lexicon: "lexicons/house", bomMapping: "bomMappings/team", partList: "", symbolPacks: [] } };
    fake.design = create(DesignSchema, { name: "designs/d1", title: "DV0 r1", series: "series/sdv0", revision: 1, readConfig: { lexicon: "lexicons/board" } });
    const el = mount((e) => designIsland(e, null, "d1"));
    await vi.waitFor(() => expect(el.querySelector("[data-testid=reads-under-config] [data-kind='BOM mapping']")).not.toBeNull());
    const rows = [...el.querySelectorAll("[data-testid=reads-under-config] tr")].map((tr) => [...tr.children].map((td) => td.textContent).join("|"));
    expect(rows).toEqual(["Lexicon|lexicons/board|its own", "BOM mapping|bomMappings/team|from its project"]);
    expect(el.querySelector("[data-testid=reads-under-config] a")?.getAttribute("href")).toBe("/lexicons/board");
  });

  it("saves its title and libraries together from Edit design", async () => {
    fake.libs = [create(LibrarySchema, { name: "libraries/house" }), create(LibrarySchema, { name: "libraries/esd", title: "ESD" })];
    fake.design = create(DesignSchema, { name: "designs/d1", title: "DV0 r1", libraries: ["libraries/house"] });
    const el = mount((e) => designIsland(e, null, "d1"));
    await vi.waitFor(() => expect(el.querySelector("[data-action=edit-design]")).not.toBeNull());
    expect(el.querySelector("[data-testid=design-info]")).toBeNull();
    (el.querySelector("[data-action=edit-design]") as HTMLButtonElement).click();
    const modal = el.querySelector("[data-testid=design-info]")!;
    set(modal.querySelector("[name=title]"), "DV0 bring-up");
    await vi.waitFor(() => expect(modal.querySelector("[data-testid=add-design-library] select")).not.toBeNull());
    set(modal.querySelector("[data-testid=add-design-library] select"), "libraries/esd", "change");
    (modal.querySelector("[data-testid=add-design-library] button") as HTMLButtonElement).click();
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.archivedUpdates.length).toBe(1));
    expect(fake.archivedUpdates[0]).toEqual({ design: { name: "designs/d1", title: "DV0 bring-up", libraries: ["libraries/house", "libraries/esd"] }, updateMask: { paths: ["title", "libraries"] } });
  });

  it("asks before it removes a file", async () => {
    fake.design = create(DesignSchema, { name: "designs/d1", title: "DV0 r1" });
    fake.artifacts = [create(ArtifactSchema, { name: "designs/d1/artifacts/schematic", type: ArtifactType.SCHEMATIC })];
    const el = mount((e) => designIsland(e, null, "d1"));
    await vi.waitFor(() => expect(el.querySelector("[data-artifact=schematic] [data-action=remove]")).not.toBeNull());
    (el.querySelector("[data-artifact=schematic] [data-action=remove]") as HTMLButtonElement).click();
    const confirm = el.querySelector("[data-testid=confirm-remove]")!;
    expect(confirm.querySelector(".lb-title")?.textContent).toBe("Remove schematic?");
    expect(fake.removedArtifacts).toEqual([]);
    (confirm as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.removedArtifacts).toEqual(["designs/d1/artifacts/schematic"]));
  });
});

// set changes a control as a person would, and tells Solid.
function set(el: Element | null, value: string, event = "input") {
  const c = el as HTMLInputElement | HTMLSelectElement;
  c.value = value;
  c.dispatchEvent(new Event(event, { bubbles: true }));
}

describe("linking a design to a mount (agni issue 1727)", () => {
  const linkedSchematic = (source: Record<string, unknown>) =>
    create(ArtifactSchema, { name: "designs/bb/artifacts/schematic", type: ArtifactType.SCHEMATIC, entry: "bb.kicad_sch", files: [{ path: "bb.kicad_sch" }], source: { mount: "board", path: "hw/bb.kicad_sch", readHash: "sha256:ab", ...source } });

  it("moves a pinned artifact to another ref, unlinks it, and says who it opens for", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb" });
    fake.artifacts = [linkedSchematic({ ref: "1.1.2", version: "3411086e6d6ad2384d0609c53cd6b96323f97c24", accessSource: "github://acme/board" })];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="move-schematic"]')).not.toBeNull());
    expect(el.querySelector('tr[data-artifact="schematic"] .lb-access')?.textContent).toBe(" · opens for who can read github://acme/board");
    // A pinned artifact with nothing newer has nothing to sync.
    expect(el.querySelector('[data-testid="sync-schematic"]')).toBeNull();
    const move = el.querySelector('[data-testid="move-schematic"]') as HTMLButtonElement;
    expect(move.disabled).toBe(true);
    set(el.querySelector('[data-testid="ref-schematic"]'), " 1.1.3 ");
    await vi.waitFor(() => expect(move.disabled).toBe(false));
    move.click();
    await vi.waitFor(() => expect(fake.linked).toEqual([{ name: "designs/bb/artifacts/schematic", mount: "board", path: "hw/bb.kicad_sch", ref: "1.1.3", allowMissing: false }]));
    (el.querySelector('[data-testid="unlink-schematic"]') as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.unlinked).toEqual([{ name: "designs/bb/artifacts/schematic" }]));
  });

  it("offers the repo's tags as Move's choices once the field is focused", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb" });
    fake.artifacts = [linkedSchematic({ ref: "1.1.2", version: "3411086e6d6ad2384d0609c53cd6b96323f97c24" })];
    fake.tags = [create(DesignRevisionSchema, { name: "designs/bb@1.1.3", refs: ["1.1.3"] }), create(DesignRevisionSchema, { name: "designs/bb@1.1.2", refs: ["1.1.2"], revisionId: "90deab8dd75e" })];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="ref-schematic"]')).not.toBeNull());
    const field = el.querySelector('[data-testid="ref-schematic"]') as HTMLInputElement;
    expect(field.getAttribute("list")).toBe("tags-schematic");
    // Nothing asks for the tags until a person goes to move the artifact.
    expect(fake.tagLists).toEqual([]);
    field.dispatchEvent(new FocusEvent("focus"));
    field.dispatchEvent(new FocusEvent("focus"));
    await vi.waitFor(() => expect([...el.querySelectorAll('[data-testid="tags-schematic"] option')].map((o) => o.getAttribute("value"))).toEqual(["1.1.3", "1.1.2"]));
    expect(fake.tagLists).toEqual([{ parent: "designs/bb", source: 1 }]);
  });

  it("offers a sync on a followed artifact, and no link controls on an uploaded one", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb" });
    fake.artifacts = [create(ArtifactSchema, { name: "designs/bb/artifacts/notes", files: [{ path: "notes.md" }], source: { mount: "uploads" } }), linkedSchematic({ ref: "main", follow: true })];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="sync-schematic"]')).not.toBeNull());
    expect(el.querySelector('tr[data-artifact="notes"] .lb-link-controls')).toBeNull();
    expect(el.querySelector('tr[data-artifact="schematic"] .lb-access')).toBeNull();
    (el.querySelector('[data-testid="sync-schematic"]') as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.synced).toEqual([{ name: "designs/bb", artifacts: ["schematic"] }]));
  });

  it("lists the design's revisions, each opening in the viewer", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb" });
    fake.revisions = [
      create(DesignRevisionSchema, { name: "designs/bb@8e087f4f946a", revisionId: "8e087f4f946a", refs: ["1.1.3"], current: true }),
      create(DesignRevisionSchema, { name: "designs/bb@90deab8dd75e", revisionId: "90deab8dd75e", refs: [], sourceVersions: { schematic: "3411086e6d6ad2384d0609c53cd6b96323f97c24", board: "3411086e6d6ad2384d0609c53cd6b96323f97c24" } }),
    ];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelectorAll("tr[data-revision]").length).toBe(2));
    const rows = [...el.querySelectorAll("tr[data-revision]")].map((r) => [(r as HTMLElement).dataset.revision, r.querySelector("td")?.textContent, r.querySelector("a")?.getAttribute("href")]);
    expect(rows).toEqual([
      ["1.1.3", "1.1.3", "/designs/bb%401.1.3/view"],
      ["90deab8dd75e", "90deab8dd75e", "/designs/bb%4090deab8dd75e/view"],
    ]);
    // A link records its commit in source_versions, not refs, and the row names it once.
    expect(el.querySelector('tr[data-revision="90deab8dd75e"] .lb-versions')?.textContent).toBe("3411086e6d6a");
    expect(el.querySelector('tr[data-revision="1.1.3"]')?.textContent).toMatch(/current/);
  });

  // agni issue 2203: a link adds one artifact to a design from its page, where New once made both.
  it("links an artifact into a design from a file it walks to in a mount, at the mount's ref", async () => {
    fake.mounts = [create(MountSchema, { name: "uploads", kind: MountKind.UPLOADS }), create(MountSchema, { name: "board", kind: MountKind.GITHUB, source: "github://acme/board", ref: "1.1.2" })];
    fake.dirs = {
      [artifactUri("board", "")]: [{ name: "hw", isDir: true }, { name: "README.md", isDir: false, kind: FileKind.UNSPECIFIED }],
      [artifactUri("board", "hw")]: [{ name: "bb.kicad_sch", isDir: false, kind: FileKind.DESIGN }],
    };
    fake.design = create(DesignSchema, { name: "designs/bb" });
    const el = mount((e) => designIsland(e, null, "bb"));
    const form = () => el.querySelector('[data-testid="link-artifact"]') as HTMLDetailsElement;
    await vi.waitFor(() => expect(form()).not.toBeNull());
    form().open = true;
    form().dispatchEvent(new Event("toggle"));
    await vi.waitFor(() => expect(form().querySelectorAll('select[name="mount"] option').length).toBe(2));
    // The uploads mount holds uploads, not sources, so it isn't offered.
    expect([...form().querySelectorAll('select[name="mount"] option')].map((o) => o.textContent)).toEqual(["choose a mount", "board (acme/board)"]);
    set(form().querySelector('select[name="mount"]'), "board", "change");
    await vi.waitFor(() => expect(form().querySelector('button[data-path="hw"]')).not.toBeNull());
    expect(form().querySelector('button[data-path="README.md"]')).toBeNull();
    expect((form().querySelector('input[name="link-ref"]') as HTMLInputElement).value).toBe("1.1.2");
    const submit = form().querySelector("button.lb-submit") as HTMLButtonElement;
    expect(submit.textContent).toBe("Link");
    expect(submit.disabled).toBe(true);
    (form().querySelector('button[data-path="hw"]') as HTMLButtonElement).click();
    await vi.waitFor(() => expect(form().querySelector('button[data-path="hw/bb.kicad_sch"]')).not.toBeNull());
    (form().querySelector('button[data-path="hw/bb.kicad_sch"]') as HTMLButtonElement).click();
    await vi.waitFor(() => expect(submit.disabled).toBe(false));
    expect((form().querySelector('input[name="artifact"]') as HTMLInputElement).value).toBe("schematic");
    expect(form().querySelector('[data-testid="link-picked"]')?.textContent).toBe("Links hw/bb.kicad_sch@1.1.2");
    submit.click();
    await vi.waitFor(() => expect(fake.linked).toHaveLength(1));
    expect(fake.madeDesigns).toEqual([]);
    expect(fake.linked).toEqual([{ name: "designs/bb/artifacts/schematic", mount: "board", path: "hw/bb.kicad_sch", ref: "1.1.2", allowMissing: true }]);
  });

  it("names a picked file's artifact by its kind", () => {
    expect(artifactFor("hw/bb.kicad_sch")).toBe("schematic");
    expect(artifactFor("hw/bb.kicad_pcb")).toBe("board");
    expect(artifactFor("out/bb.NET")).toBe("netlist");
    expect(artifactFor("docs/Bill Of Materials.csv")).toBe("bill-of-materials");
  });
});

describe("the library's filter", () => {
  it("offers no choice of where when every design is kept on the server", async () => {
    fake.designs = [create(DesignSchema, { name: "designs/bb", entryUri: "mount://uploads/bb/r/schematic/bb.kicad_sch" })];
    const el = mount((e) => libraryIsland(e, null));
    await vi.waitFor(() => expect(el.querySelectorAll(".lb-row").length).toBe(1));
    expect(el.querySelector('select[name="where"]')).toBeNull();
  });

  it("narrows the list by text and by where a design is kept", async () => {
    fake.designs = [
      create(DesignSchema, { name: "designs/bb-1.1.3", title: "Baseboard", series: "bb", entryUri: "mount://uploads/bb-1.1.3/r/schematic/bb.kicad_sch" }),
      create(DesignSchema, { name: "designs/gateway", title: "Gateway", uri: "mount://tut/designs/gateway", entryUri: "mount://tut/designs/gateway/gateway.edn", readOnly: true }),
    ];
    const el = mount((e) => libraryIsland(e, null));
    await vi.waitFor(() => expect(el.querySelectorAll(".lb-row").length).toBe(2));
    const shown = () => [...el.querySelectorAll(".lb-row")].map((r) => (r as HTMLElement).dataset.design);
    const where = el.querySelector('select[name="where"]') as HTMLSelectElement;
    expect([...where.options].map((o) => o.textContent)).toEqual(["Kept anywhere", "Kept on this server", "In the mount tut"]);
    where.value = "";
    where.dispatchEvent(new Event("change"));
    await vi.waitFor(() => expect(shown()).toEqual(["designs/bb-1.1.3"]));
    where.value = "tut";
    where.dispatchEvent(new Event("change"));
    await vi.waitFor(() => expect(shown()).toEqual(["designs/gateway"]));
    where.value = "*";
    where.dispatchEvent(new Event("change"));
    const text = el.querySelector('input[name="text"]') as HTMLInputElement;
    text.value = "BASE";
    text.dispatchEvent(new Event("input", { bubbles: true }));
    await vi.waitFor(() => expect(shown()).toEqual(["designs/bb-1.1.3"]));
  });
});

describe("a design's reports", () => {
  it("shows each report as a tab, marks a stale one, and keeps a new one run against the chosen rule set", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb", entryUri: "mount://uploads/bb/r/schematic/bb.kicad_sch" });
    fake.packs = [create(RuleSetSchema, { name: "rulesets/house", title: "House rules" })];
    fake.reports = [
      create(ReportSchema, {
        name: "designs/bb/reports/older",
        libraries: ["libraries/mb"],
        ruleSets: ["rulesets/house"],
        designChanged: true,
        findingCount: 2,
        results: {
          findings: [
            { rule: "bulk-cap", severity: "warning", subject: { kind: "net", ref: "VCC" }, message: "no bulk cap", verdictIds: ["bulk-cap:(net:VCC)"] },
            { rule: "house/naming", severity: "warning", subject: { kind: "net", ref: "x" }, message: "off-convention" },
          ],
        },
      }),
    ];
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector('[data-testid="report-state"]')?.textContent).toBe("run on earlier design files"));
    expect(el.querySelector('[data-rule="bulk-cap"] summary')?.textContent).toBe("warning bulk-cap 1");
    expect(el.querySelector('[data-rule="bulk-cap"] li')?.textContent).toBe("net VCC no bulk cap");
    expect(el.querySelector('[data-rule="bulk-cap"] li a')?.getAttribute("href")).toBe("/designs/bb/view?ruleset=house&verdict=bulk-cap%3A%28net%3AVCC%29&rule=bulk-cap");
    expect(el.querySelector('[data-rule="house/naming"] li a')).toBeNull();
    expect(el.querySelector('[data-testid="report"]')?.getAttribute("data-total")).toBe("2");
    const details = el.querySelector('[data-testid="validate"]') as HTMLDetailsElement;
    details.open = true;
    details.dispatchEvent(new Event("toggle"));
    await vi.waitFor(() => expect(el.querySelector('input[name="ruleset"]')).not.toBeNull());
    const box = el.querySelector('input[name="ruleset"]') as HTMLInputElement;
    box.checked = true;
    box.dispatchEvent(new Event("change"));
    (el.querySelector('[data-testid="validate"] button') as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelectorAll(".lb-tab").length).toBe(2));
    expect(fake.created).toEqual([{ parent: "designs/bb", project: "", report: { ruleSets: ["rulesets/house"] } }]);
    expect(el.querySelector(".lb-tab-on")?.getAttribute("data-report")).toBe("designs/bb/reports/new");
    expect(el.querySelector('[data-testid="report-state"]')?.textContent).toBe("current");
  });
});

describe("findingsByRule", () => {
  it("puts errors first, then the rules with most findings", () => {
    const f = (rule: string, severity: string) => ({ rule, severity }) as Parameters<typeof findingsByRule>[0][number];
    const groups = findingsByRule([f("a", "info"), f("a", "info"), f("b", "warning"), f("c", "error"), f("d", "warning"), f("d", "warning")]);
    expect(groups.map((g) => `${g.rule}:${g.findings.length}`)).toEqual(["c:1", "d:2", "b:1", "a:2"]);
  });
});

describe("createAndUpload", () => {
  it("deletes a design it made when the upload fails, and passes the error on", async () => {
    const deleted: string[] = [];
    const c = {
      createDesign: async ({ designId }: { designId: string }) => create(DesignSchema, { name: `designs/${designId}` }),
      deleteDesign: async ({ name }: { name: string }) => deleted.push(name),
      importDesignFiles: async () => {
        throw new ConnectError("these files hold 2 designs", Code.InvalidArgument);
      },
      updateArtifact: async () => ({}) as never,
    };
    await expect(createAndUpload(c, { uploadBlobs: async () => undefined }, { id: "two", title: "", series: "" }, { "a.edn": new Uint8Array([1]) })).rejects.toThrow("2 designs");
    expect(deleted).toEqual(["designs/two"]);
  });

  // agni issue 2212: New from folder says what it left out before it moves to the design's page.
  it("returns the files the import left out", async () => {
    const c = {
      createDesign: async ({ designId }: { designId: string }) => create(DesignSchema, { name: `designs/${designId}` }),
      deleteDesign: async () => undefined,
      importDesignFiles: async () => create(ImportDesignFilesResponseSchema, { unread: ["README.md"] }),
      updateArtifact: async () => ({}) as never,
    };
    expect(await createAndUpload(c, { uploadBlobs: async () => undefined }, { id: "bb", title: "", series: "" }, { "bb.kicad_sch": new Uint8Array([1]) })).toEqual({ name: "designs/bb", unread: ["README.md"], extendsLeftOut: "" });
  });

  // agni issue 2607: an upload whose design.yaml extends a project it did not hold says so.
  it("returns the extends the import left out", async () => {
    const c = {
      createDesign: async ({ designId }: { designId: string }) => create(DesignSchema, { name: `designs/${designId}` }),
      deleteDesign: async () => undefined,
      importDesignFiles: async () => create(ImportDesignFilesResponseSchema, { extendsLeftOut: "../../project.yaml" }),
      updateArtifact: async () => ({}) as never,
    };
    expect(await createAndUpload(c, { uploadBlobs: async () => undefined }, { id: "bb", title: "", series: "" }, { "bb.kicad_sch": new Uint8Array([1]) })).toEqual({ name: "designs/bb", unread: [], extendsLeftOut: "../../project.yaml" });
  });
});

describe("a design's archive and delete (agni issue 2442)", () => {
  it("archives and unarchives through UpdateDesign", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb", series: "series/sdv0", revision: 3 });
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector("[data-testid=archive]")).not.toBeNull());
    (el.querySelector("[data-testid=archive]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.archivedUpdates.length).toBe(1));
    expect(fake.archivedUpdates[0]).toEqual({ design: { name: "designs/bb", archived: true }, updateMask: { paths: ["archived"] } });
    await vi.waitFor(() => expect(el.querySelector("[data-testid=archive]")?.textContent).toBe("Unarchive"));
    expect(el.querySelector(".lb-meta .lb-archived")?.textContent).toBe("archived");
  });

  it("looks up the designs a refused delete keeps it for, and forces the delete only after a confirm", async () => {
    fake.design = create(DesignSchema, { name: "designs/bb", series: "series/sdv0", revision: 3 });
    // The message names no design, so the page finds them in the listing, archived ones included.
    fake.refuseDelete = "failed precondition: other designs link to designs/bb";
    fake.designs = [
      create(DesignSchema, { name: "designs/e1", predecessor: "designs/bb" }),
      create(DesignSchema, { name: "designs/x2", archived: true, related: [{ design: "designs/bb", kind: RelatedKind.INCORPORATES }] }),
      create(DesignSchema, { name: "designs/other", predecessor: "designs/zz" }),
    ];
    const confirm = vi.spyOn(window, "confirm").mockReturnValueOnce(false).mockReturnValueOnce(true);
    const el = mount((e) => designIsland(e, null, "bb"));
    await vi.waitFor(() => expect(el.querySelector("[data-testid=delete]")).not.toBeNull());
    (el.querySelector("[data-testid=delete]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=delete-refused] li").length).toBe(2));
    expect([...el.querySelectorAll("[data-testid=delete-refused] li")].map((li) => (li as HTMLElement).dataset.design)).toEqual(["designs/e1", "designs/x2"]);
    expect(el.querySelector("[data-testid=life-status]")?.textContent).toContain("other designs link to designs/bb");
    expect(fake.deletedDesigns).toEqual([]);
    (el.querySelector("[data-testid=force-delete]") as HTMLButtonElement).click();
    expect(confirm).toHaveBeenCalledTimes(1);
    expect(fake.deletedDesigns).toEqual([]);
    (el.querySelector("[data-testid=force-delete]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.deletedDesigns).toEqual([{ name: "designs/bb", force: true }]));
    confirm.mockRestore();
  });
});

// agni issue 2621: a --role serve replica's shell writes data-files="false", and the page then offers
// no way into the mounts.
describe("offersFiles", () => {
  it("reads the library shell's data-files", () => {
    document.body.innerHTML = "";
    expect(offersFiles(), "a page with no shell offers Files").toBe(true);
    document.body.innerHTML = `<div id="library" data-files="true"></div>`;
    expect(offersFiles()).toBe(true);
    document.body.innerHTML = `<div id="library" data-files="false"></div>`;
    expect(offersFiles()).toBe(false);
    document.body.innerHTML = "";
  });
});
