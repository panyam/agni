import { describe, it, expect } from "vitest";
import { readdirSync, readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { fromBinary } from "@bufbuild/protobuf";
import { PackedSheetSchema, type PackedSheet } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { mergeBoardChunks, boardOrigin } from "./boardchunks.js";
import { toRenderable, type DecodedSheet } from "./packed.js";
import { highlightSheet } from "./highlights.js";
import { PickIndex } from "./canvaspick.js";

// The Go packer's twin (core/render/boardchunks_test.go, TestBoardChunksTwin): a board packed whole,
// and the same board packed one chunk per layer row.
const dir = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "core", "render", "testdata", "board_chunks_twin");
const read = (name: string): PackedSheet => fromBinary(PackedSheetSchema, new Uint8Array(readFileSync(join(dir, name))));
const whole = toRenderable(read("whole.binpb"));
const chunks = readdirSync(dir)
  .filter((n) => n.startsWith("chunk"))
  .sort()
  .map(read);

function sameSheet(got: DecodedSheet, want: DecodedSheet): void {
  expect(got.originX).toBe(want.originX);
  expect(got.originY).toBe(want.originY);
  expect(got.primitives).toEqual(want.primitives);
  expect([...got.vertices]).toEqual([...want.vertices]);
  expect(got.keys).toEqual(want.keys);
  expect(got.labels).toEqual(want.labels);
}

describe("mergeBoardChunks", () => {
  it("has a real board's chunks to merge", () => {
    expect(chunks.length).toBeGreaterThanOrEqual(8);
    expect(whole.primitives.length).toBeGreaterThan(1000);
    expect(whole.labels.length).toBeGreaterThan(10);
    expect(chunks.every((c) => c.layer !== "" && c.runs.length > 0)).toBe(true);
  });

  // The canvas draws and picks in pack order, and a board's pack order interleaves its layers, so a
  // merge must put every chunk's primitives back where the whole board packs them.
  it("gives the whole board whichever order the chunks arrive in", () => {
    sameSheet(toRenderable(mergeBoardChunks(chunks)), whole);
    sameSheet(toRenderable(mergeBoardChunks([...chunks].reverse())), whole);
  });

  it("keeps a remembered origin when a chunk arrives later", () => {
    const some = chunks.filter((_, i) => i % 2 === 0);
    const origin = boardOrigin(some)!;
    const later = toRenderable(mergeBoardChunks(chunks, origin));
    expect(later.originX).toBe(Number(origin.x));
    const dx = Number(origin.x) - whole.originX;
    const dy = Number(origin.y) - whole.originY;
    for (let i = 0; i < whole.vertices.length; i += 2) {
      if (later.vertices[i] + dx !== whole.vertices[i] || later.vertices[i + 1] + dy !== whole.vertices[i + 1]) {
        throw new Error(`vertex ${i / 2} moved: ${later.vertices[i] + dx},${later.vertices[i + 1] + dy} against ${whole.vertices[i]},${whole.vertices[i + 1]}`);
      }
    }
  });

  // A highlight and a click land on the same copper in a merged board as in a whole one, with the
  // chunks fetched in either order.
  it("lights and picks the same copper as the whole board", () => {
    const net = whole.keys.find((k) => k.net !== "")!.net;
    const part = whole.keys.find((k) => k.refDes !== "")!.refDes;
    const specs = [{ components: [], nets: [net], pins: [], netIds: [], busIds: [], color: "#ff0000", alpha: 1, shape: 0 }, { components: [part], nets: [], pins: [], netIds: [], busIds: [], color: "#00ff00", alpha: 1, shape: 0 }] as unknown as Parameters<typeof highlightSheet>[1];
    const want = highlightSheet(whole, specs);
    expect(want.every((g) => g.primitives.size > 0)).toBe(true);
    const wholePicks = new PickIndex(whole);
    for (const order of [chunks, [...chunks].reverse()]) {
      const merged = toRenderable(mergeBoardChunks(order));
      expect(highlightSheet(merged, specs)).toEqual(want);
      const picks = new PickIndex(merged);
      let picked = 0;
      for (const k of whole.keys.slice(0, 400)) {
        const p = whole.primitives[k.primitive];
        const x = whole.vertices[p.firstVertex * 2];
        const y = whole.vertices[p.firstVertex * 2 + 1];
        const got = picks.pick(x, y, 1000);
        expect(got).toEqual(wholePicks.pick(x, y, 1000));
        if (got) picked++;
      }
      expect(picked).toBeGreaterThan(100);
    }
  });
});
