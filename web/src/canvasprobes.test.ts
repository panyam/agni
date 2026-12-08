import { describe, expect, it } from "vitest";
import { spreadTries } from "./canvas.js";

// The stack view's probes (data-stack-probes) try points on each copper layer (agni PR 2225). Many
// shapes can put their lowest point on one corner, and a corner that takes no click must not cost
// the layer its probe.
describe("spreadTries", () => {
  it("tries each pixel once, the lowest first, then points spread through the rest", () => {
    const corner = Array.from({ length: 40 }, () => ({ x: 100, y: 500 }));
    const elsewhere = Array.from({ length: 200 }, (_, i) => ({ x: 10 + i, y: 100 + (i % 50) }));
    const tries = spreadTries([...corner, ...elsewhere], 1);
    expect(tries[0]).toEqual({ x: 100, y: 500 });
    expect(tries.filter((t) => t.x === 100 && t.y === 500)).toHaveLength(1);
    expect(new Set(tries.map((t) => `${t.x},${t.y}`)).size).toBe(tries.length);
    expect(tries.length).toBe(48);
    expect(Math.max(...tries.map((t) => t.x)) - Math.min(...tries.map((t) => t.x))).toBeGreaterThan(150);
  });

  it("counts device pixels that round to one CSS pixel as one", () => {
    expect(spreadTries([{ x: 200, y: 400 }, { x: 200.8, y: 400.4 }, { x: 260, y: 300 }], 2)).toHaveLength(2);
  });
});
