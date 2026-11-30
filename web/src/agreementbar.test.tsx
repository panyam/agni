// @vitest-environment jsdom
import { describe, it, expect, vi } from "vitest";
import { NO_BOARD_TITLE, agreementBarIsland, placePopover, type AgreementBarState } from "./agreementbar.jsx";

function mount(over: Partial<AgreementBarState> = {}) {
  const onToggle = vi.fn();
  const el = document.createElement("div");
  document.body.appendChild(el);
  const bar = agreementBarIsland(el, { onToggle, onPick: vi.fn() });
  bar.island.activate();
  bar.view.setState({ agreement: null, busy: false, open: false, ...over });
  return { el, onToggle, button: () => el.querySelector('[data-action="agreement"]') as HTMLButtonElement, pop: () => el.querySelector("[data-agreement]") as HTMLElement };
}

// A design with no board has nothing to compare, so the button says so before anyone clicks, and
// it opens no panel (agni issue 1989).
describe("the agreement button on a design with no board", () => {
  it("is disabled with the reason as its tooltip", () => {
    const m = mount({ noBoard: true });
    expect(m.button().disabled).toBe(true);
    expect(m.button().title).toBe(NO_BOARD_TITLE);
    m.button().click();
    expect(m.onToggle).not.toHaveBeenCalled();
    expect(m.pop().hidden).toBe(true);
  });

  it("is offered on a design with a board", () => {
    const m = mount({ noBoard: false });
    expect(m.button().disabled).toBe(false);
    m.button().click();
    expect(m.onToggle).toHaveBeenCalledOnce();
  });

  it("opens its panel in the top layer", () => {
    expect(mount().pop().getAttribute("popover")).toBe("manual");
  });
});

// The panel sits under the button with their right edges together, and stays inside the window at
// either edge (agni issue 1989).
describe("placePopover", () => {
  const rect = (left: number, top: number, w: number, h: number) => ({ left, top, right: left + w, bottom: top + h, width: w, height: h, x: left, y: top, toJSON: () => ({}) }) as DOMRect;
  const place = (button: DOMRect, popW: number, popH: number, win = { innerWidth: 1000, innerHeight: 800 }) => {
    const b = document.createElement("button");
    b.getBoundingClientRect = () => button;
    const pop = document.createElement("div");
    Object.defineProperty(pop, "offsetWidth", { value: popW });
    Object.defineProperty(pop, "offsetHeight", { value: popH });
    placePopover(pop, b, win as Window);
    return { left: parseInt(pop.style.left), top: parseInt(pop.style.top) };
  };

  it("aligns the panel's right edge with the button's, under it", () => {
    expect(place(rect(700, 10, 100, 20), 300, 200)).toEqual({ left: 500, top: 34 });
  });

  it("keeps a panel wider than the space to its left inside the window", () => {
    expect(place(rect(20, 10, 100, 20), 300, 200).left).toBe(4);
  });

  it("keeps a button at the window's right edge from pushing the panel off it", () => {
    expect(place(rect(990, 10, 100, 20), 300, 200).left).toBe(1000 - 300 - 4);
  });

  it("opens above the button when there is no room below", () => {
    expect(place(rect(700, 700, 100, 20), 300, 200).top).toBe(700 - 200 - 4);
  });
});
