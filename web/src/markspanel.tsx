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
  // onCopyLink puts a mark's link on the clipboard and resolves once it is there (agni issue 1614).
  // It defaults to the browser's clipboard.
  onCopyLink?: (url: string) => Promise<void>;
}

// copyToClipboard writes text to the system clipboard.
const copyToClipboard = (url: string): Promise<void> => navigator.clipboard.writeText(url);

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
  // A focused mark stays shown while resolved marks are hidden, since a link asked for it.
  const shown = () => (hide() ? s().marks.filter((m) => !m.resolved || m.name === s().focused) : s().marks);
  const [copied, setCopied] = createSignal("");
  const copy = (m: MarkRow) => {
    const url = new URL(m.link, window.location.href).href;
    (props.onCopyLink ?? copyToClipboard)(url).then(
      () => {
        setCopied(m.name);
        setTimeout(() => setCopied((c) => (c === m.name ? "" : c)), 1500);
      },
      () => setCopied(""),
    );
  };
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
                <li
                  class={`marks-row marks-${m.state}`}
                  classList={{ "marks-focused": m.name === s().focused }}
                  ref={(el) => m.name === s().focused && queueMicrotask(() => el.scrollIntoView?.({ block: "nearest" }))}
                  data-mark
                  data-mark-key={m.key}
                  data-mark-state={m.state}
                  data-mark-link={m.link || undefined}
                  data-mark-focused={m.name === s().focused ? "" : undefined} onClick={() => m.reading !== "missing" && props.onSelect(m)} title={m.reading === "missing" ? "nothing in this revision has its name" : `select ${m.title}`}>
                  <span class="marks-title">{m.title}</span>
                  <span class="marks-state">{m.state}</span>
                  <span class="marks-note">{m.note}</span>
                  <span class="marks-actions">
                    <Show when={m.link}>
                      <button
                        type="button"
                        class="marks-link"
                        data-action="copy-mark-link"
                        title="Copy a link that opens the design at this mark"
                        onClick={(e) => {
                          e.stopPropagation();
                          copy(m);
                        }}
                      >
                        {copied() === m.name ? "copied" : "link"}
                      </button>
                    </Show>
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
