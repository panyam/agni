// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { createSignal } from "solid-js";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { ArtifactSchema, ArtifactType } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { designAddIsland } from "./designaddmenu.jsx";
import type { AddOutcome, FilesControl } from "./designslots.jsx";

const held = [create(ArtifactSchema, { name: "designs/g/artifacts/schematic", type: ArtifactType.SCHEMATIC, entry: "g.kicad_sch" })];

// mount mounts the Add menu over control, and answers the host and the notice's lines.
function mount(control: FilesControl | undefined) {
  const el = document.createElement("div");
  el.hidden = true;
  document.body.appendChild(el);
  const notes: string[] = [];
  const [c] = createSignal(control);
  designAddIsland(el, null, c, (s) => notes.push(s)).activate();
  return { el, notes };
}

// pick opens the menu, chooses kind's item, and picks files through its files input.
async function pick(el: HTMLElement, kind: string, files: File[]) {
  (el.querySelector('[data-testid="design-add"]') as HTMLButtonElement).click();
  (el.querySelector(`.design-add-item[data-kind="${kind}"]`) as HTMLButtonElement).click();
  const input = el.querySelector(`[data-testid="design-add-${kind}-pick-files"]`) as HTMLInputElement;
  Object.defineProperty(input, "files", { value: files });
  input.dispatchEvent(new Event("change"));
}

beforeEach(() => document.body.replaceChildren());

// agni issue 2569: a stored design takes a schematic, board, netlist or symbol library from the top bar.
describe("the viewer's Add menu", () => {
  it("stays hidden, with no button, on a design the viewer may not change", () => {
    const { el } = mount(undefined);
    expect(el.hidden).toBe(true);
    expect(el.querySelector('[data-testid="design-add"]')).toBeNull();
  });

  it("offers each kind on a stored design, naming what each slot holds", async () => {
    const { el } = mount({ artifacts: async () => held, upload: vi.fn() });
    expect(el.hidden).toBe(false);
    expect(el.querySelector('[data-testid="design-add"]')?.textContent).toBe("Files ▾");
    (el.querySelector('[data-testid="design-add"]') as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector('.design-add-item[data-kind="schematic"] .design-add-held')?.textContent).toBe(" g.kicad_sch"));
    // A slot kind reads by its name alone, held or not. Only a symbol library, which a design holds several of, reads "Add".
    expect([...el.querySelectorAll(".design-add-item")].map((b) => b.firstChild?.textContent)).toEqual(["Schematic…", "Board…", "Netlist…", "Add symbol library…"]);
    expect([...el.querySelectorAll(".design-add-item")].map((b) => b.querySelector(".design-add-held")?.textContent ?? null)).toEqual([" g.kicad_sch", " none", " none", null]);
  });

  it("picks a folder for a board and only files for a netlist", async () => {
    const { el } = mount({ artifacts: async () => held, upload: vi.fn() });
    (el.querySelector('[data-testid="design-add"]') as HTMLButtonElement).click();
    (el.querySelector('.design-add-item[data-kind="board"]') as HTMLButtonElement).click();
    expect(el.querySelector('[data-testid="design-add-board-pick-choose-folder"]')).not.toBeNull();
    (el.querySelector('.design-add-item[data-kind="netlist"]') as HTMLButtonElement).click();
    expect(el.querySelector('[data-testid="design-add-board"]')).toBeNull();
    expect(el.querySelector('[data-testid="design-add-netlist-pick-files"]')).not.toBeNull();
    expect(el.querySelector('[data-testid="design-add-netlist-pick-choose-folder"]')).toBeNull();
  });

  it("sends a pick as its kind and says how it went", async () => {
    const sent: [string, string[]][] = [];
    const upload = async (kind: string, files: Record<string, Uint8Array>, status?: (s: string) => void): Promise<AddOutcome> => {
      sent.push([kind, Object.keys(files)]);
      status?.("Sending 1 file, 11 bytes…");
      return { failed: false, words: "Added the board." };
    };
    const { el, notes } = mount({ artifacts: async () => held, upload });
    await pick(el, "board", [new File(["(kicad_pcb)"], "g.kicad_pcb")]);
    await vi.waitFor(() => expect(notes).toEqual(["Sending the board…", "Sending 1 file, 11 bytes…", "Added the board."]));
    expect(sent).toEqual([["board", ["g.kicad_pcb"]]]);
    expect(el.querySelector('[data-testid="design-add-list"]')).toBeNull();
  });

  it("shows the server's refusal", async () => {
    const upload = async (): Promise<AddOutcome> => {
      throw new ConnectError("artifact board's files read as a schematic, from g.kicad_sch, not a board", Code.InvalidArgument);
    };
    const { el, notes } = mount({ artifacts: async () => held, upload });
    await pick(el, "board", [new File(["x"], "g.kicad_sch")]);
    await vi.waitFor(() => expect(notes[notes.length - 1]).toBe("Couldn't add the board: artifact board's files read as a schematic, from g.kicad_sch, not a board"));
    expect((el.querySelector('[data-testid="design-add"]') as HTMLButtonElement).disabled).toBe(false);
  });
});
