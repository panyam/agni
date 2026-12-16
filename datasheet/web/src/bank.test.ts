import { describe, it, expect, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { LimitKind, ConditionCoverage, PinFunction, PinRelationKind, Modality, VerificationSchema } from "./gen/agni/v1/param/param_pb.js";
import { ProposedCandidateSchema } from "./gen/agni/v1/dsapi/datasheet_pb.js";
import type { BBox } from "./gen/agni/v1/doc/doc_pb.js";
import type { Region } from "./regions.js";
import {
  documentTitle,
  acceptedParameter,
  openDoc,
  sourceDocFor,
  suggestMpn,
  newParameter,
  emptySpec,
  adoptDocRevision,
  handVerification,
  docRevisionNote,
  exportSpecJson,
  importSpecJson,
  loadUiState,
  saveUiState,
  paramsForRegion,
  docId,
  getAuthor,
  uiToSet,
  setToUi,
  otherUserRegions,
  loadLayers,
  saveLayers,
  DEFAULT_LAYERS,
  REGION_ATTR,
  type NewParamFields,
  type NewPinFields,
  type UiState,
  newPin,
  newPackage,
  derivePinId,
  pinsForRegion,
  setPinNumber,
  bindParam,
  unbindParam,
  newRelation,
  relationsForRegion,
  fmtRelation,
  type NewRelationFields,
} from "./bank.js";

const bbox = (): BBox => ({ x: 0, y: 0, width: 1, height: 1 }) as unknown as BBox;
const bb = (x: number, y: number, w: number, h: number): BBox => ({ x, y, width: w, height: h }) as unknown as BBox;
const region: Region = { id: "p1.t1", kind: "table", label: "Abs Max", bbox: bbox(), page: 4 };
const fields = (over: Partial<NewParamFields> = {}): NewParamFields => ({
  name: "VIN",
  symbol: "VIN",
  limitKind: LimitKind.ABSOLUTE_MAX,
  max: 20,
  unit: "V",
  condition: "",
  ...over,
});

describe("suggestMpn", () => {
  it("offers the datasheet's file stem, which the author confirms or edits", () => {
    expect(suggestMpn("ti/LM1117.pdf")).toBe("LM1117");
    expect(suggestMpn("ti/lm1117-family.PDF")).toBe("lm1117-family");
    expect(suggestMpn("datasheet")).toBe("datasheet");
  });
});

describe("bank", () => {
  beforeEach(() => localStorage.clear());

  it("newParameter stamps provenance and the region link", () => {
    const p = newParameter(fields(), region, 4, "LM1117");
    expect(p.value?.max).toBe(20);
    expect(p.value?.min).toBeUndefined(); // explicit presence, not a zero
    expect(p.limitKind).toBe(LimitKind.ABSOLUTE_MAX);
    expect(p.conditionCoverage).toBe(ConditionCoverage.UNCONDITIONAL); // no condition given
    expect(p.attributes[REGION_ATTR]).toBe("p1.t1");
    expect(p.prov?.docRef).toBe("LM1117");
    expect(p.prov?.page).toBe(4);
    expect(p.prov?.tableOrFigure).toBe("Abs Max"); // the citation is the region label
    expect(p.prov?.method).toBe("hand");
    expect(p.prov?.confidence).toBe(1);
  });

  it("uiToSet/setToUi round-trip user regions (geometry) and doc-IR type tags", () => {
    const ui: UiState = {
      userRegions: [{ id: "u1", kind: "user", label: "my box", bbox: bb(1, 2, 3, 4), page: 5 }],
      types: { u1: "schematic", "p1.t1": "table" }, // a user-region tag and a doc-IR-region tag
    };
    const set = uiToSet("LM1117", "alice", ui);
    expect(set.docId).toBe("LM1117");
    expect(set.author).toBe("alice");
    const back = setToUi(set);
    expect(back.userRegions).toHaveLength(1);
    expect(back.userRegions[0].bbox.width).toBe(3);
    expect(back.userRegions[0].page).toBe(5);
    expect(back.types.u1).toBe("schematic");
    expect(back.types["p1.t1"]).toBe("table"); // the doc-IR region's tag survived
  });

  it("otherUserRegions collects others' boxes namespaced, skipping me and type-only tags", () => {
    const mine = uiToSet("d", "me", { userRegions: [{ id: "u1", kind: "user", label: "mine", bbox: bb(0, 0, 1, 1), page: 1 }], types: {} });
    const theirs = uiToSet("d", "bob", { userRegions: [{ id: "u1", kind: "user", label: "bobbox", bbox: bb(0, 0, 1, 1), page: 2 }], types: { "p1.t1": "table" } });
    const others = otherUserRegions([mine, theirs], "me");
    expect(others).toHaveLength(1); // only bob's drawn box, not mine and not bob's doc-IR type tag
    expect(others[0].id).toBe("bob:u1"); // namespaced so it can't collide with my own u1
    expect(others[0].label).toContain("bob");
    expect(others[0].page).toBe(2);
  });

  it("loadLayers defaults doc-IR text OFF and everything else on", () => {
    const L = loadLayers();
    expect(L.text).toBe(false); // the extractor emits a region per text block; hidden by default
    expect(L.table).toBe(true);
    expect(L.figure).toBe(true);
    expect(L.mine).toBe(true);
    expect(L.others).toBe(true);
  });

  it("saveLayers round-trips, and a persisted partial fills missing keys from defaults", () => {
    saveLayers({ ...DEFAULT_LAYERS, text: true, others: false });
    const L = loadLayers();
    expect(L.text).toBe(true);
    expect(L.others).toBe(false);
    expect(L.table).toBe(true);
    // an older/partial persisted value must not read a missing key as false.
    localStorage.setItem("agni.ds.layers", JSON.stringify({ text: true }));
    const L2 = loadLayers();
    expect(L2.text).toBe(true);
    expect(L2.others).toBe(true); // default fills the gap
  });

  it("getAuthor generates then persists a stable id", () => {
    const a = getAuthor();
    expect(a).toBeTruthy();
    expect(getAuthor()).toBe(a); // stable across calls (persisted in localStorage)
  });

  it("docId derives a stable stem id from the corpus path, not the content hash", () => {
    expect(docId("ti/LM1117/LM1117.pdf")).toBe("LM1117");
    expect(docId("BSS138.pdf")).toBe("BSS138");
    expect(docId("")).toBe("");
  });

  it("provenance.doc_ref resolves to the spec's SourceDoc id (referential integrity)", () => {
    const spec = emptySpec("ti/LM1117/LM1117.pdf", "SNOS412Q", "sha256:relQ");
    const p = newParameter(fields(), region, 4, spec.docs[0].id);
    expect(spec.docs[0].id).toBe("LM1117");
    expect(spec.docs[0].locator).toBe("ti/LM1117/LM1117.pdf");
    expect(p.prov?.docRef).toBe(spec.docs[0].id); // param.Validate enforces this foreign key
  });

  it("a text-only condition is captured but stays non-comparable (coverage COMPLETE, no eq)", () => {
    const p = newParameter(fields({ condition: "TA = 25C" }), region, 4, "LM1117");
    expect(p.conditions).toHaveLength(1);
    expect(p.conditions[0].raw).toBe("TA = 25C");
    expect(p.conditions[0].eq).toBeUndefined();
    expect(p.conditionCoverage).toBe(ConditionCoverage.COMPLETE);
  });

  it("exports and re-imports a PartSpec via protojson", () => {
    const spec = emptySpec("ti/LM1117/LM1117.pdf", "SNOS412Q", "sha256:relQ");
    spec.mpn = "LM1117";
    spec.parameters.push(newParameter(fields(), region, 4, spec.docs[0].id));
    const back = importSpecJson(exportSpecJson(spec));
    expect(back.mpn).toBe("LM1117");
    expect(back.docs[0].id).toBe("LM1117");
    expect(back.docs[0].title).toBe("SNOS412Q");
    expect(back.parameters).toHaveLength(1);
    expect(back.parameters[0].prov?.page).toBe(4);
  });

  it("saveUiState/loadUiState persist per datasheet and stay isolated (per-user localStorage)", () => {
    saveUiState("ds", "ti/LM1117.pdf", {
      userRegions: [{ id: "u1", kind: "user", label: "user region", bbox: bbox(), page: 2 }],
      types: { "p1.f1": "chart" },
    });
    const loaded = loadUiState("ds", "ti/LM1117.pdf");
    expect(loaded.userRegions).toHaveLength(1);
    expect(loaded.userRegions[0].page).toBe(2);
    expect(loaded.types["p1.f1"]).toBe("chart");

    // A different datasheet is a fresh, empty UI state.
    const other = loadUiState("ds", "other.pdf");
    expect(other.userRegions).toEqual([]);
    expect(other.types).toEqual({});
  });

  it("paramsForRegion filters by the region link", () => {
    const spec = emptySpec("x/y.pdf", "d", "sha256:h");
    spec.parameters.push(newParameter(fields({ name: "a", symbol: "a" }), region, 4, spec.docs[0].id));
    spec.parameters.push(newParameter(fields({ name: "b", symbol: "b" }), { ...region, id: "p1.t2" }, 4, spec.docs[0].id));
    const got = paramsForRegion(spec, "p1.t1");
    expect(got).toHaveLength(1);
    expect(got[0].name).toBe("a");
  });
});

describe("bank pin authoring", () => {
  const pinFields = (over: Partial<NewPinFields> = {}): NewPinFields => ({
    id: "vcca",
    name: "VCCA",
    fn: PinFunction.POWER_INPUT,
    description: "A-port supply.",
    ...over,
  });

  // A pin function is an extracted claim like a value, and param.Validate requires provenance on it,
  // so authoring one has to stamp the region it was read from exactly as newParameter does.
  it("newPin stamps region provenance, so an authored pin can pass param.Validate", () => {
    const p = newPin(pinFields(), region, 4, "LM1117");
    expect(p.id).toBe("vcca");
    expect(p.name).toBe("VCCA");
    expect(p.function).toBe(PinFunction.POWER_INPUT);
    expect(p.prov?.docRef).toBe("LM1117");
    expect(p.prov?.page).toBe(4);
    expect(p.prov?.method).toBe("hand");
    expect(p.prov?.confidence).toBe(1);
    expect(p.attributes[REGION_ATTR]).toBe("p1.t1");
  });

  it("pinsForRegion lists only the pins transcribed against a region", () => {
    const spec = emptySpec("d.pdf", "D", "sha256:h");
    spec.pins.push(newPin(pinFields(), region, 4, spec.docs[0].id));
    spec.pins.push(newPin(pinFields({ id: "gnd", name: "GND" }), { ...region, id: "p9.t2" }, 9, spec.docs[0].id));
    expect(pinsForRegion(spec, "p1.t1").map((p) => p.id)).toEqual(["vcca"]);
  });

  // A designator is meaningless without saying which body it belongs to, so a number is only
  // authorable against a declared package.
  it("setPinNumber records a designator per package and replaces rather than duplicating", () => {
    const pin = newPin(pinFields(), region, 4, "d");
    setPinNumber(pin, "pw", "1");
    setPinNumber(pin, "rut", "1");
    expect(pin.numbers.map((n) => [n.packageRef, n.number])).toEqual([["pw", "1"], ["rut", "1"]]);
    setPinNumber(pin, "pw", "14"); // corrected, not appended
    expect(pin.numbers.filter((n) => n.packageRef === "pw").map((n) => n.number)).toEqual(["14"]);
  });

  it("setPinNumber clears a designator when given an empty string", () => {
    const pin = newPin(pinFields(), region, 4, "d");
    setPinNumber(pin, "pw", "1");
    setPinNumber(pin, "pw", "");
    expect(pin.numbers).toHaveLength(0);
  });

  it("bindParam and unbindParam edit a parameter's terminals without duplicating", () => {
    const p = newParameter(fields(), region, 4, "d");
    bindParam(p, "vcca");
    bindParam(p, "vcca");
    expect(p.pinRefs).toEqual(["vcca"]);
    bindParam(p, "vccb");
    expect(p.pinRefs).toEqual(["vcca", "vccb"]);
    unbindParam(p, "vcca");
    expect(p.pinRefs).toEqual(["vccb"]);
  });

  // The editor has its own guard. It mirrors the structural half of param.Validate, so the author
  // sees a problem before saving rather than as a rejected write.
  
  // This is the two-NC-pins case, the real TXB0104 shape. A part prints one name on several
  // terminals, and those terminals need distinct ids. Deriving the id from the name alone would
  // give the author a duplicate that blocks the save. This contract exists for exactly that part.
  it("derivePinId suffixes rather than colliding when a name repeats", () => {
    expect(derivePinId("VCCA", [])).toBe("vcca");
    expect(derivePinId("NC", ["nc"])).toBe("nc2");
    expect(derivePinId("NC", ["nc", "nc2"])).toBe("nc3");
    expect(derivePinId("Thermal pad", [])).toBe("thermal_pad");
    expect(derivePinId("", ["x"])).toBe("");
  });

  it("a derived id never collides with an existing pin, so nothing collides", () => {
    const spec = emptySpec("d.pdf", "D", "sha256:h");
    for (const _ of [0, 1, 2]) {
      const id = derivePinId("NC", spec.pins.map((p) => p.id));
      spec.pins.push(newPin(pinFields({ id, name: "NC" }), region, 4, spec.docs[0].id));
    }
    expect(spec.pins.map((p) => p.id)).toEqual(["nc", "nc2", "nc3"]);
    expect(new Set(spec.pins.map((p) => p.id)).size).toBe(3); // no collision to report
  });

  });

describe("bank relation authoring", () => {
  const relFields = (over: Partial<NewRelationFields> = {}): NewRelationFields => ({
    subjectPinRef: "vcca",
    referencePinRef: "vccb",
    min: undefined,
    max: 0,
    unit: "V",
    modality: Modality.REQUIRED,
    raw: "VCCA <= VCCB",
    ...over,
  });

  // The argument is the same as for newPin. param.Validate requires provenance on a relation, so
  // authoring one has to stamp the region it was read in, or the draft can never be seeded.
  it("newRelation stamps region provenance and the only admitted kind", () => {
    const r = newRelation(relFields(), region, 4, "LM1117");
    expect(r.subjectPinRef).toBe("vcca");
    expect(r.referencePinRef).toBe("vccb");
    expect(r.kind).toBe(PinRelationKind.TRACKING);
    expect(r.difference?.max).toBe(0);
    expect(r.difference?.min).toBeUndefined();
    expect(r.prov?.docRef).toBe("LM1117");
    expect(r.prov?.page).toBe(4);
    expect(r.prov?.confidence).toBe(1);
    expect(r.attributes[REGION_ATTR]).toBe("p1.t1");
  });

  // A max of 0 is a real bound and a missing max is not one. RangeValue has explicit presence for
  // exactly this reason, and collapsing the two would turn "VCCA <= VCCB" into "unbounded".
  it("newRelation keeps a zero bound distinct from an absent one", () => {
    expect(newRelation(relFields({ max: 0 }), region, 4, "D").difference?.max).toBe(0);
    expect(newRelation(relFields({ max: undefined }), region, 4, "D").difference?.max).toBeUndefined();
  });

  it("relationsForRegion lists only the relations transcribed against a region", () => {
    const spec = emptySpec("d.pdf", "D", "sha256:h");
    const other: Region = { id: "p2.t1", kind: "table", label: "Other", bbox: bbox(), page: 9 };
    spec.relations = [
      newRelation(relFields(), region, 4, "D"),
      newRelation(relFields({ subjectPinRef: "a", referencePinRef: "b" }), other, 9, "D"),
    ];
    expect(relationsForRegion(spec, "p1.t1")).toHaveLength(1);
    expect(relationsForRegion(spec, "p1.t1")[0].subjectPinRef).toBe("vcca");
    expect(relationsForRegion(spec, "nope")).toHaveLength(0);
  });

  // The author transcribed a sentence, so the list has to read back as that sentence. Showing the
  // stored "max 0" instead would make a correct entry look wrong.
  it("fmtRelation reads back as the datasheet states it", () => {
    const name = (id: string): string => ({ vcca: "VCCA", vccb: "VCCB" })[id] ?? id;
    const of = (over: Partial<NewRelationFields>): string =>
      fmtRelation(newRelation(relFields(over), region, 4, "D"), name);

    expect(of({ max: 0 })).toBe("VCCA <= VCCB");
    expect(of({ max: 0.5 })).toBe("VCCA <= VCCB + 0.5 V");
    expect(of({ min: 0, max: undefined })).toBe("VCCA >= VCCB");
    expect(of({ min: -0.3, max: 0.3 })).toBe("VCCA - VCCB within -0.3 .. 0.3 V");
    expect(of({ min: undefined, max: undefined })).toBe("VCCA ? VCCB");
  });
});

describe("verification on hand transcription", () => {
  it("emptySpec records the revision the corpus holds, so a transcription can be anchored", () => {
    const spec = emptySpec("ti/LM1117/LM1117.pdf", "SNOS412Q", "sha256:relQ");
    expect(spec.docs[0].contentHash).toBe("sha256:relQ");
  });

  // Confidence 1.0 already claimed a human checked this, but could not say WHICH
  // revision, so the claim never expired.
  it("a hand-transcribed parameter records who checked it and against which revision", () => {
    const spec = emptySpec("ti/LM1117/LM1117.pdf", "SNOS412Q - REVISED JANUARY 2023", "sha256:relQ");
    const v = handVerification(spec.docs[0], "alice", "2026-08-14");
    const p = newParameter(fields(), region, 4, spec.docs[0].id, v);

    expect(p.verification?.by).toBe("alice");
    expect(p.verification?.docContentHash).toBe("sha256:relQ");
    expect(p.verification?.docRevision).toBe("SNOS412Q - REVISED JANUARY 2023");
    expect(p.verification?.at).toBe("2026-08-14");
    expect(p.prov?.confidence).toBe(1); // the older signal is kept in step
  });

  // The record exists to prevent a confirmation that nothing can invalidate, so such a confirmation
  // is not written at all. The value still saves, unverified.
  it("refuses to verify against a document whose revision is not recorded", () => {
    const spec = emptySpec("x/y.pdf", "y", "");
    expect(handVerification(spec.docs[0], "alice", "2026-08-14")).toBeUndefined();
    expect(handVerification(undefined, "alice", "2026-08-14")).toBeUndefined();

    const p = newParameter(fields(), region, 4, "y", handVerification(spec.docs[0], "alice", "2026-08-14"));
    expect(p.verification).toBeUndefined();
    expect(p.value?.max).toBe(20); // the transcription itself is not lost
  });

  it("refuses an anonymous verification", () => {
    const spec = emptySpec("x/y.pdf", "y", "sha256:h");
    expect(handVerification(spec.docs[0], "", "2026-08-14")).toBeUndefined();
  });

  // Imagine a spec saved before the workbench recorded revisions. Without this it would take a
  // verification that reads "unknown" forever. The review layer distrusts that verification, while
  // a reader sees a human's name on it.
  it("backfills the revision onto a spec that predates recording one", () => {
    const spec = emptySpec("x/y.pdf", "y", "");
    expect(adoptDocRevision(spec, "sha256:new")).toBe(true);
    expect(spec.docs[0].contentHash).toBe("sha256:new");
  });

  // A disagreement is a real re-seed. Adopting it would silently re-validate every verification
  // pinned to the old revision. The mechanism exists to expose that decay.
  it("never overwrites a recorded revision that disagrees", () => {
    const spec = emptySpec("x/y.pdf", "y", "sha256:relQ");
    expect(adoptDocRevision(spec, "sha256:relR")).toBe(false);
    expect(spec.docs[0].contentHash).toBe("sha256:relQ");
  });

  // The panel builds the record, but SaveDraft ships the spec as protojson. A verification that
  // did not survive that trip would be built correctly and persisted nowhere.
  it("a verification survives the protojson round trip the save uses", () => {
    const spec = emptySpec("ti/LM1117/LM1117.pdf", "SNOS412Q - REVISED JANUARY 2023", "sha256:relQ");
    spec.mpn = "LM1117";
    spec.parameters.push(
      newParameter(fields(), region, 4, spec.docs[0].id, handVerification(spec.docs[0], "alice", "2026-08-14")),
    );

    const back = importSpecJson(exportSpecJson(spec));
    expect(back.docs[0].contentHash).toBe("sha256:relQ");
    expect(back.parameters[0].verification?.by).toBe("alice");
    expect(back.parameters[0].verification?.docContentHash).toBe("sha256:relQ");
    expect(back.parameters[0].verification?.docRevision).toBe("SNOS412Q - REVISED JANUARY 2023");
  });

  // An author cannot act on a hash, but they can act on "nothing you type here will be confirmed".
  it("docRevisionNote reports the consequence, not the hash", () => {
    expect(docRevisionNote("")).toMatch(/save unverified/);
    expect(docRevisionNote("sha256:957ae45275a5dfa76c1ac0")).toContain("957ae45275a5");
    expect(docRevisionNote("sha256:957ae45275a5dfa76c1ac0")).toMatch(/expire when it changes/);
  });

  it("the revision snapshot survives the title being corrected afterwards", () => {
    const spec = emptySpec("ti/LM1117/LM1117.pdf", "LM1117", "sha256:relQ");
    const p = newParameter(fields(), region, 4, spec.docs[0].id, handVerification(spec.docs[0], "alice", "2026-08-14"));
    spec.docs[0].title = "SNOS412Q - REVISED JANUARY 2023";
    expect(p.verification?.docRevision).toBe("LM1117");
  });
});

// A proposed row the person accepts (agni issue 261). Hand transcription and acceptance both carry a
// human verification, and only the provenance method and confidence tell them apart.
describe("acceptedParameter", () => {
  const proposed = (value?: { max: number }) =>
    create(ProposedCandidateSchema, {
      candidate: { citation: { page: 643, regionId: "p643.t1", row: 3, col: 4, quote: "3.63" }, source: "derived", confidence: 0.9 },
      parameter: {
        symbol: "IOVDD",
        limitKind: LimitKind.ABSOLUTE_MAX,
        value,
        unit: "V",
        attributes: { quote: "3.63" },
        prov: { docRef: "src", page: 643, tableOrFigure: "p643.t1 r3c4", method: "derived", confidence: 0.9 },
      },
    });
  const verified = create(VerificationSchema, { by: "ana", docContentHash: "abc", at: "2026-12-14" });

  it("keeps the proposer's provenance and adds the person's verification", () => {
    const p = acceptedParameter(proposed({ max: 3.63 }), "", "RP2040", verified)!;
    expect(p.value?.max).toBe(3.63);
    expect(p.name).toBe("IOVDD");
    expect(p.attributes[REGION_ATTR]).toBe("p643.t1");
    expect(p.attributes.quote).toBe("3.63");
    expect(p.prov?.method).toBe("derived");
    expect(p.prov?.docRef).toBe("RP2040");
    expect(p.prov?.tableOrFigure).toBe("p643.t1 r3c4");
    expect(p.verification?.by).toBe("ana");
    expect(p.conditionCoverage).toBe(ConditionCoverage.UNCONDITIONAL);
  });

  it("records a condition the person names", () => {
    const p = acceptedParameter(proposed({ max: 3.63 }), " TA = 25 °C ", "RP2040", verified)!;
    expect(p.conditions.map((c) => c.raw)).toEqual(["TA = 25 °C"]);
    expect(p.conditionCoverage).toBe(ConditionCoverage.COMPLETE);
  });

  it("leaves the proposal it was given alone", () => {
    const pc = proposed({ max: 3.63 });
    acceptedParameter(pc, "", "RP2040", verified);
    expect(pc.parameter?.attributes[REGION_ATTR]).toBeUndefined();
    expect(pc.parameter?.verification).toBeUndefined();
  });

  it("accepts nothing from a candidate with no value", () => {
    expect(acceptedParameter(proposed(undefined), "", "RP2040", verified)).toBeNull();
  });
});

// A draft started from a family datasheet and then opened from its errata (agni issue 2531). Rows
// written while reading the errata cite the errata.
describe("sourceDocFor", () => {
  const family = () => emptySpec("rp/family.pdf", "RP family", "sha256:family");

  it("finds the document the draft already cites at that path", () => {
    const spec = family();
    expect(sourceDocFor(spec, "rp/family.pdf", "ignored", "ignored")).toBe(spec.docs[0]);
    expect(spec.docs.length).toBe(1);
  });

  it("adds the open datasheet when the draft does not cite it yet", () => {
    const spec = family();
    expect(openDoc(spec, "rp/errata.pdf")).toBeUndefined();
    const d = sourceDocFor(spec, "rp/errata.pdf", "RP errata", "sha256:errata");
    expect(d).toMatchObject({ id: "errata", title: "RP errata", locator: "rp/errata.pdf", contentHash: "sha256:errata" });
    expect(spec.docs.map((x) => x.id)).toEqual(["family", "errata"]);
    expect(openDoc(spec, "rp/errata.pdf")).toBe(d);
  });

  // The same PDF opened from another folder, or as a pushed datasheet no folder mounts, has another
  // locator and the same hash, so its rows cite the one document (agni issue 2595).
  it("finds the document by its hash when the locator differs", () => {
    const spec = family();
    expect(openDoc(spec, "TXB-family.pdf")).toBeUndefined();
    expect(openDoc(spec, "TXB-family.pdf", "sha256:family")).toBe(spec.docs[0]);
    expect(sourceDocFor(spec, "TXB-family.pdf", "ignored", "sha256:family")).toBe(spec.docs[0]);
    expect(spec.docs.length).toBe(1);
  });

  it("numbers an id another document in the draft already has", () => {
    const spec = family();
    expect(sourceDocFor(spec, "other/family.pdf", "", "").id).toBe("family-2");
    expect(sourceDocFor(spec, "third/family.pdf", "", "").id).toBe("family-3");
  });

  it("adopts a revision onto the document at path only", () => {
    const spec = family();
    spec.docs[0].contentHash = "";
    expect(adoptDocRevision(spec, "sha256:errata", "rp/errata.pdf")).toBe(false);
    expect(spec.docs[0].contentHash).toBe("");
    expect(adoptDocRevision(spec, "sha256:family", "rp/family.pdf")).toBe(true);
    expect(spec.docs[0].contentHash).toBe("sha256:family");
  });
});

// agni issue 290: a listed datasheet is cited by its literature number and revision, as core/param's
// DocumentTitle cites it, and a row naming neither gives no title, so the citation says so.
describe("documentTitle", () => {
  const row = (r: Partial<{ docNumber: string; revised: string; published: string; title: string }>) => ({ docNumber: "", revised: "", published: "", title: "", ...r });
  it("names the number and revision before the title, and nothing for a row naming neither", () => {
    expect(documentTitle(row({ docNumber: "74589", revised: "27-Aug-2018", title: "SiC431 microBUCK" }))).toBe("74589, revised 27-Aug-2018: SiC431 microBUCK");
    expect(documentTitle(row({ published: "11-Apr-2024", title: "CL05B104KB5NNNC" }))).toBe("published 11-Apr-2024: CL05B104KB5NNNC");
    expect(documentTitle(row({ docNumber: "SNOS412Q" }))).toBe("SNOS412Q");
    expect(documentTitle(row({ title: "LM1117" }))).toBe("");
    expect(documentTitle(undefined)).toBe("");
  });
});
