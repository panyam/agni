// The Load page's work (agni issue 1072). It reads a design into the engine's store, says what it is
// doing while it does, records the load, and hands over to the viewer. The viewer then opens a design
// with its drawing, netlist and board already parsed, so no panel there waits on a first read.
//
// The page (load.ts) is plain DOM over this module. This module takes its engine calls as ports, so a
// test can drive the whole flow.

// A LoadStepId is one stage the page shows. files is fetching the design's files into the browser
// engine, and is skipped where nothing is fetched (the server engine, a dropped design).
export type LoadStepId = "files" | "drawing" | "board";

export type LoadStepState = "waiting" | "running" | "done" | "failed";

export interface LoadStep {
  id: LoadStepId;
  label: string;
  state: LoadStepState;
  // detail says how far the step got or what it found, "" when there is nothing to add.
  detail: string;
}

// LoadView is what the flow pushes to the page.
export interface LoadView {
  steps(steps: LoadStep[]): void;
  // failed says the design could not be read, with the engine's reason. The page then offers the
  // viewer anyway, since a design with no netlist still has a drawing to look at.
  failed(reason: string): void;
}

// A Listing describes the design's files, for the files step's progress.
export interface Listing {
  // stamp is what a record of this load must match (engineboot.designStamp).
  stamp: string;
  files: number;
  bytes: number;
  // overCap says the server listed no files, since they are more than maxBytes, so the design is
  // read on the server and the browser fetches none of them (agni issue 1998).
  overCap?: boolean;
  maxBytes?: number;
}

// BoardRead is what reading the board found, from the Ingest answer's tiers.
export interface BoardRead {
  boardRead: boolean;
  boardPersisted: boolean;
}

export interface LoadDeps {
  uri: string;
  // fetches is whether the page fetches the design's files itself (the browser engine reading a
  // design the server or a static host holds).
  fetches: boolean;
  listing(): Promise<Listing>;
  // drawing reads the design's sheets (GetSummary), board its netlist and board (Ingest with
  // read_board), each into the engine's store. A load that opens on the board has no drawing step,
  // since the board draws from the board tier alone and the viewer reads the sheets after it draws
  // (agni issue 1501).
  drawing?: () => Promise<void>;
  board(): Promise<BoardRead>;
  // seeded says the page restored the design's parsed board from the server's seed (agni issue 1525).
  // A load that opens on the board then reads nothing more, since the board draws from the restored
  // tier and the viewer builds the check model after it draws (agni issue 1572). Reading the board
  // here cost Jetson about 400 ms before the viewer could open.
  seeded?: boolean;
  record(stamp: string): void;
  // open hands over to the viewer.
  open(): void;
  now?: () => number;
  log?: (line: string) => void;
}

// loadingLabel is one line for a loader that shows a load's steps in a single label, as the viewer
// does when it reads a design itself (agni issue 2080). It names the last running step, with its
// detail when there is one.
export function loadingLabel(steps: readonly LoadStep[]): string {
  const s = steps.filter((x) => x.state === "running").pop() ?? steps.find((x) => x.state === "waiting");
  if (!s) return "opening…";
  return s.detail ? `${s.label}, ${s.detail}…` : `${s.label}…`;
}

// LoadFlow runs one load and keeps the steps it shows. fetched is called as each design file
// arrives, so the files step counts them.
export class LoadFlow {
  private readonly list: LoadStep[];
  private total: { files: number; bytes: number; overCap?: boolean; maxBytes?: number } = { files: 0, bytes: 0 };
  private got = new Map<string, number>();

  constructor(
    private readonly deps: LoadDeps,
    private readonly view: LoadView,
  ) {
    this.list = [
      ...(deps.fetches ? [{ id: "files" as const, label: "Fetching the design's files", state: "waiting" as const, detail: "" }] : []),
      ...(deps.drawing ? [{ id: "drawing" as const, label: "Reading the schematic", state: "waiting" as const, detail: "" }] : []),
      { id: "board", label: "Reading the netlist and the board", state: "waiting", detail: "" },
    ];
  }

  steps(): LoadStep[] {
    return this.list.map((s) => ({ ...s }));
  }

  // fetched counts one design file the page fetched. A file fetched again for another worker counts
  // once, since the step says how much of the design has arrived.
  fetched(path: string, bytes: number): void {
    this.got.set(path, bytes);
    this.set("files", { detail: this.filesDetail() });
  }

  async run(): Promise<boolean> {
    const now = this.deps.now ?? (() => performance.now());
    const started = now();
    let listing: Listing;
    try {
      if (this.deps.fetches) this.set("files", { state: "running" });
      listing = await this.deps.listing();
      this.total = { files: listing.files, bytes: listing.bytes, overCap: listing.overCap, maxBytes: listing.maxBytes };
      if (this.deps.fetches) this.set("files", { detail: this.filesDetail() });
      if (this.deps.drawing) {
        this.set("drawing", { state: "running" });
        await this.deps.drawing();
        this.set("drawing", { state: "done" });
      }
      this.set("board", { state: "running" });
      const restored = this.deps.seeded === true && !this.deps.drawing;
      const b = restored ? { boardRead: true, boardPersisted: true } : await this.deps.board();
      // Every file a read needs has arrived by now, the board's included. A restored board needed none.
      if (this.deps.fetches) this.set("files", { state: "done", detail: restored ? "the server sent the parsed board" : this.filesDetail() });
      this.set("board", { state: "done", detail: b.boardRead ? "" : "this design has no board" });
      const ms = Math.round(now() - started);
      // The public demo's walk reads this line (web/browser/exercise.mjs).
      this.deps.log?.(`agni loaded ${this.deps.uri} in ${ms} ms: board ${b.boardRead ? (b.boardPersisted ? "persisted" : "not persisted") : "absent"}`);
    } catch (e) {
      // The files step runs beside the reads. When a read fails, the last running step is marked
      // failed, and any other running step goes back to waiting.
      const running = this.list.filter((s) => s.state === "running");
      for (const s of running.slice(0, -1)) this.set(s.id, { state: "waiting" });
      const last = running[running.length - 1];
      if (last) this.set(last.id, { state: "failed" });
      this.view.failed(e instanceof Error ? e.message : String(e));
      return false;
    }
    this.deps.record(listing.stamp);
    this.deps.open();
    return true;
  }

  private filesDetail(): string {
    const n = this.got.size;
    const mb = (b: number) => (b / (1 << 20)).toFixed(1);
    if (this.total.overCap) return `over the ${Math.round((this.total.maxBytes ?? 0) / (1 << 20))} MB this server lets a browser fetch, so the server reads it`;
    const bytes = [...this.got.values()].reduce((a, b) => a + b, 0);
    if (!this.total.files) return n ? `${n} files, ${mb(bytes)} MB` : "";
    return `${Math.min(n, this.total.files)} of ${this.total.files} files, ${mb(Math.min(bytes, this.total.bytes))} of ${mb(this.total.bytes)} MB`;
  }

  private set(id: LoadStepId, change: Partial<LoadStep>): void {
    const s = this.list.find((x) => x.id === id);
    if (!s) return;
    Object.assign(s, change);
    this.view.steps(this.steps());
  }
}
