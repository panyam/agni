import { afterEach, describe, expect, it } from "vitest";
import type { BoardLayerRow } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { LayerPopover, type LayerHost } from "./layerpopover.js";

const rows = [
  { name: "F.SilkS", kind: "silk", side: "front", color: "", groups: [] },
  { name: "F.Cu", kind: "copper", side: "front", color: "", groups: [] },
  { name: "In1.Cu", kind: "copper", side: "inner", color: "", groups: [] },
  { name: "In2.Cu", kind: "copper", side: "inner", color: "", groups: [] },
  { name: "B.Cu", kind: "copper", side: "back", color: "", groups: [] },
  { name: "Edge", kind: "edge", side: "", color: "", groups: [] },
] as unknown as BoardLayerRow[];

function host(hidden: string[] = []): LayerHost & { set: Set<string> } {
  const h = {
    set: new Set(hidden),
    rows: () => rows,
    hidden: () => h.set,
    setHidden: (next: Set<string>) => {
      h.set = next;
    },
  };
  return h;
}

let pops: LayerPopover[] = [];
afterEach(() => {
  for (const p of pops) p.dispose();
  pops = [];
});

function open(h: LayerHost): LayerPopover {
  const p = new LayerPopover(h);
  pops.push(p);
  p.show({ x: 10, y: 10 });
  return p;
}

function key(p: LayerPopover, key: string): void {
  const input = p.element.querySelector<HTMLInputElement>(".board-layer-filter")!;
  input.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
}

function type(p: LayerPopover, text: string): void {
  const input = p.element.querySelector<HTMLInputElement>(".board-layer-filter")!;
  input.value = text;
  input.dispatchEvent(new InputEvent("input", { bubbles: true }));
}

const shown = (h: { set: Set<string> }) => rows.map((r) => r.name).filter((n) => !h.set.has(n));
const cursor = (p: LayerPopover) => p.element.querySelector("li[data-cursor] .board-layer-name")?.textContent;

describe("LayerPopover", () => {
  it("opens with its filter focused and every row listed", () => {
    const p = open(host());
    expect(p.isOpen).toBe(true);
    expect(document.activeElement?.className).toBe("board-layer-filter");
    expect(p.element.querySelectorAll(".board-layer-row").length).toBe(rows.length);
  });

  it("filters the rows by what the reader types", () => {
    const p = open(host());
    type(p, "in");
    expect([...p.element.querySelectorAll(".board-layer-name")].map((e) => e.textContent)).toEqual(["In1.Cu", "In2.Cu"]);
    expect(cursor(p)).toBe("In1.Cu");
  });

  it("Space shows or hides the row under the cursor", () => {
    const h = host();
    const p = open(h);
    key(p, "ArrowDown");
    key(p, "ArrowDown");
    expect(cursor(p)).toBe("F.Cu");
    key(p, " ");
    expect(h.set.has("F.Cu")).toBe(true);
    key(p, " ");
    expect(h.set.has("F.Cu")).toBe(false);
  });

  it("Enter shows one layer alone, the arrows walk the copper, and Enter again restores the view", () => {
    const h = host(["B.Cu"]);
    const p = open(h);
    type(p, "cu");
    key(p, "Enter");
    expect(shown(h)).toEqual(["F.Cu", "Edge"]);
    const walked: string[] = [];
    for (let i = 0; i < 4; i++) {
      walked.push(shown(h)[0]);
      key(p, "ArrowDown");
    }
    expect(walked).toEqual(["F.Cu", "In1.Cu", "In2.Cu", "B.Cu"]);
    expect(p.single).toBe("B.Cu");
    key(p, "Enter");
    expect(shown(h)).toEqual(["F.SilkS", "F.Cu", "In1.Cu", "In2.Cu", "Edge"]);
  });

  it("Escape closes the popup and keeps the layer shown alone", () => {
    const h = host();
    const p = open(h);
    type(p, "In2");
    key(p, "Enter");
    key(p, "Escape");
    expect(p.isOpen).toBe(false);
    expect(p.element.contains(document.activeElement)).toBe(false);
    expect(shown(h)).toEqual(["In2.Cu", "Edge"]);
    p.show({ x: 0, y: 0 });
    expect(cursor(p)).toBe("In2.Cu");
    key(p, "Enter");
    expect(shown(h)).toEqual(rows.map((r) => r.name));
  });

  it("a row click keeps the focus in the popup, and Escape from elsewhere still closes it", () => {
    const p = open(host());
    (p.element.querySelectorAll<HTMLElement>(".board-layer-row")[1]).click();
    expect(document.activeElement?.className).toBe("board-layer-filter");
    (document.activeElement as HTMLElement).blur();
    document.body.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
    expect(p.isOpen).toBe(false);
  });

  it("Enter on another row while one shows alone switches to it, and Enter on it restores the view", () => {
    const h = host();
    const p = open(h);
    type(p, "In1");
    key(p, "Enter");
    type(p, "In2");
    key(p, "Enter");
    expect(shown(h)).toEqual(["In2.Cu", "Edge"]);
    key(p, "Enter");
    expect(shown(h)).toEqual(rows.map((r) => r.name));
  });

  it("a press outside closes it", () => {
    const p = open(host());
    document.body.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true }));
    expect(p.isOpen).toBe(false);
  });
});
