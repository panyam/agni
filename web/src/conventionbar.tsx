import { For, Show } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import {
  type ConventionState,
  type ConventionBarView,
  EDITED_REF,
  activeLabel,
  conventionError,
  emptyConvention,
  defaultLabel,
  isOverridden,
} from "./conventions.js";

// ConventionBar is the top-bar control that chooses the naming vocabulary a run is answered under.
// The picker shows the one in effect, and its tooltip names it.
//
// A request convention REPLACES the server's rather than adding to it, so choosing one can stop the
// deployment's rules running. A rule that stops running produces no findings, which in a findings
// list looks the same as a design that got better. The bar takes a distinct style while a request
// convention is applied so that state stays visible on screen.
function ConventionBar(props: { state: () => ConventionState; onSelect: (ref: string) => void; staticHost: boolean }) {
  return (
    <div class={`convbar${isOverridden(props.state()) ? " convbar-overridden" : ""}`}>
      <span class="convbar-label" title="the naming vocabulary these answers were computed under">
        vocabulary
      </span>
      {/* The picker's tooltip names the convention in effect, which its findings carry as their
          namespace. The bar shows no second label beside the picker (agni issue 2573). */}
      <select
        class="convbar-pick"
        title={activeLabel(props.state(), props.staticHost)}
        value={props.state().active}
        disabled={props.state().busy}
        onChange={(e) => props.onSelect(e.currentTarget.value)}
      >
        <option value="">{defaultLabel(props.staticHost)}</option>
        <For each={props.state().choices}>{(c) => <option value={c.ref}>{c.label}</option>}</For>
        <Show when={props.state().active === EDITED_REF}>
          <option value={EDITED_REF}>edited in Lexicon</option>
        </Show>
      </select>
      <Show when={props.state().error}>
        <span class="convbar-error" role="alert" title={props.state().error}>
          {conventionError(props.state().error)}
        </span>
      </Show>
    </div>
  );
}

// conventionBarIsland mounts the bar and returns its command-down view. onSelect carries the intent
// up, with the convention ref the user chose or "" to go back to the server's. staticHost labels that
// default for a page with no server behind it.
export function conventionBarIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  handlers: { onSelect: (ref: string) => void },
  opts: { staticHost?: boolean } = {},
): { island: SolidIsland; view: ConventionBarView } {
  const [state, setState] = signalView<ConventionState>(emptyConvention());
  const island = new SolidIsland(
    "conventionbar",
    el,
    () => <ConventionBar state={state} onSelect={handlers.onSelect} staticHost={opts.staticHost ?? false} />,
    eventBus,
  );
  return { island, view: { setState } };
}
