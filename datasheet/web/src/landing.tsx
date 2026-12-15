// The workbench's opening page at /datasheets/, shown while no document is open (agni issue 2578).
// It asks which part a person wants, rather than which file. The mounted folders' tree is still
// there, behind Browse files.
import { createMemo, createResource, createSignal, For, Show } from "solid-js";
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";
import { resolveToUrl } from "@agni/web-shared/dsrouter.js";
import { badges, label, loadCatalog, openTarget, partsOf, searchParts, type CatalogClients } from "./landingdata.js";

// LandingDeps is what the landing page reads and calls. The page's boot passes the real clients, and
// a test passes fakes.
export interface LandingDeps {
  // browse shows the mounted folders' tree.
  browse: () => void;
  catalog: CatalogClients;
}

function Search(props: { deps: LandingDeps }) {
  const [catalog] = createResource(() => loadCatalog(props.deps.catalog));
  const [query, setQuery] = createSignal("");
  const parts = createMemo(() => (catalog() ? partsOf(catalog()!) : []));
  const found = createMemo(() => searchParts(parts(), query()));
  return (
    <section class="ld-sec ld-search">
      <label class="ld-search-label">
        Find a part or datasheet
        <input
          class="ld-search-input"
          type="search"
          placeholder="Part number, maker or title, such as TXB0104"
          value={query()}
          onInput={(e) => setQuery(e.currentTarget.value)}
        />
      </label>
      <Show when={catalog.loading}>
        <div class="ld-note">Reading the datasheets, specs and drafts…</div>
      </Show>
      <Show when={query().trim() && !catalog.loading}>
        <Show
          when={found().length > 0}
          fallback={
            <div class="ld-none">
              No part or datasheet matches {query().trim()}.{" "}
              <a class="ld-resolve" href={resolveToUrl({ mpn: query().trim(), symbol: "" })}>
                Look for {query().trim()} in the corpus listing
              </a>
            </div>
          }
        >
          <ul class="ld-results">
            <For each={found()}>
              {(r) => (
                <li class="ld-result">
                  <a class="ld-part" href={openTarget(r)}>
                    {label(r)}
                  </a>
                  <Show when={r.maker}>
                    <span class="ld-maker">{r.maker}</span>
                  </Show>
                  <For each={badges(r)}>{(b) => <span class={`ld-badge ld-badge-${b.kind}`}>{b.text}</span>}</For>
                </li>
              )}
            </For>
          </ul>
        </Show>
      </Show>
      <For each={catalog()?.notes ?? []}>{(n) => <div class="ld-note ld-source-note">{n}</div>}</For>
    </section>
  );
}

export function Landing(props: { deps: LandingDeps }) {
  return (
    <div class="ld-page">
      <h2 class="ld-title">Which part?</h2>
      <p class="ld-lead">
        Find a part or a datasheet, or pick a part your boards need data for.{" "}
        <button class="ld-link ld-browse" onClick={() => props.deps.browse()}>
          Browse files
        </button>
      </p>
      <Search deps={props.deps} />
    </div>
  );
}

// landingIsland mounts the landing page in el.
export function landingIsland(el: HTMLElement, eventBus: EventBus | null, deps: LandingDeps): { island: SolidIsland } {
  const island = new SolidIsland("ds-landing", el, () => <Landing deps={deps} />, eventBus);
  return { island };
}
