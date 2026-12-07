// A board open runs through several phases, and on a large board or a slow link any of them can be
// the slow one (agni issue 2158). The loader names the phase it is in, and a finished open logs each
// phase's time, so a report of a slow open says where the time went.

// MB is how the loader counts megabytes, as the Load page counts a design's files.
const MB = 1 << 20;

// downloadLabel is the loader's label while a board's layers arrive. total is the layers' encoded size
// from the board catalog, or 0 when the catalog gave none, and then the label counts bytes alone.
export function downloadLabel(got: number, total: number): string {
  const mb = (b: number) => (b / MB).toFixed(1);
  if (total <= 0) return `downloading board… ${mb(got)} MB`;
  return `downloading board… ${mb(Math.min(got, total))} of ${mb(total)} MB`;
}

// OpenPhases times the phases of one open. Entering a phase ends the one before it. Each phase
// appears once in the line, in the order it was first entered, with its times added up.
export class OpenPhases {
  private readonly started: number;
  private readonly spans = new Map<string, number>();
  private current: { name: string; at: number } | null = null;
  private last = 0;
  bytes = 0;

  constructor(readonly now: () => number = () => performance.now()) {
    this.started = now();
  }

  // enter starts the named phase. from backdates its start to a time already past, as when the
  // download ended at its last byte and decoding started then. The phase before it ends there too.
  enter(name: string, from?: number): void {
    const at = from ?? this.now();
    this.close(at);
    this.current = { name, at };
  }

  // elapsed is the time since the open started, in milliseconds.
  elapsed(): number {
    return this.now() - this.started;
  }

  // end closes the phase in progress and returns the open's whole time in milliseconds.
  end(): number {
    this.close(this.now());
    return Math.round(this.last - this.started);
  }

  // line lists each phase's time, as "reading design 40, preparing board 900, … ms", with the bytes
  // the download counted beside it.
  line(): string {
    const parts = [...this.spans].map(([name, ms]) => `${name} ${Math.round(ms)}${name === "downloading board" && this.bytes > 0 ? ` (${(this.bytes / MB).toFixed(1)} MB)` : ""}`);
    return `${parts.join(", ")} ms`;
  }

  private close(at: number): void {
    if (this.current) {
      const ms = Math.max(0, at - this.current.at);
      this.spans.set(this.current.name, (this.spans.get(this.current.name) ?? 0) + ms);
      this.current = null;
    }
    this.last = Math.max(this.last, at);
  }
}
