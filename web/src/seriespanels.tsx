// The series page (agni issue 2442). /series/<id> shows one series: its revisions in order as @n,
// each after its predecessor, an upload of the next revision, and the series' title and archived
// state. A project's page lists its series, and links here.

import { createSignal, For, Show } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Design, Series } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { designClient, projectClient, uploadsClient } from "./api.js";
import { createAndUpload, explain, FilePicker, listAll, StoreNav, when } from "./librarypanels.jsx";
import { designId, libraryUrl, pickWords, summarize, type Picked } from "./libraryupload.js";
import { lastSegment, projectUrl } from "./storepages.js";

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

// byRevision orders a series' designs by their number, oldest first.
export function byRevision(designs: Design[]): Design[] {
  return [...designs].sort((a, b) => a.revision - b.revision);
}

// designNameOf reads what a person typed for a design: its name, its id, or a series' revision,
// "series/{series}@{n}", which the server resolves. Empty stays empty.
export async function designNameOf(typed: string): Promise<string> {
  const t = typed.trim();
  if (t === "") return "";
  if (t.startsWith("series/")) return (await designClient().getDesign({ name: t })).name;
  return t.startsWith("designs/") ? t : `designs/${t}`;
}

// NextRevision uploads a folder as the series' next revision, after its latest unless the person
// names another predecessor, in any series.
function NextRevision(props: { series: string; onDone: () => void }) {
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
      setStatus(r.unread.length ? `Left out, as no reader opens them: ${r.unread.join(", ")}` : "");
      setPicked(null);
      props.onDone();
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

// SeriesPage shows one series: its revisions, newest last, and the controls to add, rename and
// archive.
function SeriesPage(props: { id: string }) {
  const name = `series/${props.id}`;
  const [series, setSeries] = createSignal<Series | null>(null);
  const [designs, setDesigns] = createSignal<Design[]>([]);
  const [showArchived, setShowArchived] = createSignal(false);
  const [title, setTitle] = createSignal("");
  const [status, setStatus] = createSignal("Loading…");
  const load = async () => {
    const s = await projectClient().getSeries({ name });
    setSeries(s);
    setTitle(s.title);
    setDesigns(byRevision((await listAll(`series = "${name}"`, showArchived())).designs));
    setStatus("");
  };
  const reload = () => void load().catch((err) => setStatus(explain(err)));
  reload();
  const update = (patch: { title?: string; archived?: boolean }, path: string) => {
    setStatus("Saving…");
    void projectClient()
      .updateSeries({ series: { name, ...patch }, updateMask: { paths: [path] } })
      .then(load)
      .catch((err) => setStatus(explain(err)));
  };
  return (
    <div class="lb-design" data-testid="series-page">
      <StoreNav here="projects" />
      <Show when={series()}>
        {(s) => (
          <>
            <h2 class="lb-title">{s().title || props.id}</h2>
            <p class="lb-meta">
              {name}
              {" · in "}
              <a href={projectUrl(lastSegment(s().project))}>{s().project}</a>
              {` · latest @${s().latestRevision}`}
              <Show when={s().archived}>
                {" · "}
                <span class="lb-archived">archived</span>
              </Show>
            </p>
            <form
              class="lb-info"
              data-testid="series-info"
              onSubmit={(e) => {
                e.preventDefault();
                update({ title: title() }, "title");
              }}
            >
              <label>
                Title <input name="title" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
              </label>
              <button type="submit">Rename</button>{" "}
              <button type="button" data-testid="series-archive" onClick={() => update({ archived: !s().archived }, "archived")}>
                {s().archived ? "Unarchive" : "Archive"}
              </button>
            </form>
            <h2>Revisions</h2>
            <label class="lb-note">
              <input
                type="checkbox"
                data-testid="show-archived"
                checked={showArchived()}
                onChange={(e) => {
                  setShowArchived(e.currentTarget.checked);
                  reload();
                }}
              />{" "}
              Show archived revisions
            </label>
            <Show when={designs().length > 0} fallback={<p class="lb-note">No revisions yet.</p>}>
              <ol class="lb-list" data-testid="revisions">
                <For each={designs()}>
                  {(d) => (
                    <li class="lb-row" data-design={d.name} data-revision={d.revision}>
                      <span class="lb-revision">@{d.revision}</span>{" "}
                      <a class="lb-link" href={libraryUrl(designId(d.name))}>
                        <span class="lb-label">{d.title || designId(d.name)}</span>
                      </a>
                      <Show when={d.predecessor}>
                        <span class="lb-after">
                          {" after "}
                          <a href={libraryUrl(designId(d.predecessor))}>{designId(d.predecessor)}</a>
                        </span>
                      </Show>
                      <Show when={d.archived}>
                        {" "}
                        <span class="lb-archived">archived</span>
                      </Show>
                      <span class="lb-when">{when(d)}</span>
                    </li>
                  )}
                </For>
              </ol>
            </Show>
            <Show when={!s().archived}>
              <NextRevision series={name} onDone={reload} />
            </Show>
          </>
        )}
      </Show>
      <p class="lb-status" data-testid="series-status">
        {status()}
      </p>
    </div>
  );
}

// seriesIsland mounts the series page.
export function seriesIsland(el: HTMLElement, eventBus: EventBus | null, id: string): SolidIsland {
  return new SolidIsland("series", el, () => <SeriesPage id={id} />, eventBus);
}
