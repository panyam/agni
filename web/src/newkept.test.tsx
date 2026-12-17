// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { Code, ConnectError } from "@connectrpc/connect";
import { keptListIsland } from "./storepanels.jsx";
import { MODULES, SYMBOL_PACKS } from "./keptkinds.js";
import { NewModule, NewSymbolPack } from "./newkept.jsx";

const fake = vi.hoisted(() => ({
  refuse: "",
  calls: [] as { method: string; req: unknown }[],
}));
vi.mock("./api.js", () => ({
  symbolPackClient: () => ({
    listSymbolPacks: async () => ({ symbolPacks: [], nextPageToken: "" }),
    createSymbolPack: async (req: { symbolPackId: string }) => {
      fake.calls.push({ method: "createSymbolPack", req });
      return { name: `symbolPacks/${req.symbolPackId || "lab-symbols"}` };
    },
  }),
  moduleClient: () => ({
    listModules: async () => ({ modules: [], nextPageToken: "" }),
    createModule: async (req: { moduleId: string }) => {
      fake.calls.push({ method: "createModule", req });
      if (fake.refuse) throw new ConnectError(fake.refuse, Code.InvalidArgument);
      return { name: `modules/${req.moduleId || "house"}` };
    },
  }),
  projectClient: () => ({}),
  uploadsClient: () => ({}),
  workspaceClient: () => ({ listMounts: async () => ({ mounts: [] }) }),
  libraryClient: () => ({}),
  ruleSetClient: () => ({}),
  lexiconClient: () => ({}),
  bomMappingClient: () => ({}),
  partListClient: () => ({}),
  designClient: () => ({}),
}));

function input(el: Element, name: string, value: string) {
  const f = el.querySelector(`[name=${name}]`) as HTMLInputElement | HTMLTextAreaElement;
  f.value = value;
  f.dispatchEvent(new Event("input", { bubbles: true }));
}

let assign: ReturnType<typeof vi.fn>;

beforeEach(() => {
  document.body.replaceChildren();
  fake.calls = [];
  fake.refuse = "";
  assign = vi.fn();
  vi.stubGlobal("location", { ...window.location, assign });
});

afterEach(() => {
  vi.unstubAllGlobals();
});

// The list pages of symbol packs and modules make one with a New modal, the id under More (agni
// issue 2683).
describe("New symbol pack and New module (agni issue 2683)", () => {
  it("makes a symbol pack from its title and opens its page", async () => {
    const el = document.createElement("div");
    document.body.appendChild(el);
    keptListIsland(el, null, SYMBOL_PACKS, { modal: NewSymbolPack }).activate();
    (el.querySelector("[data-action=new-symbolPack]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=new-symbolPack]")!;
    expect((modal.querySelector("[data-action=save]") as HTMLButtonElement).title).toBe("A symbol pack needs a title.");
    expect(modal.querySelector("[data-testid=new-symbolPack-more] [name=id]")).not.toBeNull();
    input(modal, "title", "Lab symbols");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(assign).toHaveBeenCalledWith("/symbolPacks/lab-symbols"));
    expect(fake.calls[0].req).toEqual({ symbolPackId: "", symbolPack: { title: "Lab symbols", config: { folder: "" } } });
  });

  it("makes a module under the id given, and refuses one with a slash", async () => {
    const el = document.createElement("div");
    document.body.appendChild(el);
    keptListIsland(el, null, MODULES, { modal: NewModule }).activate();
    (el.querySelector("[data-action=new-module]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=new-module]")!;
    input(modal, "path", "house");
    input(modal, "text", "a(?n: net) :- net.rail(?n);\n");
    input(modal, "id", "a/b");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(document.querySelector("[data-testid=new-module-error]")?.textContent).toBe("An id has no /. Leave it empty to make one."));
    input(modal, "id", "house-rules");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(assign).toHaveBeenCalledWith("/modules/house-rules"));
    expect(fake.calls).toHaveLength(1);
    expect(fake.calls[0].req).toEqual({ moduleId: "house-rules", module: { title: "", config: { path: "house", text: "a(?n: net) :- net.rail(?n);\n" } } });
  });

  it("keeps the module's modal open with the server's parse error", async () => {
    fake.refuse = 'invalid argument: modules/house does not load: facts: modules/house: query: "broken(:- ." is a goal; rules-only text defines relations and asks nothing (in module "house")';
    const el = document.createElement("div");
    document.body.appendChild(el);
    keptListIsland(el, null, MODULES, { modal: NewModule }).activate();
    (el.querySelector("[data-action=new-module]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=new-module]")!;
    input(modal, "path", "house");
    input(modal, "text", "broken(:- .");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(document.querySelector("[data-testid=new-module-error]")?.textContent).toBe(fake.refuse));
    expect(assign).not.toHaveBeenCalled();
  });

  it("leaves the New button off a kind with no modal", async () => {
    const el = document.createElement("div");
    document.body.appendChild(el);
    keptListIsland(el, null, MODULES).activate();
    expect(el.querySelector("[data-action=new-module]")).toBeNull();
  });
});
