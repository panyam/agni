import { beforeEach, describe, expect, it, vi } from "vitest";

const startEngine = vi.fn();
vi.mock("./wasm/client.js", async (importOriginal) => ({
  ...(await importOriginal<typeof import("./wasm/client.js")>()),
  startEngine: (...args: unknown[]) => startEngine(...args),
}));

// A stub engine: startPageEngine only hands it to mountingFetch, which calls nothing on it until a
// request comes.
const engine = { fetch: vi.fn(), add: vi.fn(), lanes: {}, memoryBytes: vi.fn(), stats: vi.fn() };

beforeEach(() => {
  document.body.innerHTML = `<div class="app" data-engine="wasm"></div>`;
  startEngine.mockReset();
});

// agni issue 2088: a reload's viewer asks the server for the design's listing before it opens the
// design, and the engine's workers waited for that answer before they started loading.
describe("warming the page's engine", () => {
  it("starts the workers at once, and startPageEngine takes them rather than starting more", async () => {
    vi.resetModules();
    let ready!: (e: typeof engine) => void;
    startEngine.mockReturnValue(new Promise((r) => (ready = r)));
    const { warmPageEngine, startPageEngine } = await import("./engineboot.js");

    warmPageEngine();
    expect(startEngine).toHaveBeenCalledTimes(1);
    warmPageEngine();
    const page = startPageEngine();
    ready(engine);
    expect(await page).toBe(engine);
    expect(startEngine).toHaveBeenCalledTimes(1);
  });

  it("starts again after a start that failed", async () => {
    vi.resetModules();
    startEngine.mockRejectedValueOnce(new Error("no wasm")).mockResolvedValueOnce(engine);
    const { warmPageEngine, startPageEngine } = await import("./engineboot.js");

    warmPageEngine();
    await Promise.resolve();
    await Promise.resolve();
    expect(await startPageEngine()).toBe(engine);
    expect(startEngine).toHaveBeenCalledTimes(2);
  });

  it("starts nothing on a page that runs on the server", async () => {
    vi.resetModules();
    document.body.innerHTML = `<div class="app" data-engine="server"></div>`;
    const { warmPageEngine } = await import("./engineboot.js");

    warmPageEngine();
    expect(startEngine).not.toHaveBeenCalled();
  });
});
