// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { AssignmentSchema } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import { LexiconSchema } from "@panyam/agni-client/gen/agni/v1/webapi/lexicon_pb";
import { PackDraftSchema, PackOperationSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { lexiconPageIsland } from "./lexiconpage.jsx";

const fake = vi.hoisted(() => ({
  lexicon: undefined as unknown,
  drafts: [] as unknown[],
  assignments: [] as unknown[],
  calls: [] as { method: string; req: unknown }[],
}));
vi.mock("./api.js", () => {
  const log = (method: string) => async (req: unknown) => {
    fake.calls.push({ method, req });
    return {};
  };
  return {
    lexiconClient: () => ({
      getLexicon: async () => fake.lexicon,
      listLexiconAssignments: async () => ({ assignments: fake.assignments, nextPageToken: "" }),
      listLexiconKeys: async () => ({ keys: [], nextPageToken: "" }),
      createLexiconAssignment: log("createLexiconAssignment"),
      updateLexiconAssignment: log("updateLexiconAssignment"),
      deleteLexiconAssignment: log("deleteLexiconAssignment"),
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

const i2c = create(AssignmentSchema, { name: "i2c", nameIs: "SDA", sets: { bus: "i2c" } });
const rail = create(AssignmentSchema, { name: "rail", match: ["^\\+"], sets: { role: "rail" } });

function mount(section: string) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  lexiconPageIsland(el, null, "lab", section).activate();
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
  fake.lexicon = create(LexiconSchema, { name: "lexicons/lab", title: "Lab", hash: "sha256:aaaaaaaaaaaaaaaaaaaa", lexicon: { assign: [rail] } });
  fake.assignments = [{ name: "lexicons/lab/assignments/rail", assignment: rail }];
});

// A lexicon's page edits its assignments and keys through one draft (agni issue 2677). These came
// from a library's page, which held the lexicon before.
describe("a lexicon's page", () => {
  it("counts its assignments and keys on the overview, and offers no import or link", async () => {
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=lexicon-overview]")).not.toBeNull());
    const rows = [...el.querySelectorAll("[data-testid=lexicon-overview] tbody tr")].map((tr) => tr.textContent);
    expect(rows).toEqual(["Assignments1", "Keys0"]);
    expect(el.querySelector("[data-testid=kept-upload]")).toBeNull();
    expect(el.querySelector("[data-testid=draft-bar]")?.textContent).toContain("No draft");
  });

  it("saves a new assignment into a new draft, never straight into the lexicon", async () => {
    const el = mount("assignments");
    await vi.waitFor(() => expect(el.querySelector("[data-name=rail]")).not.toBeNull());
    (el.querySelector("[data-action=new-assignment]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=assignment-modal]")!;
    input(modal, "name", "i2c");
    input(modal, "match", "^I2C_SDA$");
    input(modal, "sets", "bus=i2c");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("createLexiconAssignment"));
    const req = fake.calls.find((c) => c.method === "createLexiconAssignment")!.req as { parent: string; assignmentId: string; draft: string; assignment: { assignment: { match: string[]; sets: Record<string, string> } } };
    expect(req.parent).toBe("lexicons/lab");
    expect(req.assignmentId).toBe("i2c");
    expect(req.draft).toMatch(/^lexicons\/lab\/drafts\/d/);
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
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updateLexiconAssignment"));
    const req = fake.calls[0].req as { assignment: { name: string; assignment: { overrides: string[]; match: string[] } }; updateMask: { paths: string[] } };
    expect(req.assignment.name).toBe("lexicons/lab/assignments/rail");
    expect(req.assignment.assignment.overrides).toEqual(["i2c"]);
    expect(req.assignment.assignment.match).toEqual(["^\\+"]);
    expect(req.updateMask.paths).not.toContain("assignment.name_is");
  });

  it("marks what the draft adds, and the bar counts its changes", async () => {
    const op = create(PackOperationSchema, { op: { case: "putAssignment", value: i2c } });
    fake.drafts = [create(PackDraftSchema, { name: "lexicons/lab/drafts/d7", operations: [op] })];
    fake.assignments = [...fake.assignments, { name: "lexicons/lab/assignments/i2c", assignment: i2c }];
    const el = mount("assignments");
    await vi.waitFor(() => expect(el.querySelector("[data-name=i2c] [data-mark]")?.textContent).toBe("added in draft"));
    expect(el.querySelector("[data-name=rail] [data-mark]")).toBeNull();
    expect(el.querySelector("[data-testid=draft-bar]")?.textContent).toContain("Draft d7: 1 change, not yet in the lexicon");
    expect(el.querySelector("[data-section=assignments] .lb-badge")?.textContent).toBe("1");
  });

  it("undoes one operation of the draft, keeping the rest", async () => {
    const ops = [create(PackOperationSchema, { op: { case: "putAssignment", value: i2c } }), create(PackOperationSchema, { op: { case: "removeKey", value: "zone" } })];
    fake.drafts = [create(PackDraftSchema, { name: "lexicons/lab/drafts/d7", operations: ops })];
    const el = mount("draft");
    await vi.waitFor(() => expect(el.querySelectorAll("[data-testid=draft-ops] tbody tr").length).toBe(2));
    (el.querySelector("[data-testid=draft-ops] tbody tr [data-action=undo]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updatePackDraft"));
    const req = fake.calls[0].req as { draft: { name: string; operations: { op: { case: string } }[] }; updateMask: { paths: string[] } };
    expect(req.draft.name).toBe("lexicons/lab/drafts/d7");
    expect(req.draft.operations.map((o) => o.op.case)).toEqual(["removeKey"]);
  });

});
