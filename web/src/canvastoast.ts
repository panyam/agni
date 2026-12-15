// The canvas's toasts (agni issue 2608). A note that states a one-off fact about the design, such as
// the back-annotation note, used to be a strip over the drawing with no way to close it. Each such
// note now sits in a `.canvas-toast` with a close button. A closed toast stays closed for that design
// in that tab, and the status bar's Notes button shows the closed ones again.
//
// The note's own strip function still fills the note and sets its `on` class, so the toast shows by
// CSS while its note is on and the toast is not closed. This module only closes and reopens.

// ToastStorage is the part of sessionStorage the toasts read and write.
export interface ToastStorage {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
}

// closedKey names where a toast's closed state is kept, per design and per toast kind.
export function closedKey(design: string, kind: string): string {
  return `agni:toast-closed:${design}:${kind}`;
}

// canvasToasts wires the close buttons of every `.canvas-toast` under root, and the Notes button.
// design names the design the page shows, such as its path. A toast whose kind was closed for that
// design starts closed. Notes shows while any closed toast's note is on, with their count, and a
// click on it opens them all again. storage null keeps the closed state for the page alone.
export function canvasToasts(root: HTMLElement | null, notes: HTMLButtonElement | null, design: string, storage: ToastStorage | null): { refresh: () => void } {
  const toasts = root ? [...root.querySelectorAll<HTMLElement>(".canvas-toast")] : [];
  const on = (t: HTMLElement) => [...t.children].some((c) => c.classList.contains("on"));
  const refresh = () => {
    if (!notes) return;
    const closed = toasts.filter((t) => t.classList.contains("closed") && on(t)).length;
    notes.hidden = closed === 0;
    notes.textContent = closed === 1 ? "1 note" : `${closed} notes`;
  };
  for (const t of toasts) {
    const kind = t.dataset.toast ?? "";
    if (storage?.getItem(closedKey(design, kind)) === "1") t.classList.add("closed");
    t.querySelector<HTMLButtonElement>(".toast-close")?.addEventListener("click", () => {
      t.classList.add("closed");
      storage?.setItem(closedKey(design, kind), "1");
      refresh();
    });
    if (typeof MutationObserver !== "undefined") {
      new MutationObserver(refresh).observe(t, { subtree: true, attributes: true, attributeFilter: ["class"] });
    }
  }
  notes?.addEventListener("click", () => {
    for (const t of toasts) t.classList.remove("closed");
    refresh();
  });
  refresh();
  return { refresh };
}
