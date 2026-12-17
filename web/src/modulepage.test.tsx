// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { ModuleSchema } from "@panyam/agni-client/gen/agni/v1/webapi/modules_pb";
import { PackDraftSchema, PackOperationSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { modulePageIsland, moduleOpRow } from "./modulepage.jsx";

const fake = vi.hoisted(() => ({
  module: undefined as unknown,
  inDraft: undefined as unknown,
  drafts: [] as unknown[],
  refuse: "",
  calls: [] as { method: string; req: unknown }[],
}));
vi.mock("./api.js", () => ({
  moduleClient: () => ({
    getModule: async (req: { draft?: string }) => (req.draft && fake.inDraft ? fake.inDraft : fake.module),
    updateModule: async (req: unknown) => {
      fake.calls.push({ method: "updateModule", req });
      if (fake.refuse) throw new ConnectError(fake.refuse, Code.InvalidArgument);
      return {};
    },
  }),
  packDraftClient: () => ({
    listPackDrafts: async () => ({ drafts: fake.drafts, nextPageToken: "" }),
  }),
  operationsClient: () => ({}),
  libraryClient: () => ({}),
  projectClient: () => ({ listProjects: async () => ({ projects: [], nextPageToken: "" }) }),
  uploadsClient: () => ({}),
  designClient: () => ({}),
  workspaceClient: () => ({ listMounts: async () => ({ mounts: [] }) }),
  ruleSetClient: () => ({}),
}));

function mount(section: string) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  modulePageIsland(el, null, "house", section).activate();
  return el;
}

function input(el: Element, name: string, value: string) {
  const f = el.querySelector(`[name=${name}]`) as HTMLInputElement | HTMLTextAreaElement;
  f.value = value;
  f.dispatchEvent(new Event("input", { bubbles: true }));
}

const text = 'pmic_rail(?n: net) :- net.rail(?n), str.prefix(?n, "PMIC_");\n';

beforeEach(() => {
  document.body.replaceChildren();
  fake.calls = [];
  fake.drafts = [];
  fake.inDraft = undefined;
  fake.refuse = "";
  fake.module = create(ModuleSchema, { name: "modules/house", title: "House", hash: "sha256:cccccccccccccccccccc", config: { path: "house", text } });
});

// A module's page shows its path and text read-only and edits them through its draft (agni issue
// 2683).
describe("a module's page (agni issue 2683)", () => {
  it("shows the module's path and text", async () => {
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=module-path]")?.textContent).toBe("house"));
    expect(el.querySelector("[data-testid=module-text]")?.textContent?.trim()).toBe(text.trim());
    expect(el.querySelector("[data-action=export]")).toBeNull();
  });

  it("writes an edit into the draft", async () => {
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=module-path]")?.textContent).toBe("house"));
    (el.querySelector("[data-action=edit-module]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=module-modal]")!;
    input(modal, "text", text + 'io_rail(?n: net) :- net.rail(?n), str.prefix(?n, "IO_");\n');
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(document.querySelector("[data-testid=module-modal]")).toBeNull());
    const req = fake.calls[0].req as { module: { name: string; config: { path: string; text: string } }; updateMask: { paths: string[] }; draft: string };
    expect(req.module.name).toBe("modules/house");
    expect(req.module.config.path).toBe("house");
    expect(req.module.config.text).toContain("io_rail");
    expect(req.updateMask.paths).toEqual(["config.path", "config.text"]);
    expect(req.draft).toMatch(/^modules\/house\/drafts\/d/);
  });

  it("keeps the modal open with the error the server refuses it with", async () => {
    fake.refuse = 'invalid argument: modules/house does not load: facts: modules/house: query: malformed atom "net.rail(?n" (want reln(args)) (in module "house")';
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-action=edit-module]")).not.toBeNull());
    (el.querySelector("[data-action=edit-module]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=module-modal]")!;
    input(modal, "text", text + "b(?n: net) :- net.rail(?n\n");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(document.querySelector("[data-testid=module-modal-error]")?.textContent).toBe(fake.refuse));
    expect(document.querySelector("[data-testid=module-modal]")).not.toBeNull();
  });

  it("shows the module as its draft leaves it", async () => {
    fake.drafts = [create(PackDraftSchema, { name: "modules/house/drafts/d7", operations: [create(PackOperationSchema, { op: { case: "putModuleConfig", value: { path: "lab", text } } })] })];
    fake.inDraft = create(ModuleSchema, { name: "modules/house", config: { path: "lab", text } });
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=module-path]")?.textContent).toBe("lab"));
    expect(el.querySelector("[data-section=overview] .lb-badge")?.textContent).toBe("1");
  });

  it("says what a draft's operation changes", () => {
    const op = create(PackOperationSchema, { op: { case: "putModuleConfig", value: { path: "house", text: "a(?n: net) :- net.rail(?n);\n\nb(?n: net) :- net.ground(?n);\n" } } });
    expect(moduleOpRow(op)).toEqual({ section: "overview", verb: "changed", what: "path house, 2 lines" });
  });
});
