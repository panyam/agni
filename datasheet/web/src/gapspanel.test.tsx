// @vitest-environment jsdom
import { describe, it, expect, vi } from "vitest";
import { gapsPanelIsland } from "./gapspanel.jsx";
import type { GapsState } from "./gaps.js";

function mount(state: GapsState) {
  const onLocate = vi.fn();
  const el = document.createElement("div");
  document.body.appendChild(el);
  const panel = gapsPanelIsland(el, null, onLocate);
  panel.island.activate();
  panel.view.setState(state);
  return { el, onLocate };
}

// agni issue 1212: a person tuning a recipe sees which tables a run declined, by kind, and opens each.
describe("the gaps panel", () => {
  it("lists each kind with its count, and goes to a gap's table on a click", () => {
    const { el, onLocate } = mount({
      status: "ok",
      total: 3,
      groups: [
        { kind: "unclassified-table", gaps: [{ kind: "unclassified-table", region: "p7.t1", detail: "7.4 Thermal Information", page: 7 }] },
        {
          kind: "unparsed-row",
          gaps: [
            { kind: "unparsed-row", region: "p4.t1", detail: "row 3", page: 4 },
            { kind: "unidentified-document", region: "", detail: "no revision", page: 0 },
          ],
        },
      ],
    });
    const groups = [...el.querySelectorAll(".gp-group summary")].map((s) => s.textContent);
    expect(groups).toEqual(["unclassified-table 1", "unparsed-row 2"]);
    const buttons = [...el.querySelectorAll("button.gp-row")] as HTMLButtonElement[];
    expect(buttons.map((b) => b.textContent)).toEqual(["7.4 Thermal Informationp7", "row 3p4"]);
    buttons[0].click();
    expect(onLocate).toHaveBeenCalledWith(7, "p7.t1");
    // A gap about the whole document has no table to go to, so it is text, not a button.
    expect(el.querySelector("div.gp-row")?.textContent).toBe("no revision");
  });

  it("says a run that missed nothing apart from one that was never made", () => {
    expect(mount({ status: "ok", total: 0, groups: [] }).el.textContent).toBe("Derive extracted everything it saw.");
    expect(mount({ status: "unextracted" }).el.textContent).toContain("no doc-IR yet");
    expect(mount({ status: "noderive" }).el.textContent).toContain("--recipes");
    expect(mount({ status: "error", message: "boom" }).el.textContent).toBe("boom");
    expect(mount({ status: "idle" }).el.querySelectorAll(".gp-row")).toHaveLength(0);
  });
});
