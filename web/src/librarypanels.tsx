// The designs page's two views (agni issue 1719). The list shows the designs a server holds, grouped
// by series with each series' latest marked, and a New button whose dialog makes a design (agni issue
// 2186). A
// design's own page lists its artifacts, and replaces or deletes one. Files go up as the CLI's
// `agni designs push` sends them (libraryupload.ts), and the server groups a folder into artifacts.

import { createEffect, createMemo, createSignal, For, onCleanup, Show, type JSX } from "solid-js";
import { Code, ConnectError } from "@connectrpc/connect";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Design, Series } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { create } from "@bufbuild/protobuf";
import { ArtifactSourceSchema, ArtifactType, type Artifact, type ArtifactSource, DesignRevisionSource, type DesignRevision, type Report } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import type { Project } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { uriMount } from "@agni/web-shared/uri.js";
import { designClient, projectClient, uploadsClient } from "./api.js";
import { LIBRARIES, listKept, RULE_SETS, type Kept, type StoreSpace } from "./keptkinds.js";
import { ConfirmRemove, EntityModal } from "./entity.jsx";
import { KeptOrder } from "./keptorder.jsx";
import { designViewUrl, diffUrl, filterDesigns, findingUrl, KEPT_HERE, keptPageOf, resolvedConfig, type ConfigRow, lastSegment, projectUrl, reportState, seriesUrl, wheres } from "./storepages.js";
import { ImportFromGitHub } from "./importform.js";
import { addArtifact, ARTIFACT_KINDS, designId, DESIGNS_PREFIX, extendsWords, groupBySeries, importFolder, kindChoice, leftOutOf, libraryRoute, libraryUrl, nextArtifactId, pickedFolder, pickWords, replaceArtifact, SLOT_KINDS, slotArtifact, slotId, summarize, unreadWords, type ArtifactKind, type DesignsClient, type Picked, type UploadsClient } from "./libraryupload.js";
import { LinkArtifact } from "./linkform.js";
import { designFeatures, FilePicker, type DesignFeatures } from "./designslots.js";
import { OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import { operationWords } from "./preparing.js";
import { createPreparing, PreparingLine, type Preparing } from "./preparingpanel.jsx";
import { ShippedTag, ShipPanel } from "./shippanel.jsx";

// The designs page and the viewer share these (agni issue 2219), and other store pages import them
// from here.
export { designFeatures, FilePicker, forgetFeatures, type DesignFeatures } from "./designslots.js";

// noStore words the answer of a server started without --store or --uploads.
export const noStore = "This server keeps no designs of its own. Start it with --store and --uploads to create and upload designs here.";

// noFiles words a server with --store and no --uploads, which makes designs but keeps no files for
// them (agni issue 2202).
export const noFiles = "This server keeps no files for its designs. Start it with --uploads to upload or link them.";

// noImport words a server that copies no GitHub repos into designs.
export const noImport = "This server imports no designs from GitHub. Start it with --store, --uploads and --connections-key.";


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

// listAll pages through every design the server holds, or those filter keeps. Archived designs come
// only when showArchived asks for them (agni issue 2431).
export async function listAll(filter = "", showArchived = false): Promise<{ designs: Design[]; unreachable: string[] }> {
  const c = designClient();
  const designs: Design[] = [];
  const unreachable: string[] = [];
  let pageToken = "";
  for (let pages = 0; pages < 1000; pages++) {
    const r = await c.listDesigns({ pageToken, filter, showArchived });
    designs.push(...r.designs);
    unreachable.push(...r.unreachable);
    pageToken = r.nextPageToken;
    if (!pageToken) break;
  }
  return { designs, unreachable };
}

// listAllSeries pages through the series filter keeps, archived ones only when showArchived asks.
export async function listAllSeries(filter = "", showArchived = false): Promise<Series[]> {
  const c = projectClient();
  const out: Series[] = [];
  let pageToken = "";
  for (let pages = 0; pages < 1000; pages++) {
    const r = await c.listSeries({ pageToken, filter, showArchived });
    out.push(...r.series);
    pageToken = r.nextPageToken;
    if (!pageToken) break;
  }
  return out;
}

// designNameOf reads what a person typed for a design: its name, its id, or a series' revision,
// "series/{series}@{n}", which the server resolves. Empty stays empty.
export async function designNameOf(typed: string): Promise<string> {
  const t = typed.trim();
  if (t === "") return "";
  if (t.startsWith("series/")) return (await designClient().getDesign({ name: t })).name;
  return t.startsWith("designs/") ? t : `designs/${t}`;
}

// SeriesPicker picks the series a new design is appended to, or none, which gives the design a series
// of its own (agni issue 2442). The box above the list finds a series by its title.
function SeriesPicker(props: { value: string; onChange: (series: string) => void }) {
  const [all, setAll] = createSignal<Series[]>([]);
  const [find, setFind] = createSignal("");
  void listAllSeries()
    .then(setAll)
    .catch(() => setAll([]));
  const shown = () => all().filter((s) => s.title.toLowerCase().includes(find().trim().toLowerCase()) || s.name === props.value);
  return (
    <span class="lb-series-picker" data-testid="series-picker">
      <input type="search" name="find-series" placeholder="Find a series by title" value={find()} onInput={(e) => setFind(e.currentTarget.value)} />
      <select name="series" value={props.value} onChange={(e) => props.onChange(e.currentTarget.value)}>
        <option value="">A series of its own</option>
        <For each={shown()}>{(s) => <option value={s.name}>{`${s.title || lastSegment(s.name)} (${lastSegment(s.name)}, @${s.latestRevision})`}</option>}</For>
      </select>
    </span>
  );
}

// offersFiles says whether this server offers the mounts browser. The library page's shell writes
// data-files="false" on a --role serve replica, which opens no file from its mounts (agni issue
// 2621). A page with no shell, such as a test's, offers it.
export function offersFiles(): boolean {
  return document.getElementById("library")?.dataset.files !== "false";
}

// StoreNav links the store's lists, marking the one shown.
export function StoreNav(props: { here: StoreSpace }) {
  const link = (k: StoreSpace, label: string) => (
    <a class="lb-nav-link" classList={{ "lb-nav-here": props.here === k }} href={`/${k}/`}>
      {label}
    </a>
  );
  return (
    <nav class="lb-nav" data-testid="store-nav">
      {link("designs", "Designs")}
      {link("projects", "Projects")}
      {link("libraries", "Libraries")}
      {link("rulesets", "Rule sets")}
      {link("lexicons", "Lexicons")}
      {link("bomMappings", "BOM mappings")}
      {link("partLists", "Part lists")}
      {link("symbolPacks", "Symbol packs")}
      {link("modules", "Modules")}
    </nav>
  );
}

// noViewer says why a design's View button is off.
export const noViewer = "Nothing to open yet. Add the design's files on its page.";

// DesignList shows designs grouped by series. titles names each series by its title, and links its
// heading to the series' page (agni issue 2442). Each row's title is plain text. Under it a small line
// names the design's id, its revision and when it changed. A View button opens the design in the
// viewer, and a Details button opens its page (agni issue 2568). A design with nothing to open has
// View turned off, with the reason as its tooltip. action, when given, adds a control to each row.
export function DesignList(props: { designs: Design[]; titles?: Map<string, string>; action?: (d: Design) => JSX.Element }) {
  return (
    <For each={groupBySeries(props.designs)}>
      {(g) => (
        <section class="lb-series" data-series={g.series}>
          <h2>
            <Show when={g.series} fallback="No series">
              <a href={seriesUrl(lastSegment(g.series))}>{props.titles?.get(g.series) || lastSegment(g.series)}</a>
            </Show>
          </h2>
          <ul class="lb-list">
            <For each={g.designs}>
              {(d) => (
                <li class="lb-row" data-design={d.name}>
                  <div class="lb-main">
                    <span class="lb-label">{d.title || designId(d.name)}</span>
                    <span class="lb-id">
                      {designId(d.name)}
                      <Show when={d.revision > 0}>
                        {" · "}
                        <span class="lb-rev">@{d.revision}</span>
                      </Show>
                      <Show when={when(d)}>{(w) => ` · ${w()}`}</Show>
                    </span>
                  </div>
                  <Show when={d.archived}>
                    <span class="lb-archived">archived</span>
                  </Show>
                  <Show when={d.readOnly}>
                    <span class="lb-where">{uriMount(d.uri || d.entryUri)}</span>
                  </Show>
                  <Show
                    when={d.entryUri}
                    fallback={
                      <button type="button" class="lb-btn lb-view" disabled title={noViewer}>
                        View
                      </button>
                    }
                  >
                    <a class="lb-btn lb-view" href={designViewUrl(d.name, [])}>
                      View
                    </a>
                  </Show>
                  <a class="lb-btn lb-details" href={libraryUrl(designId(d.name))}>
                    Details
                  </a>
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

// ADD_KINDS are Add files' choices, the whole design folder first, as the common case.
const ADD_KINDS: ArtifactKind[] = ["folder", ...ARTIFACT_KINDS.map((c) => c.kind).filter((k) => k !== "folder")];

// shortName is an artifact's id, the last segment of its name.
const shortName = (name: string) => name.slice(name.lastIndexOf("/") + 1);

// AddUpload adds one artifact from picked files. The person says what the artifact holds, so the
// server checks the files rather than grouping them (agni issue 2205), and a folder can be picked only
// for a kind that is one. "Whole design folder" still sends a folder for the server to sort. A design
// reads one netlist, schematic and board (agni issue 2218), so an upload of one it holds replaces
// that artifact, and one held as a link offers no picker until it is unlinked.
function AddUpload(props: { artifacts: () => Artifact[]; onPick: (kind: ArtifactKind, id: string, files: Picked) => void }) {
  const [kind, setKind] = createSignal<ArtifactKind>(ADD_KINDS[0]);
  const choice = () => kindChoice(kind());
  const held = () => (SLOT_KINDS.includes(kind()) ? slotArtifact(kind(), props.artifacts()) : undefined);
  const id = () => (SLOT_KINDS.includes(kind()) ? slotId(kind(), props.artifacts()) : nextArtifactId(kind(), props.artifacts().map((a) => shortName(a.name))));
  const placed = () => (kind() === "folder" ? "" : held() ? `. It replaces ${id()}.` : `. It is added as ${id()}.`);
  return (
    <div class="lb-add-upload" data-testid="import-files">
      <label>
        Upload as{" "}
        <select data-testid="artifact-kind" value={kind()} onChange={(ev) => setKind(ev.currentTarget.value as ArtifactKind)}>
          <For each={ADD_KINDS}>{(k) => <option value={k}>{kindChoice(k).label}</option>}</For>
        </select>
      </label>
      <Show
        when={!held()?.source?.readHash}
        fallback={<p class="lb-note">{`${id()} is linked from a mount. Unlink it to replace it with an upload.`}</p>}
      >
        <p class="lb-note" data-testid="artifact-kind-hint">
          {`Pick ${choice().hint}${placed()}`}
        </p>
        <FilePicker label="" testid="add-files" folder={choice().folder} onPick={(files) => props.onPick(kind(), id(), files)} />
      </Show>
    </div>
  );
}

// LibraryClient is the part of DesignService the new-design form calls.
export interface LibraryClient extends DesignsClient {
  createDesign(req: { designId: string; design: { title: string; series: string; predecessor?: string } }): Promise<Design>;
  deleteDesign(req: { name: string }): Promise<unknown>;
}

// NewRevision is what a new design is made with. An empty id lets the server assign one, an empty
// series gives the design a series of its own, and an empty predecessor takes the series' latest
// revision (agni issues 2429, 2430). predecessor is a design's name, "designs/{design}".
export interface NewRevision {
  id: string;
  title: string;
  series: string;
  predecessor?: string;
}

// createAndUpload makes a design and sends its files, and returns the design's name with the files
// the server left out as no reader opens them, and the extends its design.yaml names that the upload
// did not hold (agni issue 2607). A design it made and could not fill is deleted before the error is
// passed on, so a failed upload leaves nothing behind.
export async function createAndUpload(c: LibraryClient, uploads: UploadsClient, d: NewRevision, files: Picked, status: (s: string) => void = () => undefined): Promise<{ name: string; unread: string[]; extendsLeftOut: string }> {
  status("Creating the design…");
  const made = await c.createDesign({ designId: d.id, design: { title: d.title, series: d.series, predecessor: d.predecessor ?? "" } });
  try {
    status("Sending files…");
    const r = await importFolder(c, uploads, made.name, files, status);
    return { name: made.name, unread: r.unread, extendsLeftOut: r.extendsLeftOut };
  } catch (err) {
    await c.deleteDesign({ name: made.name }).catch(() => undefined);
    throw err;
  }
}

// NewDesign makes a design, empty or from uploaded files (agni issue 2203). It asks for the files and
// a title alone (agni issue 2568). The server picks the id, and an empty title takes the picked
// folder's name. Series and predecessor wait under More. With no files the design is empty, and its
// page adds the artifacts. files false says the server keeps no files, so the form offers no picker.
// A design it made and could not fill is deleted, so a failure leaves nothing behind.
function NewDesign(props: { files: boolean; onDone: (id: string) => void }) {
  const [title, setTitle] = createSignal("");
  const [series, setSeries] = createSignal("");
  const [picked, setPicked] = createSignal<Picked | null>(null);
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  // leftOut is what the upload left out, said before the page moves on, since the design's page
  // cannot know it (agni issue 2212).
  const [leftOut, setLeftOut] = createSignal("");
  // preparing follows the new design's preparation, and the form waits on it before it opens the
  // design (agni issue 2318).
  const [preparing, setPreparing] = createSignal<Preparing | null>(null);
  const [predecessor, setPredecessor] = createSignal("");
  // made is the new design's id, which the server assigns.
  const [made, setMade] = createSignal("");
  const folder = () => {
    const p = picked();
    return p ? pickedFolder(p) : "";
  };
  const submit = async () => {
    setBusy(true);
    try {
      const d = { id: "", title: title().trim() || folder(), series: series(), predecessor: await designNameOf(predecessor()) };
      const files = picked();
      let unread: string[] = [];
      let extendsLeftOut = "";
      let failed = "";
      if (files) {
        const r = await createAndUpload(designClient(), uploadsClient(), d, files, setStatus);
        unread = r.unread;
        extendsLeftOut = r.extendsLeftOut;
        setMade(designId(r.name));
        setStatus("");
        const p = createPreparing(r.name);
        setPreparing(p);
        const op = await p.afterWrite();
        if (op?.state === OperationState.FAILED) failed = operationWords(op);
      } else setMade(designId((await designClient().createDesign({ designId: d.id, design: { title: d.title, series: d.series, predecessor: d.predecessor } })).name));
      if (unread.length > 0 || extendsLeftOut || failed) {
        setStatus("");
        setLeftOut([unreadWords(unread), extendsWords(extendsLeftOut), failed].filter(Boolean).join(" "));
        return;
      }
      props.onDone(made());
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
      <h2>New design</h2>
      <Show
        when={props.files}
        fallback={
          <p class="lb-note" data-testid="new-no-files">
            {noFiles}
          </p>
        }
      >
        <FilePicker label="Drop a design's folder here, or" testid="new-files" onPick={setPicked} />
        <Show when={picked()} fallback={<p class="lb-note">Or pick nothing, and add the files on the design's page.</p>}>
          {(p) => (
            <p class="lb-note" data-testid="new-picked">
              {pickWords(summarize(p()))}
            </p>
          )}
        </Show>
      </Show>
      <label>
        Title <input name="title" placeholder={folder() || (props.files ? "the folder's name" : "Baseboard rev 1.1.3")} value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
      </label>
      <details class="lb-more" data-testid="new-more">
        <summary>More</summary>
        <label>
          Series <SeriesPicker value={series()} onChange={setSeries} />
        </label>
        <label>
          After <input name="predecessor" placeholder="the series' latest, or series/…@n in any series" value={predecessor()} onInput={(e) => setPredecessor(e.currentTarget.value)} />
        </label>
      </details>
      <Show
        when={leftOut()}
        fallback={
          <button type="submit" class="lb-submit" disabled={busy()}>
            {picked() ? "Create and upload" : "Create"}
          </button>
        }
      >
        <p class="lb-note" data-testid="new-left-out">
          {leftOut()}
        </p>
        <button type="button" class="lb-submit" data-testid="new-open" onClick={() => props.onDone(made())}>
          Open the design
        </button>
      </Show>
      <p class="lb-status" data-testid="new-status">
        {status()}
      </p>
      <Show when={!leftOut() && preparing()}>{(p) => <PreparingLine p={p()} />}</Show>
    </form>
  );
}

// NewDesignDialog is the New button's dialog (agni issues 2186, 2568). It opens on the new-design
// form, and a button below it swaps in the GitHub import. A choice this server can't make is off,
// with the reason as its tooltip (agni issue 2202). Escape, Cancel or a click on the backdrop closes
// it. A failure keeps it open with the form's status line.
export function NewDesignDialog(props: { features: DesignFeatures; onClose: () => void; onDone: (id: string) => void }) {
  const [github, setGithub] = createSignal(false);
  const importOff = () => (props.features.import ? "" : noImport);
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
        <Show when={github()} fallback={<NewDesign files={props.features.files} onDone={props.onDone} />}>
          <ImportFromGitHub onDone={props.onDone} />
        </Show>
        <p class="lb-dialog-actions">
          <Show
            when={github()}
            fallback={
              <button type="button" class="lb-dialog-other" data-source="github" disabled={importOff() !== ""} title={importOff()} onClick={() => setGithub(true)}>
                Import from GitHub instead
              </button>
            }
          >
            <button type="button" data-action="back" onClick={() => setGithub(false)}>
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

// NextRevision uploads a folder as the series' next revision, after its latest unless the person
// names another predecessor, in any series. onDone gets the new revision's name. The series page and
// a design's page both show it (agni issue 2568).
export function NextRevision(props: { series: string; onDone: (name: string) => void }) {
  const [title, setTitle] = createSignal("");
  const [predecessor, setPredecessor] = createSignal("");
  const [picked, setPicked] = createSignal<Picked | null>(null);
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const submit = async () => {
    const files = picked();
    if (!files) return;
    setBusy(true);
    try {
      const pred = await designNameOf(predecessor());
      const r = await createAndUpload(designClient(), uploadsClient(), { id: "", title: title(), series: props.series, predecessor: pred }, files, setStatus);
      setStatus([r.unread.length ? `Left out, as no reader opens them: ${r.unread.join(", ")}.` : "", extendsWords(r.extendsLeftOut)].filter(Boolean).join(" "));
      setPicked(null);
      props.onDone(r.name);
    } catch (err) {
      setStatus(explain(err));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form
      class="lb-new"
      data-testid="next-revision"
      onSubmit={(e) => {
        e.preventDefault();
        void submit();
      }}
    >
      <h2>Upload the next revision</h2>
      <label>
        Title <input name="title" placeholder="r18" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
      </label>
      <label>
        After{" "}
        <input name="predecessor" placeholder="the latest revision, or series/…@n" value={predecessor()} onInput={(e) => setPredecessor(e.currentTarget.value)} />
      </label>
      <FilePicker label="Drop the revision's folder here, or" testid="next-files" onPick={setPicked} />
      <Show when={picked()}>
        {(p) => (
          <p class="lb-note" data-testid="next-picked">
            {pickWords(summarize(p()))}
          </p>
        )}
      </Show>
      <button type="submit" class="lb-submit" disabled={busy() || !picked()}>
        Upload
      </button>
      <p class="lb-status" data-testid="next-status">
        {status()}
      </p>
    </form>
  );
}

// NewRevisionModal holds the upload of a series' next revision over a page: the series' page and a
// design's page in it (agni issue 2660). next, when known, is the number the revision becomes.
// NextRevision is a form of its own, so the modal is a dialog with a Close button rather than an
// EntityModal. Escape and a click on the backdrop close it too.
export function NewRevisionModal(props: { series: string; label: string; next?: number; onClose: () => void; onDone: (name: string) => void }) {
  const onKey = (e: KeyboardEvent) => {
    if (e.key === "Escape") props.onClose();
  };
  document.addEventListener("keydown", onKey);
  onCleanup(() => document.removeEventListener("keydown", onKey));
  return (
    <div
      class="lb-backdrop"
      data-testid="new-revision-backdrop"
      onClick={(e) => {
        if (e.target === e.currentTarget) props.onClose();
      }}
    >
      <div class="lb-dialog lb-entity-form" role="dialog" aria-modal="true" aria-label={`New revision of ${props.label}`} data-testid="new-revision">
        <h2 class="lb-title">New revision of {props.label}</h2>
        <p class="lb-note">
          {props.next ? `It becomes @${props.next}, after` : "It becomes the series' next revision, after"} the latest unless you name another. From a laptop, <code>agni designs push ./board --series {lastSegment(props.series)}</code> does the same.
        </p>
        <NextRevision series={props.series} onDone={props.onDone} />
        <p class="lb-dialog-actions">
          <button type="button" class="lb-btn" data-action="cancel" onClick={() => props.onClose()}>
            Close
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
  const [showArchived, setShowArchived] = createSignal(false);
  const [titles, setTitles] = createSignal(new Map<string, string>());
  // The page asks what the server keeps as it loads, so a server with no store says so before anyone
  // fills the form (agni issue 2202).
  const load = () =>
    void Promise.all([listAll("", showArchived()), designFeatures()])
      .then(([r, f]) => {
        setDesigns(r.designs);
        setUnreachable(r.unreachable);
        setFeatures(f);
        setStatus(!f.store ? noStore : r.designs.length ? "" : "No designs yet. Press New to add one.");
      })
      .catch((err) => setStatus(explain(err)));
  load();
  // Each series' heading shows its title, archived series' too (agni issue 2442).
  void listAllSeries("", true)
    .then((all) => setTitles(new Map(all.map((s) => [s.name, s.title]))))
    .catch(() => setTitles(new Map()));
  const shown = createMemo(() => filterDesigns(designs(), { text: text(), where: where() === ALL_WHERES ? undefined : where() }));
  return (
    <div class="lb-library">
      <StoreNav here="designs" />
      <p class="lb-tagline">
        The designs this server keeps.
        <Show when={offersFiles()}>
          {" "}
          <a href="/mounts/">Browse the mounted folders</a> to add the boards in one as designs, or open a file that is not a design.
        </Show>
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
      <label class="lb-note">
        <input
          type="checkbox"
          data-testid="show-archived"
          checked={showArchived()}
          onChange={(e) => {
            setShowArchived(e.currentTarget.checked);
            load();
          }}
        />{" "}
        Show archived designs
      </label>
      <DesignList designs={shown()} titles={titles()} />
      <Show when={unreachable().length > 0}>
        <p class="lb-note">Left out, as two mounted folders declare each: {unreachable().join(", ")}</p>
      </Show>
      <Show when={adding() && features()}>
        {(f) => <NewDesignDialog features={f()} onClose={() => setAdding(false)} onDone={(id) => window.location.assign(libraryUrl(id))} />}
      </Show>
    </div>
  );
}

// successorsOf lists the designs that name design as their predecessor or a related design, archived
// ones too: the server's rule for refusing a plain delete (agni issue 2431).
export async function successorsOf(design: string): Promise<string[]> {
  const { designs } = await listAll("", true);
  return designs.filter((d) => d.predecessor === design || d.related.some((r) => r.design === design)).map((d) => d.name);
}

// DesignLife archives, unarchives and deletes a stored design (agni issues 2431, 2442). A delete the
// server refuses, since other designs name this one as their predecessor or a related design, shows
// the server's message, lists those designs, which the page looks up itself, and offers to archive
// instead, or to force the delete after a confirm, which unlinks them.
function DesignLife(props: { design: Design; onChanged: (d: Design) => void; onDeleted: () => void }) {
  const [successors, setSuccessors] = createSignal<string[]>([]);
  const [status, setStatus] = createSignal("");
  const archive = async (on: boolean) => {
    setStatus(on ? "Archiving…" : "Unarchiving…");
    try {
      props.onChanged(await designClient().updateDesign({ design: { name: props.design.name, archived: on }, updateMask: { paths: ["archived"] } }));
      setSuccessors([]);
      setStatus("");
    } catch (err) {
      setStatus(explain(err));
    }
  };
  const remove = async (force: boolean) => {
    if (force && !window.confirm(`Delete ${props.design.name} anyway? ${successors().length} designs that name it lose the link, and each records that it was deleted.`)) return;
    setStatus("Deleting…");
    try {
      await designClient().deleteDesign({ name: props.design.name, force });
      props.onDeleted();
    } catch (err) {
      setStatus(explain(err));
      setSuccessors(ConnectError.from(err).code === Code.FailedPrecondition ? await successorsOf(props.design.name).catch(() => []) : []);
    }
  };
  return (
    <div class="lb-life" data-testid="design-life">
      <button type="button" data-testid="archive" onClick={() => void archive(!props.design.archived)}>
        {props.design.archived ? "Unarchive" : "Archive"}
      </button>{" "}
      <button type="button" class="lb-delete" data-testid="delete" onClick={() => void remove(false)}>
        Delete
      </button>
      <Show when={successors().length > 0}>
        <div class="lb-refused" data-testid="delete-refused">
          <p class="lb-note">These designs name it as their predecessor or a related design, so it was not deleted:</p>
          <ul>
            <For each={successors()}>
              {(n) => (
                <li data-design={n}>
                  <a href={libraryUrl(designId(n))}>{designId(n)}</a>
                </li>
              )}
            </For>
          </ul>
          <Show when={!props.design.archived}>
            <button type="button" data-testid="archive-instead" onClick={() => void archive(true)}>
              Archive instead
            </button>{" "}
          </Show>
          <button type="button" class="lb-delete" data-testid="force-delete" onClick={() => void remove(true)}>
            Force delete
          </button>
        </div>
      </Show>
      <span class="lb-note" data-testid="life-status">
        {status()}
      </span>
    </div>
  );
}

// DesignModal edits a design's title and the libraries it reads under, after its project's defaults,
// in one save (agni issue 2660). A file is replaced on its own row.
function DesignModal(props: { design: Design; onClose: () => void; onSaved: (d: Design) => void }) {
  const [title, setTitle] = createSignal(props.design.title);
  const [libs, setLibs] = createSignal<string[]>(props.design.libraries);
  const [libraries, setLibraries] = createSignal<Kept[]>([]);
  void listKept(LIBRARIES)
    .then(setLibraries)
    .catch(() => setLibraries([]));
  return (
    <EntityModal
      title={`Edit ${props.design.title || designId(props.design.name)}`}
      testid="design-info"
      saveLabel="Save"
      onClose={props.onClose}
      onSave={async () => {
        const d = await designClient().updateDesign({ design: { name: props.design.name, title: title().trim(), libraries: libs() }, updateMask: { paths: ["title", "libraries"] } });
        props.onSaved(d);
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Title <input name="title" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        </label>
        <h3>Libraries it reads under, after its project's defaults</h3>
        <KeptOrder names={libs()} kept={libraries()} testid="design-libraries" attr="data-library" add="Add a library" addTestid="add-design-library" empty="None of its own." onChange={setLibs} />
        <p class="lb-note">Files are replaced on their own rows.</p>
      </div>
    </EntityModal>
  );
}

// ReadsUnder says which libraries a design reads under: its project's defaults first, through its
// series, then its own (agni issue 2660). Then it lists what the design reads and is checked under by
// kind, each from the design or its project (agni issue 2678).
function ReadsUnder(props: { design: Design }) {
  const [project, setProject] = createSignal("");
  const [rows, setRows] = createSignal<ConfigRow[]>(resolvedConfig(props.design));
  if (props.design.series) {
    void projectClient()
      .getSeries({ name: props.design.series })
      .then(async (s) => {
        setProject(s.project);
        if (!s.project) return;
        // The design's own fields still show when its project cannot be read.
        try {
          setRows(resolvedConfig(props.design, await projectClient().getProject({ name: s.project })));
        } catch {
          // The rows keep the design's own.
        }
      })
      .catch(() => setProject(""));
  }
  return (
    <section data-testid="reads-under">
      <h2>Reads under</h2>
      <Show
        when={rows().length}
        fallback={
          <p class="lb-note" data-testid="reads-under-config">
            No lexicon, BOM mapping, part list, symbol pack, rule set or module named by kind. agni designs config sets them.
          </p>
        }
      >
        <table class="lb-artifacts" data-testid="reads-under-config">
          <tbody>
            <For each={rows()}>
              {(r) => (
                <tr data-kind={r.kind}>
                  <td>{r.kind}</td>
                  <td>
                    <a href={keptPageOf(r.ref)}>{r.ref}</a>
                  </td>
                  <td class="lb-meta">{r.from === "design" ? "its own" : "from its project"}</td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </Show>
      <Show when={project()}>
        {(p) => (
          <p class="lb-note">
            First, the default libraries of <a href={projectUrl(lastSegment(p()))}>{lastSegment(p())}</a>.
          </p>
        )}
      </Show>
      <Show when={props.design.libraries.length} fallback={<p class="lb-note" data-testid="reads-under-own">No libraries of its own.</p>}>
        <ol class="lb-packs" data-testid="reads-under-own">
          <For each={props.design.libraries}>
            {(l) => (
              <li data-library={l}>
                <a href={keptPageOf(l)}>{l}</a>
              </li>
            )}
          </For>
        </ol>
      </Show>
    </section>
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

// listProjects pages through the projects the server keeps, for the Validate form.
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


// ReportView shows one kept report: what it ran against, whether that changed since, and its findings
// grouped by rule, each rule folded open on its subjects.
function ReportView(props: { report: Report; onDelete: () => void }) {
  const findings = () => props.report.results?.findings ?? [];
  const groups = createMemo(() => findingsByRule(findings()));
  const design = () => props.report.name.replace(/\/reports\/.*$/, "");
  // read is what the run read under: the design's libraries, then the rule sets it applied.
  const read = () => [...props.report.libraries, ...props.report.ruleSets];
  return (
    <div class="lb-report" data-testid="report" data-report={props.report.name} data-total={props.report.findingCount}>
      <p class="lb-meta">
        {read().length ? "Read under " : "No library or rule set"}
        <For each={read()}>
          {(k, i) => (
            <>
              {i() > 0 ? ", " : ""}
              <a href={keptPageOf(k)}>{k}</a>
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
        <a class="lb-open" data-testid="report-view" href={designViewUrl(design(), props.report.ruleSets)}>
          Open in the viewer under {props.report.ruleSets.length ? "these rule sets" : "no rule set"}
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
                    const href = findingUrl(design(), props.report.ruleSets, f);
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

// Validate picks rule sets, and a project whose default rule sets apply first, and keeps a new report.
// The design reads under its own libraries either way.
function Validate(props: { design: string; onMade: (r: Report) => void }) {
  const [packs, setPacks] = createSignal<Kept[]>([]);
  const [projects, setProjects] = createSignal<Project[]>([]);
  const [chosen, setChosen] = createSignal<string[]>([]);
  const [project, setProject] = createSignal("");
  const [status, setStatus] = createSignal("");
  const [busy, setBusy] = createSignal(false);
  const load = () => {
    void listKept(RULE_SETS).then(setPacks).catch((err) => setStatus(explain(err)));
    void listProjects()
      .then((ps) => setProjects(ps.filter((p) => p.defaultRuleSets.length > 0)))
      .catch(() => setProjects([]));
  };
  const toggle = (name: string, on: boolean) => setChosen(on ? [...chosen(), name] : chosen().filter((n) => n !== name));
  const run = async () => {
    setBusy(true);
    setStatus("Running the check…");
    try {
      const r = await designClient().createReport({ parent: props.design, project: project(), report: { ruleSets: chosen() } });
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
      <Show when={packs().length > 0} fallback={<p class="lb-note">No rule sets on this server yet. <a href="/rulesets/">Add one</a>.</p>}>
        <fieldset>
          <legend>Rule sets, in the order they layer</legend>
          <For each={packs()}>
            {(k) => (
              <label>
                <input type="checkbox" name="ruleset" value={k.name} checked={chosen().includes(k.name)} onChange={(e) => toggle(k.name, e.currentTarget.checked)} /> {k.title || lastSegment(k.name)}{" "}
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
                {p.defaultRuleSets.length ? ` (applies ${p.defaultRuleSets.join(", ")} first)` : ""}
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

// RevisionPicker picks among the revisions of a design's series, newest first, archived ones marked
// (agni issue 2568). onPick gets the chosen revision's id, and the page swaps to it in place.
function RevisionPicker(props: { design: Design; onPick: (id: string) => void }) {
  const [revs, setRevs] = createSignal<Design[]>([props.design]);
  void listAll(`series = "${props.design.series}"`, true)
    .then((r) => {
      const all = r.designs.some((d) => d.name === props.design.name) ? r.designs : [...r.designs, props.design];
      setRevs([...all].sort((a, b) => b.revision - a.revision));
    })
    .catch(() => undefined);
  return (
    <label class="lb-pick-revision">
      Revision{" "}
      <select data-testid="revision-picker" onChange={(e) => props.onPick(e.currentTarget.value)}>
        <For each={revs()}>
          {(d) => (
            <option value={designId(d.name)} selected={d.name === props.design.name}>
              {`@${d.revision} ${d.title || designId(d.name)}${d.archived ? " (archived)" : ""}`}
            </option>
          )}
        </For>
      </select>
    </label>
  );
}

// DesignPage shows one design: its revision picker and viewer button, its artifacts and the control
// that adds files, a diff with another design, and its reports. A design declared in a mounted folder
// has no artifacts and is read-only. onPick swaps the page to another revision of the series.
function DesignPage(props: { id: string; onPick: (id: string) => void }) {
  const name = `designs/${props.id}`;
  const [design, setDesign] = createSignal<Design | null>(null);
  const [artifacts, setArtifacts] = createSignal<Artifact[]>([]);
  const [status, setStatus] = createSignal("Loading…");
  const [leftOut, setLeftOut] = createSignal("");
  const [editing, setEditing] = createSignal(false);
  const [adding, setAdding] = createSignal(false);
  const [removing, setRemoving] = createSignal<Artifact | null>(null);
  // preparing follows the design's preparation: an upload's, which the upload waits on, or one still
  // running when the page opened, as after a refresh mid-upload (agni issue 2318).
  const preparing = createPreparing(name);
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
  // prepared waits on an upload's preparation, with the status line cleared so the preparing line
  // says how it stands.
  const prepared = async () => {
    setStatus("");
    await preparing.afterWrite();
  };
  const mounted = () => design()?.readOnly ?? false;
  return (
    <div class="lb-design" data-testid="design-page">
      <StoreNav here="designs" />
      <Show when={design()}>
        {(d) => (
          <>
            <h2 class="lb-title">{d().title || props.id}</h2>
            {/* The page leads with the viewer, the one thing most visits come for. A design in a
                series picks its revision here, so no revision needs a page of its own (agni issue
                2568). */}
            <div class="lb-head">
              <Show when={d().series}>
                <RevisionPicker design={d()} onPick={props.onPick} />
              </Show>
              <Show when={d().entryUri} fallback={<span class="lb-note">Nothing to open yet. Add the design's files below.</span>}>
                <a class="lb-open-main" data-testid="open-viewer" href={designViewUrl(d().name, [])}>
                  Open in viewer
                </a>
              </Show>
              <span class="lb-entity-actions">
                <Show when={!d().readOnly}>
                  <button type="button" class="lb-btn" data-action="edit-design" onClick={() => setEditing(true)}>
                    Edit design
                  </button>
                </Show>{" "}
                <Show when={d().series && !d().readOnly && keepsFiles()}>
                  <button type="button" class="lb-btn lb-view" data-action="new-revision" onClick={() => setAdding(true)}>
                    New revision
                  </button>
                </Show>
              </span>
            </div>
            <Show when={adding()}>
              <NewRevisionModal
                series={d().series}
                label={lastSegment(d().series)}
                onClose={() => setAdding(false)}
                onDone={(n) => {
                  setAdding(false);
                  props.onPick(designId(n));
                }}
              />
            </Show>
            <Show when={editing()}>
              <DesignModal design={d()} onClose={() => setEditing(false)} onSaved={setDesign} />
            </Show>
            <p class="lb-meta">
              {designId(d().name)}
              <Show when={d().series}>
                {" · "}
                <a href={seriesUrl(lastSegment(d().series))}>
                  {d().series}@{d().revision}
                </a>
              </Show>
              <Show when={d().predecessor}>
                {" · after "}
                <a href={libraryUrl(designId(d().predecessor))}>{designId(d().predecessor)}</a>
              </Show>
              <Show when={d().removedPredecessor}>
                {(r) => <span class="lb-after">{` · after ${designId(r().design)}${r().title ? ` (${r().title})` : ""}, since deleted`}</span>}
              </Show>
              <Show when={d().archived}>
                {" · "}
                <span class="lb-archived">archived</span>
              </Show>
              <ShippedTag design={d()} />
              {" · updated "}
              {when(d())}
            </p>
            <ReadsUnder design={d()} />
            <Show when={!d().readOnly}>
              <DesignLife design={d()} onChanged={setDesign} onDeleted={() => window.location.assign(DESIGNS_PREFIX)} />
            </Show>
            <DiffWith design={d()} />
            <ShipPanel design={d()} />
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
                    <td class="lb-row-actions">
                      {/* A linked artifact is replaced at its source, so it offers no upload. */}
                      <Show when={keepsFiles() && !a.source?.readHash}>
                        <details class="lb-replace">
                          <summary>Replace…</summary>
                          <FilePicker
                            label=""
                            testid={`replace-${short}`}
                            folder={ARTIFACT_KINDS.find((c) => c.type === a.type)?.folder ?? true}
                            onPick={(files) =>
                              act(`Replacing ${short}…`, async () => {
                                setLeftOut("");
                                const rounds = leftOutOf(setStatus);
                                await replaceArtifact(designClient(), uploadsClient(), a.name, files, rounds.onRound);
                                setLeftOut(unreadWords(rounds.unread()));
                                await prepared();
                              })
                            }
                          />
                        </details>
                      </Show>
                      <button type="button" class="lb-delete" data-action="remove" onClick={() => setRemoving(a)}>
                        Remove
                      </button>
                    </td>
                  </tr>
                );
              }}
            </For>
          </tbody>
        </table>
        <Show when={removing()}>
          {(a) => (
            <ConfirmRemove
              what={a().name.slice(a().name.lastIndexOf("/") + 1)}
              note="The design reads without it from its next read. A revision keeps the files it was made with."
              onClose={() => setRemoving(null)}
              onRemove={async () => {
                await designClient().deleteArtifact({ name: a().name });
                await load();
              }}
            />
          )}
        </Show>
        <Show when={design() && artifacts().length === 0}>
          <p class="lb-note" data-testid="no-artifacts">
            No artifacts yet. Add one below.
          </p>
        </Show>
        {/* Each artifact is added from its own source, an upload or a link, and records where it came
            from (agni issue 2203). One closed control holds both, so the page leads with the viewer
            (agni issue 2568). An empty design has nothing else to do, so it starts open. */}
        <details class="lb-add" data-testid="add-artifact" open={design() !== null && artifacts().length === 0}>
          <summary>Add files…</summary>
          <Show when={keepsFiles()} fallback={<p class="lb-note">{noFiles}</p>}>
            <AddUpload
              artifacts={artifacts}
              onPick={(kind, id, files) =>
                act("Sending files…", async () => {
                  setLeftOut("");
                  if (kind === "folder") {
                    const r = await importFolder(designClient(), uploadsClient(), name, files, setStatus);
                    setLeftOut([unreadWords(r.unread), extendsWords(r.extendsLeftOut)].filter(Boolean).join(" "));
                  } else {
                    const rounds = leftOutOf(setStatus);
                    await addArtifact(designClient(), uploadsClient(), name, id, kind, files, rounds.onRound);
                    setLeftOut(unreadWords(rounds.unread()));
                  }
                  await prepared();
                })
              }
            />
            <LinkArtifact design={name} onLinked={reload} />
          </Show>
        </details>
      </Show>
      <p class="lb-status" data-testid="design-status">
        {status()}
      </p>
      <PreparingLine p={preparing} />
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

// DesignPages shows one design's page, and swaps it in place for another revision the picker
// chooses. The address follows, so a revision's own address opens the page on it, and Back returns
// to the revision before (agni issue 2568).
function DesignPages(props: { id: string }) {
  const [id, setId] = createSignal(props.id);
  const pick = (next: string) => {
    if (!next || next === id()) return;
    window.history.pushState(null, "", libraryUrl(next));
    setId(next);
  };
  const onPop = () => {
    const r = libraryRoute(window.location.pathname);
    if (r.kind === "design") setId(r.id);
  };
  window.addEventListener("popstate", onPop);
  onCleanup(() => window.removeEventListener("popstate", onPop));
  return (
    <Show when={id()} keyed>
      {(i) => <DesignPage id={i} onPick={pick} />}
    </Show>
  );
}

// designIsland mounts one design's page.
export function designIsland(el: HTMLElement, eventBus: EventBus | null, id: string): SolidIsland {
  return new SolidIsland("library-design", el, () => <DesignPages id={id} />, eventBus);
}
