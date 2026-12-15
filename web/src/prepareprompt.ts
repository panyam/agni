// Preparing a view on request (agni issue 2628). A --role serve host reads only parts its ingest side
// prepared, so a view nobody prepared, such as an older saved revision or a file opened from a mount,
// refuses with a PartsUnprepared detail. On a host that lists prepare_on_demand, this module asks the
// person whether to prepare it. If they do, it sends the snapshot's definition to PrepareSnapshot,
// which the host passes on to ingest, follows the operation, and asks the refused question again.
// Every question waiting on one snapshot shares one prompt, and a snapshot the person declined is
// not offered again on this page.
import { Code, ConnectError, type Interceptor } from "@connectrpc/connect";
import { partsUnprepared } from "@panyam/agni-client";
import { OperationState, type Operation } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { followOperation, operationWords, type OperationsClient } from "./preparing.js";
import type { Definition } from "./snapshots.js";

// PromptView is what the page shows while it offers and runs a preparation.
export interface PromptView {
  // ask offers to prepare the view, and answers whether the person said yes.
  ask(): Promise<boolean>;
  // progress says how the preparation stands.
  progress(words: string): void;
  // failed says why the preparation failed, and leaves the prompt for the person to close.
  failed(words: string): void;
  // close takes the prompt away.
  close(): void;
}

// PrepareDeps are what the interceptor reads and calls.
export interface PrepareDeps {
  // offered says whether the host takes PrepareSnapshot, from its prepare_on_demand feature.
  offered: () => Promise<boolean>;
  // definitionOf is the page's definition of a snapshot it ingested, or undefined.
  definitionOf: (name: string) => Definition | undefined;
  prepare: (req: { snapshot: Definition }) => Promise<Operation>;
  ops: OperationsClient;
  view: () => PromptView;
}

// preparingInterceptor asks a refused question again once its snapshot is prepared, when the host
// said nobody prepared it and the person chose to prepare it. Any other error, a host without
// prepare_on_demand, a snapshot the page didn't ingest, a person who says no and a preparation that
// fails all give back the original error.
export function preparingInterceptor(deps: PrepareDeps): Interceptor {
  // asked holds each snapshot's outcome, true once prepared and false once declined or failed.
  const asked = new Map<string, Promise<boolean>>();
  const prepareOnce = (name: string, def: Definition): Promise<boolean> => {
    let p = asked.get(name);
    if (!p) {
      p = (async () => {
        const view = deps.view();
        if (!(await view.ask())) {
          view.close();
          return false;
        }
        try {
          view.progress("Asking the server to prepare it…");
          let op = await deps.prepare({ snapshot: def });
          op = await followOperation(deps.ops, op, (o) => view.progress(operationWords(o)));
          if (op.state !== OperationState.DONE) {
            view.failed(operationWords(op));
            return false;
          }
          view.close();
          return true;
        } catch (err) {
          view.failed(`Couldn't prepare it: ${ConnectError.from(err).rawMessage}`);
          return false;
        }
      })();
      asked.set(name, p);
    }
    return p;
  };
  return (next) => async (req) => {
    try {
      return await next(req);
    } catch (e) {
      const ce = ConnectError.from(e);
      if (ce.code !== Code.FailedPrecondition) throw e;
      const d = partsUnprepared(ce);
      const def = d && deps.definitionOf(d.snapshot);
      if (!d || !def || !(await deps.offered().catch(() => false))) throw e;
      if (!(await prepareOnce(d.snapshot, def))) throw e;
      return next(req);
    }
  };
}

// PROMPT_TEXT is what the prompt says before the person chooses.
export const PROMPT_TEXT =
  "This view isn't prepared yet. This server opens only what its ingest side has prepared. Preparing it can take a minute on a large board.";

// promptView shows the offer as a modal dialog over the page, built from plain DOM so it works on
// any page, and answers a view over it.
export function promptView(doc: Document = document): PromptView {
  const dialog = doc.createElement("div");
  dialog.className = "prepare-prompt";
  dialog.setAttribute("role", "dialog");
  dialog.setAttribute("aria-modal", "true");
  dialog.dataset.testid = "prepare-prompt";
  const text = doc.createElement("p");
  text.textContent = PROMPT_TEXT;
  const line = doc.createElement("p");
  line.className = "prepare-prompt-line";
  line.setAttribute("aria-live", "polite");
  const buttons = doc.createElement("p");
  const yes = doc.createElement("button");
  yes.type = "button";
  yes.dataset.action = "prepare";
  yes.textContent = "Prepare it";
  const no = doc.createElement("button");
  no.type = "button";
  no.dataset.action = "not-now";
  no.textContent = "Not now";
  buttons.append(yes, " ", no);
  dialog.append(text, line, buttons);
  doc.body.append(dialog);
  yes.focus();
  return {
    ask: () =>
      new Promise((resolve) => {
        yes.addEventListener("click", () => resolve(true), { once: true });
        no.addEventListener("click", () => resolve(false), { once: true });
      }),
    progress: (words) => {
      buttons.hidden = true;
      line.textContent = words;
    },
    failed: (words) => {
      line.textContent = words;
      yes.remove();
      no.textContent = "Close";
      no.addEventListener("click", () => dialog.remove(), { once: true });
      buttons.hidden = false;
    },
    close: () => dialog.remove(),
  };
}
