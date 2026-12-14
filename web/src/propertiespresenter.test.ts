import { describe, it, expect, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { GetSummaryResponseSchema, type GetSummaryResponse } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { ExplainEntityResponseSchema, type ExplainEntityResponse } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { INVENTORY_PATHS, SERVED_QUERIES, type PropertiesState } from "./properties.js";
import { PropertiesPresenter, areaSubjects, followSubjects } from "./propertiespresenter.js";
import type { VerdictItem } from "./findings.js";
import type { SubjectRef } from "./router.js";
import type { Feature, FeatureSet } from "./measurefeatures.js";
import type { BoardPart } from "./footprint.js";

function design(name: string, nets: string[]): GetSummaryResponse {
  return create(GetSummaryResponseSchema, { name, design: { nets: nets.map((n) => ({ name: n })) } });
}

function harness(getSummary = vi.fn(async (_uri: string, _readMask: string[]) => design("gateway", ["VIN"]))) {
  const states: PropertiesState[] = [];
  const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary, drawn: () => ({ refs: ["U1"], nets: [] }) });
  const last = () => states[states.length - 1];
  return { p, getSummary, last };
}

const sheets = [
  { id: "s1", name: "Power" },
  { id: "s2", name: "IO" },
];

describe("PropertiesPresenter", () => {
  it("reads the design's inventory once per open, under the inventory mask", async () => {
    const { p, getSummary, last } = harness();
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s2" });
    await vi.waitFor(() => expect(last().crumbs[0].label).toBe("gateway"));
    expect(getSummary).toHaveBeenCalledTimes(1);
    expect(getSummary.mock.calls[0]).toEqual(["mount://m/d", ["name", ...INVENTORY_PATHS]]);
  });

  // agni issue 1045: a net's test points and a pin's name are the engine's answers, asked once per open.
  it("asks the engine for pin names and test points once per open, and shows its answers", async () => {
    const states: PropertiesState[] = [];
    const getSummary = vi.fn(async () =>
      create(GetSummaryResponseSchema, { name: "g", design: { nets: [{ name: "3V3", connections: [{ componentRef: "TP1", pinRef: "1" }, { componentRef: "U1", pinRef: "10" }] }] } }),
    );
    const ask = vi.fn(async (_uri: string, q: string) => (q === SERVED_QUERIES.testPoints ? [["TP1"]] : [["U1", "10", "OUT"]]));
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary, drawn: () => null, ask });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s2" });
    p.selectEntity({ kind: "net", net: "3V3" });
    const last = () => states[states.length - 1];
    await vi.waitFor(() => expect(last().groups.find((g) => g.name === "test points")?.refs.map((r) => r.label)).toEqual(["TP1"]));
    expect(last().groups.find((g) => g.name === "pins")?.refs.find((r) => r.label === "U1.10")?.detail).toBe("OUT");
    expect(ask.mock.calls.map((c) => c[1]).sort()).toEqual([SERVED_QUERIES.pinNames, SERVED_QUERIES.testPoints].sort());
  });

  // agni issue 2319: the two queries build the engine's model on the server, about 16 MB on the pour
  // board, so an open that selects nothing asks neither, and the first selection asks each once.
  it("asks the engine nothing until a selection needs its answers, then once per open", async () => {
    const getSummary = vi.fn(async () => design("g", ["3V3"]));
    const ask = vi.fn(async (_uri: string, _q: string) => [] as string[][]);
    const p = new PropertiesPresenter({ setState: () => {} }, { getSummary, drawn: () => null, ask });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    await vi.waitFor(() => expect(getSummary).toHaveBeenCalledTimes(1));
    await new Promise((r) => setTimeout(r, 0));
    expect(ask).not.toHaveBeenCalled();
    p.selectEntity({ kind: "net", net: "3V3" });
    p.selectEntity({ kind: "net", net: "3V3" });
    await vi.waitFor(() => expect(ask).toHaveBeenCalledTimes(2));
    expect(ask.mock.calls.map((c) => c[1]).sort()).toEqual([SERVED_QUERIES.pinNames, SERVED_QUERIES.testPoints].sort());
  });

  // agni issue 2319: the find box matches pins by their engine names, so a search asks as a selection does.
  it("asks the engine once for a search, even one opened before the design's lists arrive", async () => {
    let answer: (r: GetSummaryResponse) => void = () => {};
    const getSummary = vi.fn(() => new Promise<GetSummaryResponse>((r) => (answer = r)));
    const ask = vi.fn(async (_uri: string, _q: string) => [] as string[][]);
    const p = new PropertiesPresenter({ setState: () => {} }, { getSummary, drawn: () => null, ask });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.askServed();
    expect(ask).not.toHaveBeenCalled();
    answer(design("g", ["3V3"]));
    await vi.waitFor(() => expect(ask).toHaveBeenCalledTimes(2));
    p.askServed();
    await new Promise((r) => setTimeout(r, 0));
    expect(ask).toHaveBeenCalledTimes(2);
  });

  it("selects the sheet on screen for a click on empty paper, and follows it to the next sheet", () => {
    const { p, last } = harness();
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.selectSheet();
    expect(last().crumbs.map((c) => c.label)).toEqual(["d", "Power"]);
    expect(last().groups.find((g) => g.name === "components")?.refs.map((r) => r.label)).toEqual(["U1"]);
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s2" });
    expect(last().crumbs.map((c) => c.label)).toEqual(["d", "IO"]);
  });

  it("keeps an entity selected across a sheet change, since it names a thing rather than a place", () => {
    const { p, last } = harness();
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.selectEntity({ kind: "net", net: "VIN" });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s2" });
    expect(last().title).toBe("VIN");
  });

  it("returns to the design when another design opens, and drops a slow answer for the old one", async () => {
    let release: (r: GetSummaryResponse) => void = () => {};
    const slow = new Promise<GetSummaryResponse>((r) => (release = r));
    const getSummary = vi.fn().mockReturnValueOnce(slow).mockResolvedValueOnce(design("second", ["B"]));
    const { p, last } = harness(getSummary);
    p.setSheets({ mount: "m", path: "first", sheets, activeId: "s1" });
    p.selectEntity({ kind: "net", net: "VIN" });
    p.setSheets({ mount: "m", path: "second", sheets, activeId: "s1" });
    expect(last().kind).toBe("design");
    await vi.waitFor(() => expect(last().crumbs[0].label).toBe("second"));
    release(design("first", ["A"]));
    await Promise.resolve();
    expect(last().crumbs[0].label).toBe("second");
    expect(last().rows.find((r) => r.label === "nets")?.value).toBe("1");
  });

  it("asks where a selected part is drawn, and drops an answer for a part no longer selected", async () => {
    let releaseU1: (ids: string[]) => void = () => {};
    const drawnOn = vi
      .fn()
      .mockReturnValueOnce(new Promise<string[]>((r) => (releaseU1 = r)))
      .mockResolvedValueOnce(["s2"]);
    const states: PropertiesState[] = [];
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: async () => design("d", []), drawn: () => null, drawnOn });
    const sheetsGroup = () => states[states.length - 1].groups.find((g) => g.name === "sheets");
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.selectEntity({ kind: "component", ref: "U1" });
    expect(sheetsGroup()?.empty).toBe("locating…");
    p.selectEntity({ kind: "net", net: "VIN" });
    await vi.waitFor(() => expect(sheetsGroup()?.refs).toEqual([{ label: "IO", sheet: "s2" }]));
    releaseU1(["s1"]);
    await Promise.resolve();
    expect(states[states.length - 1].title).toBe("VIN");
    expect(sheetsGroup()?.refs).toEqual([{ label: "IO", sheet: "s2" }]);
    expect(drawnOn.mock.calls.map((c) => c[1])).toEqual([{ kind: "component", ref: "U1" }, { kind: "net", net: "VIN" }]);
    expect(drawnOn.mock.calls[0][0]).toBe("mount://m/d");
  });

  // A selected net's claims come from ExplainEntity, and an answer for a selection no longer held is
  // dropped (agni issue 2424).
  it("asks for a selected net's claims, and drops an answer for one no longer selected", async () => {
    let releaseVIN: (r: ExplainEntityResponse) => void = () => {};
    const answer = (producer: string) =>
      create(ExplainEntityResponseSchema, { claims: [{ property: { key: "volts", value: "3.3", source: { producer } }, counts: true }] });
    const explain = vi
      .fn()
      .mockReturnValueOnce(new Promise<ExplainEntityResponse>((r) => (releaseVIN = r)))
      .mockResolvedValueOnce(answer("assign:voltage"));
    const states: PropertiesState[] = [];
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: async () => design("d", []), drawn: () => null, explain });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.selectEntity({ kind: "net", net: "VIN" });
    p.selectEntity({ kind: "net", net: "3V3" });
    await vi.waitFor(() => expect(states[states.length - 1].claims?.rows.map((r) => r.producer)).toEqual(["assign:voltage"]));
    releaseVIN(answer("assign:old"));
    await Promise.resolve();
    expect(states[states.length - 1].claims?.rows.map((r) => r.producer)).toEqual(["assign:voltage"]);
    expect(explain.mock.calls.map((c) => c[1])).toEqual([{ kind: "net", ref: "VIN", pin: "" }, { kind: "net", ref: "3V3", pin: "" }]);
    p.selectEntity({ kind: "bus", busId: "D[0:7]" });
    expect(states[states.length - 1].claims).toBeUndefined();
  });

  it("offers the served questions it was handed for the selection's kind", () => {
    const { p, last } = harness();
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.setQuestions([{ kind: "net", label: "What pins are on it?", query: "q", teaches: "", binds: ["net"] }]);
    p.selectEntity({ kind: "net", net: "VIN" });
    expect(last().ask?.questions.map((q) => q.label)).toEqual(["What pins are on it?"]);
  });

  it("selects the design on Escape", () => {
    const { p, last } = harness();
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.selectEntity({ kind: "component", ref: "U1" });
    p.selectDesign();
    expect(last().kind).toBe("design");
  });
});

// agni issue 897: selecting a net, part or pin asks the selected rules about it alone.
describe("a selection's own checks", () => {
  function checking(check: (s: SubjectRef) => Promise<{ verdicts: VerdictItem[]; notAsked: { name: string; reason: string }[] } | null>, key = () => "k1") {
    const states: PropertiesState[] = [];
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: async () => design("g", ["VIN"]), drawn: () => null, check, checkKey: key });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    return { p, last: () => states[states.length - 1] };
  }
  const answer = (rule: string) => ({ verdicts: [{ id: `${rule}:(net:VIN)`, rule, outcome: "fail", subjects: [], statement: "s", terms: [], context: [], reason: "", sheets: [] }], notAsked: [] });
  const checksRow = (s: PropertiesState) => s.rows.find((r) => r.label === "checks")?.value;

  it("asks about the selection on selecting it, saying so while it waits", async () => {
    let resolve!: (v: ReturnType<typeof answer>) => void;
    const check = vi.fn((_s: SubjectRef) => new Promise<ReturnType<typeof answer>>((r) => (resolve = r)));
    const { p, last } = checking(check);
    p.selectEntity({ kind: "pin", ref: "U1", pin: "3" });
    expect(check).toHaveBeenCalledWith({ kind: "pin", ref: "U1", pin: "3" });
    expect(checksRow(last())).toBe("checking…");
    resolve(answer("r"));
    await vi.waitFor(() => expect(checksRow(last())).toBe("1 fail"));
  });

  it("drops an answer for a selection the reader has left", async () => {
    const pending: ((v: ReturnType<typeof answer>) => void)[] = [];
    const check = vi.fn((_s: SubjectRef) => new Promise<ReturnType<typeof answer>>((r) => pending.push(r)));
    const { p, last } = checking(check);
    p.selectEntity({ kind: "net", net: "VIN" });
    p.selectEntity({ kind: "component", ref: "U1" });
    pending[0](answer("about-vin"));
    await new Promise((r) => setTimeout(r, 0));
    expect(checksRow(last())).toBe("checking…");
    pending[1](answer("about-u1"));
    await vi.waitFor(() => expect(last().groups.find((g) => g.name === "checks")?.refs.map((r) => r.label)).toEqual(["about-u1"]));
  });

  it("asks again when the rules it was asked under change, and not otherwise", async () => {
    let key = "k1";
    const check = vi.fn(async (_s: SubjectRef) => answer("r"));
    const { p } = checking(check, () => key);
    p.selectEntity({ kind: "net", net: "VIN" });
    await vi.waitFor(() => expect(check).toHaveBeenCalledTimes(1));
    const ran = { findings: [], verdicts: [], focusedVerdict: "", selected: "", ruleCount: 1, pending: 0, running: false, catalogLoading: false, skipped: [], ruleSummaries: {}, saveNote: "" };
    p.setFindings(ran);
    p.select({ level: "entity", sel: { kind: "net", net: "VIN" } });
    expect(check).toHaveBeenCalledTimes(1);
    key = "k2";
    p.setFindings(ran);
    await vi.waitFor(() => expect(check).toHaveBeenCalledTimes(2));
  });

  it("asks nothing about a bus, which no scope covers, and lists the run's findings instead", () => {
    const check = vi.fn(async (_s: SubjectRef) => answer("r"));
    const { p, last } = checking(check);
    p.selectEntity({ kind: "bus", busId: "D[7:0]" });
    expect(check).not.toHaveBeenCalled();
    expect(last().groups.find((g) => g.name === "findings")).toBeDefined();
  });

  it("says no rule is selected, and says why it could not ask", async () => {
    const { p, last } = checking(async () => null);
    p.selectEntity({ kind: "net", net: "VIN" });
    await vi.waitFor(() => expect(checksRow(last())).toBe("no rules selected"));
    const failing = checking(async () => {
      throw new Error("no netlist");
    });
    failing.p.selectEntity({ kind: "net", net: "VIN" });
    await vi.waitFor(() => expect(checksRow(failing.last())).toBe("could not check: no netlist"));
  });
});

// agni issue 918: a selection's check can be queued on a worker, and a cancelled run ends that
// worker. So a failed answer is asked again when a run ends, and not on every other push.
describe("a selection's checks after a cancelled run", () => {
  it("asks a failed selection again when a run ends, and only then", async () => {
    let fail = true;
    const check = vi.fn(async (_s: SubjectRef) => {
      if (fail) throw new Error("stopped");
      return { verdicts: [], notAsked: [] };
    });
    const states: PropertiesState[] = [];
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: async () => design("g", ["VIN"]), drawn: () => null, check, checkKey: () => "k" });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    p.selectEntity({ kind: "net", net: "VIN" });
    await vi.waitFor(() => expect(states[states.length - 1].rows.find((r) => r.label === "checks")?.value).toBe("could not check: stopped"));
    const base = { findings: [], verdicts: [], focusedVerdict: "", selected: "", ruleCount: 1, pending: 1, catalogLoading: false, skipped: [], ruleSummaries: {}, saveNote: "" };
    p.setFindings({ ...base, running: false });
    expect(check).toHaveBeenCalledTimes(1);
    p.setFindings({ ...base, running: true });
    fail = false;
    p.setFindings({ ...base, running: false, cancelled: true });
    await vi.waitFor(() => expect(check).toHaveBeenCalledTimes(2));
    await vi.waitFor(() => expect(states[states.length - 1].rows.find((r) => r.label === "checks")?.value).toBe("no selected rule considers it"));
  });
});

describe("sharing the inventory (agni issue 1133)", () => {
  it("hands each design's inventory on once read, and clears it when another design opens", async () => {
    const heard: (string[] | null)[] = [];
    const getSummary = vi.fn(async () =>
      create(GetSummaryResponseSchema, { name: "g", design: { nets: [{ name: "SDA", connections: [{ componentRef: "U1", pinRef: "3" }] }] } }),
    );
    const p = new PropertiesPresenter({ setState: () => {} }, { getSummary, drawn: () => null, onInventory: (inv) => heard.push(inv ? [...inv.pinsOf.keys()] : null) });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    await vi.waitFor(() => expect(heard).toEqual([null, ["U1"]]));
    p.setSheets({ mount: "m", path: "other", sheets, activeId: "s1" });
    await vi.waitFor(() => expect(heard).toEqual([null, ["U1"], null, ["U1"]]));
  });
});

// agni issue 2213: a board view follows an area by its parts and loose pins, and by its nets only when
// it holds nothing else.
describe("followSubjects", () => {
  it("names an area's parts and loose pins, and leaves its nets out", () => {
    expect(followSubjects({ kind: "area", refs: ["R119", "R120"], pins: ["J1.3"], nets: ["GND", "VBUS"] })).toEqual([
      { kind: "component", ref: "R119", pin: "" },
      { kind: "component", ref: "R120", pin: "" },
      { kind: "pin", ref: "J1", pin: "3" },
    ]);
  });

  it("names an area's nets when it holds no part or pin, and one entity as itself", () => {
    expect(followSubjects({ kind: "area", wires: ["GND"], nets: ["GND"] })).toEqual([{ kind: "net", ref: "GND", pin: "" }]);
    expect(followSubjects({ kind: "component", ref: "U1" })).toEqual([{ kind: "component", ref: "U1", pin: "" }]);
    expect(followSubjects({ kind: "bus", busId: "D" })).toEqual([]);
  });
});

describe("areaSubjects", () => {
  it("names each part, loose pin and net in an area, so a sheet step visits every sheet that draws one", () => {
    expect(areaSubjects({ kind: "area", refs: ["U1"], pins: ["J1.3"], nets: ["GND", "VBUS"] })).toEqual([
      { kind: "component", ref: "U1", pin: "" },
      { kind: "pin", ref: "J1", pin: "3" },
      { kind: "net", ref: "GND", pin: "" },
      { kind: "net", ref: "VBUS", pin: "" },
    ]);
    expect(areaSubjects({ kind: "area" })).toEqual([]);
  });
});

// agni issue 2177: an area of parts on a board says how far apart they sit, from the features the
// measuring tool reads, asked once per design.
describe("an area's part distances", () => {
  const pad = (ref: string, x: number): Feature =>
    ({ kind: "pad", ref, pin: "1", layer: "F.Cu", a: { x, y: 0 }, sizeX: 1, sizeY: 1, shape: "rect", cornerRadius: 0, outline: [], rotationDeg: 0 }) as unknown as Feature;
  const set: FeatureSet = { features: [pad("R119", 0), pad("R120", 3)], outline: [] };

  it("gives each pair's centre and copper gap, and asks for the features once", async () => {
    const states: PropertiesState[] = [];
    const boardFeatures = vi.fn(async () => set);
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: async () => design("g", []), drawn: () => null, boardFeatures });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    const last = () => states[states.length - 1];
    p.selectEntity({ kind: "area", refs: ["R119", "R120"] });
    expect(last().rows.find((r) => r.label === "apart")?.value).toBe("measuring…");
    await vi.waitFor(() => expect(last().rows.find((r) => r.label === "R119 to R120")?.value).toBe("centre 3.000 mm · copper gap 2.000 mm"));
    p.selectEntity({ kind: "area", refs: ["R119", "R120", "X9"] });
    await vi.waitFor(() => expect(last().rows.find((r) => r.label === "R119 to R120")).toBeDefined());
    expect(boardFeatures).toHaveBeenCalledTimes(1);
  });

  it("gives no distances for one part, or on a design with no board", async () => {
    const states: PropertiesState[] = [];
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: async () => design("g", []), drawn: () => null, boardFeatures: async () => null });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    const last = () => states[states.length - 1];
    p.selectEntity({ kind: "area", refs: ["R119"] });
    expect(last().rows.some((r) => r.label === "apart")).toBe(false);
    p.selectEntity({ kind: "area", refs: ["R119", "R120"] });
    await vi.waitFor(() => expect(last().rows.find((r) => r.label === "apart")?.value).toBe("the board places fewer than two of them"));
  });
});

// agni issue 2173: a selected part says how big its footprint is, how tall its body is and which side
// it sits on, asked once per design and not before the board opens.
describe("a part's footprint size", () => {
  const boardSheets = [...sheets, { id: "board", name: "Board" }];
  const r119: BoardPart = { ref: "R119", side: "front", pads: [1.55, 0.64], courtyard: [1.85, 0.94], heightMm: null };
  const u6: BoardPart = { ref: "U6", side: "back", pads: [3.4, 3.2], courtyard: null, heightMm: 1.04 };
  const withFootprint = async () =>
    create(GetSummaryResponseSchema, { name: "g", design: { components: [{ refDes: "R119", footprintRef: "antmicro-footprints:R_0402_1005Metric" }] } });
  const row = (s: PropertiesState, label: string) => s.rows.find((r) => r.label === label)?.value;

  it("gives the size, body and side, and asks for the parts once", async () => {
    const states: PropertiesState[] = [];
    const boardParts = vi.fn(async () => [r119, u6]);
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: withFootprint, drawn: () => null, boardParts });
    p.setSheets({ mount: "m", path: "d", sheets: boardSheets, activeId: "board" });
    const last = () => states[states.length - 1];
    await vi.waitFor(() => expect(last().note).toBeUndefined());
    p.selectEntity({ kind: "component", ref: "R119" });
    expect(row(last(), "size")).toBe("measuring…");
    await vi.waitFor(() => expect(row(last(), "size")).toBe("1.550 × 0.640 mm over pads · courtyard 1.850 × 0.940 mm"));
    expect(row(last(), "footprint")).toBe("antmicro-footprints:R_0402_1005Metric · 0402 (1005 metric)");
    expect(row(last(), "body")).toBe("not given");
    expect(row(last(), "side")).toBe("top");
    p.selectEntity({ kind: "component", ref: "U6" });
    await vi.waitFor(() => expect(row(last(), "side")).toBe("bottom"));
    expect(row(last(), "size")).toBe("3.400 × 3.200 mm over pads");
    expect(row(last(), "body")).toBe("1.040 mm tall · length and width not given");
    p.selectEntity({ kind: "component", ref: "X9" });
    await vi.waitFor(() => expect(row(last(), "size")).toBe("the board does not place it"));
    expect(boardParts).toHaveBeenCalledTimes(1);
  });

  it("waits for the board to open, then measures the part on the board", async () => {
    const states: PropertiesState[] = [];
    let opened = false;
    const boardParts = vi.fn(async () => (opened ? [r119] : null));
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: withFootprint, drawn: () => null, boardParts });
    p.setSheets({ mount: "m", path: "d", sheets: boardSheets, activeId: "s1" });
    const last = () => states[states.length - 1];
    p.selectEntity({ kind: "component", ref: "R119" });
    await vi.waitFor(() => expect(row(last(), "size")).toBe("open the board to measure it"));
    opened = true;
    p.setSheets({ mount: "m", path: "d", sheets: boardSheets, activeId: "board" });
    await vi.waitFor(() => expect(row(last(), "size")).toBe("1.550 × 0.640 mm over pads · courtyard 1.850 × 0.940 mm"));
    expect(boardParts).toHaveBeenCalledTimes(2);
  });

  it("asks nothing on a design with no board", async () => {
    const states: PropertiesState[] = [];
    const boardParts = vi.fn(async () => [r119]);
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary: withFootprint, drawn: () => null, boardParts });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    const last = () => states[states.length - 1];
    await vi.waitFor(() => expect(last().note).toBeUndefined());
    p.selectEntity({ kind: "component", ref: "R119" });
    await vi.waitFor(() => expect(row(last(), "footprint")).toBe("antmicro-footprints:R_0402_1005Metric · 0402 (1005 metric)"));
    expect(row(last(), "size")).toBeUndefined();
    expect(boardParts).not.toHaveBeenCalled();
  });

  it("names the schematic's Footprint field when the design joined no board footprint", async () => {
    const states: PropertiesState[] = [];
    const getSummary = async () => create(GetSummaryResponseSchema, { name: "g", design: { components: [{ refDes: "C44", attributes: { Footprint: "Lib:C_0603_1608Metric" } }] } });
    const p = new PropertiesPresenter({ setState: (s) => states.push(s) }, { getSummary, drawn: () => null });
    p.setSheets({ mount: "m", path: "d", sheets, activeId: "s1" });
    const last = () => states[states.length - 1];
    await vi.waitFor(() => expect(last().note).toBeUndefined());
    p.selectEntity({ kind: "component", ref: "C44" });
    await vi.waitFor(() => expect(row(last(), "footprint")).toBe("Lib:C_0603_1608Metric · 0603 (1608 metric)"));
  });
});
