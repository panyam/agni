// The top bar's Files menu (agni issue 2569). A reader looking at a stored design adds a schematic,
// board, netlist or symbol library to it without leaving the viewer. Each item opens a picker for
// that kind, and the pick goes up through the same FilesControl as the Sheets panel's slots. The
// top bar's notice line says how the upload stands and what it did.
import { createEffect, createSignal, For, onCleanup, Show, type Accessor } from "solid-js";
import { ConnectError } from "@connectrpc/connect";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import type { Artifact } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { FilePicker, kindWords, type FilesControl } from "./designslots.js";
import { kindChoice, SLOT_KINDS, slotArtifact, type ArtifactKind, type Picked } from "./libraryupload.js";

// ADD_KINDS are the Files menu's items, in the order it shows them.
export const ADD_KINDS: ArtifactKind[] = ["schematic", "board", "netlist", "symbols"];

// addLabel is an item's words. A design reads one netlist, schematic and board, and an item for one
// of them names the kind alone, since a pick sets the slot whether it holds one or not. A design may
// hold several symbol libraries, so that item adds one.
export function addLabel(kind: ArtifactKind): string {
  return SLOT_KINDS.includes(kind) ? `${kindChoice(kind).label}…` : `Add ${kindWords(kind)}…`;
}

// heldWords says what a slot holds now: its artifact's main file, else its id, or "none". A kind
// with no slot says nothing.
export function heldWords(kind: ArtifactKind, held: Artifact[]): string {
  if (!SLOT_KINDS.includes(kind)) return "";
  const a = slotArtifact(kind, held);
  return a ? a.entry || a.name.slice(a.name.lastIndexOf("/") + 1) : "none";
}

// errorText is the server's own message for a Connect error, and the error's text otherwise.
const errorText = (e: unknown): string => ConnectError.from(e).rawMessage || String(e);

// DesignAddMenu is the Files button and its list. note shows a line in the top bar's notice.
export function DesignAddMenu(props: { control: FilesControl; note: (s: string) => void }) {
  const [open, setOpen] = createSignal(false);
  const [held, setHeld] = createSignal<Artifact[]>([]);
  const [picking, setPicking] = createSignal<ArtifactKind | null>(null);
  const [busy, setBusy] = createSignal(false);
  let host!: HTMLDivElement;
  const refresh = () => void props.control.artifacts().then(setHeld, () => undefined);
  refresh();
  const toggle = () => {
    if (!open()) refresh();
    setPicking(null);
    setOpen(!open());
  };
  // A click anywhere else closes the list, as the Highlight menu's does.
  const outside = (e: MouseEvent) => {
    if (host && !host.contains(e.target as Node)) setOpen(false);
  };
  document.addEventListener("click", outside);
  onCleanup(() => document.removeEventListener("click", outside));
  // While the upload waits, the notice follows the design's preparation.
  createEffect(() => {
    const words = props.control.preparing?.words();
    if (busy() && words) props.note(words);
  });
  const send = (kind: ArtifactKind, files: Picked) => {
    setOpen(false);
    setBusy(true);
    props.note(`Sending the ${kindWords(kind)}…`);
    props.control
      .upload(kind, files, props.note)
      // A done upload opens the design's new version, and that page says what it added.
      .then((out) => props.note(out.words))
      .catch((err) => props.note(`Couldn't add the ${kindWords(kind)}: ${errorText(err)}`))
      .finally(() => setBusy(false));
  };
  return (
    <div class="design-add-inner" ref={host}>
      <button type="button" class="mode-btn design-add-btn" data-testid="design-add" disabled={busy()} onClick={toggle}>
        Files ▾
      </button>
      <Show when={open()}>
        <div class="panels-list design-add-list" data-testid="design-add-list">
          <For each={ADD_KINDS}>
            {(kind) => (
              <>
                <button type="button" class="panels-item design-add-item" data-kind={kind} onClick={() => setPicking(picking() === kind ? null : kind)}>
                  {addLabel(kind)}
                  <Show when={heldWords(kind, held())}>{(w) => <span class="design-add-held"> {w()}</span>}</Show>
                </button>
                <Show when={picking() === kind}>
                  <div class="design-add-pick" data-testid={`design-add-${kind}`}>
                    <p class="lb-note">Pick {kindChoice(kind).hint}.</p>
                    <FilePicker label="" testid={`design-add-${kind}-pick`} folder={kindChoice(kind).folder} onPick={(files) => send(kind, files)} />
                  </div>
                </Show>
              </>
            )}
          </For>
        </div>
      </Show>
    </div>
  );
}

// designAddIsland mounts the Files menu in el once control answers a control, and shows el then. A
// design the viewer may not change answers none, and el stays hidden.
export function designAddIsland(el: HTMLElement, eventBus: EventBus | null, control: Accessor<FilesControl | undefined>, note: (s: string) => void): SolidIsland {
  return new SolidIsland(
    "design-add",
    el,
    () => {
      createEffect(() => {
        el.hidden = !control();
      });
      return <Show when={control()}>{(c) => <DesignAddMenu control={c()} note={note} />}</Show>;
    },
    eventBus,
  );
}
