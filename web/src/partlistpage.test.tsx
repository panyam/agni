// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { PartListSchema } from "@panyam/agni-client/gen/agni/v1/webapi/part_lists_pb";
import { PackDraftSchema, PackOperationSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { partListPageIsland } from "./partlistpage.jsx";

const fake = vi.hoisted(() => ({
  partList: undefined as unknown,
  drafts: [] as unknown[],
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
    partListClient: () => ({
      getPartList: async () => fake.partList,
      listApprovedParts: async (req: { draft?: string }) => ({ approvedParts: req.draft && fake.approvedInDraft ? fake.approvedInDraft : fake.approved, nextPageToken: "" }),
      createApprovedPart: log("createApprovedPart"),
      updateApprovedPart: log("updateApprovedPart"),
      deleteApprovedPart: log("deleteApprovedPart"),
    }),
    packDraftClient: () => ({
      listPackDrafts: async () => ({ drafts: fake.drafts, nextPageToken: "" }),
      updatePackDraft: log("updatePackDraft"),
      commitPackDraft: async (req: unknown) => {
        fake.calls.push({ method: "commitPackDraft", req });
        return { pack: "x", hash: "sha256:0123456789abcdef0123" };
      },
    }),
    operationsClient: () => ({}),
    libraryClient: () => ({}),
    projectClient: () => ({ listProjects: async () => ({ projects: [], nextPageToken: "" }) }),
    uploadsClient: () => ({}),
    designClient: () => ({}),
    workspaceClient: () => ({ listMounts: async () => ({ mounts: [] }) }),
    ruleSetClient: () => ({}),
  };
});

function mount(section: string) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  partListPageIsland(el, null, "lab", section).activate();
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
  fake.partList = create(PartListSchema, { name: "partLists/lab", title: "Lab", hash: "sha256:aaaaaaaaaaaaaaaaaaaa" });
  fake.approved = [{ name: "partLists/lab/parts/SST26VF064B-104I%2FSM", part: { id: "SST26VF064B-104I%2FSM", partNumber: "SST26VF064B-104I/SM", sources: [{ mpn: "SST26VF064B-104I/SM", manufacturer: "Microchip" }] } }];
  fake.approvedInDraft = undefined;
});

// A part list's page edits its parts through one draft (agni issue 2677). These came from a
// library's page, which held approved parts before.
describe("a part list's parts (agni issues 2665, 2677)", () => {
  it("lists each part with its sources", async () => {
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-name='SST26VF064B-104I%2FSM']")).not.toBeNull());
    const row = el.querySelector("[data-name='SST26VF064B-104I%2FSM']")!;
    expect(row.children[0].textContent?.trim()).toBe("SST26VF064B-104I/SM");
    expect(row.children[1].textContent).toBe("SST26VF064B-104I/SM (Microchip)");
  });

  it("approves a part with two sources into the draft, the id left to the server", async () => {
    const el = mount("");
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
    expect(req.parent).toBe("partLists/lab");
    expect(req.approvedPartId).toBe("");
    expect(req.draft).toMatch(/^partLists\/lab\/drafts\/d/);
    expect(req.approvedPart.part.partNumber).toBe("CAP-100N");
    expect(req.approvedPart.part.sources).toEqual([
      { mpn: "GRM155R61H104KE14D", manufacturer: "Murata" },
      { mpn: "CL05B104KB5NNNC", manufacturer: "Samsung" },
    ]);
  });

  it("keeps Save off until the part has a number and a source", async () => {
    const el = mount("");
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
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-action=edit]")).not.toBeNull());
    (el.querySelector("[data-action=edit]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=approved-part-modal]")!;
    expect((modal.querySelector("[name=id]") as HTMLInputElement).disabled).toBe(true);
    input(modal, "manufacturer-0", "Microchip Technology");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updateApprovedPart"));
    const upd = fake.calls.find((c) => c.method === "updateApprovedPart")!.req as { approvedPart: { name: string; part: { sources: { manufacturer: string }[] } } };
    expect(upd.approvedPart.name).toBe("partLists/lab/parts/SST26VF064B-104I%2FSM");
    expect(upd.approvedPart.part.sources[0].manufacturer).toBe("Microchip Technology");

    (el.querySelector("[data-action=remove]") as HTMLButtonElement).click();
    const confirm = document.querySelector("[data-testid=confirm-remove]")!;
    expect(confirm.querySelector(".lb-title")?.textContent).toBe("Remove approved part SST26VF064B-104I/SM?");
    (confirm as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("deleteApprovedPart"));
    expect((fake.calls.find((c) => c.method === "deleteApprovedPart")!.req as { name: string }).name).toBe("partLists/lab/parts/SST26VF064B-104I%2FSM");
  });

  it("marks a part the draft adds, and one it removes", async () => {
    const cap = { name: "partLists/lab/parts/CAP-100N", part: { id: "CAP-100N", partNumber: "CAP-100N", sources: [{ mpn: "GRM155R61H104KE14D", manufacturer: "Murata" }] } };
    fake.drafts = [create(PackDraftSchema, { name: "partLists/lab/drafts/d7", operations: [create(PackOperationSchema, { op: { case: "removeApprovedPart", value: "SST26VF064B-104I%2FSM" } })] })];
    fake.approvedInDraft = [cap];
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-name=CAP-100N] [data-mark]")?.textContent).toBe("added in draft"));
    expect(el.querySelector("[data-name='SST26VF064B-104I%2FSM'] [data-mark]")?.textContent).toBe("removed in draft");
    expect(el.querySelector("[data-section=overview] .lb-badge")?.textContent).toBe("1");
  });
});
