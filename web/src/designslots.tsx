// The parts of a stored design's page that the viewer shares with it (agni issue 2219): what the
// server keeps, a file picker, and a slot for each of a design's netlist, schematic and board. This
// file imports nothing of the designs page, so the viewer's bundle does not carry that page.
import { createSignal, For, Show } from "solid-js";
import { ConnectError } from "@connectrpc/connect";
import { filesFromDrop, filesFromFileList } from "@panyam/tsappkit/wasmhost";
import type { Artifact } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { designClient, operationsClient, serverClient, uploadsClient } from "./api.js";
import { OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import type { OperationsClient } from "./preparing.js";
import { createPreparing, PreparingLine, type Preparing } from "./preparingpanel.jsx";
import { addArtifact, kindChoice, SLOT_KINDS, slotArtifact, slotId, type ArtifactKind, type Picked } from "./libraryupload.js";
import { designViewUrl } from "./storepages.js";

// DesignFeatures are the design features a server has on, from GetServerInfo (agni issue 2202).
export interface DesignFeatures {
  store: boolean;
  files: boolean;
  import: boolean;
}

let featuresAsked: Promise<DesignFeatures> | null = null;

// designFeatures asks the server once which design features it has on. A page served by an agni
// server reads its own server, so the answer and the page come from one release. A server that does
// not answer is read as having them all, and its refusals still explain themselves.
export function designFeatures(): Promise<DesignFeatures> {
  featuresAsked ??= serverClient()
    .getServerInfo({})
    .then((info) => ({ store: info.features.includes("design_store"), files: info.features.includes("design_files"), import: info.features.includes("design_import") }))
    .catch(() => ({ store: true, files: true, import: true }));
  return featuresAsked;
}

// forgetFeatures drops the asked answer, so a test can serve another.
export function forgetFeatures(): void {
  featuresAsked = null;
}

// FilePicker is a pair of buttons that pick files or a whole folder, and a drop zone, each handing
// what it read to onPick. folder false leaves out the folder button, for a pick that is one file.
export function FilePicker(props: { label: string; onPick: (files: Picked) => void; testid: string; folder?: boolean }) {
  let files!: HTMLInputElement;
  let folder!: HTMLInputElement;
  const [over, setOver] = createSignal(false);
  const take = (read: Promise<Picked>) => void read.then(props.onPick);
  return (
    <div
      class="lb-drop"
      classList={{ "lb-drop-over": over() }}
      data-testid={props.testid}
      onDragOver={(ev) => {
        if (ev.dataTransfer?.types.includes("Files")) {
          ev.preventDefault();
          setOver(true);
        }
      }}
      onDragLeave={() => setOver(false)}
      onDrop={(ev) => {
        if (!ev.dataTransfer?.types.includes("Files")) return;
        ev.preventDefault();
        setOver(false);
        take(filesFromDrop(ev.dataTransfer));
      }}
    >
      <Show when={props.label}>
        <span>{props.label}</span>
      </Show>
      <button type="button" class="lb-pick" onClick={() => files.click()}>
        Choose files
      </button>
      <Show when={props.folder !== false}>
        <button type="button" class="lb-pick" data-testid={props.testid + "-choose-folder"} onClick={() => folder.click()}>
          Choose folder
        </button>
      </Show>
      <input
        ref={files}
        type="file"
        multiple
        hidden
        data-testid={props.testid + "-files"}
        onChange={() => {
          if (files.files?.length) take(filesFromFileList(files.files));
          files.value = "";
        }}
      />
      <input
        ref={folder}
        type="file"
        hidden
        data-testid={props.testid + "-folder"}
        {...{ webkitdirectory: true }}
        onChange={() => {
          if (folder.files?.length) take(filesFromFileList(folder.files));
          folder.value = "";
        }}
      />
    </div>
  );
}

// Slot is one of a design's netlist, schematic and board. It names the artifact it holds, and its
// picker adds one or replaces it (agni issue 2218). A linked artifact is replaced at its source, so
// its slot offers no picker. compact leaves out the hint, for the viewer's narrow drawer, and keeps
// it as the slot's title.
export function Slot(props: { kind: ArtifactKind; held: Artifact | undefined; onPick: (files: Picked) => void; compact?: boolean }) {
  const choice = () => kindChoice(props.kind);
  const short = () => (props.held ? props.held.name.slice(props.held.name.lastIndexOf("/") + 1) : "");
  const hint = () => `${props.held ? "Replace with" : "Pick"} ${choice().hint}.`;
  return (
    <div class="lb-slot" data-testid={`slot-${props.kind}`} data-held={short()} title={props.compact ? hint() : undefined}>
      <strong>{choice().label}</strong>{" "}
      <span class="lb-slot-held">{props.held ? `${short()}, reads ${props.held.entry || "nothing"}` : "none yet"}</span>
      <Show
        when={!props.held?.source?.readHash}
        fallback={<p class="lb-note">Linked from a mount. Unlink it to replace it with an upload.</p>}
      >
        <Show when={!props.compact}>
          <p class="lb-note">{hint()}</p>
        </Show>
        <FilePicker label="" testid={`slot-${props.kind}-pick`} folder={choice().folder} onPick={props.onPick} />
      </Show>
    </div>
  );
}

// FilesControl is what the viewer's Sheets panel needs to show a stored design's slots: the design's
// artifacts, and an upload into one slot. The page supplies both, so the panel makes no call itself.
// upload resolves once the server took the files and prepared the design, and the page then opens
// the new version. preparing, when set, says how the design's preparation stands, an upload's or
// one still running when the page opened (agni issue 2318).
export interface FilesControl {
  artifacts: () => Promise<Artifact[]>;
  upload: (kind: ArtifactKind, files: Picked) => Promise<void>;
  preparing?: Preparing;
}

// errorText is the server's own message for a Connect error, and the error's text otherwise.
const errorText = (e: unknown): string => ConnectError.from(e).rawMessage || String(e);

// SlotsStrip shows a stored design's three slots in the viewer (agni issue 2219). An upload says it
// is sending, and a refusal shows the server's message under the slots.
export function SlotsStrip(props: { control: FilesControl }) {
  const [held, setHeld] = createSignal<Artifact[]>([]);
  const [status, setStatus] = createSignal("");
  void props.control
    .artifacts()
    .then(setHeld)
    .catch((err) => setStatus(errorText(err)));
  const send = (kind: ArtifactKind, files: Picked) => {
    setStatus(`Sending the ${kind}…`);
    props.control
      .upload(kind, files)
      .then(() => setStatus(""))
      .catch((err) => setStatus(errorText(err)));
  };
  return (
    <div class="sheet-slots" data-testid="sheet-slots">
      <For each={SLOT_KINDS}>{(kind) => <Slot compact kind={kind} held={slotArtifact(kind, held())} onPick={(files) => send(kind, files)} />}</For>
      <Show when={props.control.preparing}>{(p) => <PreparingLine p={p()} />}</Show>
      <Show when={status()}>
        <p class="lb-note" data-testid="sheet-slots-status">
          {status()}
        </p>
      </Show>
    </div>
  );
}

// StoredClient is the part of DesignService that storedFilesControl calls.
export interface StoredClient {
  getDesign(req: { name: string }): Promise<{ readOnly: boolean }>;
  listArtifacts(req: { parent: string; pageToken: string }): Promise<{ artifacts: Artifact[]; nextPageToken: string }>;
}

// storedFilesControl is the Sheets panel's slots for the stored design name, "designs/<id>", read
// under rule sets, or undefined when the viewer may not change it. That is a revision, named
// "designs/<id>@<ref>", a design declared in a mounted folder, or a server that keeps no files. An
// upload waits until the server prepared the design, then opens its current version through
// /designs/<id>/view, which redirects to it. A preparation that failed stays on the page and says why.
export async function storedFilesControl(
  name: string,
  ruleSets: string[],
  go: (url: string) => void = (u) => window.location.assign(u),
  c: StoredClient = designClient(),
  ops: OperationsClient = operationsClient(),
): Promise<FilesControl | undefined> {
  if (!name.startsWith("designs/") || name.includes("@")) return undefined;
  if (!(await designFeatures()).files) return undefined;
  if ((await c.getDesign({ name })).readOnly) return undefined;
  const artifacts = async (): Promise<Artifact[]> => {
    const out: Artifact[] = [];
    let pageToken = "";
    for (let pages = 0; pages < 1000; pages++) {
      const r = await c.listArtifacts({ parent: name, pageToken });
      out.push(...r.artifacts);
      pageToken = r.nextPageToken;
      if (!pageToken) break;
    }
    return out;
  };
  const preparing = createPreparing(name, ops);
  return {
    artifacts,
    preparing,
    upload: async (kind, files) => {
      await addArtifact(designClient(), uploadsClient(), name, slotId(kind, await artifacts()), kind, files);
      // A failed preparation keeps the page, and the preparing line says why.
      const op = await preparing.afterWrite();
      if (op?.state !== OperationState.FAILED) go(designViewUrl(name, ruleSets));
    },
  };
}
