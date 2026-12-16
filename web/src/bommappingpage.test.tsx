// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { BomMappingSchema } from "@panyam/agni-client/gen/agni/v1/webapi/bom_mappings_pb";
import { PackDraftSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { bomMappingPageIsland } from "./bommappingpage.jsx";

const fake = vi.hoisted(() => ({
  mapping: undefined as unknown,
  drafts: [] as unknown[],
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
  packDraftClient: () => ({ listPackDrafts: async () => ({ drafts: fake.drafts, nextPageToken: "" }) }),
  operationsClient: () => ({}),
  libraryClient: () => ({}),
  projectClient: () => ({}),
  uploadsClient: () => ({}),
  designClient: () => ({}),
  workspaceClient: () => ({ listMounts: async () => ({ mounts: [] }) }),
  ruleSetClient: () => ({}),
}));

function mount(section = "") {
  const el = document.createElement("div");
  document.body.appendChild(el);
  bomMappingPageIsland(el, null, "team", section).activate();
  return el;
}

beforeEach(() => {
  document.body.replaceChildren();
  fake.calls = [];
  fake.drafts = [];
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

  // A try reads each design's BOM under the mapping and under the draft, and the draft section lists
  // each line that changed (agni issue 2648).
  it("lists the BOM lines a try found changed", async () => {
    fake.drafts = [
      create(PackDraftSchema, {
        name: "bomMappings/team/drafts/qty",
        operations: [{ op: { case: "putBomMapping", value: { refDesColumn: "Ref", mpnColumn: "MPN", quantityColumn: "Qty" } } }],
        lastTry: {
          designs: ["designs/gw"],
          tables: [
            { name: "claim_changes", columns: [{ name: "snapshot" }], rows: [] },
            { name: "bom", columns: ["snapshot", "ref_des", "field", "before", "after"].map((name) => ({ name })), rows: [{ cells: ["snapshots/gw", "U1", "quantity", "", "3"] }] },
          ],
        },
      }),
    ];
    const el = mount("draft");
    await vi.waitFor(() => expect(el.querySelector("table[data-table=bom]")).not.toBeNull());
    const cells = [...el.querySelectorAll("table[data-table=bom] tbody td")].map((td) => td.textContent);
    expect(cells).toEqual(["snapshots/gw", "U1", "quantity", "", "3"]);
    expect(el.querySelector("[data-testid=draft-try]")?.textContent).toContain("claim changes: none");
  });
});
