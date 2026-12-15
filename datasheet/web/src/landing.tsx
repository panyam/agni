// The workbench's opening page at /datasheets/, shown while no document is open (agni issue 2578).
// It asks which part a person wants, rather than which file. The mounted folders' tree is still
// there, behind Browse files.
import type { EventBus } from "@panyam/tsappkit";
import { SolidIsland } from "@panyam/tsappkit-solid";

// LandingDeps is what the landing page reads and calls. The page's boot passes the real clients, and
// a test passes fakes.
export interface LandingDeps {
  // browse shows the mounted folders' tree.
  browse: () => void;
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
    </div>
  );
}

// landingIsland mounts the landing page in el.
export function landingIsland(el: HTMLElement, eventBus: EventBus | null, deps: LandingDeps): { island: SolidIsland } {
  const island = new SolidIsland("ds-landing", el, () => <Landing deps={deps} />, eventBus);
  return { island };
}
