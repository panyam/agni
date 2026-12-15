// The compare picker's list of stored designs (agni issue 1774). The file tree beside it offers the
// mounted files, and a stored design or a revision of it lives in the uploads mount under a folder
// per revision, which no one browses for. So this lists the server's designs by series, and each
// one's revisions on request, and a pick resolves the design's entry to the same mount and path the
// tree would give.
//
// A page reading a stored design by name lists its related designs first (agni issue 2436): its
// predecessor, then the designs it links as related, then the rest of its series, then the
// predecessor's series when that is another one. Archived revisions come only when the reader asks.

import { createSignal, For, Show } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import { uriMount, uriPath } from "@agni/web-shared/uri.js";
import { RelatedKind, type Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import type { DesignRevision } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { designClient, projectClient } from "./api.js";
import type { CompareTarget } from "./comparepicker.js";

// entryTarget is the mount and path a design's entry names, or null for a design no reader opens yet.
export function entryTarget(d: Design): CompareTarget | null {
  return d.entryUri ? { mount: uriMount(d.entryUri), path: uriPath(d.entryUri), design: d.name } : null;
}

// resolveTarget finds the entry of a target that names a stored design alone, as a diff link from a
// design's page does (agni issue 2566). A target with a mount and path is already resolved. It answers
// null for a design no reader opens yet.
export async function resolveTarget(t: CompareTarget, getDesign: (name: string) => Promise<Design> = (name) => designClient().getDesign({ name })): Promise<CompareTarget | null> {
  if (t.mount || !t.design) return t;
  return entryTarget(await getDesign(t.design));
}

// revisionLabel names a revision by its refs, else its id, and marks the current one.
export function revisionLabel(r: DesignRevision): string {
  return (r.refs.length ? r.refs.join(", ") : r.revisionId) + (r.current ? " (current)" : "");
}

// relatedOrder lists the designs related to current: its predecessor, then the designs it links as
// related in the order it lists them, then the rest of its series newest first, then the rest of the
// predecessor's series newest first. current is left out, and no design comes twice.
export function relatedOrder(current: Design, predecessor: Design | null, linked: Design[], series: Design[], predecessorSeries: Design[]): Design[] {
  const out: Design[] = [];
  const seen = new Set([current.name]);
  const add = (d: Design) => {
    if (seen.has(d.name)) return;
    seen.add(d.name);
    out.push(d);
  };
  if (predecessor) add(predecessor);
  linked.forEach(add);
  const newest = (ds: Design[]) => [...ds].sort((a, b) => b.revision - a.revision);
  newest(series).forEach(add);
  newest(predecessorSeries).forEach(add);
  return out;
}

// Related is a design related to the open one, with the title of its series. how says why it is
// listed when that is more than sharing a series: "predecessor", "incorporated" or "variant of".
export interface Related {
  design: Design;
  seriesTitle: string;
  how: string;
}

// relatedHow names a related link's kind as the picker shows it. The open design incorporates the
// other, so the other is "incorporated".
export function relatedHow(kind: RelatedKind): string {
  return kind === RelatedKind.INCORPORATES ? "incorporated" : kind === RelatedKind.VARIANT_OF ? "variant of" : "related";
}

// listSeries pages through one series' designs, archived ones only when showArchived asks.
async function listSeries(series: string, showArchived: boolean): Promise<Design[]> {
  const out: Design[] = [];
  let pageToken = "";
  for (let pages = 0; pages < 100; pages++) {
    const r = await designClient().listDesigns({ filter: `series = "${series}"`, showArchived, pageToken });
    out.push(...r.designs);
    pageToken = r.nextPageToken;
    if (!pageToken) break;
  }
  return out;
}

// loadRelated reads the designs related to the stored design current, in relatedOrder. A design in
// no series has none.
export async function loadRelated(current: string, showArchived: boolean): Promise<Related[]> {
  const c = designClient();
  const d = await c.getDesign({ name: current });
  if (!d.series) return [];
  const pred = d.predecessor ? await c.getDesign({ name: d.predecessor }).catch(() => null) : null;
  // A linked design that is gone or archived is left out, unless the reader asked for archived ones.
  const linked = (await Promise.all(d.related.map((r) => c.getDesign({ name: r.design }).catch(() => null)))).filter(
    (x): x is Design => x !== null && (showArchived || !x.archived),
  );
  const how = new Map<string, string>(d.related.map((r) => [r.design, relatedHow(r.kind)]));
  if (pred) how.set(pred.name, "predecessor");
  const other = pred?.series && pred.series !== d.series ? pred.series : "";
  const [mine, theirs] = await Promise.all([listSeries(d.series, showArchived), other ? listSeries(other, showArchived) : Promise.resolve([])]);
  const titles = new Map<string, string>();
  for (const s of new Set([d.series, other, ...linked.map((x) => x.series)].filter((s) => s !== ""))) {
    titles.set(s, await projectClient().getSeries({ name: s }).then((x) => x.title, () => ""));
  }
  return relatedOrder(d, pred, linked, mine, theirs)
    .filter((r) => r.entryUri && !r.readOnly)
    .map((r) => ({ design: r, seriesTitle: titles.get(r.series) || r.series.replace(/^series\//, ""), how: how.get(r.name) ?? "" }));
}

// RelatedList shows the designs related to the open one, each picking its entry.
function RelatedList(props: { current: string; onPick: (t: CompareTarget) => void }) {
  const [related, setRelated] = createSignal<Related[]>([]);
  const [showArchived, setShowArchived] = createSignal(false);
  const load = () =>
    void loadRelated(props.current, showArchived())
      .then(setRelated)
      .catch(() => setRelated([]));
  load();
  return (
    <div class="compare-related" data-testid="compare-related" hidden={related().length === 0 && !showArchived()}>
      <div class="compare-designs-head">This board's revisions</div>
      <ul>
        <For each={related()}>
          {(r) => (
            <li data-design={r.design.name} data-revision={r.design.revision}>
              <button type="button" class="node file" onClick={() => entryTarget(r.design) && props.onPick(entryTarget(r.design) as CompareTarget)}>
                {r.seriesTitle} @{r.design.revision}
                <Show when={r.how}>
                  <span class="note"> · {r.how}</span>
                </Show>
                <Show when={r.design.archived}>
                  <span class="note compare-archived"> · archived</span>
                </Show>
              </button>
            </li>
          )}
        </For>
      </ul>
      <label class="note">
        <input
          type="checkbox"
          data-testid="compare-show-archived"
          checked={showArchived()}
          onChange={(e) => {
            setShowArchived(e.currentTarget.checked);
            load();
          }}
        />{" "}
        Show archived revisions
      </label>
    </div>
  );
}

// listStored pages through the server's stored designs that a reader opens, by series then id. A
// server without --store answers with none. The viewer's Open menu lists them too (agni issue 2569).
export async function listStored(): Promise<Design[]> {
  const c = designClient();
  const out: Design[] = [];
  let pageToken = "";
  for (let pages = 0; pages < 100; pages++) {
    const r = await c.listDesigns({ pageToken });
    out.push(...r.designs.filter((d) => !d.readOnly && d.entryUri));
    pageToken = r.nextPageToken;
    if (!pageToken) break;
  }
  return out.sort((a, b) => a.series.localeCompare(b.series) || a.name.localeCompare(b.name));
}

// Revisions lists one design's revisions once its row opens, each picking that revision's files.
function Revisions(props: { design: Design; onPick: (t: CompareTarget) => void }) {
  const [revisions, setRevisions] = createSignal<DesignRevision[] | null>(null);
  const [error, setError] = createSignal("");
  const load = () => {
    if (revisions() !== null) return;
    designClient()
      .listDesignRevisions({ parent: props.design.name })
      .then((r) => setRevisions(r.revisions))
      .catch((e) => {
        setRevisions([]);
        setError(String(e));
      });
  };
  const pick = async (r: DesignRevision) => {
    try {
      // A past revision is read by its files. Its name would read the design's current revision.
      const t = entryTarget(await designClient().getDesign({ name: `${props.design.name}@${r.revisionId}` }));
      if (t) props.onPick({ mount: t.mount, path: t.path });
    } catch (e) {
      setError(String(e));
    }
  };
  return (
    <details class="compare-revisions" onToggle={(e) => e.currentTarget.open && load()}>
      <summary>revisions</summary>
      <Show when={revisions()?.length === 0 && !error()}>
        <span class="note">none kept</span>
      </Show>
      <ul>
        <For each={revisions() ?? []}>
          {(r) => (
            <li>
              <button type="button" class="node file" data-revision={r.revisionId} onClick={() => void pick(r)}>
                {revisionLabel(r)}
              </button>
            </li>
          )}
        </For>
      </ul>
      <Show when={error()}>{(m) => <span class="error">{m()}</span>}</Show>
    </details>
  );
}

function CompareDesigns(props: { current?: string; onPick: (t: CompareTarget) => void }) {
  const [designs, setDesigns] = createSignal<Design[]>([]);
  void listStored()
    .then(setDesigns)
    .catch(() => setDesigns([]));
  // The wrapper always renders, hidden while there is nothing to list, so the page's hole is filled
  // on a server that keeps no designs too.
  return (
    <div class="compare-designs-list" data-testid="compare-designs" hidden={designs().length === 0}>
      <Show when={props.current}>{(c) => <RelatedList current={c()} onPick={props.onPick} />}</Show>
      <Show when={designs().length > 0}>
        <div class="compare-designs-head">Stored designs</div>
        <ul>
          <For each={designs()}>
            {(d) => (
              <li data-design={d.name}>
                <button type="button" class="node file" onClick={() => entryTarget(d) && props.onPick(entryTarget(d) as CompareTarget)}>
                  {d.title || d.name.replace(/^designs\//, "")}
                  <Show when={d.series}>
                    <span class="note"> · {d.series}</span>
                  </Show>
                </button>
                <Revisions design={d} onPick={props.onPick} />
              </li>
            )}
          </For>
        </ul>
      </Show>
    </div>
  );
}

// compareDesignsIsland mounts the list in el, calling onPick with the chosen design's or revision's
// entry. current is the stored design the page reads by name, whose related designs come first.
export function compareDesignsIsland(el: HTMLElement, eventBus: EventBus | null, onPick: (t: CompareTarget) => void, current?: string): SolidIsland {
  return new SolidIsland("compare-designs", el, () => <CompareDesigns current={current} onPick={onPick} />, eventBus);
}
