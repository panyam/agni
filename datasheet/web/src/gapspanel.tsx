import { For, Match, Show, Switch } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { GapsState } from "./gaps.js";

// GapsView is the handle the workbench pushes the open document's derive gaps to (agni issue 1212).
export interface GapsView {
  setState: (s: GapsState) => void;
}

// GapsList shows a derive run's gaps, one collapsible group per kind with its count. A gap whose
// region sits on a page is a button that goes there, and one about the whole document is plain text.
function GapsList(props: { state: () => GapsState; onLocate: (page: number, regionId: string) => void }) {
  return (
    <Switch>
      <Match when={props.state().status === "idle"}>
        <div class="gp-empty">Open a datasheet to see what derive left out.</div>
      </Match>
      <Match when={props.state().status === "loading"}>
        <div class="gp-empty">Running the recipes…</div>
      </Match>
      <Match when={props.state().status === "unextracted"}>
        <div class="gp-empty">This datasheet has no doc-IR yet, so derive has nothing to run over.</div>
      </Match>
      <Match when={props.state().status === "noderive"}>
        <div class="gp-empty">This server runs no recipes. Start agnids serve with --recipes.</div>
      </Match>
      <Match when={(() => { const s = props.state(); return s.status === "error" ? s : null; })()}>
        {(s) => <div class="gp-empty gp-error">{s().message}</div>}
      </Match>
      <Match when={(() => { const s = props.state(); return s.status === "ok" ? s : null; })()}>
        {(s) => (
          <Show when={s().total > 0} fallback={<div class="gp-empty">Derive extracted everything it saw.</div>}>
            <For each={s().groups}>
              {(g) => (
                <details class="gp-group" open>
                  <summary>
                    <span class="gp-kind">{g.kind}</span> <span class="gp-count">{g.gaps.length}</span>
                  </summary>
                  <ul class="gp-list">
                    <For each={g.gaps}>
                      {(gap) => (
                        <li>
                          <Show
                            when={gap.page > 0}
                            fallback={
                              <div class="gp-row">
                                <span class="gp-detail">{gap.detail || gap.region}</span>
                              </div>
                            }
                          >
                            <button class="gp-row" onClick={() => props.onLocate(gap.page, gap.region)} title={`show ${gap.region} on page ${gap.page}`}>
                              <span class="gp-detail">{gap.detail || gap.region}</span>
                              <span class="gp-page">p{gap.page}</span>
                            </button>
                          </Show>
                        </li>
                      )}
                    </For>
                  </ul>
                </details>
              )}
            </For>
          </Show>
        )}
      </Match>
    </Switch>
  );
}

// gapsPanelIsland mounts the gap list. onLocate is called with a gap's page and region id when the
// person clicks it, so the workbench jumps there and selects the region, as a parameter row does.
export function gapsPanelIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  onLocate: (page: number, regionId: string) => void,
): { island: SolidIsland; view: GapsView } {
  const [state, setState] = signalView<GapsState>({ status: "idle" });
  const island = new SolidIsland("ds-gaps", el, () => <GapsList state={state} onLocate={onLocate} />, eventBus);
  return { island, view: { setState } };
}
