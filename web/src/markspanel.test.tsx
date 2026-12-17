// @vitest-environment jsdom
import { beforeEach, describe, expect, it, vi } from "vitest";
import { marksPanelIsland } from "./markspanel.jsx";
import { ACK_LIST, type MarkRow, type MarksState } from "./marks.js";

function row(over: Partial<MarkRow>): MarkRow {
  return { name: "marks/k.m1", key: "component:C38", title: "C38", sel: { kind: "component", ref: "C38" }, note: "n", state: "open", reading: "open", resolved: false, reason: "", from: "", author: "", when: "", link: "", madeOn: "", list: "", ...over };
}

function mount(st: MarksState) {
  const onSelect = vi.fn();
  const onDelete = vi.fn();
  const onResolve = vi.fn();
  const onCopyLink = vi.fn(async (_url: string) => {});
  const el = document.createElement("div");
  document.body.appendChild(el);
  const p = marksPanelIsland(el, null, { onSelect, onDelete, onResolve, onCopyLink });
  p.island.activate();
  p.view.setState(st);
  return { el, onSelect, onDelete, onResolve, onCopyLink };
}

beforeEach(() => document.body.replaceChildren());

describe("the Marks panel (agni issue 1594)", () => {
  it("lists each mark with its key, state, note and what changed", () => {
    const { el } = mount({ available: true, error: "", marks: [row({ state: "changed", reason: "value 100n to 220n", note: "check value" })] });
    const li = el.querySelector<HTMLElement>('[data-mark][data-mark-key="component:C38"]')!;
    expect(li.dataset.markState).toBe("changed");
    expect(li.textContent).toContain("check value");
    expect(li.textContent).toContain("value 100n to 220n");
  });

  it("selects a mark's entity on a click, and a missing one selects nothing", () => {
    const open = row({});
    const gone = row({ name: "marks/k.m2", key: "component:C34", title: "C34", state: "missing", reading: "missing" });
    const goneResolved = row({ name: "marks/k.m3", key: "component:C35", title: "C35", state: "resolved", reading: "missing", resolved: true });
    const { el, onSelect } = mount({ available: true, error: "", marks: [open, gone, goneResolved] });
    el.querySelector<HTMLElement>('[data-mark-key="component:C38"]')!.click();
    el.querySelector<HTMLElement>('[data-mark-key="component:C34"]')!.click();
    el.querySelector<HTMLElement>('[data-mark-key="component:C35"]')!.click();
    expect(onSelect.mock.calls.map((c) => c[0].key)).toEqual(["component:C38"]);
  });

  it("deletes a mark without selecting it", () => {
    const { el, onSelect, onDelete } = mount({ available: true, error: "", marks: [row({})] });
    el.querySelector<HTMLElement>('[data-action="delete-mark"]')!.click();
    expect(onDelete).toHaveBeenCalledWith("marks/k.m1");
    expect(onSelect).not.toHaveBeenCalled();
  });

  it("resolves an open mark and reopens a resolved one, without selecting either (agni issue 1615)", () => {
    const open = row({});
    const done = row({ name: "marks/k.m2", key: "component:C34", title: "C34", state: "resolved", resolved: true });
    const { el, onSelect, onResolve } = mount({ available: true, error: "", marks: [open, done] });
    el.querySelector<HTMLElement>('[data-mark-key="component:C38"] [data-action="resolve"]')!.click();
    el.querySelector<HTMLElement>('[data-mark-key="component:C34"] [data-action="reopen"]')!.click();
    expect(onResolve.mock.calls).toEqual([["marks/k.m1", true], ["marks/k.m2", false]]);
    expect(onSelect).not.toHaveBeenCalled();
  });

  it("hides the resolved marks and shows them again", () => {
    const open = row({});
    const done = row({ name: "marks/k.m2", key: "component:C34", title: "C34", state: "resolved", resolved: true });
    const { el } = mount({ available: true, error: "", marks: [open, done] });
    const toggle = el.querySelector<HTMLElement>('[data-action="hide-resolved"]')!;
    expect(toggle.textContent).toContain("hide 1 resolved");
    toggle.click();
    expect([...el.querySelectorAll<HTMLElement>("[data-mark]")].map((li) => li.dataset.markKey)).toEqual(["component:C38"]);
    expect(toggle.textContent).toContain("show 1 resolved");
    toggle.click();
    expect(el.querySelectorAll("[data-mark]")).toHaveLength(2);
  });

  it("offers no hide control while nothing is resolved", () => {
    const { el } = mount({ available: true, error: "", marks: [row({})] });
    expect(el.querySelector('[data-action="hide-resolved"]')).toBeNull();
  });

  it("copies a mark's link as an absolute URL, without selecting it (agni issue 1614)", async () => {
    const { el, onSelect, onCopyLink } = mount({ available: true, error: "", marks: [row({ link: "/mounts/probe/b/view?mark=marks%2Fk.m1" })] });
    const li = el.querySelector<HTMLElement>("[data-mark]")!;
    expect(li.dataset.markLink).toBe("/mounts/probe/b/view?mark=marks%2Fk.m1");
    const button = li.querySelector<HTMLElement>('[data-action="copy-mark-link"]')!;
    button.click();
    expect(onCopyLink).toHaveBeenCalledWith(new URL("/mounts/probe/b/view?mark=marks%2Fk.m1", window.location.href).href);
    expect(onSelect).not.toHaveBeenCalled();
    await vi.waitFor(() => expect(button.textContent).toBe("copied"));
  });

  it("offers no link for a row that has none", () => {
    const { el } = mount({ available: true, error: "", marks: [row({})] });
    expect(el.querySelector("[data-mark-link]")).toBeNull();
    expect(el.querySelector('[data-action="copy-mark-link"]')).toBeNull();
  });

  it("highlights the mark a link opened, and keeps it shown when the resolved ones are hidden", () => {
    const open = row({});
    const done = row({ name: "marks/k.m2", key: "component:C34", title: "C34", state: "resolved", resolved: true });
    const other = row({ name: "marks/k.m3", key: "component:C35", title: "C35", state: "resolved", resolved: true });
    const { el } = mount({ available: true, error: "", marks: [open, done, other], focused: "marks/k.m2" });
    expect([...el.querySelectorAll<HTMLElement>("[data-mark-focused]")].map((li) => li.dataset.markKey)).toEqual(["component:C34"]);
    el.querySelector<HTMLElement>('[data-action="hide-resolved"]')!.click();
    expect([...el.querySelectorAll<HTMLElement>("[data-mark]")].map((li) => li.dataset.markKey)).toEqual(["component:C38", "component:C34"]);
  });

  it("says so on a host that keeps no marks", () => {
    const { el } = mount({ available: false, error: "", marks: [] });
    expect(el.textContent).toContain("keeps no marks");
    expect(el.querySelector("[data-mark]")).toBeNull();
  });
});

describe("the Marks panel's lists (agni issue 2174)", () => {
  function mountLists(st: MarksState) {
    const onList = vi.fn();
    const onImport = vi.fn();
    const onExport = vi.fn();
    const onRename = vi.fn();
    const onDeleteList = vi.fn();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const p = marksPanelIsland(el, null, { onSelect: vi.fn(), onDelete: vi.fn(), onResolve: vi.fn(), onList, onImport, onExport, onRename, onDeleteList });
    p.island.activate();
    p.view.setState(st);
    return { el, onList, onImport, onExport, onRename, onDeleteList };
  }
  const pick = (el: HTMLElement) => el.querySelector<HTMLSelectElement>(".marks-list-pick")!;

  it("offers each list, the acknowledgements and a new list, and shows the one chosen", () => {
    const { el, onList } = mountLists({ available: true, error: "", marks: [], lists: ["", "bring-up"], list: "bring-up", acks: 2 });
    expect([...pick(el).options].map((o) => o.textContent)).toEqual(["Marks", "bring-up", "Acknowledgements (2)", "new list…"]);
    expect(pick(el).value).toBe("bring-up");
    pick(el).value = "";
    pick(el).dispatchEvent(new Event("change"));
    expect(onList).toHaveBeenCalledWith("");
  });

  it("names a new list, and Enter shows it", () => {
    const { el, onList } = mountLists({ available: true, error: "", marks: [], lists: [""], list: "" });
    pick(el).value = pick(el).options[pick(el).options.length - 1].value;
    pick(el).dispatchEvent(new Event("change"));
    const name = el.querySelector<HTMLInputElement>(".marks-list-name")!;
    name.value = " layout review ";
    name.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    expect(onList).toHaveBeenCalledWith("layout review");
  });

  it("hands a chosen file to the import, exports the list shown, and says what the import did", () => {
    const { el, onImport, onExport } = mountLists({ available: true, error: "", marks: [], lists: [""], list: "", note: "3 marks added to bring-up." });
    const input = el.querySelector<HTMLInputElement>("[data-marks-file]")!;
    const f = new File(["C38\n"], "bring-up.csv", { type: "text/csv" });
    Object.defineProperty(input, "files", { value: [f], configurable: true });
    input.dispatchEvent(new Event("change"));
    expect(onImport).toHaveBeenCalledWith(f);
    el.querySelector<HTMLButtonElement>('[data-action="export-marks"]')!.click();
    expect(onExport).toHaveBeenCalled();
    expect(el.querySelector('[role="status"]')!.textContent).toBe("3 marks added to bring-up.");
  });

  it("renames the list shown, and deletes it only on a second click (agni issue 2720)", () => {
    const { el, onRename, onDeleteList } = mountLists({ available: true, error: "", marks: [row({})], lists: ["", "probe"], list: "probe" });
    el.querySelector<HTMLButtonElement>('[data-action="rename-list"]')!.click();
    const name = el.querySelector<HTMLInputElement>("[data-list-rename]")!;
    expect(name.value).toBe("probe");
    name.value = "bench";
    name.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
    expect(onRename).toHaveBeenCalledWith("bench");
    const del = el.querySelector<HTMLButtonElement>('[data-action="delete-list"]')!;
    del.click();
    expect(onDeleteList).not.toHaveBeenCalled();
    expect(del.textContent).toBe("delete 1 mark?");
    del.click();
    expect(onDeleteList).toHaveBeenCalledTimes(1);
  });

  it("offers no delete for the default list or the acknowledgements", () => {
    const def = mountLists({ available: true, error: "", marks: [], lists: [""], list: "" });
    expect(def.el.querySelector('[data-action="delete-list"]')).toBeNull();
    expect(def.el.querySelector('[data-action="rename-list"]')).not.toBeNull();
    document.body.replaceChildren();
    const acks = mountLists({ available: true, error: "", marks: [], lists: [""], list: ACK_LIST });
    expect(acks.el.querySelector('[data-action="delete-list"]')).toBeNull();
    expect(acks.el.querySelector('[data-action="rename-list"]')).toBeNull();
  });

  it("points at the Checks panel while the acknowledgements are chosen", () => {
    const { el } = mountLists({ available: true, error: "", marks: [], lists: [""], list: ACK_LIST, acks: 1 });
    expect(el.textContent).toContain("The Checks panel lists the acknowledgements");
    expect(el.querySelector("[data-mark]")).toBeNull();
  });
});
