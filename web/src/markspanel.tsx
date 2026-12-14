import { For, Show } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import type { MarkRow, MarksState, MarksView } from "./marks.js";

// The Marks panel lists the marks on the open design's series (agni issue 1594). A click on a row
// selects its part, pin or net in every linked view and frames it. A row whose anchor is gone says
// missing and selects nothing, since a guess at a replacement could land on the wrong thing.
function MarksPanel(props: { state: () => MarksState; onSelect: (row: MarkRow) => void; onDelete: (name: string) => void }) {
  const s = props.state;
  return (
    <div class="marks">
      <Show when={s().error}>
        <div class="marks-error" role="alert">{s().error}</div>
      </Show>
      <Show
        when={s().available}
        fallback={<div class="marks-empty">This viewer keeps no marks. Open the design with agni open, or on a server started with --store.</div>}
      >
        <Show when={s().marks.length > 0} fallback={<div class="marks-empty">No marks yet. Select a part, a pin or a net, and press B or mark in Properties.</div>}>
          <ul class="marks-list">
            <For each={s().marks}>
              {(m) => (
                <li class={`marks-row marks-${m.state}`} data-mark data-mark-key={m.key} data-mark-state={m.state} onClick={() => m.state !== "missing" && props.onSelect(m)} title={m.state === "missing" ? "nothing in this revision has its name" : `select ${m.title}`}>
                  <span class="marks-title">{m.title}</span>
                  <span class="marks-state">{m.state}</span>
                  <span class="marks-note">{m.note}</span>
                  <Show when={m.reason}>
                    <span class="marks-reason">{m.reason}</span>
                  </Show>
                  <Show when={m.from}>
                    <span class="marks-from">made on {m.from}</span>
                  </Show>
                  <span class="marks-by">{[m.author, m.when].filter((x) => x).join(", ")}</span>
                  <button
                    type="button"
                    class="marks-delete"
                    data-action="delete-mark"
                    title="Delete this mark"
                    onClick={(e) => {
                      e.stopPropagation();
                      props.onDelete(m.name);
                    }}
                  >
                    delete
                  </button>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </Show>
    </div>
  );
}

// marksPanelIsland mounts the Marks panel on the "marks" island and returns its view
// (docsite/content/architecture/web-client.md#wiring-a-new-panel).
export function marksPanelIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  handlers: { onSelect: (row: MarkRow) => void; onDelete: (name: string) => void },
): { island: SolidIsland; view: MarksView } {
  const [state, setState] = signalView<MarksState>({ marks: [], available: false, error: "" });
  const island = new SolidIsland("marks", el, () => <MarksPanel state={state} onSelect={handlers.onSelect} onDelete={handlers.onDelete} />, eventBus);
  return { island, view: { setState } };
}
