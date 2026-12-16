// The series page (agni issues 2442, 2660). /series/<id> shows one series: its revisions in order as
// @n, each after its predecessor, with Rename, Archive and New revision at its head. A project's page
// lists its series, and links here.

import { createSignal, For, onCleanup, Show } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Design, Series } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { projectClient } from "./api.js";
import { explain, listAll, NextRevision, StoreNav, when } from "./librarypanels.jsx";
import { designId, libraryUrl } from "./libraryupload.js";
import { EntityModal } from "./entity.jsx";
import { designViewUrl, diffUrl, lastSegment, PROJECTS_PREFIX, projectUrl } from "./storepages.js";
import { ShippedTag, ShipPanel } from "./shippanel.jsx";

// byRevision orders a series' designs by their number, oldest first.
export function byRevision(designs: Design[]): Design[] {
  return [...designs].sort((a, b) => a.revision - b.revision);
}

// SeriesPage shows one series: its revisions in a table, newest last, with Rename, Archive and New
// revision at its head (agni issues 2442, 2660). Rename and New revision open modals. A URL ending in
// ?new=revision opens New revision, as a new series' Upload files choice does.
function SeriesPage(props: { id: string }) {
  const name = `series/${props.id}`;
  const [series, setSeries] = createSignal<Series | null>(null);
  const [designs, setDesigns] = createSignal<Design[]>([]);
  const [showArchived, setShowArchived] = createSignal(false);
  const [status, setStatus] = createSignal("Loading…");
  const [renaming, setRenaming] = createSignal(false);
  const [adding, setAdding] = createSignal(new URLSearchParams(window.location.search).get("new") === "revision");
  const load = async () => {
    const s = await projectClient().getSeries({ name });
    setSeries(s);
    setDesigns(byRevision((await listAll(`series = "${name}"`, showArchived())).designs));
    setStatus("");
  };
  const reload = () => void load().catch((err) => setStatus(explain(err)));
  reload();
  const update = (patch: { title?: string; archived?: boolean }, path: string) =>
    projectClient()
      .updateSeries({ series: { name, ...patch }, updateMask: { paths: [path] } })
      .then(load);
  const before = (d: Design) => designs().find((x) => x.name === d.predecessor);
  return (
    <div class="lb-design" data-testid="series-page">
      <StoreNav here="projects" />
      <Show when={series()}>
        {(s) => (
          <>
            <p class="lb-meta">
              <a href={PROJECTS_PREFIX}>Projects</a> / <a href={projectUrl(lastSegment(s().project))}>{lastSegment(s().project)}</a> /
            </p>
            <div class="lb-head">
              <h2 class="lb-title">{s().title || props.id}</h2>
              <span class="lb-entity-actions">
                <button type="button" class="lb-btn" data-action="rename" onClick={() => setRenaming(true)}>
                  Rename
                </button>{" "}
                <button type="button" class="lb-btn" data-testid="series-archive" onClick={() => void update({ archived: !s().archived }, "archived").catch((err) => setStatus(explain(err)))}>
                  {s().archived ? "Unarchive" : "Archive"}
                </button>{" "}
                <Show when={!s().archived}>
                  <button type="button" class="lb-btn lb-view" data-action="new-revision" onClick={() => setAdding(true)}>
                    New revision
                  </button>
                </Show>
              </span>
            </div>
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
            <h2>Revisions</h2>
            <p class="lb-note">A revision does not change once made. Rename and Archive act on the series, and each upload adds a revision.</p>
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
              <table class="lb-artifacts" data-testid="revisions">
                <thead>
                  <tr>
                    <th>Revision</th>
                    <th>Title</th>
                    <th>After</th>
                    <th>Updated</th>
                    <th />
                  </tr>
                </thead>
                <tbody>
                  <For each={designs()}>
                    {(d) => (
                      <tr data-design={d.name} data-revision={d.revision}>
                        <td>
                          <span class="lb-revision">@{d.revision}</span>
                          <Show when={d.archived}>
                            {" "}
                            <span class="lb-archived">archived</span>
                          </Show>
                          <ShippedTag design={d} />
                        </td>
                        <td>
                          <a class="lb-link" href={libraryUrl(designId(d.name))}>
                            <span class="lb-label">{d.title || designId(d.name)}</span>
                          </a>
                        </td>
                        <td class="lb-after">
                          <Show when={d.predecessor} fallback={<span class="lb-meta">none</span>}>
                            <a href={libraryUrl(designId(d.predecessor))}>{designId(d.predecessor)}</a>
                          </Show>
                        </td>
                        <td class="lb-when">{when(d)}</td>
                        <td class="lb-row-actions">
                          <Show when={d.entryUri}>
                            <a class="lb-open" href={designViewUrl(d.name, [])}>
                              Open
                            </a>
                          </Show>
                          <Show when={before(d) && diffUrl(d, before(d)!)}>
                            {(u) => (
                              <>
                                {" · "}
                                <a class="lb-open" data-action="compare" href={u()}>
                                  Compare with previous
                                </a>
                              </>
                            )}
                          </Show>
                          <ShipPanel design={d} />
                        </td>
                      </tr>
                    )}
                  </For>
                </tbody>
              </table>
            </Show>
            <Show when={renaming()}>
              <RenameSeries series={s()} onClose={() => setRenaming(false)} onSave={(title) => update({ title }, "title")} />
            </Show>
            <Show when={adding() && !s().archived}>
              <NewRevisionModal
                series={s()}
                onClose={() => setAdding(false)}
                onDone={() => {
                  setAdding(false);
                  reload();
                }}
              />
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

// RenameSeries changes a series' title. Its id stays.
export function RenameSeries(props: { series: Series; onClose: () => void; onSave: (title: string) => Promise<unknown> }) {
  const [title, setTitle] = createSignal(props.series.title);
  return (
    <EntityModal
      title={`Rename ${props.series.title || lastSegment(props.series.name)}`}
      testid="series-info"
      saveLabel="Rename"
      saveOff={title().trim() ? undefined : "A series needs a title."}
      onClose={props.onClose}
      onSave={async () => {
        await props.onSave(title().trim());
        return undefined;
      }}
    >
      <div class="lb-new">
        <label>
          Title <input name="title" value={title()} onInput={(e) => setTitle(e.currentTarget.value)} />
        </label>
        <p class="lb-note">The series keeps its name, {props.series.name}, and its revisions keep theirs.</p>
      </div>
    </EntityModal>
  );
}

// NewRevisionModal holds the upload of a series' next revision over the page. NextRevision is a form
// of its own, so the modal is a dialog with a Close button rather than an EntityModal. Escape and a
// click on the backdrop close it too.
export function NewRevisionModal(props: { series: Series; onClose: () => void; onDone: (name: string) => void }) {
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
      <div class="lb-dialog lb-entity-form" role="dialog" aria-modal="true" aria-label={`New revision of ${props.series.title}`} data-testid="new-revision">
        <h2 class="lb-title">New revision of {props.series.title || lastSegment(props.series.name)}</h2>
        <p class="lb-note">
          It becomes @{props.series.latestRevision + 1}, after the latest unless you name another. From a laptop, <code>agni designs push ./board --series {lastSegment(props.series.name)}</code> does the same.
        </p>
        <NextRevision series={props.series.name} onDone={props.onDone} />
        <p class="lb-dialog-actions">
          <button type="button" class="lb-btn" data-action="cancel" onClick={() => props.onClose()}>
            Close
          </button>
        </p>
      </div>
    </div>
  );
}

// seriesIsland mounts the series page.
export function seriesIsland(el: HTMLElement, eventBus: EventBus | null, id: string): SolidIsland {
  return new SolidIsland("series", el, () => <SeriesPage id={id} />, eventBus);
}
