// A frozen revision's ship report, and what today's rules find that it did not (agni issue 2434).
// The design page and the series page show it. Asking what changed runs a check on the server, so
// the panel asks only when the person does.

import { createSignal, For, Show } from "solid-js";
import type { Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import type { ShipDelta } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { designClient } from "./api.js";
import { resolvedConfig } from "./storepages.js";
import { ConnectError } from "@connectrpc/connect";

// shipReportId is the report's own id, "r1" for "designs/d1/reports/r1".
export function shipReportId(name: string): string {
  return name.slice(name.lastIndexOf("/") + 1);
}

// shippedWhen is the date a design was frozen, or "" for one that is not.
export function shippedWhen(d: Design): string {
  const s = d.freezeTime?.seconds;
  return s === undefined ? "" : new Date(Number(s) * 1000).toLocaleDateString();
}

// ShippedTag marks a frozen revision in a list.
export function ShippedTag(props: { design: Design }) {
  return (
    <Show when={props.design.shipReport}>
      {" "}
      <span class="lb-shipped" title={`ship report ${props.design.shipReport}`}>
        shipped
      </span>
    </Show>
  );
}

// ShipPanel shows a frozen revision's ship report and, on request, the findings changed since.
export function ShipPanel(props: { design: Design }) {
  const [delta, setDelta] = createSignal<ShipDelta | null>(null);
  const [status, setStatus] = createSignal("");
  const ask = async () => {
    setStatus("Checking under today's rule sets…");
    try {
      setDelta(await designClient().getShipDelta({ name: props.design.name }));
      setStatus("");
    } catch (err) {
      setStatus(ConnectError.from(err).rawMessage || String(err));
    }
  };
  return (
    <Show when={props.design.shipReport}>
      <section class="lb-ship" data-testid="ship-panel" data-design={props.design.name}>
        <p class="lb-note">
          Shipped {shippedWhen(props.design)} with ship report {shipReportId(props.design.shipReport)}. It reads under{" "}
          {resolvedConfig({ readConfig: props.design.readConfig }).map((r) => r.ref).join(", ") || "no read config of its own"}, as it shipped.{" "}
          <button type="button" data-testid="ship-delta" onClick={() => void ask()}>
            What changed since it shipped
          </button>
        </p>
        <Show when={delta()}>
          {(d) => (
            <>
              <p class="lb-meta" data-testid="ship-summary">
                {d().summary}
              </p>
              <Show when={d().newFindings.length > 0}>
                <table class="lb-artifacts" data-testid="ship-new">
                  <thead>
                    <tr>
                      <th>New finding</th>
                      <th>On</th>
                      <th>Message</th>
                      <th>From</th>
                    </tr>
                  </thead>
                  <tbody>
                    <For each={d().newFindings}>
                      {(f) => (
                        <tr>
                          <td>{f.finding?.rule}</td>
                          <td>{f.finding?.subject?.ref}</td>
                          <td>{f.finding?.message}</td>
                          <td>{f.ruleSets.join(", ") || "this server's rules"}</td>
                        </tr>
                      )}
                    </For>
                  </tbody>
                </table>
              </Show>
            </>
          )}
        </Show>
        <Show when={status()}>
          <p class="lb-status">{status()}</p>
        </Show>
      </section>
    </Show>
  );
}
