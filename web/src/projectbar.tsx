import { Show } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";
import type { EventBus } from "@panyam/tsappkit";
import { type ProjectState, type ProjectBarView, emptyProject } from "./project.js";

// ProjectBar shows a failure to resolve the open design's project, and nothing else (agni issue
// 2573). It names no project, offers no built-in-catalog toggle and says nothing about a companion
// file. The presenter still keeps the plain-catalog state, which no control sets today.
function ProjectBar(props: { state: () => ProjectState }) {
  return (
    <div class="projbar" hidden={!props.state().error}>
      <Show when={props.state().error}>
        <span class="projbar-error" role="alert" title={props.state().error}>
          {props.state().error}
        </span>
      </Show>
    </div>
  );
}

// projectBarIsland mounts the bar and returns its command-down view.
export function projectBarIsland(
  el: HTMLElement,
  eventBus: EventBus | null,
): { island: SolidIsland; view: ProjectBarView } {
  const [state, setState] = signalView<ProjectState>(emptyProject());
  const island = new SolidIsland(
    "projectbar",
    el,
    () => <ProjectBar state={state} />,
    eventBus,
  );
  return { island, view: { setState } };
}
