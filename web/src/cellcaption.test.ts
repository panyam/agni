import { describe, expect, it } from "vitest";
import { captionNotes, parseCaptionMode, sameMpn } from "./cellcaption.js";
import type { Label } from "./packed.js";

const label = (text: string, extra: Partial<Label> = {}): Label => ({ x: 0, y: 0, text, height: 10, rotationDeg: 0, justify: "", color: "", maxWidth: 0, runs: [], ...extra });

// The issue's board: U1 captioned by its cell 40012345, MPN TLV70033DDCR. R1's caption already names
// its MPN, C1 has no MPN, and U1's designator is a field but no caption.
const labels = [
  label("U1", { refDes: "U1" }),
  label("40012345", { textKind: "cell", refDes: "U1" }),
  label("RC0402-10K", { textKind: "cell", refDes: "R1" }),
  label("CAP-100N", { textKind: "cell", refDes: "C1" }),
  label("IN"),
];
const mpns: Record<string, string> = { U1: "TLV70033DDCR", R1: "rc0402-10k " };
const mpnOf = (r: string) => mpns[r];

describe("captionNotes", () => {
  it("notes the caption that names a cell rather than its part's MPN, and only that one", () => {
    const notes = captionNotes(labels, mpnOf, "export");
    expect(notes).toHaveLength(1);
    expect(notes[0]).toMatchObject({ label: 1, refDes: "U1", caption: "40012345", mpn: "TLV70033DDCR", text: "40012345" });
    expect(notes[0].title).toContain("MPN TLV70033DDCR");
  });

  it("shows the MPN in the caption when the reader captions by MPN", () => {
    const notes = captionNotes(labels, mpnOf, "mpn");
    expect(notes.map((n) => n.text)).toEqual(["TLV70033DDCR"]);
    expect(notes[0].title).toContain("40012345");
  });

  it("notes nothing on a sheet with no Cell captions", () => {
    expect(captionNotes([label("U1", { refDes: "U1" }), label("IN")], mpnOf, "export")).toEqual([]);
  });
});

describe("sameMpn", () => {
  it("ignores case and spaces, and nothing else", () => {
    expect(sameMpn("RC0402-10K", "rc0402 -10k")).toBe(true);
    expect(sameMpn("40012345", "TLV70033DDCR")).toBe(false);
  });
});

describe("parseCaptionMode", () => {
  it("keeps the export's captions unless the reader chose MPN", () => {
    expect([parseCaptionMode(null), parseCaptionMode("mpn"), parseCaptionMode("junk")]).toEqual(["export", "mpn", "export"]);
  });
});
