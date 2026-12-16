import { describe, it, expect } from "vitest";
import { create } from "@bufbuild/protobuf";
import { AssignmentSchema, KeySpecSchema } from "@panyam/agni-client/gen/agni/v1/config/naming_pb";
import { BomMappingSchema } from "@panyam/agni-client/gen/agni/v1/config/bom_pb";
import { PackOperationSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { LibraryConfigSchema } from "@panyam/agni-client/gen/agni/v1/webapi/libraries_pb";
import { ApprovedPartSchema } from "@panyam/agni-client/gen/agni/v1/ir/ir_pb";
import { changesBySection, keySummary, marked, opRow, overviewRows, parseSets, parseTolerance, partOfID, sectionOf, setBy, setsText, sourcesSummary } from "./libraryedit.js";

const putA = create(PackOperationSchema, { op: { case: "putAssignment", value: create(AssignmentSchema, { name: "i2c", nameIs: "SDA", sets: { bus: "i2c" } }) } });
const putBom = create(PackOperationSchema, { op: { case: "putBomMapping", value: create(BomMappingSchema, { refDesColumn: "Ref", quantityColumn: "Qty" }) } });
const rmKey = create(PackOperationSchema, { op: { case: "removeKey", value: "zone" } });
const cap = { partNumber: "CAP-100N", sources: [{ mpn: "GRM155R61H104KE14D", manufacturer: "Murata" }, { mpn: "CL05B104KB5NNNC", manufacturer: "Samsung" }] };
const putPart = create(PackOperationSchema, { op: { case: "putApprovedPart", value: create(ApprovedPartSchema, cap) } });
const rmPart = create(PackOperationSchema, { op: { case: "removeApprovedPart", value: "SST26VF064B-104I%2FSM" } });

describe("a draft's operations", () => {
  it("each say which section they change and what", () => {
    expect(opRow(putA)).toEqual({ section: "assignments", verb: "changed", what: "i2c: name SDA sets bus=i2c" });
    // Against the library as it is, a put of an entry it lacks adds it.
    const base = create(LibraryConfigSchema, { lexicon: { assign: [{ name: "rail" }] } });
    expect(opRow(putA, base).verb).toBe("added");
    expect(opRow(create(PackOperationSchema, { op: { case: "putAssignment", value: create(AssignmentSchema, { name: "rail" }) } }), base).verb).toBe("changed");
    expect(opRow(putBom)).toEqual({ section: "bom-mapping", verb: "changed", what: "Designators from Ref, Quantity from Qty" });
    expect(opRow(rmKey)).toEqual({ section: "keys", verb: "removed", what: "zone" });
    expect(opRow(create(PackOperationSchema, { op: { case: "putBomMapping", value: create(BomMappingSchema) } })).what).toBe("maps no BOM");
  });

  it("say what an approved part's put and remove do, naming the part by its number (agni issue 2665)", () => {
    expect(opRow(putPart)).toEqual({ section: "approved-parts", verb: "changed", what: "CAP-100N: GRM155R61H104KE14D (Murata), CL05B104KB5NNNC (Samsung)" });
    expect(opRow(putPart, create(LibraryConfigSchema, {})).verb).toBe("added");
    expect(opRow(putPart, create(LibraryConfigSchema, { approvedParts: [{ partNumber: "CAP-100N" }] })).verb).toBe("changed");
    // A part kept under a slug is the same part when the put names that slug.
    const slugged = create(PackOperationSchema, { op: { case: "putApprovedPart", value: create(ApprovedPartSchema, { ...cap, id: "cap", partNumber: "CAP-100N-B" }) } });
    expect(opRow(slugged, create(LibraryConfigSchema, { approvedParts: [{ id: "cap", partNumber: "CAP-100N" }] })).verb).toBe("changed");
    expect(opRow(rmPart)).toEqual({ section: "approved-parts", verb: "removed", what: "SST26VF064B-104I/SM" });
    expect(partOfID("cap-100n")).toBe("cap-100n");
    expect(partOfID("100%")).toBe("100%");
    expect(sourcesSummary(create(ApprovedPartSchema, { partNumber: "X", sources: [{ mpn: "X" }] }))).toBe("X");
  });

  it("count per section, which the menu's badges and the overview show", () => {
    expect([...changesBySection([putA, putBom, rmKey, putA, putPart, rmPart])]).toEqual([
      ["assignments", 2],
      ["bom-mapping", 1],
      ["keys", 1],
      ["approved-parts", 2],
    ]);
  });
});

describe("the overview", () => {
  it("says what each section holds and how many changes the draft makes to it", () => {
    const cfg = create(LibraryConfigSchema, {
      bom: { refDesColumn: "Ref", mpnColumn: "MPN" },
      lexicon: { assign: [{ name: "a" }, { name: "b" }], keys: { bus: { type: "string" } } },
      symbolPathUris: ["symbols"],
    });
    expect(overviewRows(cfg, [putBom, putA, putA, putPart]).map((r) => [r.section, r.holds, r.changes])).toEqual([
      ["BOM mapping", "2 columns mapped", 1],
      ["Assignments", "2 assignments", 2],
      ["Keys", "1 key", 0],
      ["Approved parts", "none", 1],
      ["Symbol paths", "1 path", 0],
      ["Datalog modules", "none", 0],
    ]);
    expect(overviewRows(undefined, [])[0].holds).toBe("maps no BOM");
    // Only the sections this page edits link to a page of their own.
    expect(overviewRows(cfg, []).map((r) => r.page ?? "")).toEqual(["bom-mapping", "assignments", "keys", "approved-parts", "", ""]);
  });
});

describe("marked", () => {
  it("marks what the draft adds and changes, and lists what it removes at the end", () => {
    const base = new Map([
      ["a", 1],
      ["b", 2],
      ["c", 3],
    ]);
    const got = marked(
      base,
      [
        { name: "a", value: 1 },
        { name: "b", value: 20 },
        { name: "d", value: 4 },
      ],
      (x, y) => x === y,
    );
    expect(got.map((r) => [r.name, r.mark])).toEqual([
      ["a", ""],
      ["b", "changed in draft"],
      ["d", "added in draft"],
      ["c", "removed in draft"],
    ]);
  });
});

describe("the forms' fields", () => {
  it("read sets as one key=value per line, and refuse a line with no =", () => {
    expect(parseSets("role = rail\n\nbus=i2c\n")).toEqual({ sets: { role: "rail", bus: "i2c" }, error: "" });
    expect(parseSets("role").error).toBe('"role" is not key=value');
    expect(setsText({ role: "rail", bus: "i2c" })).toBe("bus=i2c\nrole=rail");
  });

  it("read a tolerance as none, or a fraction from 0 to below 1", () => {
    expect(parseTolerance(" ")).toEqual({ error: "" });
    expect(parseTolerance("0.05")).toEqual({ tolerance: 0.05, error: "" });
    expect(parseTolerance("1").error).not.toBe("");
    expect(parseTolerance("x").error).not.toBe("");
  });
});

describe("keys", () => {
  it("say their type and values, and which assignments set them", () => {
    expect(keySummary(create(KeySpecSchema, { type: "enum", values: ["rail", "ground"] }))).toBe("enum (rail, ground)");
    expect(keySummary(create(KeySpecSchema, { type: "voltage", tolerance: 0.05 }))).toBe("voltage, tolerance 0.05");
    expect(keySummary(create(KeySpecSchema, {}))).toBe("string");
    const as = [create(AssignmentSchema, { name: "i2c", sets: { bus: "i2c" } }), create(AssignmentSchema, { name: "rail", sets: { role: "rail" } })];
    expect(setBy("bus", as)).toEqual(["i2c"]);
    expect(setBy("zone", as)).toEqual([]);
  });
});

describe("sectionOf", () => {
  it("reads a section from the path, and the overview for one it does not know", () => {
    // A library's page has its overview alone since agni issue 2677; its parts have pages of their own.
    expect(sectionOf("")).toBe("overview");
    expect(sectionOf("keys")).toBe("overview");
    expect(sectionOf("symbol-paths")).toBe("overview");
  });
});
