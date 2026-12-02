// @vitest-environment jsdom
import { describe, expect, it, vi } from "vitest";
import { FindBox } from "./findbox.js";
import type { FindEntry } from "./findindex.js";

const entries: FindEntry[] = [
  { kind: "part", text: "U1", label: "U1", sel: { kind: "component", ref: "U1" } },
  { kind: "part", text: "U12", label: "U12", sel: { kind: "component", ref: "U12" } },
  { kind: "net", text: "/USB Hub/USBC4_D+", label: "/USB Hub/USBC4_D+", sel: { kind: "net", net: "/USB Hub/USBC4_D+" } },
  { kind: "net", text: "/USB Hub/USBC4_D-", label: "/USB Hub/USBC4_D-", sel: { kind: "net", net: "/USB Hub/USBC4_D-" } },
];

function setup() {
  const host = { choose: vi.fn(), chooseAll: vi.fn() };
  const box = new FindBox(host);
  document.body.replaceChildren(box.element);
  box.setEntries(entries);
  const input = box.element.querySelector("input")!;
  const type = (v: string) => {
    input.value = v;
    input.dispatchEvent(new Event("input"));
  };
  const key = (k: string) => input.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true }));
  return { host, box, input, type, key };
}

describe("FindBox (agni issue 2035)", () => {
  it("lists the matches as the reader types, and Enter goes to the first", () => {
    const h = setup();
    h.box.focus();
    h.type("u1");
    expect([...h.box.element.querySelectorAll(".find-label")].map((e) => e.textContent)).toEqual(["U1", "U12"]);
    expect(h.box.element.dataset.findCount).toBe("2");
    expect(h.box.element.querySelector<HTMLElement>(".find-results")!.hidden).toBe(false);
    h.key("Enter");
    expect(h.host.choose).toHaveBeenCalledWith(entries[0]);
  });

  it("moves through the rows with the arrow keys", () => {
    const h = setup();
    h.box.focus();
    h.type("u1");
    h.key("ArrowDown");
    h.key("Enter");
    expect(h.host.choose).toHaveBeenLastCalledWith(entries[1]);
    h.key("ArrowUp");
    h.key("Enter");
    expect(h.host.choose).toHaveBeenLastCalledWith(entries[0]);
  });

  it("goes to every match of a pattern on Enter", () => {
    const h = setup();
    h.box.focus();
    h.type("*USBC4_D*");
    expect(h.box.element.querySelector(".find-count")!.textContent).toBe("2 matches, Enter lights all");
    h.key("Enter");
    expect(h.host.chooseAll).toHaveBeenCalledWith([entries[3], entries[2]]);
    expect(h.host.choose).not.toHaveBeenCalled();
  });

  it("goes to a row the reader clicks", () => {
    const h = setup();
    h.box.focus();
    h.type("usbc4");
    h.box.element.querySelectorAll<HTMLElement>(".find-row")[1].click();
    expect(h.host.choose).toHaveBeenCalledWith(entries[2]);
  });

  it("says when nothing matches, and Escape clears the box", () => {
    const h = setup();
    h.box.focus();
    h.type("nothing");
    expect(h.box.element.querySelector(".find-count")!.textContent).toBe("no match");
    h.key("Enter");
    expect(h.host.choose).not.toHaveBeenCalled();
    h.key("Escape");
    expect(h.input.value).toBe("");
    expect(h.box.element.dataset.findCount).toBe("0");
  });

  it("shows as a Find button until opened, and closes when left empty", () => {
    const h = setup();
    const opener = h.box.element.querySelector<HTMLButtonElement>(".find-open")!;
    expect(h.box.element.dataset.open).toBe("false");
    expect(opener.hidden).toBe(false);
    expect(h.input.hidden).toBe(true);
    opener.click();
    expect(h.box.element.dataset.open).toBe("true");
    expect(h.input.hidden).toBe(false);
    expect(document.activeElement).toBe(h.input);
    h.type("U1");
    h.input.blur();
    expect(h.box.element.dataset.open).toBe("true");
    h.box.focus();
    h.key("Escape");
    expect(h.box.element.dataset.open).toBe("false");
    expect(opener.hidden).toBe(false);
  });
});
