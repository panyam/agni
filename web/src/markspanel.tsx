import { For, Show, createSignal } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import { ACK_LIST, listLabel, type MarkRow, type MarksState, type MarksView } from "./marks.js";

// MarksHandlers are what the Marks panel's controls ask the presenter to do.
export interface MarksHandlers {
  onSelect: (row: MarkRow) => void;
  onDelete: (name: string) => void;
  // onResolve resolves a mark when resolved is true, and reopens it otherwise (agni issue 1615).
  onResolve: (name: string, resolved: boolean) => void;
  // onCopyLink puts a mark's link on the clipboard and resolves once it is there (agni issue 1614).
  // It defaults to the browser's clipboard.
  onCopyLink?: (url: string) => Promise<void>;
  // onList shows one list, a new one included. onImport reads a CSV file into a list of its own, and
  // onExport saves the list shown as CSV (agni issue 2174). A panel without them offers neither.
  onList?: (list: string) => void;
  onImport?: (file: File) => void;
  onExport?: () => void;
  // onRename moves the list shown, its marks with it, to a new name. onDeleteList deletes the named
  // list shown and its marks (agni issue 2720).
  onRename?: (to: string) => void;
  onDeleteList?: () => void;
}

// NEW_LIST is the picker's entry that asks for a new list's name.
const NEW_LIST = "\u0002new";

// copyToClipboard writes text to the system clipboard.
const copyToClipboard = (url: string): Promise<void> => navigator.clipboard.writeText(url);

// The Marks panel lists the marks on the open design's series (agni issue 1594). A click on a row
// selects its part, pin or net in every linked view and frames it. A row whose anchor is gone says
// missing and selects nothing, since a guess at a replacement could land on the wrong thing.
//
// A reader resolves each mark once checked, and the panel can hide the resolved ones, so the list
// shrinks as a review goes on (agni issue 1615). Hiding is the page's alone and changes no mark.
//
// Marks belong to named lists, and the panel shows one at a time (agni issue 2174). Import reads a
// CSV into a list named after the file, and Export saves the list shown in the same shape. The
// Acknowledgements entry imports and exports the team's acknowledgements, which the Checks panel
// lists.
function MarksPanel(props: { state: () => MarksState } & MarksHandlers) {
  const s = props.state;
  const list = () => s().list ?? "";
  const [naming, setNaming] = createSignal(false);
  const [renaming, setRenaming] = createSignal(false);
  // A list's delete asks once more on the same button, since it takes every mark in the list.
  const [doomed, setDoomed] = createSignal(false);
  let file: HTMLInputElement | undefined;
  const pick = (v: string) => {
    setRenaming(false);
    setDoomed(false);
    setNaming(v === NEW_LIST);
    if (v !== NEW_LIST) props.onList?.(v);
  };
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
        <Show when={props.onList}>
          <div class="marks-lists">
            <select class="marks-list-pick" aria-label="Mark list" value={naming() ? NEW_LIST : list()} onChange={(e) => pick(e.currentTarget.value)}>
              <For each={s().lists ?? [""]}>{(l) => <option value={l} selected={!naming() && l === list()}>{listLabel(l)}</option>}</For>
              <option value={ACK_LIST} selected={!naming() && list() === ACK_LIST}>{`${listLabel(ACK_LIST)} (${s().acks ?? 0})`}</option>
              <option value={NEW_LIST} selected={naming()}>new list…</option>
            </select>
            <Show when={naming()}>
              <input
                class="marks-list-name"
                aria-label="New list's name"
                placeholder="name the list, then Enter"
                ref={(el) => queueMicrotask(() => el.focus())}
                onKeyDown={(e) => {
                  const name = e.currentTarget.value.trim();
                  if (e.key === "Enter" && name) pick(name);
                  if (e.key === "Escape") pick(list());
                }}
              />
            </Show>
            <button type="button" class="marks-import" data-action="import-marks" title="Read a CSV of mark,note,status rows into a list named after the file" onClick={() => file?.click()}>
              import
            </button>
            <input
              type="file"
              accept=".csv,text/csv"
              hidden
              data-marks-file
              ref={file}
              onChange={(e) => {
                const f = e.currentTarget.files?.[0];
                e.currentTarget.value = "";
                if (f) props.onImport?.(f);
              }}
            />
            <button type="button" class="marks-export" data-action="export-marks" title="Save this list as CSV" onClick={() => props.onExport?.()}>
              export
            </button>
            <Show when={props.onRename && list() !== ACK_LIST && !naming()}>
              <button type="button" class="marks-rename" data-action="rename-list" title="Rename this list, moving its marks" onClick={() => setRenaming(!renaming())}>
                rename
              </button>
            </Show>
            <Show when={props.onDeleteList && list() && list() !== ACK_LIST && !naming()}>
              <button
                type="button"
                class="marks-delete-list"
                data-action="delete-list"
                title="Delete this list and every mark in it"
                onClick={() => {
                  if (doomed()) props.onDeleteList?.();
                  setDoomed(!doomed());
                }}
              >
                {doomed() ? `delete ${s().marks.length} ${s().marks.length === 1 ? "mark" : "marks"}?` : "delete list"}
              </button>
            </Show>
            <Show when={renaming()}>
              <input
                class="marks-list-name"
                data-list-rename
                aria-label="The list's new name"
                value={list()}
                ref={(el) => queueMicrotask(() => el.select())}
                onKeyDown={(e) => {
                  const name = e.currentTarget.value.trim();
                  if (e.key === "Enter") {
                    setRenaming(false);
                    props.onRename?.(name);
                  }
                  if (e.key === "Escape") setRenaming(false);
                }}
              />
            </Show>
          </div>
        </Show>
        <Show when={s().note}>
          <div class="marks-note-line" role="status">{s().note}</div>
        </Show>
        <Show when={list() !== ACK_LIST} fallback={<div class="marks-empty">The Checks panel lists the acknowledgements. Import and export them here.</div>}>
          <Show when={s().marks.length > 0} fallback={<div class="marks-empty">No marks yet. Select a part, a pin or a net, and press B or mark in Properties, or import a CSV.</div>}>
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
