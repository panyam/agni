// The line the library's design page, its New design form and the viewer's slots strip show while a
// design is prepared (agni issue 2318). Each upload in them waits on the write's operation through
// the same tracker, and a tracker made for a design whose preparation still runs, as after a refresh
// mid-upload, picks it up and says how it stands.
import { createSignal, Show } from "solid-js";
import { ConnectError } from "@connectrpc/connect";
import { OperationState, type Operation } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { operationsClient } from "./api.js";
import { afterWrite, followOperation, operationWords, pendingOperation, type OperationsClient } from "./preparing.js";

// Preparing tracks one design's preparation: words says how it stands, busy is true while the page
// waits on it, and afterWrite waits on the operation the write just made or joined.
export interface Preparing {
  words: () => string;
  busy: () => boolean;
  afterWrite: () => Promise<Operation | undefined>;
}

// createPreparing starts tracking design, "designs/{design}", and picks up an operation still
// queued or running. A server that answers no operations, such as one that prepares nothing,
// leaves words empty.
export function createPreparing(design: string, ops: OperationsClient = operationsClient()): Preparing {
  const [words, setWords] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const said = (op: Operation) => setWords(operationWords(op));
  const run = async (follow: () => Promise<Operation | undefined>): Promise<Operation | undefined> => {
    setBusy(true);
    try {
      const op = await follow();
      // A finished preparation says so only when it failed, so the page doesn't keep a stale line.
      if (op && op.state !== OperationState.FAILED) setWords("");
      return op;
    } catch (err) {
      setWords(`Couldn't follow the design's preparation: ${ConnectError.from(err).rawMessage}`);
      return undefined;
    } finally {
      setBusy(false);
    }
  };
  // A page that can't read the design's operations says nothing on load, and an upload says why.
  void run(async () => {
    const op = await pendingOperation(ops, design).catch(() => undefined);
    return op ? followOperation(ops, op, said) : undefined;
  });
  return { words, busy, afterWrite: () => run(() => afterWrite(ops, design, said)) };
}

// PreparingLine shows how p stands, and nothing once the design is prepared.
export function PreparingLine(props: { p: Preparing }) {
  return (
    <Show when={props.p.words()}>
      <p class="lb-note" data-testid="preparing" aria-live="polite">
        {props.p.words()}
      </p>
    </Show>
  );
}
