import { describe, expect, it } from "vitest";
import { create } from "@bufbuild/protobuf";
import { OperationSchema, OperationState, type Operation } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { afterWrite, followOperation, operationWords, pendingOperation, type OperationsClient } from "./preparing.js";

const op = (state: OperationState, done = 0): Operation => create(OperationSchema, { name: "operations/1-a", design: "designs/gw", state, producers: 2, producersDone: done, error: state === OperationState.FAILED ? "no board" : "" });

// fake answers list with the first of states, and each wait with the next.
function fake(states: OperationState[]): OperationsClient & { filters: string[]; waits: number } {
  let i = 0;
  const c = {
    filters: [] as string[],
    waits: 0,
    listOperations: async (req: { filter: string }) => {
      c.filters.push(req.filter);
      return { operations: states.length ? [op(states[0])] : [] };
    },
    waitOperation: async () => {
      c.waits++;
      i++;
      return op(states[i], i);
    },
  };
  return c;
}

describe("preparing", () => {
  it("follows the design's newest operation until it is done, saying each step", async () => {
    const c = fake([OperationState.QUEUED, OperationState.RUNNING, OperationState.DONE]);
    const said: string[] = [];
    const got = await afterWrite(c, "designs/gw", (o) => said.push(operationWords(o)));
    expect(c.filters).toEqual(['design = "designs/gw"']);
    expect(got?.state).toBe(OperationState.DONE);
    expect(c.waits).toBe(2);
    expect(said).toEqual(["Waiting to prepare the design…", "Preparing the design, 1 of 2 kinds of parts made…", "The design is prepared."]);
  });

  it("answers a failed operation with its error", async () => {
    const got = await followOperation(fake([OperationState.RUNNING, OperationState.FAILED]), op(OperationState.RUNNING));
    expect(operationWords(got)).toBe("Preparing the design failed: no board");
  });

  it("finds an operation still running, and none once it finished or for a design never prepared", async () => {
    expect((await pendingOperation(fake([OperationState.RUNNING]), "designs/gw"))?.name).toBe("operations/1-a");
    expect(await pendingOperation(fake([OperationState.DONE]), "designs/gw")).toBeUndefined();
    expect(await pendingOperation(fake([]), "designs/gw")).toBeUndefined();
    expect(await afterWrite(fake([]), "designs/gw")).toBeUndefined();
  });
});
