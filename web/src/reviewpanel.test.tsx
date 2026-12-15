// @vitest-environment jsdom
import { describe, it, expect, vi } from "vitest";
import { reviewPanelIsland } from "./reviewpanel.jsx";
import { type ReviewState, type ReviewRunView, emptyReview, findingKey, outcomeClass, OUTCOME_PASS } from "./review.js";

function mount(state: Partial<ReviewState>, staticHost = false) {
  const handlers = {
    onSelectRun: vi.fn(),
    onSelectChecklist: vi.fn(),
    onCreate: vi.fn(),
    onLocate: vi.fn(),
    onExplain: vi.fn(),
    onLocateValue: vi.fn(),
  };
  const el = document.createElement("div");
  document.body.appendChild(el);
  const panel = reviewPanelIsland(el, null, handlers, { staticHost });
  panel.island.activate();
  panel.view.setState({ ...emptyReview(), ...state });
  return { el, handlers, setState: panel.view.setState };
}

function run(overrides: Partial<ReviewRunView> = {}): ReviewRunView {
  return {
    name: "reviews/r1",
    design: "proj/board.edn",
    designHash: "sha256:abc",
    createdAt: "2026-08-10T20:04:22Z",
    manifest: "Sample Board review",
    producerVersion: "v0.1.1",
    areas: [
      {
        name: "Power",
        items: [
          { id: "P1", title: "bulk capacitance", outcome: "pass", note: "", findings: [] },
          {
            id: "P2",
            title: "reverse polarity protection",
            outcome: "fail",
            note: "",
            findings: [
              {
                rule: "reverse-blocking-absent", category: "", profile: "", severity: "error",
                kind: "net", subject: "VIN", pin: "", netId: "n1", busId: "", inconclusive: false, context: [],
                message: "no blocking element", sheets: [], locateReason: 0,
              },
            ],
          },
          { id: "P3", title: "needs a datasheet value", outcome: "needs-data", note: "no seeded spec", findings: [] },
          { id: "P4", title: "reviewed by hand", outcome: "not-automated", note: "the EE signs this off", findings: [] },
          { id: "P5", title: "no CAN on this board", outcome: "not-applicable", note: "", findings: [] },
        ],
      },
    ],
    ...overrides,
  };
}

const withRun = { runs: [run()], selected: "reviews/r1", checklists: [{ ref: "proj/review.yaml", label: "review.yaml" }], checklist: "proj/review.yaml" };

describe("reviewPanel", () => {
  it("renders each area's items with their outcomes", () => {
    const { el } = mount(withRun);
    expect(el.querySelectorAll(".rv-item")).toHaveLength(5);
    expect(el.querySelector(".rv-area-name")?.textContent).toBe("Power");
    expect(el.textContent).toContain("bulk capacitance");
  });

  // The acceptance assertion from the issue: "An item that could not be evaluated must not look like
  // a pass; that distinction is the whole point of the vocabulary." Asserted structurally, on the
  // class the chip carries, rather than on wording that could change.
  it("gives no unevaluated item the pass style", () => {
    const { el } = mount(withRun);
    const passClass = outcomeClass(OUTCOME_PASS);
    const chips = Array.from(el.querySelectorAll(".rv-outcome"));
    expect(chips).toHaveLength(5);
    const passing = chips.filter((c) => c.classList.contains(passClass));
    expect(passing).toHaveLength(1);
    expect(passing[0].getAttribute("title")).toBe("pass");
    // Every other verdict, including the two that produced no findings, is styled as something else.
    for (const chip of chips) {
      if (chip === passing[0]) continue;
      expect(chip.classList.contains(passClass), `${chip.getAttribute("title")} looks like a pass`).toBe(false);
    }
  });

  it("shows the coverage axis first in the summary, not just pass/fail", () => {
    const { el } = mount(withRun);
    const summary = el.querySelector(".rv-summary")?.textContent ?? "";
    // Four of the five items have a mechanism; only the not-automated one does not.
    expect(summary).toContain("4 of 5 covered");
    expect(summary.indexOf("covered")).toBeLessThan(summary.indexOf("pass"));
  });

  it("carries an item's note, which is where a not-automated item says who answers it", () => {
    const { el } = mount(withRun);
    expect(el.textContent).toContain("the EE signs this off");
  });

  it("collapses findings until asked, then locates the one clicked", () => {
    const { el, handlers } = mount(withRun);
    expect(el.querySelectorAll(".rv-finding")).toHaveLength(0);
    const toggle = el.querySelector(".rv-findings-toggle") as HTMLButtonElement;
    expect(toggle.textContent).toContain("1 finding");
    toggle.click();
    const finding = el.querySelector(".rv-finding") as HTMLButtonElement;
    expect(finding.textContent).toContain("VIN");
    finding.click();
    expect(handlers.onLocate).toHaveBeenCalledWith(expect.objectContaining({ kind: "net", subject: "VIN" }));
  });

  it("renders an unknown outcome under its own name rather than dropping or passing it", () => {
    const r = run();
    r.areas[0].items = [{ id: "X", title: "future verdict", outcome: "signed-off-by-hand", note: "", findings: [] }];
    const { el } = mount({ ...withRun, runs: [r] });
    const chip = el.querySelector(".rv-outcome");
    expect(chip?.textContent).toBe("signed-off-by-hand");
    expect(chip?.classList.contains(outcomeClass(OUTCOME_PASS))).toBe(false);
  });
});

describe("reviewPanel empty states", () => {
  // The two empty states differ. One says the deployment cannot keep runs at
  // all; the other says nobody has reviewed this board. A user shown the wrong one goes looking for
  // a button that was never going to appear.
  // agni issue 931: an engine that keeps no store still runs a checklist, held by the page, and the
  // panel says the run lasts until the reader leaves it.
  it("names the flag when the server keeps no reviews, and still offers a run", () => {
    const { el } = mount({ storeConfigured: false, checklists: [{ ref: "proj/review.yaml", label: "review.yaml" }], checklist: "proj/review.yaml" });
    expect(el.querySelector(".rv-note")!.textContent).toContain("lasts until you leave the page");
    expect(el.textContent).toContain("--store");
    expect((el.querySelector(".rv-run") as HTMLButtonElement).disabled).toBe(false);
    expect(el.querySelector(".rv-checklist")).not.toBeNull();
  });

  it("names neither a server nor a flag on a static page, and still offers a run", () => {
    const { el } = mount({ storeConfigured: false, checklists: [{ ref: "proj/review.yaml", label: "review.yaml" }], checklist: "proj/review.yaml" }, true);
    expect(el.querySelector(".rv-note")!.textContent).toBe("This demo keeps no review runs, so a run here lasts until you leave the page.");
    expect(el.textContent).not.toContain("--store");
    expect((el.querySelector(".rv-run") as HTMLButtonElement).disabled).toBe(false);
  });

  it("invites a first run when the design simply has none", () => {
    const { el } = mount({ checklists: [{ ref: "proj/review.yaml", label: "review.yaml" }], checklist: "proj/review.yaml" });
    expect(el.textContent).toContain("No review runs for this design yet");
    expect(el.textContent).not.toContain("--store");
    expect((el.querySelector(".rv-run") as HTMLButtonElement).disabled).toBe(false);
  });

  it("disables the run control when no checklist sits beside the design", () => {
    const { el } = mount({});
    expect((el.querySelector(".rv-run") as HTMLButtonElement).disabled).toBe(true);
    expect(el.querySelector(".rv-checklist")?.textContent).toContain("no checklist");
  });

  it("disables the run control while a run is in flight", () => {
    const { el } = mount({ ...withRun, running: true });
    const button = el.querySelector(".rv-run") as HTMLButtonElement;
    expect(button.disabled).toBe(true);
    expect(button.textContent).toContain("Running");
  });

  it("shows a server error inline instead of results", () => {
    const { el } = mount({ ...withRun, runs: [], selected: "", error: "review manifest item \"P1\": declares more than one binding" });
    expect(el.querySelector(".rv-error")?.textContent).toContain("more than one binding");
    expect(el.textContent).not.toContain("No review runs for this design yet");
  });
});

describe("reviewPanel history", () => {
  it("lists past runs newest first and emits the one chosen", () => {
    const older = run({ name: "reviews/r0", createdAt: "2026-08-01T09:00:00Z" });
    const { el, handlers } = mount({ ...withRun, runs: [run(), older] });
    const history = el.querySelector(".rv-history") as HTMLSelectElement;
    expect(history.options).toHaveLength(2);
    expect(history.options[0].value).toBe("reviews/r1");
    expect(history.options[1].value).toBe("reviews/r0");
    history.value = "reviews/r0";
    history.dispatchEvent(new Event("change"));
    expect(handlers.onSelectRun).toHaveBeenCalledWith("reviews/r0");
  });

  it("hides the history control when there is only nothing to pick between", () => {
    const { el } = mount({ checklists: [{ ref: "a.yaml", label: "a.yaml" }], checklist: "a.yaml" });
    expect(el.querySelector(".rv-history")).toBeNull();
  });

  it("labels a run with when it ran and what it found", () => {
    const { el } = mount(withRun);
    const label = (el.querySelector(".rv-history") as HTMLSelectElement | null)?.options[0]?.text ?? "";
    expect(label).toContain("2026-08-10");
    expect(label).toContain("1 fail");
    expect(label).toContain("4/5 covered");
  });

  it("emits the chosen checklist and the create intent", () => {
    const { el, handlers } = mount(withRun);
    const picker = el.querySelector(".rv-checklist") as HTMLSelectElement;
    picker.dispatchEvent(new Event("change"));
    expect(handlers.onSelectChecklist).toHaveBeenCalled();
    (el.querySelector(".rv-run") as HTMLButtonElement).click();
    expect(handlers.onCreate).toHaveBeenCalled();
  });
});

// agni issue 1030: a run shown can be saved as the checklist page, and a failed save says why.
describe("Save report", () => {
  function mountSaving(state: Partial<ReviewState>) {
    const onSave = vi.fn();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const panel = reviewPanelIsland(el, null, { onSelectRun: vi.fn(), onSelectChecklist: vi.fn(), onCreate: vi.fn(), onLocate: vi.fn(), onSave });
    panel.island.activate();
    panel.view.setState({ ...emptyReview(), ...state });
    return { el, onSave };
  }

  it("offers Save report on a shown run and asks the host to save it", () => {
    const { el, onSave } = mountSaving({ runs: [run()], selected: "reviews/r1" });
    el.querySelector<HTMLButtonElement>(".rv-save")!.click();
    expect(onSave).toHaveBeenCalledTimes(1);
  });

  it("offers no save with no run to save, or with no host to save it", () => {
    expect(mountSaving({ runs: [], selected: "" }).el.querySelector(".rv-save")).toBeNull();
    expect(mount({ runs: [run()], selected: "reviews/r1" }).el.querySelector(".rv-save")).toBeNull();
  });

  it("says why the last save failed", () => {
    const { el } = mountSaving({ runs: [run()], selected: "reviews/r1", saveNote: "Could not save the report: boom" });
    expect(el.querySelector(".rv-save-note")!.textContent).toContain("boom");
  });
});

// agni issue 918: a checklist run in flight can be stopped from its button.
describe("cancelling from the review panel", () => {
  it("turns Run review into Cancel while running and says when a run was cancelled", () => {
    const onCancel = vi.fn();
    const el = document.createElement("div");
    document.body.appendChild(el);
    const handlers = { onSelectRun: vi.fn(), onSelectChecklist: vi.fn(), onCreate: vi.fn(), onCancel, onLocate: vi.fn() };
    const panel = reviewPanelIsland(el, null, handlers);
    panel.island.activate();
    panel.view.setState({ ...emptyReview(), checklist: "c", checklists: [{ ref: "c", label: "C" }], running: true } as ReviewState);
    const button = el.querySelector<HTMLButtonElement>(".rv-run")!;
    expect(button.textContent?.trim()).toBe("Cancel");
    button.click();
    expect(onCancel).toHaveBeenCalledOnce();
    expect(handlers.onCreate).not.toHaveBeenCalled();
    expect(el.querySelector(".rv-running")?.textContent).toContain("Scoring the checklist");
    panel.view.setState({ ...emptyReview(), checklist: "c", checklists: [{ ref: "c", label: "C" }], cancelled: true } as ReviewState);
    expect(el.querySelector(".rv-cancelled")?.textContent).toContain("Cancelled");
    expect(el.querySelector(".rv-run")?.textContent?.trim()).toBe("Run review");
  });
});

// agni issue 1166: an inline-query item's finding opens onto how it holds.
describe("reviewPanel explaining a finding", () => {
  function queried(): ReviewRunView {
    const r = run();
    r.areas[0].items[1].query = { match: "net.rail(?n) => ?n", subject: "n" };
    return r;
  }

  it("offers how a query item's finding holds, and asks when opened", () => {
    const { el, handlers } = mount({ ...withRun, runs: [queried()] });
    (el.querySelector(".rv-findings-toggle") as HTMLButtonElement).click();
    const how = el.querySelector(".rv-finding-how") as HTMLButtonElement;
    expect(how).not.toBeNull();
    how.click();
    expect(handlers.onExplain).toHaveBeenCalledWith("P2", 0);
  });

  it("offers nothing to open for a finding a rule produced", () => {
    const { el } = mount(withRun);
    (el.querySelector(".rv-findings-toggle") as HTMLButtonElement).click();
    expect(el.querySelector(".rv-finding-how")).toBeNull();
  });

  it("draws the tree once it arrives, with each value locating", () => {
    const r = queried();
    const { el, handlers, setState } = mount({ ...withRun, runs: [r] });
    (el.querySelector(".rv-findings-toggle") as HTMLButtonElement).click();
    (el.querySelector(".rv-finding-how") as HTMLButtonElement).click();
    const value = { text: "VIN", kind: "net", ref: "", sheets: [], reason: 0 };
    setState({
      ...emptyReview(), ...withRun, runs: [r],
      explained: {
        [findingKey("reviews/r1", "P2", 0)]: {
          loading: false, note: "",
          rows: [{ cells: ["VIN"], witnesses: [
            { relation: "net.rail", rule: "", negated: false, cites: ["board.edn:VIN"], values: [value], children: [] },
            { relation: "net.has_blocker", rule: "", negated: true, cites: [], values: [value], children: [] },
          ] }],
        },
      },
    });
    const facts = Array.from(el.querySelectorAll(".query-witness")).map((w) => w.textContent);
    expect(facts).toHaveLength(2);
    expect(facts[0]).toContain("net.rail(VIN)");
    expect(facts[1]).toContain("absent");
    (el.querySelector(".query-witness .query-locate") as HTMLButtonElement).click();
    expect(handlers.onLocateValue).toHaveBeenCalledWith(expect.objectContaining({ kind: "net", text: "VIN" }), undefined);
  });

  it("says why there is nothing to show", () => {
    const r = queried();
    const { el, setState } = mount({ ...withRun, runs: [r] });
    (el.querySelector(".rv-findings-toggle") as HTMLButtonElement).click();
    (el.querySelector(".rv-finding-how") as HTMLButtonElement).click();
    setState({
      ...emptyReview(), ...withRun, runs: [r],
      explained: { [findingKey("reviews/r1", "P2", 0)]: { loading: false, note: "This finding no longer holds.", rows: [] } },
    });
    expect(el.querySelector(".rv-finding-note")?.textContent).toBe("This finding no longer holds.");
  });

  // An item lists the parts its rules lacked a datasheet value for, whatever its outcome, each linked
  // to the workbench's resolve page for that part and symbol (agni issue 2507).
  it("links each part an item lacked a datasheet value for to the workbench", () => {
    const r = run();
    r.areas[0].items = [
      {
        id: "C1",
        title: "capacitor voltage ratings",
        outcome: "fail",
        note: "",
        findings: [],
        unmet: [
          { mpn: "GRM155R61H104KE14D", manufacturer: "", symbol: "VDC/VR/VRATED/WV", specAbsent: true },
          { mpn: "CL05B104KB5NNNC", manufacturer: "Samsung", symbol: "VDC/VR/VRATED/WV", specAbsent: false },
        ],
      },
    ];
    const handlers = { onSelectRun: vi.fn(), onSelectChecklist: vi.fn(), onCreate: vi.fn(), onLocate: vi.fn() };
    const el = document.createElement("div");
    el.dataset.datasheetsUrl = "https://agni.example.com";
    document.body.appendChild(el);
    const panel = reviewPanelIsland(el, null, handlers);
    panel.island.activate();
    panel.view.setState({ ...emptyReview(), ...withRun, runs: [r] });
    const links = [...el.querySelectorAll(".rv-unmet-link")].map((a) => [a.textContent, a.getAttribute("href")]);
    expect(links).toEqual([
      ["GRM155R61H104KE14D", "https://agni.example.com/datasheets/resolve/GRM155R61H104KE14D/VDC"],
      ["CL05B104KB5NNNC", "https://agni.example.com/datasheets/resolve/CL05B104KB5NNNC/VDC?maker=Samsung"],
    ]);
    expect(el.querySelector(".rv-unmet")?.textContent).toContain("(no datasheet yet)");

    // With no workbench named, the parts are plain text.
    const plain = mount({ ...withRun, runs: [r] });
    expect(plain.el.querySelectorAll(".rv-unmet-link")).toHaveLength(0);
    expect([...plain.el.querySelectorAll(".rv-unmet-mpn")].map((x) => x.textContent)).toEqual(["GRM155R61H104KE14D", "CL05B104KB5NNNC"]);
  });

  // A board can lack values for twenty parts, so an item lists five and offers the rest.
  it("lists five unmet parts and offers the rest", () => {
    const r = run();
    const unmet = Array.from({ length: 8 }, (_, i) => ({ mpn: `PART-${i}`, manufacturer: "", symbol: "VIN", specAbsent: true }));
    r.areas[0].items = [{ id: "P4", title: "abs max", outcome: "needs-data", note: "", findings: [], unmet }];
    const { el } = mount({ ...withRun, runs: [r] });
    const parts = () => [...el.querySelectorAll(".rv-unmet-mpn")].map((x) => x.textContent);
    expect(parts()).toEqual(["PART-0", "PART-1", "PART-2", "PART-3", "PART-4"]);
    const more = el.querySelector(".rv-unmet-more") as HTMLButtonElement;
    expect(more.textContent).toBe("+3 more");
    more.click();
    expect(parts()).toHaveLength(8);
    expect(more.textContent).toBe("show fewer");
  });
});
