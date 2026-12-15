// Part captions that name a library cell rather than the part (agni issue 2581). Some EDIF exports
// caption U1 with its cell, 40012345, while U1's MPN, TLV70033DDCR, is a hidden property. The sheet
// then reads as if 40012345 were the part. The engine packs such a caption as kind "cell" with its
// part's ref-des. The viewer compares the caption with the part's MPN and marks the ones that differ.
// The reader may also caption parts by MPN, which changes the drawing only.

import type { Label } from "./packed.js";

// CaptionMode says what a part's Cell caption shows: the export's own text, or the part's MPN.
export type CaptionMode = "export" | "mpn";

export const CAPTION_MODE_KEY = "agni.captions.mode";

// CaptionNote is what the viewer draws for one Cell caption whose text is not its part's MPN.
export interface CaptionNote {
  label: number; // the caption's index among the sheet's labels
  refDes: string;
  caption: string; // the export's text
  mpn: string;
  text: string; // what the caption shows in this mode
  title: string; // the hover text
}

// sameMpn compares two part numbers as a reader would, ignoring case and spaces.
export function sameMpn(a: string, b: string): boolean {
  const norm = (s: string) => s.replace(/\s+/g, "").toUpperCase();
  return norm(a) === norm(b);
}

// captionNote is the note for one Cell caption of part refDes, or null when the part has no MPN or
// the caption already names it.
export function captionNote(caption: string, refDes: string, mpnOf: (refDes: string) => string | undefined, mode: CaptionMode): Omit<CaptionNote, "label"> | null {
  const mpn = mpnOf(refDes)?.trim();
  if (!mpn || sameMpn(mpn, caption)) return null;
  return {
    refDes,
    caption,
    mpn,
    text: mode === "mpn" ? mpn : caption,
    title:
      mode === "mpn"
        ? `${refDes}: captioned by MPN. The export captions it ${caption}, its library cell.`
        : `${refDes}: MPN ${mpn}. The export captions it ${caption}, its library cell.`,
  };
}

// captionNotes lists the Cell captions on a sheet whose text differs from their part's MPN. A part
// with no MPN, or whose caption already names it, gets none.
export function captionNotes(labels: readonly Label[], mpnOf: (refDes: string) => string | undefined, mode: CaptionMode): CaptionNote[] {
  const out: CaptionNote[] = [];
  labels.forEach((l, i) => {
    if (l.textKind !== "cell" || !l.refDes) return;
    const note = captionNote(l.text, l.refDes, mpnOf, mode);
    if (note) out.push({ label: i, ...note });
  });
  return out;
}

// CAPTION_MARK_FILL colours the ≠ after a caption that isn't its part's MPN. Amber reads on the light
// and the dark page.
export const CAPTION_MARK_FILL = "#d97706";

const SVGNS = "http://www.w3.org/2000/svg";

// markCaption draws note on a caption's <text>: its text for the mode, a small ≠ after it, and the
// note's hover text. The caption takes the pointer, so hovering it shows the part's MPN. Both the
// WebGL text overlay and the SVG drawing mark captions with it.
export function markCaption(t: SVGElement, note: Omit<CaptionNote, "label">): void {
  const doc = t.ownerDocument;
  t.textContent = note.text;
  const mark = doc.createElementNS(SVGNS, "tspan");
  mark.setAttribute("class", "caption-mark");
  mark.setAttribute("baseline-shift", "super");
  mark.setAttribute("font-size", "70%");
  mark.setAttribute("fill", CAPTION_MARK_FILL);
  mark.textContent = "\u2009\u2260";
  const title = doc.createElementNS(SVGNS, "title");
  title.textContent = note.title;
  t.append(mark, title);
  t.setAttribute("data-caption-differs", note.refDes);
  t.style.pointerEvents = "auto";
  t.style.cursor = "help";
}

// unmarkCaption undoes markCaption. restore writes the caption's own text back.
export function unmarkCaption(t: SVGElement, restore: (t: SVGElement) => void): void {
  t.textContent = "";
  restore(t);
  t.removeAttribute("data-caption-differs");
  t.style.removeProperty("pointer-events");
  t.style.removeProperty("cursor");
  if (!t.getAttribute("style")) t.removeAttribute("style");
}

// parseCaptionMode reads a stored choice. Anything but "mpn" keeps the export's captions.
export function parseCaptionMode(raw: string | null): CaptionMode {
  return raw === "mpn" ? "mpn" : "export";
}

// markSvgCaptions marks the Cell captions an SVG drawing holds, each a <text> inside
// <g data-caption-ref="U1"> (core/render/svg.go), and puts back the ones an earlier call marked
// (agni issue 2584). A null mpnOf marks none. It returns how many it marked. A caption drawn in
// several runs keeps the export's text, as the WebGL overlay keeps one drawn on several lines.
export function markSvgCaptions(root: ParentNode, mpnOf: ((refDes: string) => string | undefined) | null, mode: CaptionMode): number {
  let marked = 0;
  for (const g of root.querySelectorAll<SVGGElement>("g[data-caption-ref]")) {
    const t = g.querySelector<SVGElement>("text");
    if (!t) continue;
    const kept = t.getAttribute("data-caption-text");
    if (kept === null && t.children.length > 0) continue;
    const caption = kept ?? t.textContent ?? "";
    if (kept !== null) {
      unmarkCaption(t, (el) => (el.textContent = caption));
      t.removeAttribute("data-caption-text");
    }
    const note = mpnOf ? captionNote(caption, g.getAttribute("data-caption-ref") ?? "", mpnOf, mode) : null;
    if (!note) continue;
    t.setAttribute("data-caption-text", caption);
    markCaption(t, note);
    marked++;
  }
  return marked;
}

// CaptionState holds the open design's MPN lookup and the reader's caption mode, for every drawing
// on the page: the canvas and each sheet view beside it (agni issue 2584). A drawing subscribes and
// marks its captions again on each change.
export class CaptionState {
  mpnOf: ((refDes: string) => string | undefined) | null = null;
  mode: CaptionMode = "export";
  private readonly listeners = new Set<() => void>();

  // set changes the lookup, the mode or both, and tells every subscriber.
  set(change: { mpnOf?: ((refDes: string) => string | undefined) | null; mode?: CaptionMode }): void {
    if (change.mpnOf !== undefined) this.mpnOf = change.mpnOf;
    if (change.mode !== undefined) this.mode = change.mode;
    for (const l of this.listeners) l();
  }

  // subscribe calls fn on each change, and returns the call that stops it.
  subscribe(fn: () => void): () => void {
    this.listeners.add(fn);
    return () => this.listeners.delete(fn);
  }
}
