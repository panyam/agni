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

// captionNotes lists the Cell captions on a sheet whose text differs from their part's MPN. A part
// with no MPN, or whose caption already names it, gets none.
export function captionNotes(labels: readonly Label[], mpnOf: (refDes: string) => string | undefined, mode: CaptionMode): CaptionNote[] {
  const out: CaptionNote[] = [];
  labels.forEach((l, i) => {
    if (l.textKind !== "cell" || !l.refDes) return;
    const mpn = mpnOf(l.refDes)?.trim();
    if (!mpn || sameMpn(mpn, l.text)) return;
    out.push({
      label: i,
      refDes: l.refDes,
      caption: l.text,
      mpn,
      text: mode === "mpn" ? mpn : l.text,
      title:
        mode === "mpn"
          ? `${l.refDes}: captioned by MPN. The export captions it ${l.text}, its library cell.`
          : `${l.refDes}: MPN ${mpn}. The export captions it ${l.text}, its library cell.`,
    });
  });
  return out;
}

// parseCaptionMode reads a stored choice. Anything but "mpn" keeps the export's captions.
export function parseCaptionMode(raw: string | null): CaptionMode {
  return raw === "mpn" ? "mpn" : "export";
}
