import { describe, expect, it, vi } from "vitest";

// startEngine's lanes are tsappkit's, so a fake stands in for them and records what each was given.
const calls = vi.hoisted(() => ({ compiled: [] as string[], lanes: [] as unknown[], workers: [] as unknown[] }));
vi.mock("@panyam/tsappkit/wasmhost", () => {
  const worker = {};
  return {
    compileWasm: (url: string) => {
      calls.compiled.push(url);
      return Promise.resolve({ compiled: url });
    },
    startLane: (opts: { wasm: unknown }) => {
      calls.lanes.push(opts.wasm);
      return { worker: async () => worker, fetch: async () => new Response("answered") };
    },
    startWorker: async (opts: { wasm: unknown }) => {
      calls.workers.push(opts.wasm);
      return { terminate: () => {} };
    },
    workerFetch: () => async () => new Response("answered"),
    workerMemory: async () => 0,
    workerStats: async () => ({ memoryBytes: 0 }),
    addFiles: async () => {},
  };
});

import { startEngine } from "./client.js";

// agni issue 2078
describe("startEngine", () => {
  it("compiles agni.wasm once and hands the same module to every lane and every prepare worker", async () => {
    const engine = await startEngine({ worker: "/static/agni-worker.js", wasm: "/static/agni.wasm", exec: "/static/wasm_exec.js" });
    await engine.lanes.jobs.holder();
    await engine.lanes.prepare.begin!().then((run) => run.release());
    expect(calls.compiled).toEqual(["/static/agni.wasm"]);
    expect(calls.lanes).toHaveLength(2);
    expect(calls.workers).toHaveLength(1);
    const first = calls.lanes[0];
    expect(first).toBeInstanceOf(Promise);
    for (const wasm of [...calls.lanes, ...calls.workers]) expect(wasm).toBe(first);
  });
});
