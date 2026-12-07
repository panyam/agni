import { describe, it, expect } from "vitest";
import { OpenPhases, downloadLabel } from "./openphases.js";

describe("downloadLabel", () => {
  it("counts megabytes against the catalog's total, and alone when the catalog gave none", () => {
    expect(downloadLabel(13 << 20, 40 << 20)).toBe("downloading board… 13.0 of 40.0 MB");
    expect(downloadLabel(0, 40 << 20)).toBe("downloading board… 0.0 of 40.0 MB");
    // The answer's envelope runs a little past the catalog's sizes, so the count stops at the total.
    expect(downloadLabel(41 << 20, 40 << 20)).toBe("downloading board… 40.0 of 40.0 MB");
    expect(downloadLabel(5 << 19, 0)).toBe("downloading board… 2.5 MB");
  });
});

describe("OpenPhases", () => {
  it("times each phase, ends the download at its last byte, and adds up a phase entered twice", () => {
    let t = 1000;
    const p = new OpenPhases(() => t);
    p.enter("reading design");
    t = 1040;
    p.enter("preparing board");
    t = 1940;
    p.enter("downloading board");
    t = 4100;
    // The last byte arrived at 4040, and the decode that followed finished at 4100.
    p.enter("decoding", 4040);
    p.bytes = 12 << 20;
    // The merge after the decode counts as decoding too.
    p.enter("decoding");
    t = 4120;
    p.enter("drawing");
    t = 4240;
    expect(p.end()).toBe(3240);
    expect(p.line()).toBe("reading design 40, preparing board 900, downloading board 2100 (12.0 MB), decoding 80, drawing 120 ms");
  });

  it("leaves out a phase the open never entered", () => {
    let t = 0;
    const p = new OpenPhases(() => t);
    p.enter("reading design");
    t = 5;
    p.enter("decoding");
    t = 7;
    p.enter("drawing");
    t = 20;
    expect(p.end()).toBe(20);
    expect(p.line()).toBe("reading design 5, decoding 2, drawing 13 ms");
  });
});
