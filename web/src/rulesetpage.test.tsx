// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { AssertSchema, EdgeClassSchema, GroupKindSchema } from "@panyam/agni-client/gen/agni/v1/config/packs_pb";
import { RuleSetSchema } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import { PackDraftSchema, PackOperationSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { ruleSetPageIsland } from "./rulesetpage.jsx";

const fake = vi.hoisted(() => ({
  ruleSet: undefined as unknown,
  drafts: [] as unknown[],
  asserts: [] as unknown[],
  kinds: [] as unknown[],
  classes: [] as unknown[],
  calls: [] as { method: string; req: unknown }[],
}));
vi.mock("./api.js", () => {
  const log = (method: string) => async (req: unknown) => {
    fake.calls.push({ method, req });
    return {};
  };
  return {
    ruleSetClient: () => ({
      getRuleSet: async () => fake.ruleSet,
      syncRuleSet: async (req: { name: string }) => {
        fake.calls.push({ method: "syncRuleSet", req });
        return { ruleSet: fake.ruleSet, changed: true, fromVersion: "c1", toVersion: "c2c2c2c2c2c2c2c2" };
      },
    }),
    packDraftClient: () => ({ listPackDrafts: async () => ({ drafts: fake.drafts, nextPageToken: "" }) }),
    ruleSetAssertClient: () => ({ listRuleSetAsserts: async () => ({ asserts: fake.asserts, nextPageToken: "" }), createRuleSetAssert: log("createRuleSetAssert") }),
    ruleSetGroupKindClient: () => ({ listRuleSetGroupKinds: async () => ({ groupKinds: fake.kinds, nextPageToken: "" }), updateRuleSetGroupKind: log("updateRuleSetGroupKind") }),
    ruleSetEdgeClassClient: () => ({ listRuleSetEdgeClasses: async () => ({ edgeClasses: fake.classes, nextPageToken: "" }) }),
    operationsClient: () => ({}),
    projectClient: () => ({ listProjects: async () => ({ projects: [], nextPageToken: "" }) }),
    uploadsClient: () => ({}),
    designClient: () => ({}),
    workspaceClient: () => ({ listMounts: async () => ({ mounts: [] }) }),
    libraryClient: () => ({}),
  };
});

const usb = create(GroupKindSchema, { key: "usb", role: "signal", roles: ["dp", "dn"] });
const tvs = create(EdgeClassSchema, { part: { class: ["tvs"] }, throughRails: true });
const usbEsd = create(AssertSchema, { name: "usb-esd", template: "esd-protected", params: { kind: "usb", clamp: "tvs-path" } });

function mount(section: string) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  ruleSetPageIsland(el, null, "team", section).activate();
  return el;
}

beforeEach(() => {
  document.body.replaceChildren();
  fake.calls = [];
  fake.drafts = [];
  fake.ruleSet = create(RuleSetSchema, { name: "rulesets/team", title: "Team", hash: "sha256:aaaaaaaaaaaaaaaaaaaa", config: { groupKinds: { usb }, edgeClasses: { "tvs-path": tvs }, asserts: [usbEsd] } });
  fake.asserts = [{ name: "rulesets/team/asserts/usb-esd", assertion: usbEsd }];
  fake.kinds = [{ name: "rulesets/team/group-kinds/usb", groupKind: usb }];
  fake.classes = [{ name: "rulesets/team/edge-classes/tvs-path", edgeClass: tvs }];
});

describe("a rule set's page", () => {
  it("lists its parts and its file sections on the overview", async () => {
    fake.ruleSet = create(RuleSetSchema, {
      name: "rulesets/jetson",
      title: "Jetson rules",
      hash: "sha256:4f95adf4462d5de5d1c7724a21037260cff7b1e5",
      config: { namingNamespace: "jetson", namingRules: [{ name: "r" }], checklists: [{ name: "review" }, { name: "drc" }], profileUris: ["profiles"], paramUris: ["params"], asserts: [usbEsd], groupKinds: { usb } },
      files: [{ path: "profiles/can.yaml" }, { path: "params/a.textproto" }],
    });
    const el = mount("");
    await vi.waitFor(() => expect(el.querySelector(".lb-title")?.textContent).toBe("Jetson rules"));
    const rows = [...el.querySelectorAll("[data-testid=kept-sections] tr")].map((tr) => [tr.querySelector("th")?.textContent, tr.querySelector("td")?.textContent]);
    expect(rows).toEqual([
      ["Naming rules", "jetson (1 rule)"],
      ["Checklists", "review, drc"],
      ["Profiles", "profiles"],
      ["Params", "params"],
    ]);
    const parts = [...el.querySelectorAll("[data-testid=ruleset-overview] tbody tr")].map((tr) => tr.textContent);
    expect(parts).toEqual(["Asserts1 assert", "Edge classesnone", "Group kinds1 group kind"]);
    // The rule set's own files are listed under the source, as the page before it did.
    expect([...el.querySelectorAll(".lb-files li")].map((li) => li.textContent)).toEqual(["profiles/can.yaml", "params/a.textproto"]);
  });

  it("shows where a linked rule set came from, syncs it, and offers no upload over it", async () => {
    fake.ruleSet = create(RuleSetSchema, {
      name: "rulesets/house",
      title: "House rules",
      hash: "sha256:4f95adf4462d5de5d1c7724a21037260cff7b1e5",
      source: { mount: "rules", ref: "main", follow: true, version: "0b3cf5c09bee7fe29d6b", readHash: "sha256:ab" },
    });
    const el = document.createElement("div");
    document.body.appendChild(el);
    ruleSetPageIsland(el, null, "house", "").activate();
    await vi.waitFor(() => expect(el.querySelector("[data-testid=kept-source]")?.textContent).toContain("From rules@main at 0b3cf5c09bee, followed"));
    expect(el.querySelector("[data-testid=kept-upload]")).toBeNull();
    expect(el.querySelector("[data-testid=ruleset-linked]")?.textContent).toContain("Change the repo and Sync, or Unlink to edit here.");
    const sync = [...el.querySelectorAll("[data-testid=kept-source] button")].find((b) => b.textContent === "Sync") as HTMLButtonElement;
    sync.click();
    await vi.waitFor(() => expect(el.querySelector("[data-testid=kept-status]")?.textContent).toBe("Moved to c2c2c2c2c2c2."));
    expect(fake.calls.filter((c) => c.method === "syncRuleSet").map((c) => (c.req as { name: string }).name)).toEqual(["rulesets/house"]);
  });

  it("asks a new assert only for the arguments its template reads, and saves it into a draft", async () => {
    const el = mount("asserts");
    await vi.waitFor(() => expect(el.querySelector("[data-name=usb-esd]")).not.toBeNull());
    (el.querySelector("[data-action=new-assert]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=assert-modal]") as HTMLFormElement;
    const pick = (name: string, value: string) => {
      const s = modal.querySelector(`[name=${name}]`) as HTMLSelectElement | HTMLInputElement;
      s.value = value;
      s.dispatchEvent(new Event(s.tagName === "SELECT" ? "change" : "input", { bubbles: true }));
    };
    pick("name", "usb-clamp");
    pick("template", "esd-protected");
    await vi.waitFor(() => expect(modal.querySelector("[name=clamp]")).not.toBeNull());
    expect(modal.querySelector("[name=roles]")).toBeNull();
    expect(modal.querySelector("[name=host]")).toBeNull();
    pick("clamp", "tvs-path");
    modal.requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("createRuleSetAssert"));
    const req = fake.calls.find((c) => c.method === "createRuleSetAssert")!.req as { parent: string; assertId: string; draft: string; assertion: { assertion: { template: string; params: { kind: string; clamp: string; roles: string[] } } } };
    expect(req.parent).toBe("rulesets/team");
    expect(req.assertId).toBe("usb-clamp");
    expect(req.draft).toMatch(/^rulesets\/team\/drafts\/d/);
    expect(req.assertion.assertion.template).toBe("esd-protected");
    expect(req.assertion.assertion.params).toMatchObject({ kind: "usb", clamp: "tvs-path", roles: [] });
  });

  it("edits a group kind into the draft by its name", async () => {
    const el = mount("group-kinds");
    await vi.waitFor(() => expect(el.querySelector("[data-name=usb] [data-action=edit]")).not.toBeNull());
    (el.querySelector("[data-name=usb] [data-action=edit]") as HTMLButtonElement).click();
    const modal = document.querySelector("[data-testid=group-kind-modal]") as HTMLFormElement;
    const roles = modal.querySelector("[name=roles]") as HTMLInputElement;
    roles.value = "dp, dn, vbus";
    roles.dispatchEvent(new Event("input", { bubbles: true }));
    modal.requestSubmit();
    await vi.waitFor(() => expect(fake.calls.map((c) => c.method)).toContain("updateRuleSetGroupKind"));
    const req = fake.calls[0].req as { groupKind: { name: string; groupKind: { key: string; roles: string[] } } };
    expect(req.groupKind.name).toBe("rulesets/team/group-kinds/usb");
    expect(req.groupKind.groupKind).toMatchObject({ key: "usb", roles: ["dp", "dn", "vbus"] });
  });

  it("marks an edge class the draft removes, and counts it in the menu", async () => {
    const op = create(PackOperationSchema, { op: { case: "removeEdgeClass", value: "tvs-path" } });
    fake.drafts = [create(PackDraftSchema, { name: "rulesets/team/drafts/d9", operations: [op] })];
    fake.classes = [];
    const el = mount("edge-classes");
    await vi.waitFor(() => expect(el.querySelector("[data-name=tvs-path] [data-mark]")?.textContent).toBe("removed in draft"));
    expect(el.querySelector("[data-name=tvs-path] [data-action=edit]")).toBeNull();
    expect(el.querySelector("[data-section=edge-classes] .lb-badge")?.textContent).toBe("1");
    expect(el.querySelector("[data-testid=draft-bar]")?.textContent).toContain("Draft d9: 1 change, not yet in the rule set");
  });
});
