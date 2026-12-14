// @vitest-environment jsdom
import { describe, it, expect, vi } from "vitest";
import { propertiesPanelIsland } from "./propertiespanel.jsx";
import type { PropertiesState } from "./properties.js";
import type { EntityQueryItem } from "./query.js";

function mount(state: PropertiesState) {
  const onFocus = vi.fn();
  const onAsk = vi.fn();
  const onTrace = vi.fn();
  const onLengths = vi.fn();
  const el = document.createElement("div");
  document.body.appendChild(el);
  const onAssignment = vi.fn();
  const panel = propertiesPanelIsland(el, null, { onFocus, onAsk, onTrace, onLengths, onAssignment });
  panel.island.activate();
  panel.view.setState(state);
  return { el, onFocus, onAsk, onTrace, onLengths, onAssignment };
}

const QUESTIONS: EntityQueryItem[] = [
  { kind: "component", label: "What nets does it touch?", query: "component.net(?ref, ?net) => ?net", teaches: "projection", binds: ["ref"] },
  { kind: "component", label: "Which test points reach its nets?", query: "q2", teaches: "t", binds: ["ref"] },
];

const component: PropertiesState = {
  crumbs: [
    { label: "gateway", focus: { level: "design" } },
    { label: "Power", focus: { level: "sheet", sheetId: "s1" } },
    { label: "U1", focus: { level: "entity", sel: { kind: "component", ref: "U1" }, sheetId: "s1" } },
  ],
  kind: "component",
  title: "U1",
  rows: [{ label: "mpn", value: "LM1117" }],
  groups: [
    { name: "sheets", refs: [{ label: "Power", sheet: "s1" }] },
    { name: "nets", refs: [{ label: "VIN", target: { kind: "net", net: "VIN" } }] },
    { name: "findings", refs: [], empty: "not checked yet" },
  ],
  datasheet: { kind: "no-corpus" },
  ask: { sel: { kind: "component", ref: "U1" }, questions: QUESTIONS },
};

describe("PropertiesPanel", () => {
  it("renders the breadcrumb, and a crumb moves the selection to its level", () => {
    const { el, onFocus } = mount(component);
    const crumbs = [...el.querySelectorAll<HTMLButtonElement>(".pr-crumb")];
    expect(crumbs.map((c) => c.textContent)).toEqual(["gateway", "Power", "U1"]);
    crumbs[1].click();
    expect(onFocus).toHaveBeenCalledWith({ level: "sheet", sheetId: "s1" });
  });

  it("moves to a referenced entity on the sheet it was reached from", () => {
    const { el, onFocus } = mount(component);
    el.querySelector<HTMLButtonElement>(".pr-ref-go:not(.pr-ref-sheet)")!.click();
    expect(onFocus).toHaveBeenCalledWith({ level: "entity", sel: { kind: "net", net: "VIN" }, sheetId: "s1" });
  });

  it("states an empty group rather than showing nothing", () => {
    const { el } = mount(component);
    expect([...el.querySelectorAll(".pr-empty")].map((e) => e.textContent)).toContain("not checked yet");
  });

  it("says no corpus was asked, which is not the same as a part with no spec", () => {
    const { el } = mount(component);
    expect(el.querySelector(".pr-datasheet")?.textContent).toContain("No datasheet corpus is connected");
    const { el: el2 } = mount({ ...component, datasheet: { kind: "no-spec", mpn: "LM1117" } });
    expect(el2.querySelector(".pr-datasheet")?.textContent).toContain("The corpus has no spec for LM1117");
  });

  it("moves to a sheet the selection is drawn on", () => {
    const { el, onFocus } = mount(component);
    el.querySelector<HTMLButtonElement>(".pr-ref-sheet")!.click();
    expect(onFocus).toHaveBeenCalledWith({ level: "sheet", sheetId: "s1" });
  });

  it("lists one Ask row per served question, and each asks its own question about the selection", () => {
    const { el, onAsk } = mount(component);
    const asks = [...el.querySelectorAll<HTMLButtonElement>(".pr-ask-go")];
    expect(asks.map((a) => a.textContent)).toEqual(["What nets does it touch?", "Which test points reach its nets?"]);
    expect(asks[0].title).toContain("component.net(?ref, ?net) => ?net");
    asks[1].click();
    expect(onAsk).toHaveBeenCalledWith({ kind: "component", ref: "U1" }, QUESTIONS[1]);
  });

  it("offers no Ask row where there is nothing to ask", () => {
    const { el } = mount({ ...component, ask: undefined });
    expect(el.querySelector(".pr-ask-go")).toBeNull();
  });
});

describe("tracing from the selection (agni issue 1133)", () => {
  it("offers a selected part or pin as either end of a trace", () => {
    const pin = { kind: "pin" as const, ref: "U1", pin: "3" };
    const { el, onTrace } = mount({ crumbs: [], kind: "pin", title: "U1.3", rows: [], groups: [], sel: pin });
    el.querySelector<HTMLButtonElement>(".pr-trace-from")!.click();
    expect(onTrace).toHaveBeenCalledWith("from", pin);
    el.querySelector<HTMLButtonElement>(".pr-trace-to")!.click();
    expect(onTrace).toHaveBeenLastCalledWith("to", pin);
  });

  it("offers nothing for a net, which is not an end a trace starts from", () => {
    const { el } = mount({ crumbs: [], kind: "net", title: "SDA", rows: [], groups: [], sel: { kind: "net", net: "SDA" } });
    expect(el.querySelector(".pr-trace")).toBeNull();
  });
});

describe("measuring a net's length from the selection (agni issue 2061)", () => {
  it("offers a selected net's lengths with its pair", () => {
    const { el, onLengths } = mount({ crumbs: [], kind: "net", title: "USB_P", rows: [], groups: [], sel: { kind: "net", net: "USB_P" } });
    el.querySelector<HTMLButtonElement>(".pr-lengths-go")!.click();
    expect(onLengths).toHaveBeenCalledWith("USB_P");
  });

  it("offers nothing for a part", () => {
    const { el } = mount({ crumbs: [], kind: "component", title: "U1", rows: [], groups: [], sel: { kind: "component", ref: "U1" } });
    expect(el.querySelector(".pr-lengths")).toBeNull();
  });

  // The claims section lists each claim with its source and layer, says the disagreement, and a
  // source an assignment made opens that assignment (agni issue 2424).
  it("lists a net's claims, says where they disagree, and opens an assignment", () => {
    const { el, onAssignment } = mount({
      ...component,
      kind: "net",
      title: "PMIC_IO_1V8",
      claims: {
        rows: [
          { key: "volts", value: "1.8 (1.71 to 1.89)", kind: "name", producer: "assign:rail-volts", layer: "project (properties)", standing: "counts", counts: true, assignment: "rail-volts", shadowed: [], selector: "", overlap: false },
          { key: "volts", value: "1.8", kind: "declared", producer: "intent:io_rail", layer: "intent", standing: "counts", counts: true, assignment: "", shadowed: [], selector: "io_rail", overlap: false },
          { key: "volts", value: "3 (2.94 to 3.06)", kind: "datasheet", producer: "datasheet:SYN-LDO-3V0", layer: "datasheet (SYN-LDO-3V0)", standing: "counts", counts: true, assignment: "", shadowed: [], selector: "", overlap: false },
        ],
        agreements: [{ key: "volts", agrees: false, text: "volts disagrees: the design declares 1.8 V (intent:io_rail), and the datasheet says 2.94 to 3.06 V" }],
      },
    });
    const rows = [...el.querySelectorAll(".pr-claim")].map((r) => r.getAttribute("data-claim"));
    expect(rows).toEqual(["volts=assign:rail-volts", "volts=intent:io_rail", "volts=datasheet:SYN-LDO-3V0"]);
    expect(el.querySelector(".pr-claim-selector")?.textContent).toContain("io_rail");
    expect(el.querySelector(".pr-disagreement")?.textContent).toContain("2.94 to 3.06 V");
    const links = el.querySelectorAll<HTMLButtonElement>(".pr-claim-link");
    expect(links).toHaveLength(1);
    links[0].click();
    expect(onAssignment).toHaveBeenCalledWith("rail-volts");
  });
});

describe("marking the selection (agni issue 1594)", () => {
  const part: PropertiesState = { crumbs: [], kind: "part", title: "C38", rows: [], groups: [], sel: { kind: "component", ref: "C38" } };
  function mountMark(state: PropertiesState) {
    const onMark = vi.fn();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const panel = propertiesPanelIsland(el, null, { onFocus: vi.fn(), onAsk: vi.fn(), onMark });
    panel.island.activate();
    panel.view.setState(state);
    return { el, panel, onMark };
  }

  it("keeps the note typed for the selected part when Enter submits it", () => {
    const { el, onMark } = mountMark(part);
    el.querySelector<HTMLButtonElement>('[data-action="mark"]')!.click();
    const input = el.querySelector<HTMLInputElement>("[data-mark-note]")!;
    input.value = "suspect, check its value";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    el.querySelector<HTMLFormElement>(".pr-mark-form")!.requestSubmit();
    expect(onMark).toHaveBeenCalledWith({ kind: "component", ref: "C38" }, "suspect, check its value");
    expect(el.querySelector("[data-mark-note]")).toBeNull();
  });

  it("keeps the form open while more of the same selection's rows arrive", () => {
    const { el, panel } = mountMark(part);
    el.querySelector<HTMLButtonElement>('[data-action="mark"]')!.click();
    panel.view.setState({ ...part, rows: [{ label: "value", value: "C_100n_0402" }] });
    expect(el.querySelector("[data-mark-note]")).not.toBeNull();
    panel.view.setState({ ...part, title: "C34", sel: { kind: "component", ref: "C34" } });
    expect(el.querySelector("[data-mark-note]")).toBeNull();
  });

  it("opens the form from the view, as the B key does, and offers no mark for an area", () => {
    const { el, panel } = mountMark(part);
    panel.view.startMark?.();
    expect(el.querySelector("[data-mark-note]")).not.toBeNull();
    panel.view.setState({ ...part, kind: "area", sel: { kind: "area", refs: ["C1", "C2"] } });
    expect(el.querySelector('[data-action="mark"]')).toBeNull();
    expect(el.querySelector("[data-mark-note]")).toBeNull();
  });
});
