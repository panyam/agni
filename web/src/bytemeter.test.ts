import { describe, it, expect } from "vitest";
import { ByteMeter, countingFetch } from "./bytemeter.js";

// chunked answers with a body that arrives in the given pieces.
function chunked(pieces: string[]): Response {
  const enc = new TextEncoder();
  const body = new ReadableStream<Uint8Array>({
    start(out) {
      for (const p of pieces) out.enqueue(enc.encode(p));
      out.close();
    },
  });
  return new Response(body, { status: 200, headers: { "content-type": "application/proto" } });
}

describe("countingFetch", () => {
  it("reports each piece of a watched answer as the caller reads it, then that it arrived whole", async () => {
    const meter = new ByteMeter();
    const seen: number[] = [];
    let done = 0;
    meter.watch((u) => u.includes("/GetBoardLayers"), { onBytes: (n) => seen.push(n), onDone: () => done++ });
    const f = countingFetch(async () => chunked(["abc", "defgh"]), meter);
    const res = await f("https://h/agni.v1.webapi.DesignView/GetBoardLayers?message=x");
    expect(seen).toEqual([]);
    expect(await res.text()).toBe("abcdefgh");
    expect(seen).toEqual([3, 5]);
    expect(done).toBe(1);
    expect(res.status).toBe(200);
    expect(res.headers.get("content-type")).toBe("application/proto");
  });

  it("hands back an answer nobody watches untouched", async () => {
    const meter = new ByteMeter();
    meter.watch((u) => u.includes("/GetBoardLayers"), { onBytes: () => {} });
    const answer = chunked(["x"]);
    const res = await countingFetch(async () => answer, meter)(new URL("https://h/agni.v1.webapi.DesignView/GetSummary"));
    expect(res).toBe(answer);
  });

  it("stops reporting once the watcher stops", async () => {
    const meter = new ByteMeter();
    const seen: number[] = [];
    const stop = meter.watch(() => true, { onBytes: (n) => seen.push(n) });
    stop();
    await (await countingFetch(async () => chunked(["abc"]), meter)("https://h/a")).text();
    expect(seen).toEqual([]);
  });
});
