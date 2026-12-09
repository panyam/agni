// Panels popped out into their own windows (agni issue 2175). tsappkit-dock moves a panel into a
// window of its own, and calls back with the window's document. The panel's elements and the page's
// script state come along, so a selection follows between the windows with no messaging. What stays
// behind is anything bound to the page's document, which this module carries across.
//
// A window takes the page's theme, and follows it as it changes. dockview copies the page's style
// rules into the window once, as it opens. The viewer rewrites a few style elements as the reader
// works, such as the rules that hide a board's layers, so those carry data-live-style. Their copies
// from the opening would go stale, so they come out, and each live style in the page's head is
// mirrored into the window instead. A live style inside the panel moves with it and needs no mirror.

import { currentTheme, onThemeChange } from "./theme.js";

// LIVE is the attribute that marks a style element the viewer rewrites as the reader works.
export const LIVE = "data-live-style";

// liveStyle makes a style element in doc's head that popout windows follow.
export function liveStyle(doc: Document = document): HTMLStyleElement {
  const style = doc.createElement("style");
  style.setAttribute(LIVE, "");
  doc.head.appendChild(style);
  return style;
}

// PopoutDocuments keeps each open popout window's document in step with the page. opened and closed
// take tsappkit-dock's onDocument calls.
export class PopoutDocuments {
  private readonly windows = new Map<Document, () => void>();

  constructor(private readonly page: Document = document) {}

  // open lists the documents of the windows open now.
  get open(): Document[] {
    return [...this.windows.keys()];
  }

  opened(doc: Document): void {
    if (this.windows.has(doc)) return;
    const stops: (() => void)[] = [];
    this.theme(doc);
    stops.push(onThemeChange(() => this.theme(doc), this.page));
    dropStaleCopies(this.page, doc);
    stops.push(mirrorLiveStyles(this.page, doc));
    this.windows.set(doc, () => stops.forEach((s) => s()));
  }

  closed(doc: Document): void {
    this.windows.get(doc)?.();
    this.windows.delete(doc);
  }

  private theme(doc: Document): void {
    const dark = currentTheme(this.page) === "dark";
    doc.documentElement.classList.toggle("dark", dark);
    doc.documentElement.setAttribute("data-theme", dark ? "dark" : "light");
  }
}

// liveRules lists the rule texts of every live style element in either document, as dockview copied
// them, one rule to a style element.
function liveRules(...docs: Document[]): Set<string> {
  const out = new Set<string>();
  for (const d of docs) {
    for (const el of d.querySelectorAll<HTMLStyleElement>(`style[${LIVE}]`)) {
      try {
        // A style with no sheet, as in a document with no window, counts as its one rule.
        if (el.sheet) for (const r of el.sheet.cssRules) out.add(r.cssText);
        else if (el.textContent?.trim()) out.add(el.textContent.trim());
      } catch {
        // A sheet the browser won't read has no copies either.
      }
    }
  }
  return out;
}

// dropStaleCopies removes the copies dockview made in doc's head of the live styles' rules.
function dropStaleCopies(page: Document, doc: Document): void {
  const live = liveRules(page, doc);
  if (live.size === 0) return;
  for (const el of doc.head.querySelectorAll<HTMLStyleElement>(`style:not([${LIVE}])`)) {
    if (live.has((el.textContent ?? "").trim())) el.remove();
  }
}

// mirrorLiveStyles copies each live style in page's head into doc's head and keeps the copy's text in
// step, including live styles added later. It returns the function that stops it.
function mirrorLiveStyles(page: Document, doc: Document): () => void {
  const copies = new Map<HTMLStyleElement, HTMLStyleElement>();
  const sync = (src: HTMLStyleElement) => {
    let copy = copies.get(src);
    if (!copy) {
      copy = doc.createElement("style");
      copy.setAttribute("data-live-copy", "");
      doc.head.appendChild(copy);
      copies.set(src, copy);
    }
    if (copy.textContent !== src.textContent) copy.textContent = src.textContent;
  };
  const all = () => {
    const now = new Set(page.head.querySelectorAll<HTMLStyleElement>(`style[${LIVE}]`));
    for (const src of now) sync(src);
    for (const [src, copy] of copies) {
      if (!now.has(src)) {
        copy.remove();
        copies.delete(src);
      }
    }
  };
  all();
  const obs = new MutationObserver(all);
  obs.observe(page.head, { childList: true, subtree: true, characterData: true });
  return () => {
    obs.disconnect();
    for (const copy of copies.values()) copy.remove();
  };
}
