// @vitest-environment jsdom
import { describe, expect, it, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { TableSchema } from "@panyam/agni-client/gen/agni/v1/webapi/tables_pb";
import { emptyPack, type PackState } from "./pack.js";
import { packPanelIsland, parseSets, type PackHandlers } from "./packpanel.jsx";

function mount(state: PackState) {
  const on = {
    onOpen: vi.fn(), onRanks: vi.fn(), onAddAssignment: vi.fn(), onAddKey: vi.fn(), onRemove: vi.fn(),
    onTryHere: vi.fn(), onTryEverywhere: vi.fn(), onCommit: vi.fn(), onSave: vi.fn(), onDiscard: vi.fn(), onLocate: vi.fn(),
  } satisfies PackHandlers;
  const el = document.createElement("div");
  document.body.appendChild(el);
  const panel = packPanelIsland(el, null, on);
  panel.island.activate();
  panel.view.setState(state);
  return { el, on };
}

const state: PackState = {
  ...emptyPack(),
  rows: [
    { kind: "assignment", name: "feedback", summary: "match _FB$ sets role=feedback", layer: "builtin", edited: "", editable: false, overrides: [], yieldsTo: [] },
    { kind: "assignment", name: "rail-prefix", summary: "match ^[0-9]+V sets role=rail", layer: "project (properties)", edited: "", editable: true, overrides: [], yieldsTo: [] },
  ],
  draft: 1,
  tables: [create(TableSchema, { name: "claim_changes", columns: [{ name: "snapshot" }, { name: "change" }, { name: "subject_kind" }, { name: "subject" }], rows: [{ cells: ["s", "gone", "net", "12V_FB"] }] })],
  tried: "this design",
};

describe("PackPanel", () => {
  it("lists assignments, and edits only the ones a draft may change", () => {
    const { el } = mount(state);
    const rows = [...el.querySelectorAll(".pack-row")].map((r) => r.getAttribute("data-part"));
    expect(rows).toEqual(["assignment:feedback", "assignment:rail-prefix"]);
    expect(el.querySelectorAll(".pack-ranks")).toHaveLength(1);
  });

  it("sets an assignment's yields_to from the row", () => {
    const { el, on } = mount(state);
    const input = el.querySelector<HTMLInputElement>('input[aria-label="rail-prefix yields to"]')!;
    input.value = "feedback, switching";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    el.querySelector<HTMLButtonElement>(".pack-ranks-set")!.click();
    expect(on.onRanks).toHaveBeenCalledWith("rail-prefix", [], ["feedback", "switching"]);
  });

  it("shows what Try changed, and a row selects its net", () => {
    const { el, on } = mount(state);
    expect(el.querySelector(".pack-tried")?.textContent).toBe("tried on this design");
    el.querySelector<HTMLTableRowElement>(".pack-change")!.click();
    expect(on.onLocate).toHaveBeenCalledWith("net", "12V_FB");
    el.querySelector<HTMLButtonElement>(".pack-try")!.click();
    expect(on.onTryHere).toHaveBeenCalled();
  });
});

describe("parseSets", () => {
  it("reads key=value words and skips the rest", () => {
    expect(parseSets("role=rail, domain=io junk")).toEqual({ role: "rail", domain: "io" });
  });
});
