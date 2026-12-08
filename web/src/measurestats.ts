// MoveStats sums what Measure's readout costs over a run of cursor moves, so a reader on a board we
// cannot see can send the numbers alone (agni issue 2181). Every MOVES_PER_LINE moves it gives one
// line for the console, in the manner of the board open's `agni drew board` line, and starts again.

// MOVES_PER_LINE is how many moves one line sums.
export const MOVES_PER_LINE = 120;

// MoveCount is what one move tested: the features whose box held the cursor, and the pour edges their
// tests walked.
export interface MoveCount {
  tested: number;
  pourEdges: number;
}

export class MoveStats {
  private ms: number[] = [];
  private tested: number[] = [];
  private edges: number[] = [];

  // record adds one move, whose handler ran for took ms. It returns the line once the run reaches
  // MOVES_PER_LINE moves, and null before.
  record(took: number, count: MoveCount, features: number): string | null {
    this.ms.push(took);
    this.tested.push(count.tested);
    this.edges.push(count.pourEdges);
    if (this.ms.length < MOVES_PER_LINE) return null;
    const ms = spread(this.ms);
    const tested = spread(this.tested);
    const edges = spread(this.edges);
    const line =
      `agni measure: ${this.ms.length} moves, handler median ${ms.median.toFixed(1)} ms, p95 ${ms.p95.toFixed(1)} ms, worst ${ms.max.toFixed(1)} ms; ` +
      `of ${features} features, ${tested.p95} tested per move at p95 (most ${tested.max}); ` +
      `${edges.p95} pour edges walked per move at p95 (most ${edges.max})`;
    this.ms = [];
    this.tested = [];
    this.edges = [];
    return line;
  }
}

function spread(xs: number[]): { median: number; p95: number; max: number } {
  const s = [...xs].sort((a, b) => a - b);
  const at = (q: number) => s[Math.min(s.length - 1, Math.floor(q * s.length))];
  return { median: at(0.5), p95: at(0.95), max: s[s.length - 1] };
}
