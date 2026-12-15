import { describe, expect, it } from "vitest";
import { keepsView, revealView } from "./camera.js";
import { computeReveal, keepsSvgView } from "./svgview.js";

// A locate keeps a reader's zoom when what it lights is already in view and the reader is zoomed in
// at least as far as the reveal would go. Zoomed out to fit, it moves (agni issue 2587).
describe("keepsView", () => {
  const sheet = { minX: 0, minY: 0, maxX: 10000, maxY: 8000 };
  const box = { minX: 4000, minY: 3000, maxX: 4400, maxY: 3200 };
  const to = revealView(box, sheet, 1000, 800, false);
  const fit = { centerX: 5000, centerY: 4000, worldPerPixel: 12 };

  it("moves a view zoomed out to fit, though the box is in it", () => {
    expect(fit.worldPerPixel).toBeGreaterThan(to.worldPerPixel);
    expect(keepsView(fit, to, box, 1000, 800, false)).toBe(false);
  });

  it("keeps a view zoomed in further than the reveal, with the box in it", () => {
    const zoomed = { centerX: 4200, centerY: 3100, worldPerPixel: to.worldPerPixel / 2 };
    expect(keepsView(zoomed, to, box, 1000, 800, false)).toBe(true);
  });

  it("moves a zoomed-in view the box lies outside", () => {
    const elsewhere = { centerX: 9000, centerY: 7000, worldPerPixel: to.worldPerPixel / 2 };
    expect(keepsView(elsewhere, to, box, 1000, 800, false)).toBe(false);
  });

  it("keeps the view a reveal already went to", () => {
    expect(keepsView(to, to, box, 1000, 800, false)).toBe(true);
  });
});

describe("keepsSvgView", () => {
  const b = { x: 400, y: 300, w: 40, h: 20 };
  const to = computeReveal(b, 1000, 800);

  it("moves a view zoomed out to fit", () => {
    expect(keepsSvgView({ tx: 0, ty: 0, scale: to.scale / 8 }, to, b, 1000, 800)).toBe(false);
  });

  it("keeps a view zoomed in further, with the box in it", () => {
    const scale = to.scale * 1.5;
    const cur = { scale, tx: 500 - 420 * scale, ty: 400 - 310 * scale };
    expect(keepsSvgView(cur, to, b, 1000, 800)).toBe(true);
  });

  it("moves a zoomed-in view the box lies outside", () => {
    expect(keepsSvgView({ tx: 0, ty: 0, scale: to.scale * 1.5 }, to, b, 1000, 800)).toBe(false);
  });
});
