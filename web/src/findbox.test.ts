// @vitest-environment jsdom
import { describe, expect, it, vi } from "vitest";
import type { LitCount } from "./findindex.js";
import { FindBox } from "./findbox.js";
import type { FindEntry } from "./findindex.js";

const entries: FindEntry[] = [
  { kind: "part", text: "U1", label: "U1", sel: { kind: "component", ref: "U1" } },
  { kind: "part", text: "U12", label: "U12", sel: { kind: "component", ref: "U12" } },
  { kind: "net", text: "/USB Hub/USBC4_D+", label: "/USB Hub/USBC4_D+", sel: { kind: "net", net: "/USB Hub/USBC4_D+" } },
  { kind: "net", text: "/USB Hub/USBC4_D-", label: "/USB Hub/USBC4_D-", sel: { kind: "net", net: "/USB Hub/USBC4_D-" } },
];

function setup() {
  const host = { choose: vi.fn(), chooseAll: vi.fn(async (): Promise<LitCount | null> => null) };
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
  // agni issue 2319: the page fetches the engine's pin names for a search only once someone searches.
  it("holds Enter on a pattern until the page's pending entries arrive, then lights them all", async () => {
    let done: () => void = () => {};
    const pending = new Promise<void>((r) => (done = r));
    const chooseAll = vi.fn(async (_ms: FindEntry[]): Promise<LitCount | null> => null);
    const box = new FindBox({ choose: vi.fn(), chooseAll, opened: () => pending });
    document.body.replaceChildren(box.element);
    box.setEntries(entries.slice(0, 1));
    box.focus();
    const input = box.element.querySelector("input")!;
    input.value = "*USB*";
    input.dispatchEvent(new Event("input"));
    expect(box.element.dataset.findPending).toBe("true");
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    expect(chooseAll).not.toHaveBeenCalled();
    box.setEntries(entries);
    done();
    await vi.waitFor(() => expect(chooseAll).toHaveBeenCalledTimes(1));
    expect(chooseAll.mock.calls[0][0].length).toBe(entries.filter((e) => e.text.includes("USB")).length);
    expect(box.element.dataset.findPending).toBeUndefined();
  });

  it("drops a held Enter on Escape", async () => {
    let done: () => void = () => {};
    const pending = new Promise<void>((r) => (done = r));
    const chooseAll = vi.fn(async (_ms: FindEntry[]): Promise<LitCount | null> => null);
    const box = new FindBox({ choose: vi.fn(), chooseAll, opened: () => pending });
    document.body.replaceChildren(box.element);
    box.setEntries(entries);
    box.focus();
    const input = box.element.querySelector("input")!;
    input.value = "*USB*";
    input.dispatchEvent(new Event("input"));
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    input.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    done();
    await new Promise((r) => setTimeout(r, 0));
    expect(chooseAll).not.toHaveBeenCalled();
  });

  it("tells the page when the field takes the focus", () => {
    const opened = vi.fn();
    const box = new FindBox({ choose: vi.fn(), chooseAll: vi.fn(async (): Promise<LitCount | null> => null), opened });
    document.body.replaceChildren(box.element);
    expect(opened).not.toHaveBeenCalled();
    box.focus();
    expect(opened).toHaveBeenCalledTimes(1);
  });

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

  it("says where a pattern lit once the host answers (agni issue 2052)", async () => {
    const h = setup();
    h.host.chooseAll.mockResolvedValueOnce({ here: 6, elsewhere: 14, sheets: 3 });
    h.box.focus();
    h.type("*USBC4_D*");
    h.key("Enter");
    await vi.waitFor(() => expect(h.box.element.querySelector(".find-count")!.textContent).toBe("6 lit here, 14 on 3 other sheets"));
    expect(h.box.element.dataset.findLit).toBe("6/14/3");
    h.type("*USBC4*");
    expect(h.box.element.querySelector(".find-count")!.textContent).toBe("2 matches, Enter lights all");
    expect(h.box.element.dataset.findLit).toBeUndefined();
  });

  it("says a pattern lit here alone without other sheets", async () => {
    const h = setup();
    h.host.chooseAll.mockResolvedValueOnce({ here: 1, elsewhere: 0, sheets: 0 });
    h.box.focus();
    h.type("*USBC4_D*");
    h.key("Enter");
    await vi.waitFor(() => expect(h.box.element.querySelector(".find-count")!.textContent).toBe("1 lit here"));
  });

  it("finds a net by its letters with gaps (agni issue 2052)", () => {
    const h = setup();
    h.box.focus();
    h.type("usbc4dp");
    expect([...h.box.element.querySelectorAll(".find-label")].map((e) => e.textContent)).toEqual(["/USB Hub/USBC4_D+"]);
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
