import { describe, expect, it } from "vitest";
import { MOVES_PER_LINE, MoveStats } from "./measurestats.js";

// agni issue 2181: Measure's console line gives numbers alone, so a reader can send it from a board we
// cannot see.
describe("MoveStats", () => {
  it("gives one line every run of moves, of times and counts alone, and starts again", () => {
    const stats = new MoveStats();
    let line: string | null = null;
    for (let i = 1; i <= MOVES_PER_LINE; i++) {
      // Every tenth move finds no feature, so the view's own snap runs.
      line = stats.record(i / 10, { tested: i, pourEdges: i * 1000, snapMs: i % 10 === 0 ? i / 100 : null, readoutMs: i / 20, edgeSegments: i === 1 ? 900 : 0 }, 5000);
      if (i < MOVES_PER_LINE) expect(line).toBeNull();
    }
    expect(line).toBe(
      "agni measure: 120 moves, handler median 6.1 ms, p95 11.5 ms, worst 12.0 ms; of 5000 features, 115 tested per move at p95 (most 120); pour edges walked per move median 61000, p95 115000 (most 120000); the view's snap ran on 12 moves, median 0.7 ms, p95 1.2 ms, worst 1.2 ms; the readout took median 3.0 ms, p95 5.8 ms, worst 6.0 ms, and tested 0 board-edge segments per move at p95 (most 900)",
    );
    expect(stats.record(1, { tested: 1, pourEdges: 0, snapMs: null, readoutMs: 0, edgeSegments: 0 }, 5000)).toBeNull();
  });
});
