// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { SymbolPackSchema } from "@panyam/agni-client/gen/agni/v1/webapi/symbol_packs_pb";
import { PackDraftSchema, PackOperationSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { symbolPackPageIsland, symbolName } from "./symbolpackpage.jsx";

const fake = vi.hoisted(() => ({
  pack: undefined as unknown,
  inDraft: undefined as unknown,
  drafts: [] as unknown[],
  listed: [] as unknown[],
  calls: [] as { method: string; req: unknown }[],
}));
vi.mock("./api.js", () => {
  const log = (method: string) => async (req: unknown) => {
    fake.calls.push({ method, req });
    return {};
  };
  return {
    symbolPackClient: () => ({
      getSymbolPack: async (req: { draft?: string }) => (req.draft && fake.inDraft ? fake.inDraft : fake.pack),
      listSymbols: async () => ({ symbols: fake.listed, nextPageToken: "" }),
      updateSymbolPack: log("updateSymbolPack"),
      createSymbol: log("createSymbol"),
      updateSymbol: log("updateSymbol"),
      deleteSymbol: log("deleteSymbol"),
    }),
    packDraftClient: () => ({
      listPackDrafts: async () => ({ drafts: fake.drafts, nextPageToken: "" }),
      updatePackDraft: log("updatePackDraft"),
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
  symbolPackPageIsland(el, null, "lab", section).activate();
  return el;
}

function input(el: Element, name: string, value: string) {
  const f = el.querySelector(`[name=${name}]`) as HTMLInputElement;
  f.value = value;
  f.dispatchEvent(new Event("input", { bubbles: true }));
}

function pick(el: Element, name: string, file: File) {
  const f = el.querySelector(`[name=${name}]`) as HTMLInputElement;
  Object.defineProperty(f, "files", { value: [file], configurable: true });
  f.dispatchEvent(new Event("change", { bubbles: true }));
}

const res = { path: "devices/res.sym", sha256: "sha256:aaaa" };
const cap = { path: "devices/cap.sym", sha256: "sha256:bbbb" };

beforeEach(() => {
  document.body.replaceChildren();
  fake.calls = [];
  fake.drafts = [];
  fake.inDraft = undefined;
  fake.listed = [];
  fake.pack = create(SymbolPackSchema, { name: "symbolPacks/lab", title: "Lab", hash: "sha256:cccccccccccccccccccc", config: { folder: "" }, files: [res, { path: "README.md", sha256: "sha256:dddd" }] });
});

// A symbol pack's page lists the keys its own files answer and edits them through one draft (agni
// issue 2683).
describe("a symbol pack's symbols (agni issue 2683)", () => {
  it("lists each symbol file by key, and leaves out a file no key names", async () => {
    const el = mount("symbols");
    await vi.waitFor(() => expect(el.querySelector("[data-name='devices/res.sym']")).not.toBeNull());
    expect([...el.querySelectorAll("[data-testid=symbols-table] tbody tr[data-name]")].map((r) => r.getAttribute("data-name"))).toEqual(["devices/res.sym"]);
  });

  it("adds a symbol into the draft, its key taken from the picked file", async () => {
    const el = mount("symbols");
    await vi.waitFor(() => expect(el.querySelector("[data-name='devices/res.sym']")).not.toBeNull());
    (el.querySelector("[data-action=new-symbol]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=symbol-modal]")!;
    const save = modal.querySelector("[data-action=save]") as HTMLButtonElement;
    expect(save.title).toBe("A symbol needs a key.");
    pick(modal, "file", new File(["v {xschem version=3.4.5}"], "cap.sym"));
    await vi.waitFor(() => expect((modal.querySelector("[name=key]") as HTMLInputElement).value).toBe("cap.sym"));
    input(modal, "key", "devices/cap.sym");
    await vi.waitFor(() => expect(save.disabled).toBe(false));
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("createSymbol"));
    const req = fake.calls.find((c) => c.method === "createSymbol")!.req as { parent: string; draft: string; symbol: { key: string; content: Uint8Array } };
    expect(req.parent).toBe("symbolPacks/lab");
    expect(req.draft).toMatch(/^symbolPacks\/lab\/drafts\/d/);
    expect(req.symbol.key).toBe("devices/cap.sym");
    expect(new TextDecoder().decode(req.symbol.content)).toBe("v {xschem version=3.4.5}");
  });

  it("refuses a key that names no symbol file", async () => {
    const el = mount("symbols");
    await vi.waitFor(() => expect(el.querySelector("[data-action=new-symbol]")).not.toBeNull());
    (el.querySelector("[data-action=new-symbol]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=symbol-modal]")!;
    input(modal, "key", "devices/res.txt");
    await vi.waitFor(() => expect((modal.querySelector("[data-action=save]") as HTMLButtonElement).title).toBe("A key names a .sym or .kicad_sym file."));
  });

  it("replaces and removes a symbol by its escaped name", async () => {
    const el = mount("symbols");
    await vi.waitFor(() => expect(el.querySelector("[data-action=replace]")).not.toBeNull());
    (el.querySelector("[data-action=replace]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=symbol-modal]")!;
    expect((modal.querySelector("[name=key]") as HTMLInputElement).disabled).toBe(true);
    pick(modal, "file", new File(["v {new}"], "res.sym"));
    await vi.waitFor(() => expect((modal.querySelector("[data-action=save]") as HTMLButtonElement).disabled).toBe(false));
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updateSymbol"));
    const upd = fake.calls.find((c) => c.method === "updateSymbol")!.req as { symbol: { name: string } };
    expect(upd.symbol.name).toBe("symbolPacks/lab/symbols/devices%2Fres.sym");

    await vi.waitFor(() => expect(document.querySelector("[data-testid=symbol-modal]")).toBeNull());
    (el.querySelector("[data-action=remove]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(document.querySelector("[data-testid=confirm-remove]")).not.toBeNull());
    (document.querySelector("[data-testid=confirm-remove]") as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("deleteSymbol"));
    expect((fake.calls.find((c) => c.method === "deleteSymbol")!.req as { name: string }).name).toBe("symbolPacks/lab/symbols/devices%2Fres.sym");
  });

  it("marks a symbol the draft adds, one it replaces and one it removes", async () => {
    const ops = [
      create(PackOperationSchema, { op: { case: "putSymbol", value: { key: "devices/cap.sym" } } }),
      create(PackOperationSchema, { op: { case: "removeSymbol", value: "devices/res.sym" } }),
    ];
    fake.drafts = [create(PackDraftSchema, { name: "symbolPacks/lab/drafts/d7", operations: ops })];
    fake.inDraft = create(SymbolPackSchema, { name: "symbolPacks/lab", config: { folder: "" }, files: [cap] });
    const el = mount("symbols");
    await vi.waitFor(() => expect(el.querySelector("[data-name='devices/cap.sym'] [data-mark]")?.textContent).toBe("added in draft"));
    expect(el.querySelector("[data-name='devices/res.sym'] [data-mark]")?.textContent).toBe("removed in draft");
    expect(el.querySelector("[data-section=symbols] .lb-badge")?.textContent).toBe("2");
  });

  it("lists a mount pack's symbols read-only", async () => {
    fake.pack = create(SymbolPackSchema, { name: "symbolPacks/lab", title: "Lab", hash: "sha256:cccccccccccccccccccc", config: { folder: "mount://kicad/symbols" } });
    fake.listed = [{ name: symbolName("symbolPacks/lab", "Device.kicad_sym"), key: "Device.kicad_sym" }];
    const el = mount("symbols");
    await vi.waitFor(() => expect(el.querySelector("[data-name='Device.kicad_sym']")).not.toBeNull());
    const add = el.querySelector("[data-action=new-symbol]") as HTMLButtonElement;
    expect(add.disabled).toBe(true);
    expect(add.title).toBe("Its symbols change at mount://kicad/symbols.");
    expect((el.querySelector("[data-action=replace]") as HTMLButtonElement).disabled).toBe(true);
  });
});

describe("a symbol pack's source (agni issue 2683)", () => {
  it("moves the pack onto a mount folder through the draft", async () => {
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=symbol-pack-source]")?.textContent?.trim()).toBe("its own files"));
    (el.querySelector("[data-action=edit-source]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=source-modal]")!;
    input(modal, "folder", " mount://kicad/symbols ");
    (modal as HTMLFormElement).requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updateSymbolPack"));
    const req = fake.calls.find((c) => c.method === "updateSymbolPack")!.req as { symbolPack: { name: string; config: { folder: string } }; updateMask: { paths: string[] }; draft: string };
    expect(req.symbolPack).toEqual({ name: "symbolPacks/lab", config: { folder: "mount://kicad/symbols" } });
    expect(req.updateMask.paths).toEqual(["config.folder"]);
    expect(req.draft).toMatch(/^symbolPacks\/lab\/drafts\/d/);
  });

  it("offers no Export yaml, since a pack has no yaml of its own", async () => {
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector("[data-testid=symbol-pack-source]")).not.toBeNull());
    expect(el.querySelector("[data-action=export]")).toBeNull();
  });
});
