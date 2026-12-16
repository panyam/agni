// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { AssignmentSchema } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import { LibrarySchema } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { PackDraftSchema, PackOperationSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { libraryPageIsland } from "./librarypage.jsx";

const fake = vi.hoisted(() => ({
  library: undefined as unknown,
  drafts: [] as unknown[],
  assignments: [] as unknown[],
  approved: [] as unknown[],
  approvedInDraft: undefined as unknown[] | undefined,
  calls: [] as { method: string; req: unknown }[],
}));
vi.mock("./api.js", () => {
  const log = (method: string) => async (req: unknown) => {
    fake.calls.push({ method, req });
    return {};
  };
  return {
    libraryClient: () => ({ getLibrary: async () => fake.library }),
    packDraftClient: () => ({
      listPackDrafts: async () => ({ drafts: fake.drafts, nextPageToken: "" }),
      updatePackDraft: log("updatePackDraft"),
      commitPackDraft: async (req: unknown) => {
        fake.calls.push({ method: "commitPackDraft", req });
        return { pack: "libraries/lab", hash: "sha256:0123456789abcdef0123" };
      },
    }),
    libraryAssignmentClient: () => ({
      listLibraryAssignments: async () => ({ assignments: fake.assignments, nextPageToken: "" }),
      createLibraryAssignment: log("createLibraryAssignment"),
      updateLibraryAssignment: log("updateLibraryAssignment"),
      deleteLibraryAssignment: log("deleteLibraryAssignment"),
    }),
    libraryKeyClient: () => ({ listLibraryKeys: async () => ({ keys: [], nextPageToken: "" }) }),
    approvedPartClient: () => ({
      listApprovedParts: async (req: { draft?: string }) => ({ approvedParts: req.draft && fake.approvedInDraft ? fake.approvedInDraft : fake.approved, nextPageToken: "" }),
      createApprovedPart: log("createApprovedPart"),
      updateApprovedPart: log("updateApprovedPart"),
      deleteApprovedPart: log("deleteApprovedPart"),
    }),
    bomMappingClient: () => ({ getBomMapping: async () => ({ mapping: {} }) }),
    operationsClient: () => ({}),
    projectClient: () => ({ listProjects: async () => ({ projects: [], nextPageToken: "" }) }),
    uploadsClient: () => ({}),
    designClient: () => ({}),
    workspaceClient: () => ({ listMounts: async () => ({ mounts: [] }) }),
    ruleSetClient: () => ({}),
  };
});

const i2c = create(AssignmentSchema, { name: "i2c", nameIs: "SDA", sets: { bus: "i2c" } });
const rail = create(AssignmentSchema, { name: "rail", match: ["^\\+"], sets: { role: "rail" } });

function mount(section: string) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  libraryPageIsland(el, null, "lab", section).activate();
  return el;
}

function input(el: Element, name: string, value: string) {
  const f = el.querySelector(`[name=${name}]`) as HTMLInputElement | HTMLTextAreaElement;
  f.value = value;
  f.dispatchEvent(new Event("input", { bubbles: true }));
}

beforeEach(() => {
  document.body.replaceChildren();
  fake.calls = [];
  fake.drafts = [];
  fake.library = create(LibrarySchema, { name: "libraries/lab", title: "Lab", hash: "sha256:aaaaaaaaaaaaaaaaaaaa", config: { bom: { refDesColumn: "Ref" }, lexicon: { assign: [rail] } } });
  fake.assignments = [{ name: "libraries/lab/assignments/rail", assignment: rail }];
  fake.approved = [{ name: "libraries/lab/approvedParts/SST26VF064B-104I%2FSM", part: { id: "SST26VF064B-104I%2FSM", partNumber: "SST26VF064B-104I/SM", sources: [{ mpn: "SST26VF064B-104I/SM", manufacturer: "Microchip" }] } }];
  fake.approvedInDraft = undefined;
});

describe("a library's page", () => {
  it("lists each section on the overview, and says there is no draft yet", async () => {
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=library-overview]")).not.toBeNull());
    const rows = [...el.querySelectorAll("[data-testid=library-overview] tbody tr")].map((tr) => tr.textContent);
    expect(rows.slice(0, 3)).toEqual(["BOM mapping1 column mapped", "Assignments1 assignment", "Keysnone"]);
    expect(el.querySelector("[data-testid=draft-bar]")?.textContent).toContain("No draft");
  });

  it("says what each section holds, including the ones other pages will edit", async () => {
    fake.library = create(LibrarySchema, {
      name: "libraries/mb",
      title: "MotherBoard libraries",
      hash: "sha256:4f95adf4462d5de5d1c7724a21037260cff7b1e5",
      config: { lexicon: { assign: [{}] }, bom: {}, symbolPathUris: ["symbols"] },
      files: [{ path: "symbols/a.kicad_sym" }],
    });
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector(".lb-title")?.textContent).toBe("MotherBoard libraries"));
    const rows = [...el.querySelectorAll("[data-testid=library-overview] tbody tr")].map((tr) => [tr.children[0].textContent, tr.children[1].textContent]);
    expect(rows).toEqual([
      ["BOM mapping", "maps no BOM"],
      ["Assignments", "1 assignment"],
      ["Keys", "none"],
      ["Approved parts", "none"],
      ["Symbol paths", "1 path"],
      ["Datalog modules", "none"],
    ]);
    expect(el.querySelector("[data-testid=kept-source]")).toBeNull();
    expect(el.querySelector("[data-testid=kept-upload]")).not.toBeNull();
  });

  it("saves a new assignment into a new draft, never straight into the library", async () => {
    const el = mount("assignments");
    await vi.waitFor(() => expect(el.querySelector("[data-name=rail]")).not.toBeNull());
    (el.querySelector("[data-action=new-assignment]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=assignment-modal]")!;
    input(modal, "name", "i2c");
    input(modal, "match", "^I2C_SDA$");
    input(modal, "sets", "bus=i2c");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("createLibraryAssignment"));
    const req = fake.calls.find((c) => c.method === "createLibraryAssignment")!.req as { parent: string; assignmentId: string; draft: string; assignment: { assignment: { match: string[]; sets: Record<string, string> } } };
    expect(req.parent).toBe("libraries/lab");
    expect(req.assignmentId).toBe("i2c");
    expect(req.draft).toMatch(/^libraries\/lab\/drafts\/d/);
    expect(req.assignment.assignment.match).toEqual(["^I2C_SDA$"]);
    expect(req.assignment.assignment.sets).toEqual({ bus: "i2c" });
  });

  it("refuses a sets line with no =, and keeps the form open", async () => {
    const el = mount("assignments");
    await vi.waitFor(() => expect(el.querySelector("[data-name=rail]")).not.toBeNull());
    (el.querySelector("[data-action=new-assignment]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=assignment-modal]")!;
    input(modal, "name", "x");
    input(modal, "sets", "role");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(document.querySelector("[data-testid=assignment-modal-error]")?.textContent).toBe('"role" is not key=value'));
    expect(fake.calls).toEqual([]);
  });

  it("edits only the fields its form shows, through an update mask", async () => {
    const el = mount("assignments");
    await vi.waitFor(() => expect(el.querySelector("[data-name=rail] [data-action=edit]")).not.toBeNull());
    (el.querySelector("[data-name=rail] [data-action=edit]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=assignment-modal]")!;
    input(modal, "overrides", "i2c");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updateLibraryAssignment"));
    const req = fake.calls[0].req as { assignment: { name: string; assignment: { overrides: string[]; match: string[] } }; updateMask: { paths: string[] } };
    expect(req.assignment.name).toBe("libraries/lab/assignments/rail");
    expect(req.assignment.assignment.overrides).toEqual(["i2c"]);
    expect(req.assignment.assignment.match).toEqual(["^\\+"]);
    expect(req.updateMask.paths).not.toContain("assignment.name_is");
  });

  it("marks what the draft adds, and the bar counts its changes", async () => {
    const op = create(PackOperationSchema, { op: { case: "putAssignment", value: i2c } });
    fake.drafts = [create(PackDraftSchema, { name: "libraries/lab/drafts/d7", operations: [op] })];
    fake.assignments = [...fake.assignments, { name: "libraries/lab/assignments/i2c", assignment: i2c }];
    const el = mount("assignments");
    await vi.waitFor(() => expect(el.querySelector("[data-name=i2c] [data-mark]")?.textContent).toBe("added in draft"));
    expect(el.querySelector("[data-name=rail] [data-mark]")).toBeNull();
    expect(el.querySelector("[data-testid=draft-bar]")?.textContent).toContain("Draft d7: 1 change, not yet in the library");
    expect(el.querySelector("[data-section=assignments] .lb-badge")?.textContent).toBe("1");
  });

  it("undoes one operation of the draft, keeping the rest", async () => {
    const ops = [create(PackOperationSchema, { op: { case: "putAssignment", value: i2c } }), create(PackOperationSchema, { op: { case: "removeKey", value: "zone" } })];
    fake.drafts = [create(PackDraftSchema, { name: "libraries/lab/drafts/d7", operations: ops })];
    const el = mount("draft");
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=draft-ops] tbody tr").length).toBe(2));
    (el.querySelector("[data-testid=draft-ops] tbody tr [data-action=undo]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updatePackDraft"));
    const req = fake.calls[0].req as { draft: { name: string; operations: { op: { case: string } }[] }; updateMask: { paths: string[] } };
    expect(req.draft.name).toBe("libraries/lab/drafts/d7");
    expect(req.draft.operations.map((o) => o.op.case)).toEqual(["removeKey"]);
  });

  it("turns every edit off on a linked library, and says why", async () => {
    fake.library = create(LibrarySchema, { ...(fake.library as object), source: { mount: "gh", path: "lib", ref: "main", readHash: "sha256:1", follow: true } });
    const el = mount("assignments");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=library-linked]")?.textContent).toContain("Change the repo and Sync, or Unlink to edit here."));
    const add = el.querySelector("[data-action=new-assignment]") as HTMLButtonElement;
    expect(add.disabled).toBe(true);
    expect(add.title).toContain("Linked to gh/lib@main");
    expect((el.querySelector("[data-name=rail] [data-action=edit]") as HTMLButtonElement).disabled).toBe(true);
  });
});

describe("a library's approved parts (agni issue 2665)", () => {
  it("lists each part with its sources", async () => {
    const el = mount("approved-parts");
    await vi.waitFor(() => expect(el.querySelector("[data-name='SST26VF064B-104I%2FSM']")).not.toBeNull());
    const row = el.querySelector("[data-name='SST26VF064B-104I%2FSM']")!;
    expect(row.children[0].textContent?.trim()).toBe("SST26VF064B-104I/SM");
    expect(row.children[1].textContent).toBe("SST26VF064B-104I/SM (Microchip)");
  });

  it("approves a part with two sources into the draft, the id left to the server", async () => {
    const el = mount("approved-parts");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=approved-parts-table] tbody tr[data-name]")).not.toBeNull());
    (el.querySelector("[data-action=new-approved-part]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=approved-part-modal]")!;
    input(modal, "partNumber", "CAP-100N");
    input(modal, "mpn-0", "GRM155R61H104KE14D");
    input(modal, "manufacturer-0", "Murata");
    (modal.querySelector("[data-action=add-source]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(modal.querySelector("[name=mpn-1]")).not.toBeNull());
    input(modal, "mpn-1", "CL05B104KB5NNNC");
    input(modal, "manufacturer-1", "Samsung");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("createApprovedPart"));
    const req = fake.calls.find((c) => c.method === "createApprovedPart")!.req as { parent: string; approvedPartId: string; draft: string; approvedPart: { part: { partNumber: string; sources: { mpn: string; manufacturer: string }[] } } };
    expect(req.parent).toBe("libraries/lab");
    expect(req.approvedPartId).toBe("");
    expect(req.draft).toMatch(/^libraries\/lab\/drafts\/d/);
    expect(req.approvedPart.part.partNumber).toBe("CAP-100N");
    expect(req.approvedPart.part.sources).toEqual([
      { mpn: "GRM155R61H104KE14D", manufacturer: "Murata" },
      { mpn: "CL05B104KB5NNNC", manufacturer: "Samsung" },
    ]);
  });

  it("keeps Save off until the part has a number and a source", async () => {
    const el = mount("approved-parts");
    await vi.waitFor(() => expect(el.querySelector("[data-action=new-approved-part]")).not.toBeNull());
    (el.querySelector("[data-action=new-approved-part]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=approved-part-modal]")!;
    const save = modal.querySelector("[data-action=save]") as HTMLButtonElement;
    expect(save.title).toBe("An approved part needs its part number.");
    input(modal, "partNumber", "CAP-100N");
    await vi.waitFor(() => expect(save.title).toBe("An approved part needs at least one source."));
    input(modal, "mpn-0", "GRM155R61H104KE14D");
    await vi.waitFor(() => expect(save.disabled).toBe(false));
  });

  it("edits a part under its own id, and removes it by that id", async () => {
    const el = mount("approved-parts");
    await vi.waitFor(() => expect(el.querySelector("[data-action=edit]")).not.toBeNull());
    (el.querySelector("[data-action=edit]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=approved-part-modal]")!;
    expect((modal.querySelector("[name=id]") as HTMLInputElement).disabled).toBe(true);
    input(modal, "manufacturer-0", "Microchip Technology");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updateApprovedPart"));
    const upd = fake.calls.find((c) => c.method === "updateApprovedPart")!.req as { approvedPart: { name: string; part: { sources: { manufacturer: string }[] } } };
    expect(upd.approvedPart.name).toBe("libraries/lab/approvedParts/SST26VF064B-104I%2FSM");
    expect(upd.approvedPart.part.sources[0].manufacturer).toBe("Microchip Technology");

    (el.querySelector("[data-action=remove]") as HTMLButtonElement).click();
    const confirm = document.querySelector("[data-testid=confirm-remove]")!;
    expect(confirm.querySelector(".lb-title")?.textContent).toBe("Remove approved part SST26VF064B-104I/SM?");
    (confirm as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("deleteApprovedPart"));
    expect((fake.calls.find((c) => c.method === "deleteApprovedPart")!.req as { name: string }).name).toBe("libraries/lab/approvedParts/SST26VF064B-104I%2FSM");
  });

  it("marks a part the draft adds, and one it removes", async () => {
    const cap = { name: "libraries/lab/approvedParts/CAP-100N", part: { id: "CAP-100N", partNumber: "CAP-100N", sources: [{ mpn: "GRM155R61H104KE14D", manufacturer: "Murata" }] } };
    fake.drafts = [create(PackDraftSchema, { name: "libraries/lab/drafts/d7", operations: [create(PackOperationSchema, { op: { case: "removeApprovedPart", value: "SST26VF064B-104I%2FSM" } })] })];
    fake.approvedInDraft = [cap];
    const el = mount("approved-parts");
    await vi.waitFor(() => expect(el.querySelector("[data-name=CAP-100N] [data-mark]")?.textContent).toBe("added in draft"));
    expect(el.querySelector("[data-name='SST26VF064B-104I%2FSM'] [data-mark]")?.textContent).toBe("removed in draft");
    expect(el.querySelector("[data-section=approved-parts] .lb-badge")?.textContent).toBe("1");
  });
});
