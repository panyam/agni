// @vitest-environment jsdom
import { describe, expect, it } from "vitest";
import { madeOnLink, markArrival, markLink, markNote, markNoteView, withLinks, type PageKnobs } from "./marklink.js";
import type { MarkRow } from "./marks.js";

const knobs: PageKnobs = { flatten: false, board: "", design: "", ruleSets: [], layout: "", symbols: false };

function row(over: Partial<MarkRow>): MarkRow {
  return { name: "marks/k.m1", key: "component:C38", title: "C38", sel: { kind: "component", ref: "C38" }, note: "check value", state: "open", reading: "open", resolved: false, reason: "", from: "", author: "", when: "", link: "", madeOn: "", list: "", ...over };
}

describe("a link to a mark (agni issue 1614)", () => {
  it("opens the design the reader has open, keeping the page's knobs and leaving the sheet to the mark", () => {
    expect(markLink("probe", "boards/jetson-cut-r2", { ...knobs, flatten: true }, "marks/k.m1")).toBe("/mounts/probe/boards/jetson-cut-r2/view?flatten=1&mark=marks%2Fk.m1");
  });

  it("offers the revision a mark was made on when that is a mount design", () => {
    expect(madeOnLink("mount://probe/boards/jetson-cut", knobs, "marks/k.m1")).toBe("/mounts/probe/boards/jetson-cut/view?mark=marks%2Fk.m1");
    expect(madeOnLink("designs/abc", knobs, "marks/k.m1")).toBe("");
  });

  it("links a row to itself, and to where it was made only when that is another revision", () => {
    const here = withLinks(row({}), "probe", "boards/jetson-cut-r2", knobs);
    expect(here).toMatchObject({ link: "/mounts/probe/boards/jetson-cut-r2/view?mark=marks%2Fk.m1", madeOn: "" });
    const older = withLinks(row({ from: "mount://probe/boards/jetson-cut" }), "probe", "boards/jetson-cut-r2", knobs);
    expect(older.madeOn).toBe("/mounts/probe/boards/jetson-cut/view?mark=marks%2Fk.m1");
  });

  it("selects a mark the revision has, and says what became of one it lacks or that was deleted", () => {
    const found = row({ state: "changed", reading: "changed" });
    const gone = row({ name: "marks/k.m2", title: "C34", note: "check the sense filter", state: "missing", reading: "missing", from: "mount://probe/boards/jetson-cut", madeOn: "/mounts/probe/boards/jetson-cut/view?mark=marks%2Fk.m2" });
    const rows = [found, gone];

    expect(markArrival(rows, "marks/k.m1")).toEqual({ kind: "found", row: found });
    expect(markNote(markArrival(rows, "marks/k.m1"))).toBeNull();

    expect(markNote(markArrival(rows, "marks/k.m2"))).toEqual({
      text: 'C34, marked "check the sense filter", is missing on this revision.',
      href: "/mounts/probe/boards/jetson-cut/view?mark=marks%2Fk.m2",
      label: "Open it on boards/jetson-cut, where it was made",
    });
    // Made on the open revision, so there is nowhere else to send the reader.
    expect(markNote(markArrival([row({ reading: "missing", state: "missing" })], "marks/k.m1"))?.href).toBe("");

    expect(markArrival(rows, "marks/k.gone")).toEqual({ kind: "deleted" });
    expect(markNote(markArrival(rows, "marks/k.gone"))?.text).toContain("deleted");
  });

  it("fills the toast with the offer as a link, and reopens a toast the reader closed", () => {
    document.body.innerHTML = '<div class="canvas-toast closed"><div id="n"></div></div>';
    const el = document.getElementById("n")!;
    const set = markNoteView(el);
    set({ text: "C34 is missing.", href: "/mounts/probe/b/view?mark=marks%2Fk", label: "Open it on b, where it was made" });
    expect(el.classList.contains("on")).toBe(true);
    expect(el.closest(".canvas-toast")!.classList.contains("closed")).toBe(false);
    const a = el.querySelector<HTMLAnchorElement>('a[data-action="open-made-on"]')!;
    expect(a.getAttribute("href")).toBe("/mounts/probe/b/view?mark=marks%2Fk");
    expect(el.textContent).toBe("C34 is missing. Open it on b, where it was made");
    set(null);
    expect(el.classList.contains("on")).toBe(false);
    expect(el.textContent).toBe("");
  });
});
