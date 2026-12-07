// @vitest-environment jsdom
import { describe, it, expect, vi } from "vitest";
import { NO_BOARD_TITLE, agreementIslands, type AgreementBarState } from "./agreementbar.jsx";
import type { Agreement, AgreementEntry } from "./agreement.js";

function mount(over: Partial<AgreementBarState> = {}) {
  const onCompare = vi.fn();
  const onPick = vi.fn<(e: AgreementEntry) => void>();
  const chip = document.createElement("div");
  const panel = document.createElement("div");
  document.body.append(chip, panel);
  const bar = agreementIslands(chip, panel, { onCompare, onPick });
  for (const i of bar.islands) i.activate();
  bar.view.setState({ agreement: null, busy: false, open: false, ...over });
  return {
    onCompare,
    onPick,
    button: () => chip.querySelector('[data-action="agreement"]') as HTMLButtonElement,
    panel: () => panel.querySelector("[data-agreement]") as HTMLElement,
  };
}

const r1: AgreementEntry = { label: "R1", sel: { kind: "component", ref: "R1" } as AgreementEntry["sel"], view: "board" };
const agreement: Agreement = {
  compared: true,
  reason: "",
  summary: "18 of 19 parts",
  lines: ["18 of 19 parts on the board"],
  sections: [{ title: "Parts only on the board", entries: [r1] }],
};

// A design with no board has nothing to compare, so the button says so before anyone clicks (agni
// issue 1989).
describe("the agreement button on a design with no board", () => {
  it("is disabled with the reason as its tooltip, and the panel says why", () => {
    const m = mount({ noBoard: true });
    expect(m.button().disabled).toBe(true);
    expect(m.button().title).toBe(NO_BOARD_TITLE);
    m.button().click();
    expect(m.onCompare).not.toHaveBeenCalled();
    expect(m.panel().textContent).toContain("no board");
  });

  it("is offered on a design with a board", () => {
    const m = mount({ noBoard: false });
    expect(m.button().disabled).toBe(false);
    m.button().click();
    expect(m.onCompare).toHaveBeenCalledOnce();
  });
});

// The lists live in the Agreement dock panel, not in a popover over the canvas (agni issue 2003).
describe("the Agreement panel", () => {
  it("is a plain panel the dock can move and close, with no popover", () => {
    const m = mount({ agreement });
    expect(m.panel().hasAttribute("popover")).toBe(false);
    expect(m.button().getAttribute("aria-controls")).toBe("agreement-panel");
  });

  it("shows the counts and lists, and an entry's click picks it", () => {
    const m = mount({ agreement, open: true });
    expect(m.button().textContent).toBe("18 of 19 parts");
    expect(m.button().getAttribute("aria-expanded")).toBe("true");
    expect(m.panel().textContent).toContain("18 of 19 parts on the board");
    expect(m.panel().querySelector("h4")?.textContent).toBe("Parts only on the board (1)");
    const entry = m.panel().querySelector(".agreement-entry") as HTMLButtonElement;
    expect(entry.dataset.agreementView).toBe("board");
    entry.click();
    expect(m.onPick).toHaveBeenCalledWith(r1);
  });

  it("says it is comparing while the engine works", () => {
    expect(mount({ busy: true }).panel().textContent).toContain("Comparing the schematic with the board");
  });
});

// agni issue 2188: the page compares nothing until asked, so the empty panel says how to ask, and a
// filled one asks again.
describe("the Agreement panel's own button", () => {
  const compare = (m: ReturnType<typeof mount>) => m.panel().querySelector('[data-action="agreement-compare"]') as HTMLButtonElement | null;

  it("offers Compare on an empty panel, and a click compares", () => {
    const m = mount({ open: true });
    expect(compare(m)?.textContent).toBe("Compare");
    expect(m.panel().textContent).not.toContain("Open it from");
    compare(m)!.click();
    expect(m.onCompare).toHaveBeenCalledOnce();
  });

  it("reads Refresh once the panel holds a result, and is held while the engine works", () => {
    expect(compare(mount({ agreement }))?.textContent).toBe("Refresh");
    expect(compare(mount({ busy: true }))?.disabled).toBe(true);
  });

  it("is not offered on a design with no board", () => {
    expect(compare(mount({ noBoard: true }))).toBeNull();
  });
});
