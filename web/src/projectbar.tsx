import { Show } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import {
  type ProjectState,
  type ProjectBarView,
  canGoPlain,
  emptyProject,
  entryNotice,
  isOverridden,
  PLAIN_LABEL,
} from "./project.js";

// ProjectBar is the top-bar strip that lets a reader take the open design's project config back off,
// says when the open file is a companion of the design's entry, and shows a resolution failure. It
// names no project (agni issue 2573). Why the toggle exists is on project.ts.
//
// The toggle answers "are these findings yours or the engine's" by subtraction, re-running the design
// under the built-in catalog. It is hidden for a design with no project (canGoPlain).
function ProjectBar(props: { state: () => ProjectState; onPlain: (plain: boolean) => void }) {
  return (
    <div class={`projbar${isOverridden(props.state()) ? " projbar-overridden" : ""}`}>
      {/* The bar names no project (agni issue 2573). The crumb names a stored design's series. */}
      <Show when={canGoPlain(props.state())}>
        <label class="projbar-plain" title={`re-run this design under the ${PLAIN_LABEL}, ignoring its project's config`}>
          <input
            type="checkbox"
            class="projbar-plain-box"
            checked={props.state().plain}
            disabled={props.state().busy}
            onChange={(e) => props.onPlain(e.currentTarget.checked)}
          />
          ignore project config
        </label>
      </Show>
      {/* The companion notice says analysis reads a different file than the one picked in the tree
          (see entryNotice in project.ts). */}
      <Show when={entryNotice(props.state())}>
        <span class="projbar-entry">{entryNotice(props.state())}</span>
      </Show>
      <Show when={props.state().error}>
        <span class="projbar-error" role="alert" title={props.state().error}>
          {props.state().error}
        </span>
      </Show>
    </div>
  );
}

// projectBarIsland mounts the bar and returns its command-down view. onPlain is the intent up, fired
// when the reader asks for the built-in catalog or for the project back.
export function projectBarIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
  handlers: { onPlain: (plain: boolean) => void },
): { island: SolidIsland; view: ProjectBarView } {
  const [state, setState] = signalView<ProjectState>(emptyProject());
  const island = new SolidIsland(
    "projectbar",
    el,
    () => <ProjectBar state={state} onPlain={handlers.onPlain} />,
    eventBus,
  );
  return { island, view: { setState } };
}
