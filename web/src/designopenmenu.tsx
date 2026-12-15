// The top bar's Open menu (agni issue 2569). A reader in the viewer opens another stored design
// from here, and lands on that design's viewer page. The list groups the server's designs by
// series, with a search box over titles and names. Its last item opens files from the reader's own
// machine on the Load page, as the "Open files…" link did.
import { createMemo, createSignal, For, onCleanup, Show } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import type { Design } from "@panyam/agni-client/gen/agni/v1/webapi/project_pb";
import { projectClient } from "./api.js";
import { listStored } from "./comparedesigns.jsx";
import { groupBySeries, type SeriesGroup } from "./libraryupload.js";
import { designViewUrl } from "./storepages.js";

// OpenList is what the menu lists: the stored designs, and each series' title by its name.
export interface OpenList {
  designs: Design[];
  seriesTitles: Map<string, string>;
}

// loadOpenList reads the server's stored designs and the titles of their series. A server that
// keeps no designs, or a page whose engine answers none, lists none.
export async function loadOpenList(): Promise<OpenList> {
  const designs = await listStored().catch(() => [] as Design[]);
  const seriesTitles = new Map<string, string>();
  for (const s of new Set(designs.map((d) => d.series).filter((s) => s !== ""))) {
    seriesTitles.set(s, await projectClient().getSeries({ name: s }).then((x) => x.title, () => ""));
  }
  return { designs, seriesTitles };
}

// designLabel is a design's title, else its id.
export function designLabel(d: Design): string {
  return d.title || d.name.replace(/^designs\//, "");
}

// matchDesigns keeps the designs whose title or name holds query, ignoring case. An empty query
// keeps them all.
export function matchDesigns(designs: Design[], query: string): Design[] {
  const q = query.trim().toLowerCase();
  if (!q) return designs;
  return designs.filter((d) => designLabel(d).toLowerCase().includes(q) || d.name.toLowerCase().includes(q));
}

// seriesLabel is a group's heading: its series' title, else its id, and "No series" for the rest.
function seriesLabel(g: SeriesGroup, titles: Map<string, string>): string {
  return g.series ? titles.get(g.series) || g.series.replace(/^series\//, "") : "No series";
}

// DesignOpenMenu is the Open button and its picker. current is the stored design the page reads by
// name, which the list marks and does not link. localHref is the Load page, for files on the
// reader's machine. go opens a design's viewer page.
export function DesignOpenMenu(props: { current: string; localHref: string; load: () => Promise<OpenList>; go: (url: string) => void }) {
  const [open, setOpen] = createSignal(false);
  const [list, setList] = createSignal<OpenList | null>(null);
  const [query, setQuery] = createSignal("");
  let host!: HTMLDivElement;
  let search: HTMLInputElement | undefined;
  const toggle = () => {
    if (!open()) {
      // Each opening reads the list again, so a design added since shows.
      void props.load().then(setList, () => setList({ designs: [], seriesTitles: new Map() }));
      setQuery("");
    }
    setOpen(!open());
    if (open()) queueMicrotask(() => search?.focus());
  };
  const outside = (e: MouseEvent) => {
    if (host && !host.contains(e.target as Node)) setOpen(false);
  };
  document.addEventListener("click", outside);
  onCleanup(() => document.removeEventListener("click", outside));
  const groups = createMemo(() => groupBySeries(matchDesigns(list()?.designs ?? [], query())));
  const stored = () => (list()?.designs.length ?? 0) > 0;
  return (
    <div class="design-open-inner" ref={host}>
      <button type="button" class="mode-btn design-open-btn" data-testid="design-open" onClick={toggle}>
        Open ▾
      </button>
      <Show when={open()}>
        <div class="panels-list design-open-list" data-testid="design-open-list">
          <Show when={stored()}>
            <input
              ref={search}
              type="search"
              class="design-open-search"
              data-testid="design-open-search"
              placeholder="Find a design by title or name"
              value={query()}
              onInput={(e) => setQuery(e.currentTarget.value)}
            />
            <div class="design-open-groups">
              <For each={groups()}>
                {(g) => (
                  <div class="design-open-group" data-series={g.series}>
                    <div class="design-open-series">{seriesLabel(g, list()!.seriesTitles)}</div>
                    <For each={g.designs}>
                      {(d) => (
                        <Show
                          when={d.name !== props.current}
                          fallback={
                            <span class="panels-item design-open-item design-open-current" data-design={d.name} data-current="true">
                              {designLabel(d)}
                              {d.revision ? ` @${d.revision}` : ""} (open)
                            </span>
                          }
                        >
                          <button type="button" class="panels-item design-open-item" data-design={d.name} onClick={() => props.go(designViewUrl(d.name, []))}>
                            {designLabel(d)}
                            {d.revision ? ` @${d.revision}` : ""}
                          </button>
                        </Show>
                      )}
                    </For>
                  </div>
                )}
              </For>
              <Show when={groups().length === 0}>
                <p class="design-open-none">No design matches.</p>
              </Show>
            </div>
          </Show>
          <a id="drop-open" class="panels-item design-open-local" href={props.localHref}>
            From your machine…
          </a>
        </div>
      </Show>
    </div>
  );
}

// designOpenIsland mounts the Open menu in el. el holds the server's "Open files…" link until the
// island takes over, and the menu's last item keeps that link's href.
export function designOpenIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  current: string,
  load: () => Promise<OpenList> = loadOpenList,
  go: (url: string) => void = (u) => window.location.assign(u),
): SolidIsland {
  const localHref = el.querySelector("a")?.getAttribute("href") ?? "";
  return new SolidIsland("design-open", el, () => <DesignOpenMenu current={current} localHref={localHref} load={load} go={go} />, eventBus);
}
