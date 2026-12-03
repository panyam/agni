import { describe, expect, it, vi } from "vitest";
import { LoadFlow, loadingLabel, type LoadDeps, type LoadStep } from "./loadflow.js";

function deferred<T>() {
  let resolve!: (v: T) => void;
  let reject!: (e: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function harness(over: Partial<LoadDeps> = {}) {
  const pushed: LoadStep[][] = [];
  const failed: string[] = [];
  const order: string[] = [];
  const deps: LoadDeps = {
    uri: "mount://m/b.kicad_sch",
    fetches: true,
    listing: async () => ({ stamp: "st", files: 2, bytes: 3 << 20 }),
    drawing: vi.fn(async () => void order.push("drawing")),
    board: vi.fn(async () => (order.push("board"), { boardRead: true, boardPersisted: true })),
    record: vi.fn((s: string) => void order.push(`record ${s}`)),
    open: vi.fn(() => void order.push("open")),
    now: (() => {
      let t = 0;
      return () => (t += 100);
    })(),
    log: vi.fn(),
    ...over,
  };
  const flow = new LoadFlow(deps, { steps: (s) => pushed.push(s), failed: (r) => failed.push(r) });
  const last = () => pushed[pushed.length - 1] ?? flow.steps();
  return { flow, deps, pushed, failed, order, last };
}

// agni issue 1072: the Load page reads a design's drawing, netlist and board into the store, records
// what it read and opens the viewer, and says at each step how far it got.
describe("the Load page's flow", () => {
  it("reads the drawing, then the board, then records the read and opens the viewer", async () => {
    const h = harness();
    expect(await h.flow.run()).toBe(true);
    expect(h.order).toEqual(["drawing", "board", "record st", "open"]);
    expect(h.last().map((s) => [s.id, s.state])).toEqual([["files", "done"], ["drawing", "done"], ["board", "done"]]);
    // The public demo's walk reads this line.
    expect(h.deps.log).toHaveBeenCalledWith("agni loaded mount://m/b.kicad_sch in 100 ms: board persisted");
  });

  // A first browser-engine visit restores the parsed board from the server's seed, and an open on the
  // board draws from it alone (agni issue 1572). Reading it again cost Jetson about 400 ms.
  it("reads nothing more for a seeded load that opens on the board, and still records and opens", async () => {
    const h = harness({ drawing: undefined, seeded: true });
    expect(await h.flow.run()).toBe(true);
    expect(h.order).toEqual(["record st", "open"]);
    expect(h.deps.board).not.toHaveBeenCalled();
    expect(h.last().map((s) => [s.id, s.state])).toEqual([["files", "done"], ["board", "done"]]);
    expect(h.deps.log).toHaveBeenCalledWith("agni loaded mount://m/b.kicad_sch in 100 ms: board persisted");
  });

  it("still reads the board for a seeded load that opens on a schematic, or an unseeded one on the board", async () => {
    const schematic = harness({ seeded: true });
    await schematic.flow.run();
    expect(schematic.order).toEqual(["drawing", "board", "record st", "open"]);
    const unseeded = harness({ drawing: undefined, seeded: false });
    await unseeded.flow.run();
    expect(unseeded.order).toEqual(["board", "record st", "open"]);
  });

  it("counts the files as they arrive, each once", async () => {
    const board = deferred<{ boardRead: boolean; boardPersisted: boolean }>();
    const h = harness({ board: () => board.promise });
    const running = h.flow.run();
    await vi.waitFor(() => expect(h.last().find((s) => s.id === "board")?.state).toBe("running"));
    h.flow.fetched("b.kicad_sch", 1 << 20);
    h.flow.fetched("b.kicad_sch", 1 << 20); // the same file again, for another worker
    expect(h.last().find((s) => s.id === "files")?.detail).toBe("1 of 2 files, 1.0 of 3.0 MB");
    board.resolve({ boardRead: false, boardPersisted: false });
    await running;
    expect(h.last().find((s) => s.id === "board")?.detail).toBe("this design has no board");
  });

  it("shows no files step where the page fetches nothing", () => {
    expect(harness({ fetches: false }).flow.steps().map((s) => s.id)).toEqual(["drawing", "board"]);
  });

  // If a design cannot be read, the Load page keeps it and shows the reason. A viewer opened on it
  // would fail at its first question.
  it("stops at the step that failed, says why, and neither records nor opens", async () => {
    const h = harness({ board: async () => { throw new Error("no netlist in b.kicad_sch"); } });
    expect(await h.flow.run()).toBe(false);
    expect(h.failed).toEqual(["no netlist in b.kicad_sch"]);
    expect(h.last().find((s) => s.id === "board")?.state).toBe("failed");
    expect(h.last().find((s) => s.id === "drawing")?.state).toBe("done");
    expect(h.deps.record).not.toHaveBeenCalled();
    expect(h.deps.open).not.toHaveBeenCalled();
  });
});

// agni issue 1501: a load that opens on the board reads no schematic first.
describe("a load that opens on the board", () => {
  it("reads the board without the drawing, then records the read and opens the viewer", async () => {
    const h = harness({ drawing: undefined });
    expect(await h.flow.run()).toBe(true);
    expect(h.order).toEqual(["board", "record st", "open"]);
    expect(h.last().map((s) => [s.id, s.state])).toEqual([["files", "done"], ["board", "done"]]);
  });
});

// A design over the server's cap lists no files, so the browser fetches none, the server reads it,
// and the Load page still opens the viewer, saying why no file was fetched (agni issue 1998).
describe("a design over the server's cap", () => {
  it("reads on the server, records the read and opens the viewer, saying why", async () => {
    const h = harness({ listing: async () => ({ stamp: "over the cap at 300 bytes", files: 0, bytes: 300 << 20, overCap: true, maxBytes: 256 << 20 }) });
    expect(await h.flow.run()).toBe(true);
    expect(h.failed).toEqual([]);
    expect(h.order).toEqual(["drawing", "board", "record over the cap at 300 bytes", "open"]);
    const files = h.last().find((s) => s.id === "files");
    expect(files?.state).toBe("done");
    expect(files?.detail).toBe("over the 256 MB this server lets a browser fetch, so the server reads it");
  });
});

describe("the viewer's one-line loader", () => {
  const step = (id: LoadStep["id"], label: string, state: LoadStep["state"], detail = ""): LoadStep => ({ id, label, state, detail });
  it("names the last running step with its detail, else the first waiting one", () => {
    const files = step("files", "Fetching the design's files", "running", "3 of 29 files, 1.0 of 12.1 MB");
    const board = step("board", "Reading the netlist and the board", "waiting");
    expect(loadingLabel([files, board])).toBe("Fetching the design's files, 3 of 29 files, 1.0 of 12.1 MB…");
    expect(loadingLabel([files, { ...board, state: "running" }])).toBe("Reading the netlist and the board…");
    expect(loadingLabel([{ ...files, state: "waiting", detail: "" }, board])).toBe("Fetching the design's files…");
    expect(loadingLabel([{ ...files, state: "done" }, { ...board, state: "done" }])).toBe("opening…");
  });
});
