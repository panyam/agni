// Following a design's preparation (agni issue 2318). A write to a stored design starts an
// operation on the server, which makes the design's parts. An upload waits on it before the page
// moves on, and a page opened while one runs, such as after a refresh mid-upload, finds it and
// waits too. The design's latest operation is the one to follow, since a later write joins or
// follows the pass an earlier one started.
import { OperationState, type Operation } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";

// OperationsClient is the part of OperationService the page calls.
export interface OperationsClient {
  listOperations(req: { filter: string; pageSize: number }): Promise<{ operations: Operation[] }>;
  waitOperation(req: { name: string; timeoutMs: bigint }): Promise<Operation>;
}

// waitSlice is how long one WaitOperation asks the server to hold, so a long preparation reports
// its progress at least this often.
const waitSlice = 10_000n;

// finished reports an operation that is done or failed.
export function finished(op: Operation): boolean {
  return op.state === OperationState.DONE || op.state === OperationState.FAILED;
}

// latestOperation is the design's newest operation, or undefined for a design never prepared, or a
// server that prepares nothing.
export async function latestOperation(ops: OperationsClient, design: string): Promise<Operation | undefined> {
  const r = await ops.listOperations({ filter: `design = "${design}"`, pageSize: 1 });
  return r.operations[0];
}

// pendingOperation is the design's newest operation while it is still queued or running, the one
// a page opened mid-upload waits on.
export async function pendingOperation(ops: OperationsClient, design: string): Promise<Operation | undefined> {
  const op = await latestOperation(ops, design);
  return op && !finished(op) ? op : undefined;
}

// followOperation waits until op is done or failed, telling onState how it stands after each wait,
// and answers it as it finished. A failed operation answers too, and the caller says why.
export async function followOperation(ops: OperationsClient, op: Operation, onState: (op: Operation) => void = () => undefined): Promise<Operation> {
  onState(op);
  while (!finished(op)) {
    op = await ops.waitOperation({ name: op.name, timeoutMs: waitSlice });
    onState(op);
  }
  return op;
}

// operationWords says how a preparation stands in one line.
export function operationWords(op: Operation): string {
  const made = op.producers > 0 ? `, ${op.producersDone} of ${op.producers} kinds of parts made` : "";
  switch (op.state) {
    case OperationState.QUEUED:
      return "Waiting to prepare the design…";
    case OperationState.RUNNING:
      return `Preparing the design${made}…`;
    case OperationState.DONE:
      return "The design is prepared.";
    case OperationState.FAILED:
      return `Preparing the design failed: ${op.error}`;
  }
  return "";
}

// afterWrite follows the design's newest operation, the one the write just made or joined, once a
// write answered. It answers undefined when the server prepares nothing.
export async function afterWrite(ops: OperationsClient, design: string, onState: (op: Operation) => void = () => undefined): Promise<Operation | undefined> {
  const op = await latestOperation(ops, design);
  return op ? followOperation(ops, op, onState) : undefined;
}
