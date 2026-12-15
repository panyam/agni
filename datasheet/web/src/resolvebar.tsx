import { For, Match, Show, Switch } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { DsResolve } from "@agni/web-shared/dsrouter.js";
import type { Found } from "./resolve.js";

// ResolveState is what the sidebar shows while the workbench resolves a part's value (agni issue
// 261). found is undefined while the listing is asked, and error is set when asking failed.
export interface ResolveState {
  want: DsResolve;
  found?: Found;
  error?: string;
  // mounted is false when the server mounts no folder of PDFs, so there is no tree to pick from
  // (agni issue 2595). Unset reads as mounted.
  mounted?: boolean;
}

// addUrl opens the landing page's Add a datasheet form with the part number filled in.
export function addUrl(mpn: string): string {
  return `/datasheets/?add=${encodeURIComponent(mpn)}#add`;
}

// ResolveView is the handle the page sets the bar's state through. null hides the bar.
export interface ResolveView {
  setState: (s: ResolveState | null) => void;
}

// The three answers, narrowed for Solid's Match, which passes on whatever its when returns.
const opened = (f?: Found) => (f?.kind === "open" ? f : undefined);
const choices = (f?: Found) => (f?.kind === "choose" ? f.rows : undefined);
const missing = (f?: Found) => (f?.kind === "none" ? f.why : undefined);
const pushedOne = (f?: Found) => (f?.kind === "pushed" ? f.ds : undefined);

function ResolveBar(props: { state: () => ResolveState | null; onOpen: (mount: string, path: string) => void }) {
  return (
    <Show when={props.state()}>
      {(s) => (
        <div class="rs-bar">
          <div class="rs-want">
            <span class="rs-mpn">{s().want.mpn}</span>
            <Show when={s().want.symbol}>
              <span class="rs-symbol">{s().want.symbol}</span>
            </Show>
          </div>
          <Switch>
            <Match when={s().error}>
              <div class="rs-error">{s().error}</div>
            </Match>
            <Match when={!s().found}>
              <div class="rs-note">Asking the corpus listing for its document…</div>
            </Match>
            <Match when={opened(s().found)}>
              {(f) => <div class="rs-note">Opened {f().row.title || f().path}.</div>}
            </Match>
            <Match when={choices(s().found)}>
              {(rows) => (
                <div>
                  <div class="rs-note">The listing names several documents for {s().want.mpn}. Pick one:</div>
                  <ul class="rs-choices">
                    <For each={rows()}>
                      {(r) => (
                        <li>
                          <button class="rs-choice" onClick={() => props.onOpen(r.mount, r.path)}>
                            <span class="rs-title">{r.row.title || r.path}</span>
                            <Show when={r.row.kind && r.row.kind !== "datasheet"}>
                              <span class="rs-kind">{r.row.kind}</span>
                            </Show>
                          </button>
                        </li>
                      )}
                    </For>
                  </ul>
                </div>
              )}
            </Match>
            <Match when={pushedOne(s().found)}>
              {(ds) => <div class="rs-note">Opened {ds().title || ds().label}, a datasheet pushed to this server.</div>}
            </Match>
            <Match when={missing(s().found)}>
              {(why) => (
                <div>
                  <div class="rs-note">
                    {why()}
                    <Show when={s().mounted !== false}> Pick its PDF in the tree below. The draft for {s().want.mpn} will cite it.</Show>
                  </div>
                  <div class="rs-note rs-add">
                    With its PDF on your machine,{" "}
                    <a class="rs-add-link" href={addUrl(s().want.mpn)}>
                      add a datasheet for {s().want.mpn}
                    </a>
                    , then run the agnids push command it prints.
                  </div>
                </div>
              )}
            </Match>
          </Switch>
        </div>
      )}
    </Show>
  );
}

// resolveBarIsland mounts the bar that says which part and parameter the workbench is resolving, and
// what the listing answered. onOpen opens a document the person picked from several.
export function resolveBarIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  onOpen: (mount: string, path: string) => void,
): { island: SolidIsland; view: ResolveView } {
  const [state, setState] = signalView<ResolveState | null>(null);
  const island = new SolidIsland("ds-resolve", el, () => <ResolveBar state={state} onOpen={onOpen} />, eventBus);
  return { island, view: { setState } };
}
