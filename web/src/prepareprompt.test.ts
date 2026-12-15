// @vitest-environment jsdom
import { describe, expect, it, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { OperationSchema, OperationState, type Operation } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { PartsUnpreparedSchema } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { preparingInterceptor, promptView, PROMPT_TEXT, type PrepareDeps, type PromptView } from "./prepareprompt.js";

const unprepared = (snapshot: string) =>
  new ConnectError("parts aren't prepared yet", Code.FailedPrecondition, undefined, [{ desc: PartsUnpreparedSchema, value: create(PartsUnpreparedSchema, { snapshot, producer: "board" }) }]);

const op = (state: OperationState, error = "") => create(OperationSchema, { name: "operations/1", kind: "prepare-snapshot", state, error });

// fakeView answers ask with yes and records what the page was told.
function fakeView(yes: boolean): PromptView & { said: string[]; asked: number; closed: number; failures: string[] } {
  const v = {
    said: [] as string[],
    failures: [] as string[],
    asked: 0,
    closed: 0,
    ask: async () => {
      v.asked++;
      return yes;
    },
    progress: (w: string) => void v.said.push(w),
    failed: (w: string) => void v.failures.push(w),
    close: () => void v.closed++,
  };
  return v;
}

// setup returns an interceptor over deps and a next that refuses each call until prepared is true.
function setup(over: Partial<Omit<PrepareDeps, "view">> & { prompt?: PromptView; final?: Operation } = {}) {
  const { prompt, final, ...rest } = over;
  let prepared = false;
  const view = prompt ?? fakeView(true);
  const prepare = vi.fn(async () => op(OperationState.QUEUED));
  const deps: PrepareDeps = {
    offered: async () => true,
    definitionOf: (name) => (name === "snapshots/a" ? { design: "designs/jb@3f2a" } : undefined),
    prepare,
    ops: {
      getOperation: async () => op(OperationState.QUEUED),
      waitOperation: async () => {
        const last = final ?? op(OperationState.DONE);
        prepared = last.state === OperationState.DONE;
        return last;
      },
      listOperations: async () => ({ operations: [] }),
    } as unknown as PrepareDeps["ops"],
    view: () => view,
    ...rest,
  };
  const calls = { n: 0 };
  const next = vi.fn(async (req: { snapshot: string }) => {
    calls.n++;
    if (!prepared) throw unprepared(req.snapshot);
    return { message: "board" };
  });
  const run = preparingInterceptor(deps)(next as never) as unknown as (req: { snapshot: string }) => Promise<{ message: string }>;
  return { run, next, prepare, view, calls };
}

describe("preparingInterceptor", () => {
  it("prepares the refused snapshot from its definition when the person says yes, and asks again", async () => {
    const { run, prepare, view, calls } = setup();
    expect(await run({ snapshot: "snapshots/a" })).toEqual({ message: "board" });
    expect(prepare).toHaveBeenCalledWith({ snapshot: { design: "designs/jb@3f2a" } });
    expect(calls.n).toBe(2);
    expect((view as ReturnType<typeof fakeView>).closed).toBe(1);
  });

  it("offers once for every question waiting on one snapshot", async () => {
    const { run, prepare, view } = setup();
    await Promise.all([run({ snapshot: "snapshots/a" }), run({ snapshot: "snapshots/a" }), run({ snapshot: "snapshots/a" })]);
    expect((view as ReturnType<typeof fakeView>).asked).toBe(1);
    expect(prepare).toHaveBeenCalledTimes(1);
  });

  it("gives back the refusal when the person says not now, and doesn't offer that snapshot again", async () => {
    const view = fakeView(false);
    const { run, prepare } = setup({ prompt: view });
    await expect(run({ snapshot: "snapshots/a" })).rejects.toThrow("aren't prepared");
    await expect(run({ snapshot: "snapshots/a" })).rejects.toThrow("aren't prepared");
    expect(view.asked).toBe(1);
    expect(prepare).not.toHaveBeenCalled();
  });

  it("says why a preparation failed, and gives back the refusal", async () => {
    const view = fakeView(true);
    const { run } = setup({ prompt: view, final: op(OperationState.FAILED, "the board does not read") });
    await expect(run({ snapshot: "snapshots/a" })).rejects.toThrow("aren't prepared");
    expect(view.failures).toEqual(["Preparing the design failed: the board does not read"]);
  });

  it("offers nothing on a host without prepare_on_demand, for a snapshot the page didn't ingest, or for another error", async () => {
    const off = setup({ offered: async () => false });
    await expect(off.run({ snapshot: "snapshots/a" })).rejects.toThrow("aren't prepared");
    expect((off.view as ReturnType<typeof fakeView>).asked).toBe(0);

    const stranger = setup();
    await expect(stranger.run({ snapshot: "snapshots/other" })).rejects.toThrow("aren't prepared");
    expect((stranger.view as ReturnType<typeof fakeView>).asked).toBe(0);

    const offered = vi.fn(async () => true);
    const deps: PrepareDeps = { offered, definitionOf: () => ({}), prepare: vi.fn(), ops: {} as PrepareDeps["ops"], view: () => fakeView(true) };
    const stale = async () => {
      throw new ConnectError("stale", Code.FailedPrecondition);
    };
    const other = preparingInterceptor(deps)(stale as never) as unknown as (req: object) => Promise<unknown>;
    await expect(other({})).rejects.toThrow("stale");
    expect(offered).not.toHaveBeenCalled();
  });
});

describe("promptView", () => {
  it("offers, shows progress, and leaves a failure for the person to close", async () => {
    document.body.innerHTML = "";
    const v = promptView(document);
    const dialog = document.querySelector<HTMLElement>("[data-testid=prepare-prompt]")!;
    expect(dialog.textContent).toContain(PROMPT_TEXT);
    const answer = v.ask();
    dialog.querySelector<HTMLButtonElement>("[data-action=prepare]")!.click();
    expect(await answer).toBe(true);
    v.progress("Preparing the design…");
    expect(dialog.querySelector(".prepare-prompt-line")!.textContent).toBe("Preparing the design…");
    v.failed("Preparing the design failed: no board");
    expect(dialog.querySelector("[data-action=prepare]")).toBeNull();
    dialog.querySelector<HTMLButtonElement>("[data-action=not-now]")!.click();
    expect(document.querySelector("[data-testid=prepare-prompt]")).toBeNull();

    const w = promptView(document);
    const no = w.ask();
    document.querySelector<HTMLButtonElement>("[data-action=not-now]")!.click();
    expect(await no).toBe(false);
    w.close();
    expect(document.querySelector("[data-testid=prepare-prompt]")).toBeNull();
  });
});
