import { For, Show } from "solid-js";
import { SolidIsland, signalView } from "@panyam/tsappkit-solid";

import { NOT_COMPARED, type Agreement, type AgreementEntry } from "./agreement.js";

// AgreementBarState is what the agreement chip and the Agreement panel show (agni issues 1590 and
// 2003). agreement is null until the engine has answered, and busy is set while it works. open says
// whether the panel is showing beside the canvas. noBoard says the design has no board tier, so there
// is nothing to compare (agni issue 1989).
export interface AgreementBarState {
  agreement: Agreement | null;
  busy: boolean;
  open: boolean;
  noBoard?: boolean;
}

// NO_BOARD_TITLE is the disabled button's tooltip on a design with no board.
export const NO_BOARD_TITLE = "no board to compare with: this design has no board";

// AgreementBarView receives AgreementBarState from the page.
export interface AgreementBarView {
  setState(s: AgreementBarState): void;
}

// onCompare runs the comparison for the open design, and opens the panel. The chip and the panel's
// Compare or Refresh button both call it (agni issue 2188).
type Handlers = { onCompare: () => void; onPick: (e: AgreementEntry) => void };

// label is the button's text. It names the comparison until the engine has answered, then reads
// its short count, or "not compared".
function label(s: AgreementBarState): string {
  if (s.agreement) return s.agreement.summary;
  return s.busy ? "comparing…" : "schematic ↔ board";
}

// The chip names its action in data-action, which the cross-probe walk clicks by. It opens the
// Agreement dock panel rather than a popover, since a popover sat over the sheet its lists are about
// and could not be moved or closed (agni issue 2003). A click compares and never closes the panel,
// so a first click on an open, empty panel fills it (agni issue 2188).
function AgreementBar(props: { state: () => AgreementBarState; onCompare: () => void }) {
  const s = () => props.state();
  return (
    <div class="agreement-bar">
      <button
        type="button"
        class="mode-btn agreement-btn"
        classList={{ "agreement-off": s().agreement?.summary === NOT_COMPARED || !!s().noBoard }}
        data-action="agreement"
        aria-expanded={s().open && !s().noBoard}
        aria-controls="agreement-panel"
        disabled={!!s().noBoard}
        title={s().noBoard ? NO_BOARD_TITLE : "how well the schematic and the board agree: parts by ref-des, nets by name or by identical pins"}
        onClick={() => props.onCompare()}
      >
        {label(s())}
      </button>
    </div>
  );
}

// AgreementPanel lists what did not match. The walk reads data-agreement, and an entry's click
// selects it in the view that draws it. The page compares nothing until someone asks, since the
// comparison shares the jobs lane with check runs. So an empty panel offers Compare, and a filled one
// offers Refresh (agni issue 2188).
function AgreementPanel(props: { state: () => AgreementBarState; onCompare: () => void; onPick: (e: AgreementEntry) => void }) {
  const s = () => props.state();
  return (
    <div class="agreement-panel" data-agreement>
      <Show when={!s().noBoard} fallback={<p class="agreement-line">This design has no board to compare the schematic with.</p>}>
        <p class="agreement-actions">
          <button type="button" class="mode-btn agreement-compare" data-action="agreement-compare" disabled={s().busy} onClick={() => props.onCompare()}>
            {s().agreement ? "Refresh" : "Compare"}
          </button>
        </p>
        <Show
          when={s().agreement}
          fallback={<p class="agreement-line">{s().busy ? "Comparing the schematic with the board…" : "Compare the schematic with the board to list what differs."}</p>}
        >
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
      </Show>
    </div>
  );
}

// agreementIslands mounts the chip in chipEl and the panel's lists in panelEl, both reading one
// state, and returns the view the page pushes that state to. A page with no panel hole passes null.
export function agreementIslands(
  chipEl: HTMLElement,
  panelEl: HTMLElement | null,
  handlers: Handlers,
): { islands: SolidIsland[]; view: AgreementBarView } {
  const [state, setState] = signalView<AgreementBarState>({ agreement: null, busy: false, open: false });
  const islands = [new SolidIsland("agreement", chipEl, () => <AgreementBar state={state} onCompare={handlers.onCompare} />, null)];
  if (panelEl) islands.push(new SolidIsland("agreement-panel", panelEl, () => <AgreementPanel state={state} onCompare={handlers.onCompare} onPick={handlers.onPick} />, null));
  return { islands, view: { setState } };
}
