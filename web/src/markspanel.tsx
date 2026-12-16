import { For, Show, createSignal } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import type { MarkRow, MarksState, MarksView } from "./marks.js";

// MarksHandlers are what the Marks panel's controls ask the presenter to do.
export interface MarksHandlers {
  onSelect: (row: MarkRow) => void;
  onDelete: (name: string) => void;
  // onResolve resolves a mark when resolved is true, and reopens it otherwise (agni issue 1615).
  onResolve: (name: string, resolved: boolean) => void;
}

// The Marks panel lists the marks on the open design's series (agni issue 1594). A click on a row
// selects its part, pin or net in every linked view and frames it. A row whose anchor is gone says
// missing and selects nothing, since a guess at a replacement could land on the wrong thing.
//
// A reader resolves each mark once checked, and the panel can hide the resolved ones, so the list
// shrinks as a review goes on (agni issue 1615). Hiding is the page's alone and changes no mark.
function MarksPanel(props: { state: () => MarksState } & MarksHandlers) {
  const s = props.state;
  const [hide, setHide] = createSignal(false);
  const resolvedCount = () => s().marks.filter((m) => m.resolved).length;
  const shown = () => (hide() ? s().marks.filter((m) => !m.resolved) : s().marks);
  return (
    <div class="marks">
      <Show when={s().error}>
        <div class="marks-error" role="alert">{s().error}</div>
      </Show>
      <Show
        when={s().available}
        fallback={<div class="marks-empty">This viewer keeps no marks.</div>}
      >
        <Show when={s().marks.length > 0} fallback={<div class="marks-empty">No marks yet. Select a part, a pin or a net, and press B or mark in Properties.</div>}>
          <Show when={resolvedCount() > 0}>
            <div class="marks-bar">
              <button type="button" class="marks-hide" data-action="hide-resolved" aria-pressed={hide()} onClick={() => setHide(!hide())}>
                {hide() ? `show ${resolvedCount()} resolved` : `hide ${resolvedCount()} resolved`}
              </button>
            </div>
          </Show>
          <ul class="marks-list">
            <For each={shown()}>
              {(m) => (
                <li class={`marks-row marks-${m.state}`} data-mark data-mark-key={m.key} data-mark-state={m.state} onClick={() => m.reading !== "missing" && props.onSelect(m)} title={m.reading === "missing" ? "nothing in this revision has its name" : `select ${m.title}`}>
                  <span class="marks-title">{m.title}</span>
                  <span class="marks-state">{m.state}</span>
                  <span class="marks-note">{m.note}</span>
                  <span class="marks-actions">
                    <button
                      type="button"
                      class="marks-resolve"
                      data-action={m.resolved ? "reopen" : "resolve"}
                      title={m.resolved ? "Reopen this mark" : "Mark this as checked"}
                      onClick={(e) => {
                        e.stopPropagation();
                        props.onResolve(m.name, !m.resolved);
                      }}
                    >
                      {m.resolved ? "reopen" : "resolve"}
                    </button>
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
                  </span>
                  <Show when={m.reason}>
                    <span class="marks-reason">{m.reason}</span>
                  </Show>
                  <Show when={m.from}>
                    <span class="marks-from">made on {m.from}</span>
                  </Show>
                  <span class="marks-by">{[m.author, m.when].filter((x) => x).join(", ")}</span>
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
  handlers: MarksHandlers,
): { island: SolidIsland; view: MarksView } {
  const [state, setState] = signalView<MarksState>({ marks: [], available: false, error: "" });
  const island = new SolidIsland("marks", el, () => <MarksPanel state={state} {...handlers} />, eventBus);
  return { island, view: { setState } };
}
