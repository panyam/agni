// The designs page's two views (agni issue 1719). The list shows the designs a server holds, grouped
// by series with each series' latest marked, and a New button whose dialog makes a design (agni issue
// 2186). A
// design's own page lists its artifacts, and replaces or deletes one. Files go up as the CLI's
// `agni designs push` sends them (libraryupload.ts), and the server groups a folder into artifacts.

import { createEffect, createMemo, createSignal, For, Match, onCleanup, Show, Switch, type JSX } from "solid-js";
import { Code, ConnectError } from "@connectrpc/connect";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import { filesFromDrop, filesFromFileList } from "@panyam/tsappkit/wasmhost";
import type { Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { create } from "@bufbuild/protobuf";
import { ArtifactSourceSchema, ArtifactType, type Artifact, type ArtifactSource, DesignRevisionSource, type DesignRevision, type Report } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import type { Pack } from "@panyam/agni-client/gen/agni/v1/webapi/packs_pb";
import type { Project } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { uriMount } from "@agni/web-shared/uri.js";
import { designClient, packClient, projectClient, serverClient, uploadsClient } from "./api.js";
import { designViewUrl, diffUrl, filterDesigns, findingUrl, KEPT_HERE, lastSegment, packUrl, projectUrl, reportState, wheres } from "./storepages.js";
import { ImportFromGitHub } from "./importform.js";
import { addArtifact, designId, groupBySeries, importFolder, kindChoice, leftOutOf, libraryUrl, nextArtifactId, pickWords, replaceArtifact, SLOT_KINDS, slotArtifact, slotId, summarize, SUPPORT_KINDS, unreadWords, type ArtifactKind, type DesignsClient, type Picked, type UploadsClient } from "./libraryupload.js";
import { LinkArtifact } from "./linkform.js";

// noStore words the answer of a server started without --store or --uploads.
export const noStore = "This server keeps no designs of its own. Start it with --store and --uploads to create and upload designs here.";

// noFiles words a server with --store and no --uploads, which makes designs but keeps no files for
// them (agni issue 2202).
export const noFiles = "This server keeps no files for its designs. Start it with --uploads to upload or link them.";

// noImport words a server that copies no GitHub repos into designs.
export const noImport = "This server imports no designs from GitHub. Start it with --store, --uploads and --connections-key.";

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

// explain turns a failed call into a sentence for the status line.
export function explain(err: unknown): string {
  const ce = ConnectError.from(err);
  if (ce.code === Code.FailedPrecondition && /--(store|uploads)\b/.test(ce.rawMessage)) return noStore;
  return ce.rawMessage || String(err);
}

// sourceWords says where an artifact's files come from, as `agni designs artifacts` does: the link
// as `mount/path@ref`, the version it read, and whether it follows or is pinned. An uploaded artifact
// is "uploaded". Only a link records a read hash (agni issue 1723).
export function sourceWords(a: Artifact): string {
  const src = a.source;
  // An import's mount is gone once it read the repo, so the words name the repo (agni issue 2036).
  const imp = src?.imported;
  if (imp) {
    const at = `imported from ${imp.source}${imp.ref ? `@${imp.ref}` : ""} at ${imp.commit.slice(0, 12)}`;
    // A push to the branch it came from marks it, and a person imports again (agni issue 2076).
    return src?.newerVersion ? `${at}; ${src.newerVersion.slice(0, 12)} is newer, import again to read it` : at;
  }
  if (!src || !src.readHash) return "uploaded";
  let out = src.mount + (src.path ? `/${src.path}` : "") + (src.ref ? `@${src.ref}` : "");
  if (src.version && src.version !== src.ref) out += ` at ${src.version.slice(0, 12)}`;
  return out + (src.follow ? ", followed" : ", pinned");
}

// typeWord is an artifact type as the page shows it.
export function typeWord(t: ArtifactType): string {
  switch (t) {
    case ArtifactType.NETLIST:
      return "netlist";
    case ArtifactType.SCHEMATIC:
      return "schematic";
    case ArtifactType.BOARD:
      return "board";
    case ArtifactType.SYMBOLS:
      return "symbol library";
    default:
      return "other files";
  }
}

export function when(d: { updateTime?: { seconds: bigint } }): string {
  const s = d.updateTime?.seconds;
  return s === undefined ? "" : new Date(Number(s) * 1000).toLocaleString();
}

// viewerLink opens a design's entry in the viewer, by its mount path, or nothing for a design no
// reader can open yet.
function viewerLink(d: Design): JSX.Element {
  return (
    <Show when={d.entryUri} fallback={<span class="lb-note">nothing to open yet</span>}>
      <a class="lb-open" href={designViewUrl(d.name, [])}>
        Open in viewer
      </a>
    </Show>
  );
}

// listAll pages through every design the server holds, or those filter keeps.
export async function listAll(filter = ""): Promise<{ designs: Design[]; unreachable: string[] }> {
  const c = designClient();
  const designs: Design[] = [];
  const unreachable: string[] = [];
  let pageToken = "";
  for (let pages = 0; pages < 1000; pages++) {
    const r = await c.listDesigns({ pageToken, filter });
    designs.push(...r.designs);
    unreachable.push(...r.unreachable);
    pageToken = r.nextPageToken;
    if (!pageToken) break;
  }
  return { designs, unreachable };
}

// StoreNav links the store's three lists, marking the one shown.
export function StoreNav(props: { here: "designs" | "projects" | "packs" }) {
  const link = (k: "designs" | "projects" | "packs", label: string) => (
    <a class="lb-nav-link" classList={{ "lb-nav-here": props.here === k }} href={`/${k}/`}>
      {label}
    </a>
  );
  return (
    <nav class="lb-nav" data-testid="store-nav">
      {link("designs", "Designs")}
      {link("projects", "Projects")}
      {link("packs", "Packs")}
    </nav>
  );
}

// DesignList shows designs grouped by series with each series' latest marked. action, when given,
// adds a control to each row.
export function DesignList(props: { designs: Design[]; action?: (d: Design) => JSX.Element }) {
  return (
    <For each={groupBySeries(props.designs)}>
      {(g) => (
        <section class="lb-series" data-series={g.series}>
          <h2>{g.series ? `Series ${g.series}` : "No series"}</h2>
          <ul class="lb-list">
            <For each={g.designs}>
              {(d) => (
                <li class="lb-row" data-design={d.name}>
                  <a class="lb-link" href={libraryUrl(designId(d.name))}>
                    <span class="lb-label">{d.title || designId(d.name)}</span>
                    <span class="lb-id">{designId(d.name)}</span>
                  </a>
                  <Show when={d.seriesLatest}>
                    <span class="lb-latest">latest</span>
                  </Show>
                  <Show when={d.readOnly}>
                    <span class="lb-where">{uriMount(d.uri || d.entryUri)}</span>
                  </Show>
                  <span class="lb-when">{when(d)}</span>
                  {viewerLink(d)}
                  {props.action?.(d)}
                </li>
              )}
            </For>
          </ul>
        </section>
      )}
    </For>
  );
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
// its slot offers no picker.
function Slot(props: { kind: ArtifactKind; held: Artifact | undefined; onPick: (files: Picked) => void }) {
  const choice = () => kindChoice(props.kind);
  const short = () => (props.held ? props.held.name.slice(props.held.name.lastIndexOf("/") + 1) : "");
  return (
    <div class="lb-slot" data-testid={`slot-${props.kind}`} data-held={short()}>
      <strong>{choice().label}</strong>{" "}
      <span class="lb-slot-held">{props.held ? `${short()}, reads ${props.held.entry || "nothing"}` : "none yet"}</span>
      <Show
        when={!props.held?.source?.readHash}
        fallback={<p class="lb-note">Linked from a mount. Unlink it to replace it with an upload.</p>}
      >
        <p class="lb-note">{`${props.held ? "Replace with" : "Pick"} ${choice().hint}.`}</p>
        <FilePicker label="" testid={`slot-${props.kind}-pick`} folder={choice().folder} onPick={props.onPick} />
      </Show>
    </div>
  );
}

// AddUpload adds one artifact from picked files. The person says what the artifact holds, so the
// server checks the files rather than grouping them (agni issue 2205), and a folder can be picked only
// for a kind that is one. "A whole design folder" still sends a folder for the server to sort.
function AddUpload(props: { taken: () => string[]; onPick: (kind: ArtifactKind, id: string, files: Picked) => void }) {
  const [kind, setKind] = createSignal<ArtifactKind>(SUPPORT_KINDS[0]);
  const choice = () => kindChoice(kind());
  return (
    <div class="lb-add-upload" data-testid="import-files">
      <label>
        Upload as{" "}
        <select data-testid="artifact-kind" value={kind()} onChange={(ev) => setKind(ev.currentTarget.value as ArtifactKind)}>
          <For each={SUPPORT_KINDS}>{(k) => <option value={k}>{kindChoice(k).label}</option>}</For>
        </select>
      </label>
      <p class="lb-note" data-testid="artifact-kind-hint">
        {`Pick ${choice().hint}`}
        <Show when={kind() !== "folder"}>{`. It is added as ${nextArtifactId(kind(), props.taken())}.`}</Show>
      </p>
      <FilePicker label="" testid="add-files" folder={choice().folder} onPick={(files) => props.onPick(kind(), nextArtifactId(kind(), props.taken()), files)} />
    </div>
  );
}

// LibraryClient is the part of DesignService the new-design form calls.
export interface LibraryClient extends DesignsClient {
  createDesign(req: { designId: string; design: { title: string; series: string } }): Promise<Design>;
  deleteDesign(req: { name: string }): Promise<unknown>;
}

// createAndUpload makes a design and sends its files, and returns the files the server left out as
// no reader opens them. A design it made and could not fill is deleted before the error is passed on,
// so a failed upload leaves nothing behind.
export async function createAndUpload(c: LibraryClient, uploads: UploadsClient, d: { id: string; title: string; series: string }, files: Picked, status: (s: string) => void = () => undefined): Promise<string[]> {
  status("Creating the design…");
  const made = await c.createDesign({ designId: d.id, design: { title: d.title, series: d.series } });
  try {
    status("Sending files…");
    return (await importFolder(c, uploads, made.name, files, status)).unread;
  } catch (err) {
    await c.deleteDesign({ name: made.name }).catch(() => undefined);
    throw err;
  }
}

// DESIGN_ID is the server's pattern for a design id.
const DESIGN_ID = /^[a-z0-9][a-z0-9._-]*$/;

// NewDesign makes a design, empty or from uploaded files (agni issue 2203). An empty design gets
// its artifacts on its own page, each from its own source. Uploading a folder at once stays as a
// shortcut, since a whole KiCad folder is the common case. A design it made and could not fill is
// deleted, so a failure leaves nothing behind.
function NewDesign(props: { mode: "empty" | "upload"; onDone: (id: string) => void }) {
  const mode = () => props.mode;
  const [id, setId] = createSignal("");
  const [title, setTitle] = createSignal("");
  const [series, setSeries] = createSignal("");
  const [picked, setPicked] = createSignal<Picked | null>(null);
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  // leftOut is what the upload left out, said before the page moves on, since the design's page
  // cannot know it (agni issue 2212).
  const [leftOut, setLeftOut] = createSignal("");
  const ready = () => DESIGN_ID.test(id()) && (mode() === "empty" || picked() !== null);
  const submit = async () => {
    if (!ready()) return;
    setBusy(true);
    const d = { id: id(), title: title(), series: series() };
    try {
      const files = picked();
      let unread: string[] = [];
      if (mode() === "upload" && files) unread = await createAndUpload(designClient(), uploadsClient(), d, files, setStatus);
      else await designClient().createDesign({ designId: d.id, design: { title: d.title, series: d.series } });
      if (unread.length > 0) {
        setStatus("");
        setLeftOut(unreadWords(unread));
        return;
      }
      props.onDone(id());
    } catch (err) {
      setStatus(explain(err));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form
      class="lb-new"
      data-testid="new-design"
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      <h2>{mode() === "empty" ? "Empty design" : "New from folder"}</h2>
      <label>
        Id <input name="id" required pattern="[a-z0-9][a-z0-9._\-]*" placeholder="bb-1.1.3" value={id()} onInput={(e) => setId(e.currentTarget.value)} />
      </label>
      <label>
        Title <input name="title" placeholder="Baseboard rev 1.1.3" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
      </label>
      <label>
        Series <input name="series" placeholder="baseboard" value={series()} onInput={(e) => setSeries(e.currentTarget.value)} />
      </label>
      <Show when={mode() === "upload"}>
        <FilePicker label="Drop a design's folder here, or" testid="new-files" onPick={setPicked} />
        <Show when={picked()}>
          {(p) => (
            <p class="lb-note" data-testid="new-picked">
              {pickWords(summarize(p()))}
            </p>
          )}
        </Show>
      </Show>
      <Show
        when={leftOut()}
        fallback={
          <button type="submit" class="lb-submit" disabled={busy() || !ready()}>
            {mode() === "empty" ? "Create" : "Create and upload"}
          </button>
        }
      >
        <p class="lb-note" data-testid="new-left-out">
          {leftOut()}
        </p>
        <button type="button" class="lb-submit" data-testid="new-open" onClick={() => props.onDone(id())}>
          Open the design
        </button>
      </Show>
      <p class="lb-status" data-testid="new-status">
        {status()}
      </p>
    </form>
  );
}

// SOURCES are the New dialog's first step. An empty design gets its artifacts on its own page, and
// the other two make a design and its artifacts in one step (agni issues 2186, 2203). off says why
// a choice is off on this server, from its features, or "" when it is on.
const SOURCES = [
  { id: "empty", label: "Empty design", note: "Name it here, then add each artifact on its page: upload one, or link one from a mount.", off: (f: DesignFeatures) => (f.store ? "" : noStore) },
  { id: "upload", label: "New from folder", note: "Drop a design's folder, and the server groups its files into artifacts.", off: (f: DesignFeatures) => (f.files ? "" : noFiles) },
  { id: "github", label: "Import from GitHub", note: "Copy one commit of a repo into the server.", off: (f: DesignFeatures) => (f.import ? "" : noImport) },
] as const;

type Source = (typeof SOURCES)[number]["id"];

// NewDesignDialog is the New button's dialog (agni issue 2186). Its first step picks how to start the
// design, and its second shows that choice's fields. A choice this server can't make is off, with
// the reason as its tooltip (agni issue 2202). Escape, Cancel or a click on the backdrop closes it. A
// failure keeps it open with the form's status line.
export function NewDesignDialog(props: { features: DesignFeatures; onClose: () => void; onDone: (id: string) => void }) {
  const [source, setSource] = createSignal<Source | null>(null);
  const onKey = (e: KeyboardEvent) => {
    if (e.key === "Escape") props.onClose();
  };
  document.addEventListener("keydown", onKey);
  onCleanup(() => document.removeEventListener("keydown", onKey));
  return (
    <div
      class="lb-backdrop"
      data-testid="new-backdrop"
      onClick={(e) => {
        if (e.target === e.currentTarget) props.onClose();
      }}
    >
      <div class="lb-dialog" role="dialog" aria-modal="true" aria-label="New design" data-testid="new-dialog">
        <Switch>
          <Match when={source() === null}>
            <h2>New design</h2>
            <ul class="lb-sources">
              <For each={SOURCES}>
                {(s) => (
                  <li>
                    <button type="button" class="lb-source" data-source={s.id} disabled={s.off(props.features) !== ""} title={s.off(props.features)} onClick={() => setSource(s.id)}>
                      <span class="lb-label">{s.label}</span>
                      <span class="lb-note">{s.off(props.features) || s.note}</span>
                    </button>
                  </li>
                )}
              </For>
            </ul>
          </Match>
          <Match when={source() === "github"}>
            <ImportFromGitHub onDone={props.onDone} />
          </Match>
          <Match when={source() === "empty" || source() === "upload"}>
            <NewDesign mode={source() as "empty" | "upload"} onDone={props.onDone} />
          </Match>
        </Switch>
        <p class="lb-dialog-actions">
          <Show when={source() !== null}>
            <button type="button" data-action="back" onClick={() => setSource(null)}>
              Back
            </button>
          </Show>
          <button type="button" data-action="cancel" onClick={() => props.onClose()}>
            Cancel
          </button>
        </p>
      </div>
    </div>
  );
}

// ALL_WHERES is the filter value that keeps designs wherever they are kept.
const ALL_WHERES = "*";

// Library lists the server's designs by series, with a filter and a New button that opens the dialog
// to make one.
function Library() {
  const [adding, setAdding] = createSignal(false);
  const [designs, setDesigns] = createSignal<Design[]>([]);
  const [unreachable, setUnreachable] = createSignal<string[]>([]);
  const [status, setStatus] = createSignal("Loading…");
  const [text, setText] = createSignal("");
  const [where, setWhere] = createSignal(ALL_WHERES);
  const [features, setFeatures] = createSignal<DesignFeatures | null>(null);
  // The page asks what the server keeps as it loads, so a server with no store says so before anyone
  // fills the form (agni issue 2202).
  void Promise.all([listAll(), designFeatures()])
    .then(([r, f]) => {
      setDesigns(r.designs);
      setUnreachable(r.unreachable);
      setFeatures(f);
      setStatus(!f.store ? noStore : r.designs.length ? "" : "No designs yet. Press New to add one.");
    })
    .catch((err) => setStatus(explain(err)));
  const shown = createMemo(() => filterDesigns(designs(), { text: text(), where: where() === ALL_WHERES ? undefined : where() }));
  return (
    <div class="lb-library">
      <StoreNav here="designs" />
      <p class="lb-tagline">
        The designs this server keeps. <a href="/mounts/">Browse the mounted folders</a> to add the boards in one as designs, or open a file that is not a design.
      </p>
      <div class="lb-filter" data-testid="design-filter">
        <input type="search" name="text" placeholder="Filter by id, title or series" value={text()} onInput={(e) => setText(e.currentTarget.value)} />
        <button type="button" class="lb-new-btn" data-testid="new-btn" disabled={!features()?.store} title={features() && !features()!.store ? noStore : ""} onClick={() => setAdding(true)}>
          New
        </button>
        {/* Only the browser engine still lists mounted designs (agni issue 1736), so the choice of
            where shows only when there is one to make. */}
        <Show when={wheres(designs()).length > 0}>
          <select name="where" value={where()} onChange={(e) => setWhere(e.currentTarget.value)}>
            <option value={ALL_WHERES}>Kept anywhere</option>
            <option value={KEPT_HERE}>Kept on this server</option>
            <For each={wheres(designs())}>{(m) => <option value={m}>In the mount {m}</option>}</For>
          </select>
        </Show>
      </div>
      <p class="lb-status" data-testid="library-status">
        {status()}
      </p>
      <Show when={designs().length > 0 && shown().length === 0}>
        <p class="lb-note">No design matches the filter.</p>
      </Show>
      <DesignList designs={shown()} />
      <Show when={unreachable().length > 0}>
        <p class="lb-note">Left out, as two mounted folders declare each: {unreachable().join(", ")}</p>
      </Show>
      <Show when={adding() && features()}>
        {(f) => <NewDesignDialog features={f()} onClose={() => setAdding(false)} onDone={(id) => window.location.assign(libraryUrl(id))} />}
      </Show>
    </div>
  );
}

// DesignInfo edits a stored design's title and series.
function DesignInfo(props: { design: Design; onSaved: (d: Design) => void }) {
  const [title, setTitle] = createSignal(props.design.title);
  const [series, setSeries] = createSignal(props.design.series);
  const [status, setStatus] = createSignal("");
  const save = async () => {
    setStatus("Saving…");
    try {
      const d = await designClient().updateDesign({ design: { name: props.design.name, title: title(), series: series() }, updateMask: { paths: ["title", "series"] } });
      setStatus("Saved.");
      props.onSaved(d);
    } catch (err) {
      setStatus(explain(err));
    }
  };
  return (
    <form
      class="lb-info"
      data-testid="design-info"
      onSubmit={(ev) => {
        ev.preventDefault();
        void save();
      }}
    >
      <label>
        Title <input name="title" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
      </label>
      <label>
        Series <input name="series" value={series()} onInput={(e) => setSeries(e.currentTarget.value)} />
      </label>
      <button type="submit">Save</button>
      <span class="lb-note">{status()}</span>
    </form>
  );
}

// DiffWith picks another design and opens the viewer comparing this one against it.
function DiffWith(props: { design: Design }) {
  const [others, setOthers] = createSignal<Design[]>([]);
  const [chosen, setChosen] = createSignal("");
  void listAll()
    .then((r) => setOthers(r.designs.filter((d) => d.name !== props.design.name && d.entryUri)))
    .catch(() => setOthers([]));
  const href = () => {
    const b = others().find((d) => d.name === chosen());
    return b ? diffUrl(props.design, b) : "";
  };
  return (
    <Show when={props.design.entryUri && others().length > 0}>
      <p class="lb-diff" data-testid="diff-with">
        Diff with{" "}
        <select name="against" value={chosen()} onChange={(e) => setChosen(e.currentTarget.value)}>
          <option value="">choose a design</option>
          <For each={others()}>{(d) => <option value={d.name}>{d.title || designId(d.name)}</option>}</For>
        </select>{" "}
        <Show when={href()}>
          <a class="lb-open" href={href()}>
            Open the diff
          </a>
        </Show>
      </p>
    </Show>
  );
}

// listReports pages through a design's reports, newest first.
async function listReports(parent: string): Promise<Report[]> {
  const out: Report[] = [];
  let pageToken = "";
  for (let pages = 0; pages < 1000; pages++) {
    const r = await designClient().listReports({ parent, pageToken });
    out.push(...r.reports);
    pageToken = r.nextPageToken;
    if (!pageToken) break;
  }
  return out;
}

// listPacks and listProjects page through what the server keeps, for the Validate form.
async function listPacks(): Promise<Pack[]> {
  const out: Pack[] = [];
  let pageToken = "";
  for (let pages = 0; pages < 1000; pages++) {
    const r = await packClient().listPacks({ pageToken });
    out.push(...r.packs);
    pageToken = r.nextPageToken;
    if (!pageToken) break;
  }
  return out;
}

export async function listProjects(): Promise<Project[]> {
  const out: Project[] = [];
  let pageToken = "";
  for (let pages = 0; pages < 1000; pages++) {
    const r = await projectClient().listProjects({ pageToken });
    out.push(...r.projects);
    pageToken = r.nextPageToken;
    if (!pageToken) break;
  }
  return out;
}

export { listPacks };

// ReportView shows one kept report: what it ran against, whether that changed since, and its findings
// grouped by rule, each rule folded open on its subjects.
function ReportView(props: { report: Report; onDelete: () => void }) {
  const findings = () => props.report.results?.findings ?? [];
  const groups = createMemo(() => findingsByRule(findings()));
  const design = () => props.report.name.replace(/\/reports\/.*$/, "");
  return (
    <div class="lb-report" data-testid="report" data-report={props.report.name} data-total={props.report.findingCount}>
      <p class="lb-meta">
        {props.report.packs.length ? "Packs " : "No pack"}
        <For each={props.report.packs}>
          {(k, i) => (
            <>
              {i() > 0 ? ", " : ""}
              <a href={packUrl(lastSegment(k))}>{k}</a>
            </>
          )}
        </For>
        <Show when={props.report.project}>
          {" · through "}
          <a href={projectUrl(lastSegment(props.report.project))}>{props.report.project}</a>
        </Show>
        {" · ran "}
        {props.report.createTime ? new Date(Number(props.report.createTime.seconds) * 1000).toLocaleString() : ""}
      </p>
      <p class="lb-state" classList={{ "lb-stale": reportState(props.report) !== "current" }} data-testid="report-state">
        {reportState(props.report)}
      </p>
      <p class="lb-note">
        <a class="lb-open" data-testid="report-view" href={designViewUrl(design(), props.report.packs)}>
          Open in the viewer under {props.report.packs.length ? "these packs" : "no pack"}
        </a>
        {" · "}
        {props.report.findingCount} findings from {groups().length} rules{" "}
        <button type="button" class="lb-delete" onClick={props.onDelete}>
          Delete report
        </button>
      </p>
      <div class="lb-findings">
        <For each={groups()}>
          {(g) => (
            <details class="lb-rule" data-rule={g.rule}>
              <summary>
                <span class={`lb-sev lb-sev-${g.severity}`}>{g.severity}</span> <span class="lb-label">{g.rule}</span> <span class="lb-id">{g.findings.length}</span>
              </summary>
              <ul>
                <For each={g.findings}>
                  {(f) => {
                    const href = findingUrl(design(), props.report.packs, f);
                    const subject = f.subject ? `${f.subject.kind} ${f.subject.ref}` : "design";
                    return (
                      <li>
                        <Show when={href} fallback={<span class="lb-subject" title="This rule states no verdicts, so the viewer has nothing to open it on.">{subject}</span>}>
                          <a class="lb-subject" href={href}>
                            {subject}
                          </a>
                        </Show>{" "}
                        {f.message}
                      </li>
                    );
                  }}
                </For>
              </ul>
            </details>
          )}
        </For>
      </div>
    </div>
  );
}

type Finding = NonNullable<Report["results"]>["findings"][number];

// severityRank orders a report's rules, errors first.
const severityRank: Record<string, number> = { error: 0, warning: 1, info: 2 };

// findingsByRule groups a report's findings by rule, errors first, then the rules with most findings.
export function findingsByRule(findings: Finding[]): { rule: string; severity: string; findings: Finding[] }[] {
  const by = new Map<string, Finding[]>();
  for (const f of findings) by.set(f.rule, [...(by.get(f.rule) ?? []), f]);
  return [...by.entries()]
    .map(([rule, fs]) => ({ rule, severity: fs[0].severity, findings: fs }))
    .sort((a, b) => (severityRank[a.severity] ?? 3) - (severityRank[b.severity] ?? 3) || b.findings.length - a.findings.length || a.rule.localeCompare(b.rule));
}

// Validate picks packs, and a project whose default packs apply first, and keeps a new report.
function Validate(props: { design: string; onMade: (r: Report) => void }) {
  const [packs, setPacks] = createSignal<Pack[]>([]);
  const [projects, setProjects] = createSignal<Project[]>([]);
  const [chosen, setChosen] = createSignal<string[]>([]);
  const [project, setProject] = createSignal("");
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const load = () => {
    void listPacks().then(setPacks).catch((err) => setStatus(explain(err)));
    void listProjects()
      .then((ps) => setProjects(ps.filter((p) => p.designs.includes(props.design) || p.defaultPacks.length > 0)))
      .catch(() => setProjects([]));
  };
  const toggle = (name: string, on: boolean) => setChosen(on ? [...chosen(), name] : chosen().filter((n) => n !== name));
  const run = async () => {
    setBusy(true);
    setStatus("Running the check…");
    try {
      const r = await designClient().createReport({ parent: props.design, project: project(), report: { packs: chosen() } });
      setStatus("");
      props.onMade(r);
    } catch (err) {
      setStatus(explain(err));
    } finally {
      setBusy(false);
    }
  };
  return (
    <details class="lb-validate" data-testid="validate" onToggle={(e) => e.currentTarget.open && load()}>
      <summary>Validate against…</summary>
      <Show when={packs().length > 0} fallback={<p class="lb-note">No packs on this server yet. <a href="/packs/">Add one</a>.</p>}>
        <fieldset>
          <legend>Packs, in the order they layer</legend>
          <For each={packs()}>
            {(k) => (
              <label>
                <input type="checkbox" name="pack" value={k.name} checked={chosen().includes(k.name)} onChange={(e) => toggle(k.name, e.currentTarget.checked)} /> {k.title || lastSegment(k.name)}{" "}
                <span class="lb-id">{k.name}</span>
              </label>
            )}
          </For>
        </fieldset>
      </Show>
      <label>
        Project{" "}
        <select name="project" value={project()} onChange={(e) => setProject(e.currentTarget.value)}>
          <option value="">none</option>
          <For each={projects()}>
            {(p) => (
              <option value={p.name}>
                {p.title || lastSegment(p.name)}
                {p.defaultPacks.length ? ` (applies ${p.defaultPacks.join(", ")} first)` : ""}
              </option>
            )}
          </For>
        </select>
      </label>
      <button type="button" class="lb-submit" disabled={busy()} onClick={() => void run()}>
        Run and keep the report
      </button>
      <p class="lb-status" data-testid="validate-status">
        {status()}
      </p>
    </details>
  );
}

// Reports shows a design's kept reports as tabs, newest first, with the form that runs a new one.
function Reports(props: { design: string }) {
  const [reports, setReports] = createSignal<Report[]>([]);
  const [selected, setSelected] = createSignal("");
  const [status, setStatus] = createSignal("");
  // full holds each report's whole run once its tab is opened. The listing leaves runs out, since a
  // run with every verdict runs to megabytes on a large board (agni issue 1753).
  const [full, setFull] = createSignal<Record<string, Report>>({});
  const open = (name: string) => {
    setSelected(name);
    if (!name || full()[name]) return;
    void designClient()
      .getReport({ name })
      .then((r) => setFull({ ...full(), [name]: r }))
      .catch((err) => setStatus(explain(err)));
  };
  const load = async (select?: string) => {
    const rs = await listReports(props.design);
    setReports(rs);
    if (select) open(select);
    else if (!rs.some((r) => r.name === selected())) open(rs[0]?.name ?? "");
  };
  void load().catch((err) => setStatus(explain(err)));
  const current = () => full()[selected()];
  return (
    <section class="lb-reports" data-testid="reports">
      <h2>Reports</h2>
      <Validate
        design={props.design}
        onMade={(r) => {
          setFull({ ...full(), [r.name]: r });
          void load(r.name).catch((err) => setStatus(explain(err)));
        }}
      />
      <Show when={reports().length > 0} fallback={<p class="lb-note">No reports yet.</p>}>
        <div class="lb-tabs" role="tablist">
          <For each={reports()}>
            {(r) => (
              <button type="button" role="tab" class="lb-tab" classList={{ "lb-tab-on": r.name === selected(), "lb-stale": reportState(r) !== "current" }} aria-selected={r.name === selected()} data-report={r.name} onClick={() => open(r.name)}>
                {lastSegment(r.name)}
              </button>
            )}
          </For>
        </div>
        <Show when={current()}>
          {(r) => (
            <ReportView
              report={r()}
              onDelete={() =>
                void designClient()
                  .deleteReport({ name: r().name })
                  .then(() => load())
                  .catch((err) => setStatus(explain(err)))
              }
            />
          )}
        </Show>
      </Show>
      <p class="lb-status">{status()}</p>
    </section>
  );
}

// DesignPage shows one design: its title and series, its artifacts, a diff with another design, and
// its reports. A design declared in a mounted folder has no artifacts and is read-only.
// revisionRef is how a link names a revision: its first tag or commit, which keeps naming the same
// files while the ref does, and else its id.
export function revisionRef(r: DesignRevision): string {
  return r.refs[0] || r.revisionId;
}

// versionsWords names the commits a revision's linked artifacts hold, each shortened, once each. A
// link records its commit here rather than in refs, so this is how a person tells two links apart.
export function versionsWords(r: DesignRevision): string {
  return [...new Set(Object.values(r.sourceVersions).map((v) => v.slice(0, 12)))].sort().join(", ");
}

// Revisions lists the revisions the server has read of a design (agni issue 1725), each with a link
// that opens it in the viewer, so a person can open 1.1.2 after the design moved to 1.1.3 (agni issue
// 1727). version changes when the artifacts do, which reloads the list.
function Revisions(props: { design: string; version: Artifact[] }) {
  const [revisions, setRevisions] = createSignal<DesignRevision[]>([]);
  createEffect(() => {
    void props.version;
    designClient()
      .listDesignRevisions({ parent: props.design })
      .then((r) => setRevisions(r.revisions))
      .catch(() => setRevisions([]));
  });
  return (
    <Show when={revisions().length > 0}>
      <h2>Revisions</h2>
      <table class="lb-revisions" data-testid="revisions">
        <tbody>
          <For each={revisions()}>
            {(r) => (
              <tr data-revision={revisionRef(r)}>
                <td>{r.refs.length ? r.refs.join(", ") : r.revisionId}</td>
                <td class="lb-versions">{versionsWords(r)}</td>
                <td>{r.current ? "current" : ""}</td>
                <td>{when({ updateTime: r.createTime })}</td>
                <td>
                  <a class="lb-open" href={designViewUrl(`${props.design}@${revisionRef(r)}`, [])}>
                    Open in viewer
                  </a>
                </td>
              </tr>
            )}
          </For>
        </tbody>
      </table>
    </Show>
  );
}

// LinkControls are a linked artifact's actions (agni issue 1727). Sync reads a followed artifact's
// branch again, or takes the newer version a webhook or poll saw. Move links the same path at
// another ref, which is how a pinned artifact goes to a new tag. Unlink keeps the files and forgets
// the source.
function LinkControls(props: { design: string; name: string; short: string; source: ArtifactSource; act: (what: string, run: () => Promise<unknown>) => void }) {
  const [ref, setRef] = createSignal("");
  const src = props.source;
  // The repo's tags, offered as Move's choices once the field is first focused (agni issue 1781). A
  // source that can't list them, such as a folder or a repo read with no connection, offers none,
  // and the field still takes any ref typed.
  const [tags, setTags] = createSignal<string[] | null>(null);
  const loadTags = () => {
    if (tags() !== null) return;
    setTags([]);
    designClient()
      .listDesignRevisions({ parent: props.design, source: DesignRevisionSource.TAGS })
      .then((r) => setTags(r.revisions.map((t) => t.name.slice(t.name.indexOf("@") + 1)).filter(Boolean)))
      .catch(() => setTags([]));
  };
  return (
    <span class="lb-link-controls">
      <Show when={src.follow || src.newerVersion}>
        {" "}
        <button type="button" data-testid={`sync-${props.short}`} onClick={() => props.act(`Syncing ${props.short}…`, () => designClient().syncDesign({ name: props.design, artifacts: [props.short] }))}>
          Sync
        </button>
      </Show>{" "}
      <input
        class="lb-ref"
        name={`ref-${props.short}`}
        data-testid={`ref-${props.short}`}
        list={`tags-${props.short}`}
        placeholder="another ref"
        aria-label={`Move ${props.short} to a tag, branch or commit`}
        value={ref()}
        onFocus={loadTags}
        onInput={(e) => setRef(e.currentTarget.value)}
      />
      <datalist id={`tags-${props.short}`} data-testid={`tags-${props.short}`}>
        <For each={tags() ?? []}>{(t) => <option value={t} />}</For>
      </datalist>
      <button
        type="button"
        data-testid={`move-${props.short}`}
        disabled={!ref().trim()}
        onClick={() =>
          props.act(`Reading ${props.short} at ${ref().trim()}…`, () =>
            designClient().linkArtifact({ name: props.name, source: create(ArtifactSourceSchema, { mount: src.mount, path: src.path, ref: ref().trim() }), allowMissing: false }),
          )
        }
      >
        Move
      </button>{" "}
      <button type="button" data-testid={`unlink-${props.short}`} onClick={() => props.act(`Unlinking ${props.short}…`, () => designClient().unlinkArtifact({ name: props.name }))}>
        Unlink
      </button>
    </span>
  );
}

function DesignPage(props: { id: string }) {
  const name = `designs/${props.id}`;
  const [design, setDesign] = createSignal<Design | null>(null);
  const [artifacts, setArtifacts] = createSignal<Artifact[]>([]);
  const [status, setStatus] = createSignal("Loading…");
  const [leftOut, setLeftOut] = createSignal("");
  const [features, setFeatures] = createSignal<DesignFeatures | null>(null);
  void designFeatures().then(setFeatures);
  // Until the server answers, the page offers what it always did.
  const keepsFiles = () => features()?.files !== false;
  const load = async () => {
    const c = designClient();
    const d = await c.getDesign({ name });
    const arts: Artifact[] = [];
    let pageToken = "";
    for (let pages = 0; pages < 1000; pages++) {
      const r = await c.listArtifacts({ parent: name, pageToken });
      arts.push(...r.artifacts);
      pageToken = r.nextPageToken;
      if (!pageToken) break;
    }
    setDesign(d);
    setArtifacts(arts);
    setStatus("");
  };
  const reload = () => void load().catch((err) => setStatus(explain(err)));
  reload();
  const act = (what: string, run: () => Promise<unknown>) => {
    setStatus(what);
    void run()
      .then(load)
      .catch((err) => setStatus(explain(err)));
  };
  const mounted = () => design()?.readOnly ?? false;
  return (
    <div class="lb-design" data-testid="design-page">
      <StoreNav here="designs" />
      <Show when={design()}>
        {(d) => (
          <>
            <h2 class="lb-title">{d().title || props.id}</h2>
            <p class="lb-meta">
              {designId(d().name)}
              <Show when={d().series}>
                {" · series "}
                {d().series}
                <Show when={d().seriesLatest}> (latest)</Show>
              </Show>
              {" · updated "}
              {when(d())}
            </p>
            <p>{viewerLink(d())}</p>
            <Show when={!d().readOnly}>
              <DesignInfo design={d()} onSaved={setDesign} />
            </Show>
            <DiffWith design={d()} />
          </>
        )}
      </Show>
      <Show
        when={!mounted()}
        fallback={<p class="lb-note">This design is declared in a mounted folder, so it is read-only here.</p>}
      >
        <table class="lb-artifacts" data-testid="artifacts">
          <thead>
            <tr>
              <th>Artifact</th>
              <th>Type</th>
              <th>Reads first</th>
              <th>Files</th>
              <th>Source</th>
              <th>Updated</th>
              <th />
            </tr>
          </thead>
          <tbody>
            <For each={artifacts()}>
              {(a) => {
                const short = a.name.slice(a.name.lastIndexOf("/") + 1);
                return (
                  <tr data-artifact={short}>
                    <td>{short}</td>
                    <td>{typeWord(a.type)}</td>
                    <td>{a.entry || "-"}</td>
                    <td>{a.files.length}</td>
                    <td class="lb-source">
                      {sourceWords(a)}
                      <Show when={a.source?.accessSource}>{(src) => <span class="lb-access"> · opens for who can read {src()}</span>}</Show>
                      {/* A design that marks a source change waits for a person to sync (agni issue 1726). */}
                      <Show when={a.source?.newerVersion}>
                        {(v) => (
                          <>
                            {" "}
                            <span class="lb-newer">newer at the source: {v().slice(0, 12)}</span>
                          </>
                        )}
                      </Show>
                      {/* An import's mount is gone once it read the repo, so it has nothing to move or
                          unlink through. A person imports it again instead (agni issue 2076). */}
                      <Show when={a.source?.readHash && !a.source.imported ? a.source : undefined}>
                        {(src) => <LinkControls short={short} name={a.name} source={src()} act={act} design={name} />}
                      </Show>
                    </td>
                    <td>{when(a)}</td>
                    <td>
                      <Show when={keepsFiles()}>
                        <FilePicker
                          label="Replace with"
                          testid={`replace-${short}`}
                          onPick={(files) =>
                            act(`Replacing ${short}…`, async () => {
                              setLeftOut("");
                              const rounds = leftOutOf(setStatus);
                              await replaceArtifact(designClient(), uploadsClient(), a.name, files, rounds.onRound);
                              setLeftOut(unreadWords(rounds.unread()));
                            })
                          }
                        />
                      </Show>
                      <button type="button" class="lb-delete" onClick={() => act(`Deleting ${short}…`, () => designClient().deleteArtifact({ name: a.name }))}>
                        Delete
                      </button>
                    </td>
                  </tr>
                );
              }}
            </For>
          </tbody>
        </table>
        <Show when={design() && artifacts().length === 0}>
          <p class="lb-note" data-testid="no-artifacts">
            No artifacts yet. Add one below.
          </p>
        </Show>
        {/* Each artifact is added from its own source, an upload or a link, and records where it came
            from (agni issue 2203). */}
        <section class="lb-add" data-testid="add-artifact">
          <h3>Add artifact</h3>
          <Show when={keepsFiles()} fallback={<p class="lb-note">{noFiles}</p>}>
            <h4>Netlist, schematic and board</h4>
            <p class="lb-note">A design reads one of each. An upload into a slot that holds one replaces it.</p>
            <div class="lb-slots" data-testid="slots">
              <For each={SLOT_KINDS}>
                {(kind) => (
                  <Slot
                    kind={kind}
                    held={slotArtifact(kind, artifacts())}
                    onPick={(files) =>
                      act(`Sending the ${kind}…`, async () => {
                        setLeftOut("");
                        const rounds = leftOutOf(setStatus);
                        await addArtifact(designClient(), uploadsClient(), name, slotId(kind, artifacts()), kind, files, rounds.onRound);
                        setLeftOut(unreadWords(rounds.unread()));
                      })
                    }
                  />
                )}
              </For>
            </div>
            <h4>Supporting files</h4>
            <AddUpload
              taken={() => artifacts().map((a) => a.name.slice(a.name.lastIndexOf("/") + 1))}
              onPick={(kind, id, files) =>
                act("Sending files…", async () => {
                  setLeftOut("");
                  if (kind === "folder") {
                    const r = await importFolder(designClient(), uploadsClient(), name, files, setStatus);
                    setLeftOut(unreadWords(r.unread));
                  } else {
                    await addArtifact(designClient(), uploadsClient(), name, id, kind, files);
                  }
                })
              }
            />
            <LinkArtifact design={name} onLinked={reload} />
          </Show>
        </section>
      </Show>
      <p class="lb-status" data-testid="design-status">
        {status()}
      </p>
      <Show when={leftOut()}>
        <p class="lb-note" data-testid="left-out">
          {leftOut()}
        </p>
      </Show>
      <Show when={design() && !mounted()}>
        <Revisions design={name} version={artifacts()} />
      </Show>
      <Show when={design()}>
        <Reports design={name} />
      </Show>
    </div>
  );
}

// libraryIsland mounts the design list and the new-design form.
export function libraryIsland(el: HTMLElement, eventBus: EventBus | null): SolidIsland {
  return new SolidIsland("library", el, () => <Library />, eventBus);
}

// designIsland mounts one design's page.
export function designIsland(el: HTMLElement, eventBus: EventBus | null, id: string): SolidIsland {
  return new SolidIsland("library-design", el, () => <DesignPage id={id} />, eventBus);
}
