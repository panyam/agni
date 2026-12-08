import { describe, it, expect } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { DARK_PALETTE } from "./darkpalette.js";

// The Go side writes the palette from DefaultStyle and DarkStyle (core/render's TestDarkPaletteFile).
describe("the dark palette", () => {
  it("is core/render's darkpalette.json", () => {
    const path = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "core", "render", "testdata", "darkpalette.json");
    expect(DARK_PALETTE).toEqual(JSON.parse(readFileSync(path, "utf8")));
  });
});
