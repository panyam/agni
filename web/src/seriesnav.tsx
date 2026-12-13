// The viewer's series line (agni issue 2436). A stored design read by name sits in a series under a
// project, so the crumb names all three, "MotherBoard / DV0 @12", and steps to the series' previous
// and next revision. A button compares the open design against its predecessor in one click, the
// same comparison the compare picker starts.

import { createSignal, Show } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { designClient, projectClient } from "./api.js";
import { entryTarget } from "./comparedesigns.js";
import type { CompareTarget } from "./comparepicker.js";
import { designViewUrl, lastSegment, projectUrl, seriesUrl } from "./storepages.js";

// SeriesNav is what the line shows about one open design.
export interface SeriesNav {
  design: Design;
  project: string;
  projectTitle: string;
  series: string;
  seriesTitle: string;
  // prev and next are the series' revisions on either side of the open one, archived ones left out.
  prev: Design | null;
  next: Design | null;
  // predecessor is the design the open one came after, in any series, and predecessorLabel names it
  // as a reader would: "@2" in the same series, "DV0 @2" in another.
  predecessor: Design | null;
  predecessorLabel: string;
}

// neighbours finds the revisions just before and just after revision among a series' designs.
export function neighbours(designs: Design[], revision: number): { prev: Design | null; next: Design | null } {
  let prev: Design | null = null;
  let next: Design | null = null;
  for (const d of designs) {
    if (d.revision < revision && (!prev || d.revision > prev.revision)) prev = d;
    if (d.revision > revision && (!next || d.revision < next.revision)) next = d;
  }
  return { prev, next };
}

// NavClient is the part of the design and project services the line reads.
export interface NavClient {
  getDesign(name: string): Promise<Design>;
  listSeriesDesigns(series: string): Promise<Design[]>;
  seriesTitle(series: string): Promise<{ title: string; project: string }>;
  projectTitle(project: string): Promise<string>;
}

function serverClient(): NavClient {
  return {
    getDesign: (name) => designClient().getDesign({ name }),
    listSeriesDesigns: async (series) => {
      const out: Design[] = [];
      let pageToken = "";
      for (let pages = 0; pages < 100; pages++) {
        const r = await designClient().listDesigns({ filter: `series = "${series}"`, pageToken });
        out.push(...r.designs);
        pageToken = r.nextPageToken;
        if (!pageToken) break;
      }
      return out;
    },
    seriesTitle: async (series) => {
      const s = await projectClient().getSeries({ name: series });
      return { title: s.title, project: s.project };
    },
    projectTitle: async (project) => (await projectClient().getProject({ name: project })).title,
  };
}

// loadSeriesNav reads what the line shows for the stored design name, or null when the name is a
// revision of a git-linked design or the design is in no series.
export async function loadSeriesNav(name: string, c: NavClient = serverClient()): Promise<SeriesNav | null> {
  if (!name.startsWith("designs/") || name.includes("@")) return null;
  const design = await c.getDesign(name);
  if (!design.series) return null;
  const [s, siblings, pred] = await Promise.all([
    c.seriesTitle(design.series),
    c.listSeriesDesigns(design.series),
    design.predecessor ? c.getDesign(design.predecessor).catch(() => null) : Promise.resolve(null),
  ]);
  const projectTitle = s.project ? await c.projectTitle(s.project).catch(() => "") : "";
  let predecessorLabel = "";
  if (pred) {
    const other = pred.series && pred.series !== design.series ? await c.seriesTitle(pred.series).catch(() => null) : null;
    predecessorLabel = other ? `${other.title || lastSegment(pred.series)} @${pred.revision}` : `@${pred.revision}`;
  }
  return {
    design,
    project: s.project,
    projectTitle,
    series: design.series,
    seriesTitle: s.title,
    ...neighbours(siblings.filter((d) => d.name !== name), design.revision),
    predecessor: pred,
    predecessorLabel,
  };
}

function SeriesLine(props: { nav: SeriesNav; ruleSets: string[]; onCompare: (t: CompareTarget) => void }) {
  const n = props.nav;
  const pred = n.predecessor ? entryTarget(n.predecessor) : null;
  return (
    <span class="series-nav" data-testid="series-nav" data-design={n.design.name} data-revision={n.design.revision}>
      {" / "}
      <Show when={n.project}>
        <a class="ld-home" href={projectUrl(lastSegment(n.project))}>
          {n.projectTitle || lastSegment(n.project)}
        </a>
        {" / "}
      </Show>
      <a class="ld-home" href={seriesUrl(lastSegment(n.series))} title={n.design.title || undefined}>
        {n.seriesTitle || lastSegment(n.series)}
      </a>{" "}
      <span class="series-rev">@{n.design.revision}</span>
      <Show when={n.design.archived}>
        {" "}
        <span class="series-archived">archived</span>
      </Show>
      <Show when={n.prev}>
        {(p) => (
          <a class="series-step" data-testid="series-prev" href={designViewUrl(p().name, props.ruleSets)} title="previous revision">
            ‹ @{p().revision}
          </a>
        )}
      </Show>
      <Show when={n.next}>
        {(p) => (
          <a class="series-step" data-testid="series-next" href={designViewUrl(p().name, props.ruleSets)} title="next revision">
            @{p().revision} ›
          </a>
        )}
      </Show>
      <Show when={pred}>
        {(t) => (
          <button type="button" class="series-compare" data-testid="compare-predecessor" onClick={() => props.onCompare(t())}>
            Compare with {n.predecessorLabel}
          </button>
        )}
      </Show>
    </span>
  );
}

function SeriesNavLine(props: { name: string; ruleSets: string[]; load: (name: string) => Promise<SeriesNav | null>; onCompare: (t: CompareTarget) => void }) {
  const [nav, setNav] = createSignal<SeriesNav | null>(null);
  // A line that fails to load shows nothing. The page still reads its design by address.
  void props.load(props.name).then(setNav, () => setNav(null));
  return <Show when={nav()}>{(n) => <SeriesLine nav={n()} ruleSets={props.ruleSets} onCompare={props.onCompare} />}</Show>;
}

// seriesNavIsland mounts the line for the stored design name, checked under rule sets, in el. onCompare
// starts a comparison against the predecessor's entry.
export function seriesNavIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  name: string,
  ruleSets: string[],
  onCompare: (t: CompareTarget) => void,
  load: (name: string) => Promise<SeriesNav | null> = (n) => loadSeriesNav(n),
): SolidIsland {
  return new SolidIsland("series-nav", el, () => <SeriesNavLine name={name} ruleSets={ruleSets} load={load} onCompare={onCompare} />, eventBus);
}
