// screenOf places board millimetres on screen from the measuring tool's own readout, as a reader would
// (agni issue 133). It moves the cursor to two points of a stage, reads where the tool says they lie,
// and maps any board point to the client point between them. The tool must be on.

import type { Page } from "playwright-core";

export function boardPoint(text: string): { x: number; y: number } {
  const m = text.match(/x (-?[\d.]+)\s+y (-?[\d.]+) mm/);
  if (!m) throw new Error(`the readout says ${JSON.stringify(text)}`);
  return { x: Number(m[1]), y: Number(m[2]) };
}

// screenOf places board points on screen from two cursor readings in the stage. It holds Alt while it
// reads, so the tool places free points rather than snapping them to copper (agni issue 2027).
export async function screenOf(page: Page, stage: string): Promise<(p: { x: number; y: number }) => { x: number; y: number }> {
  const box = await page.locator(stage).boundingBox();
  if (!box) throw new Error(`${stage} has no box`);
  const a = { x: box.x + box.width * 0.4, y: box.y + box.height * 0.45 };
  const b = { x: box.x + box.width * 0.6, y: box.y + box.height * 0.6 };
  const cursor = page.locator(`${stage} [data-measure-cursor]`);
  await page.keyboard.down("Alt");
  await page.mouse.move(a.x, a.y);
  const ma = boardPoint((await cursor.textContent()) ?? "");
  await page.mouse.move(b.x, b.y);
  const mb = boardPoint((await cursor.textContent()) ?? "");
  await page.keyboard.up("Alt");
  const sx = (b.x - a.x) / (mb.x - ma.x);
  const sy = (b.y - a.y) / (mb.y - ma.y);
  return (p) => ({ x: a.x + (p.x - ma.x) * sx, y: a.y + (p.y - ma.y) * sy });
}

