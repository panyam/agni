import { For, Show, createEffect, onCleanup } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";

import { NOT_COMPARED, type Agreement, type AgreementEntry } from "./agreement.js";

// AgreementBarState is what the canvas bar's agreement control shows (agni issue 1590). agreement
// is null until the engine has answered, and busy is set while it works. open says whether the
// panel is showing. noBoard says the design has no board tier, so there is nothing to compare
// (agni issue 1989).
export interface AgreementBarState {
  agreement: Agreement | null;
  busy: boolean;
  open: boolean;
  noBoard?: boolean;
}

// NO_BOARD_TITLE is the disabled button's tooltip on a design with no board.
export const NO_BOARD_TITLE = "no board to compare with: this design has no board";

// POP_GAP is the space between the button and its panel, and between the panel and the window's
// edge, in pixels.
const POP_GAP = 4;

// placePopover puts the panel under the button, its right edge on the button's, and keeps it inside
// the window (agni issue 1989). The panel sits in the top layer, so it is placed against the
// viewport rather than its parent.
export function placePopover(pop: HTMLElement, button: HTMLElement, win: Window = window): void {
  const b = button.getBoundingClientRect();
  const width = pop.offsetWidth;
  const height = pop.offsetHeight;
  const maxLeft = Math.max(POP_GAP, win.innerWidth - width - POP_GAP);
  const left = Math.min(Math.max(POP_GAP, b.right - width), maxLeft);
  let top = b.bottom + POP_GAP;
  if (top + height > win.innerHeight - POP_GAP) top = Math.max(POP_GAP, b.top - height - POP_GAP);
  pop.style.left = `${Math.round(left)}px`;
  pop.style.top = `${Math.round(top)}px`;
}

// AgreementBarView receives AgreementBarState from the page.
export interface AgreementBarView {
  setState(s: AgreementBarState): void;
}

type Handlers = { onToggle: () => void; onPick: (e: AgreementEntry) => void };

// label is the button's text. It names the comparison until the engine has answered, then reads
// its short count, or "not compared".
function label(s: AgreementBarState): string {
  if (s.agreement) return s.agreement.summary;
  return s.busy ? "comparing…" : "schematic ↔ board";
}

// The button names its action in data-action, which the cross-probe walk clicks by, and the panel
// carries data-agreement, which the walk reads.
function AgreementBar(props: { state: () => AgreementBarState } & Handlers) {
  const s = () => props.state();
  let button!: HTMLButtonElement;
  let pop!: HTMLDivElement;
  // The panel opens in the top layer, above the dock and its drawers, where the browser has the
  // Popover API. A page without it shows the panel in place, as before.
  createEffect(() => {
    const open = s().open && !s().noBoard;
    if (typeof pop.showPopover !== "function") return;
    if (open) {
      if (!pop.matches(":popover-open")) pop.showPopover();
      placePopover(pop, button);
    } else if (pop.matches(":popover-open")) {
      pop.hidePopover();
    }
  });
  const replace = (): void => {
    if (s().open && typeof pop.showPopover === "function") placePopover(pop, button);
  };
  window.addEventListener("resize", replace);
  window.addEventListener("scroll", replace, true);
  onCleanup(() => {
    window.removeEventListener("resize", replace);
    window.removeEventListener("scroll", replace, true);
  });
  return (
    <div class="agreement-bar">
      <button
        ref={button}
        type="button"
        class="mode-btn agreement-btn"
        classList={{ "agreement-off": s().agreement?.summary === NOT_COMPARED || !!s().noBoard }}
        data-action="agreement"
        aria-expanded={s().open && !s().noBoard}
        disabled={!!s().noBoard}
        title={s().noBoard ? NO_BOARD_TITLE : "how well the schematic and the board agree: parts by ref-des, nets by name or by identical pins"}
        onClick={() => props.onToggle()}
      >
        {label(s())}
      </button>
      <div ref={pop} class="agreement-pop" popover="manual" data-agreement hidden={!s().open || !!s().noBoard}>
        <Show when={s().agreement} fallback={<p class="agreement-line">{s().busy ? "Comparing the schematic with the board…" : ""}</p>}>
          {(a) => (
            <>
              <For each={a().lines}>{(line) => <p class="agreement-line">{line}</p>}</For>
              <Show when={a().compared && a().sections.length === 0}>
                <p class="agreement-line">Every part, pin and net on the schematic matches the board.</p>
              </Show>
              <For each={a().sections}>
                {(sec) => (
                  <section class="agreement-section">
                    <h4>
                      {sec.title} ({sec.entries.length})
                    </h4>
                    <ul>
                      <For each={sec.entries}>
                        {(e) => (
                          <li>
                            <button type="button" class="agreement-entry" data-agreement-view={e.view} onClick={() => props.onPick(e)}>
                              {e.label}
                            </button>
                          </li>
                        )}
                      </For>
                    </ul>
                  </section>
                )}
              </For>
            </>
          )}
        </Show>
      </div>
    </div>
  );
}

// agreementBarIsland mounts the agreement control and returns the view the page pushes state to.
export function agreementBarIsland(el: HTMLElement, handlers: Handlers): { island: SolidIsland; view: AgreementBarView } {
  const [state, setState] = signalView<AgreementBarState>({ agreement: null, busy: false, open: false });
  const island = new SolidIsland("agreement", el, () => <AgreementBar state={state} {...handlers} />, null);
  return { island, view: { setState } };
}
