// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { BomMappingSchema } from "@panyam/agni-client/gen/agni/v1/webapi/bom_mappings_pb";
import { bomMappingPageIsland } from "./bommappingpage.jsx";

const fake = vi.hoisted(() => ({
  mapping: undefined as unknown,
  calls: [] as { method: string; req: unknown }[],
}));
vi.mock("./api.js", () => ({
  bomMappingClient: () => ({
    getBomMapping: async () => fake.mapping,
    updateBomMapping: async (req: unknown) => {
      fake.calls.push({ method: "updateBomMapping", req });
      return {};
    },
  }),
  packDraftClient: () => ({ listPackDrafts: async () => ({ drafts: [], nextPageToken: "" }) }),
  operationsClient: () => ({}),
  libraryClient: () => ({}),
  projectClient: () => ({}),
  uploadsClient: () => ({}),
  designClient: () => ({}),
  workspaceClient: () => ({ listMounts: async () => ({ mounts: [] }) }),
  ruleSetClient: () => ({}),
}));

function mount() {
  const el = document.createElement("div");
  document.body.appendChild(el);
  bomMappingPageIsland(el, null, "team", "").activate();
  return el;
}

beforeEach(() => {
  document.body.replaceChildren();
  fake.calls = [];
  fake.mapping = create(BomMappingSchema, { name: "bomMappings/team", title: "Team", hash: "sha256:aaaaaaaaaaaaaaaaaaaa", mapping: { refDesColumn: "Ref", mpnColumn: "MPN" } });
});

// A BOM mapping's page shows its columns and saves an edit into a draft of the mapping, naming the
// mapping field alone (agni issue 2677).
describe("a BOM mapping's page", () => {
  it("shows each column it reads, and saves Edit mapping into a draft", async () => {
    const el = mount();
    await vi.waitFor(() => expect(el.querySelector("[data-testid=bom-table]")).not.toBeNull());
    expect(el.querySelector("[data-field=mpnColumn]")?.textContent).toContain("MPN");
    expect(el.querySelector("[data-testid=kept-upload]")).toBeNull();
    (el.querySelector("[data-action=edit-bom]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector("[data-testid=bom-modal]")).not.toBeNull());
    const f = el.querySelector("[name=quantityColumn]") as HTMLInputElement;
    f.value = "Qty";
    f.dispatchEvent(new Event("input", { bubbles: true }));
    (el.querySelector("[data-testid=bom-modal] [data-action=save]") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(fake.calls).toHaveLength(1));
    const req = fake.calls[0].req as { bomMapping: { name: string; mapping: { quantityColumn: string } }; updateMask: { paths: string[] }; draft: string };
    expect(req.bomMapping.name).toBe("bomMappings/team");
    expect(req.bomMapping.mapping.quantityColumn).toBe("Qty");
    expect(req.updateMask.paths).toEqual(["mapping"]);
    expect(req.draft).toMatch(/^bomMappings\/team\/drafts\/d/);
  });
});
