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

  it("says why a linked library takes no edit", async () => {
    fake.library = create(LibrarySchema, { ...(fake.library as object), source: { mount: "gh", path: "lib", ref: "main", readHash: "sha256:1", follow: true } });
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=library-linked]")?.textContent).toContain("Change the repo and Sync, or Unlink to edit here."));
    expect(el.querySelector("[data-testid=library-linked]")?.textContent).toContain("Linked to gh/lib@main");
  });
});
