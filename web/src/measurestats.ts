// MoveStats sums what Measure's readout costs over a run of cursor moves, so a reader on a board we
// cannot see can send the numbers alone (agni issue 2181). Every MOVES_PER_LINE moves it gives one
// line for the console, in the manner of the board open's `agni drew board` line, and starts again.

// MOVES_PER_LINE is how many moves one line sums.
export const MOVES_PER_LINE = 120;

// MoveCount is what one move tested: the features whose box held the cursor, and the pour edges their
// tests walked. snapMs is how long the view's own snap ran, on a move where no feature held the
// cursor, and null on a move where it did not run. readoutMs is how long writing the readout took
// (agni issue 2289), and edgeSegments the board-edge segments it tested, 0 once a feature's edge
// distance is known.
export interface MoveCount {
  tested: number;
  pourEdges: number;
  snapMs: number | null;
  readoutMs: number;
  edgeSegments: number;
}

export class MoveStats {
  private ms: number[] = [];
  private tested: number[] = [];
  private edges: number[] = [];
  private snaps: number[] = [];
  private readouts: number[] = [];
  private edgeSegs: number[] = [];

  // record adds one move, whose handler ran for took ms. It returns the line once the run reaches
  // MOVES_PER_LINE moves, and null before.
  record(took: number, count: MoveCount, features: number): string | null {
    this.ms.push(took);
    this.tested.push(count.tested);
    this.edges.push(count.pourEdges);
    if (count.snapMs !== null) this.snaps.push(count.snapMs);
    this.readouts.push(count.readoutMs);
    this.edgeSegs.push(count.edgeSegments);
    if (this.ms.length < MOVES_PER_LINE) return null;
    const ms = spread(this.ms);
    const tested = spread(this.tested);
    const edges = spread(this.edges);
    const snaps = this.snaps.length ? spread(this.snaps) : null;
    const readouts = spread(this.readouts);
    const edgeSegs = spread(this.edgeSegs);
    const line =
      `agni measure: ${this.ms.length} moves, handler median ${ms.median.toFixed(1)} ms, p95 ${ms.p95.toFixed(1)} ms, worst ${ms.max.toFixed(1)} ms; ` +
      `of ${features} features, ${tested.p95} tested per move at p95 (most ${tested.max}); ` +
      `pour edges walked per move median ${edges.median}, p95 ${edges.p95} (most ${edges.max}); ` +
      (snaps ? `the view's snap ran on ${this.snaps.length} moves, median ${snaps.median.toFixed(1)} ms, p95 ${snaps.p95.toFixed(1)} ms, worst ${snaps.max.toFixed(1)} ms` : "the view's snap ran on 0 moves") +
      `; the readout took median ${readouts.median.toFixed(1)} ms, p95 ${readouts.p95.toFixed(1)} ms, worst ${readouts.max.toFixed(1)} ms, ` +
      `and tested ${edgeSegs.p95} board-edge segments per move at p95 (most ${edgeSegs.max})`;
    this.ms = [];
    this.snaps = [];
    this.readouts = [];
    this.edgeSegs = [];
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
