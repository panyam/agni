import { For, Show } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import { type LensState, type LensView, emptyLens } from "./lens.js";

export interface LensHandlers {
  onChoose: (key: string) => void;
}

// LensControl picks the key nets are coloured by, and shows the legend under it (agni issue 2425).
function LensControl(props: { state: () => LensState; on: LensHandlers }) {
  const s = props.state;
  return (
    <div class="lens">
      <label class="lens-pick">
        Colour by{" "}
        <select aria-label="colour nets by" value={s().key} onChange={(e) => props.on.onChoose(e.currentTarget.value)}>
          <option value="">nothing</option>
          <For each={s().keys}>
            {(k) => (
              <option value={k.key}>
                {k.key} ({k.values})
              </option>
            )}
          </For>
        </select>
      </label>
      <Show when={s().error}>
        <span class="lens-error" role="alert">
          {s().error}
        </span>
      </Show>
      <Show when={s().key && s().legend.length > 0}>
        <ul class="lens-legend" data-key={s().key}>
          <For each={s().legend}>
            {(r) => (
              <li class="lens-row" data-value={r.label}>
                <span class={r.label === "claims disagree" ? "lens-swatch lens-swatch-hatch" : "lens-swatch"} style={{ background: r.color }} />
                {r.label} <span class="lens-count">({r.nets})</span>
              </li>
            )}
          </For>
        </ul>
      </Show>
    </div>
  );
}

// lensControlIsland mounts the control and returns its view.
export function lensControlIsland(el: HTMLElement, eventBus: EventBus | null, handlers: LensHandlers): { island: SolidIsland; view: LensView } {
  const [state, setState] = signalView<LensState>(emptyLens());
  const island = new SolidIsland("lens", el, () => <LensControl state={state} on={handlers} />, eventBus);
  return { island, view: { setState } };
}
