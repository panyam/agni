import { beforeEach, describe, expect, it } from "vitest";
import { canvasToasts, closedKey, type ToastStorage } from "./canvastoast.js";

function memory(): ToastStorage & { items: Map<string, string> } {
  const items = new Map<string, string>();
  return { items, getItem: (k) => items.get(k) ?? null, setItem: (k, v) => void items.set(k, v) };
}

// page builds two toasts, as ViewerPage.html holds them, and the status bar's Notes button.
function page(): { root: HTMLElement; notes: HTMLButtonElement; toast: (kind: string) => HTMLElement; note: (kind: string) => HTMLElement } {
  document.body.innerHTML = `
    <div class="canvas-toasts">
      <div class="canvas-toast" data-toast="hierarchy"><button class="toast-close"></button><div class="hierarchy-note"></div></div>
      <div class="canvas-toast" data-toast="back-annotated"><button class="toast-close"></button><div class="drawing-note"></div></div>
    </div>
    <button id="toast-notes" hidden></button>`;
  const toast = (kind: string) => document.querySelector<HTMLElement>(`[data-toast="${kind}"]`)!;
  return {
    root: document.querySelector<HTMLElement>(".canvas-toasts")!,
    notes: document.getElementById("toast-notes") as HTMLButtonElement,
    toast,
    note: (kind) => toast(kind).lastElementChild as HTMLElement,
  };
}

describe("canvasToasts", () => {
  beforeEach(() => {
    document.body.innerHTML = "";
  });

  it("closes a toast, keeps it closed for that design, and leaves another design's open", () => {
    const store = memory();
    const p = page();
    p.note("back-annotated").classList.add("on");
    const t = canvasToasts(p.root, p.notes, "/mounts/edif/a.eds/view", store);
    expect(p.toast("back-annotated").classList.contains("closed")).toBe(false);
    expect(p.notes.hidden, "Notes shows before anything is closed").toBe(true);

    p.toast("back-annotated").querySelector<HTMLButtonElement>(".toast-close")!.click();
    expect(p.toast("back-annotated").classList.contains("closed")).toBe(true);
    expect(store.items.get(closedKey("/mounts/edif/a.eds/view", "back-annotated"))).toBe("1");
    t.refresh();
    expect(p.notes.hidden).toBe(false);
    expect(p.notes.textContent).toBe("1 note");

    const again = page();
    again.note("back-annotated").classList.add("on");
    canvasToasts(again.root, again.notes, "/mounts/edif/a.eds/view", store);
    expect(again.toast("back-annotated").classList.contains("closed"), "a reload brought the toast back").toBe(true);
    expect(again.toast("hierarchy").classList.contains("closed"), "closing one toast closed the other").toBe(false);

    const other = page();
    other.note("back-annotated").classList.add("on");
    canvasToasts(other.root, other.notes, "/mounts/edif/b.eds/view", store);
    expect(other.toast("back-annotated").classList.contains("closed"), "another design's toast starts closed").toBe(false);
    expect(store.items.size).toBe(1);
  });

  it("counts only closed toasts whose note is on, and Notes opens them again", () => {
    const store = memory();
    store.setItem(closedKey("d", "hierarchy"), "1");
    store.setItem(closedKey("d", "back-annotated"), "1");
    const p = page();
    p.note("hierarchy").classList.add("on");
    canvasToasts(p.root, p.notes, "d", store);
    expect(p.notes.hidden).toBe(false);
    expect(p.notes.textContent, "a closed toast with nothing to say was counted").toBe("1 note");

    p.notes.click();
    expect(p.root.querySelectorAll(".canvas-toast.closed").length).toBe(0);
    expect(p.notes.hidden).toBe(true);
  });

  it("does nothing without a toast stack or a Notes button", () => {
    expect(() => canvasToasts(null, null, "d", null)).not.toThrow();
  });
});
