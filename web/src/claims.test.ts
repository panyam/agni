import { describe, expect, it } from "vitest";
import { create } from "@bufbuild/protobuf";
import { ClaimLayer, ExplainEntityResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { PropertySourceKind } from "@panyam/agni-client/gen/agni/v1/ir/ir_pb";
import { claimsState, claimValue } from "./claims.js";

const name = PropertySourceKind.NAME;
const declared = PropertySourceKind.DECLARED;
const datasheet = PropertySourceKind.DATASHEET;

// Rev 2b's PMIC_IO_1V8, as ExplainEntity answers it: the name's claims, a beaten one, an intent row
// found by a selector, and the LDO's datasheet claim that disagrees (agni issue 2424).
function pmicIO() {
  return create(ExplainEntityResponseSchema, {
    claims: [
      { property: { key: "volts", value: "1.8", num: 1.8, min: 1.71, max: 1.89, source: { kind: name, producer: "assign:rail-volts" } }, layer: ClaimLayer.PROJECT, layerName: "properties", counts: true, assignment: "rail-volts" },
      { property: { key: "role", value: "rail", source: { kind: name, producer: "assign:rail-prefix" }, overriddenBy: "assign:rail-volts" }, layer: ClaimLayer.PROJECT, layerName: "properties", counts: false, assignment: "rail-prefix" },
      { property: { key: "volts", value: "1.8", num: 1.8, source: { kind: declared, producer: "intent:io_rail" } }, layer: ClaimLayer.INTENT, counts: true },
      { property: { key: "volts", value: "3", num: 3, min: 2.94, max: 3.06, source: { kind: datasheet, producer: "datasheet:SYN-LDO-3V0" } }, layer: ClaimLayer.DATASHEET, layerName: "SYN-LDO-3V0", counts: true },
      { property: { key: "domain", value: "io", source: { kind: name, producer: "assign:a" }, conflictsWith: "assign:b" }, layer: ClaimLayer.PROJECT, counts: false, assignment: "a" },
    ],
    agreements: [{ key: "volts", agrees: false, kinds: 3, statement: "the design declares 1.8 V (intent:io_rail), and the datasheet says 2.94 to 3.06 V" }],
  });
}

describe("claimsState", () => {
  it("lists each claim with its range, kind, source and layer", () => {
    const s = claimsState(pmicIO(), "PMIC_IO_1V8");
    expect(s.rows).toHaveLength(5);
    expect(s.rows[0]).toMatchObject({ key: "volts", value: "1.8 (1.71 to 1.89)", kind: "name", producer: "assign:rail-volts", layer: "project (properties)", standing: "counts", assignment: "rail-volts" });
    expect(s.rows[3]).toMatchObject({ value: "3 (2.94 to 3.06)", kind: "datasheet", layer: "datasheet (SYN-LDO-3V0)", assignment: "" });
  });

  it("says what beat a claim, and lists it under the claim that beat it", () => {
    const s = claimsState(pmicIO(), "PMIC_IO_1V8");
    expect(s.rows[1]).toMatchObject({ standing: "beaten by assign:rail-volts", counts: false });
    expect(s.rows[0].shadowed).toEqual(["role rail by assign:rail-prefix"]);
  });

  it("marks an unresolved overlap and an intent row found by a selector", () => {
    const s = claimsState(pmicIO(), "PMIC_IO_1V8");
    expect(s.rows[4]).toMatchObject({ overlap: true, standing: "conflicts with assign:b" });
    expect(s.rows[2].selector).toBe("io_rail");
    expect(claimsState(pmicIO(), "io_rail").rows[2].selector).toBe("");
  });

  it("says the agreement in words", () => {
    const s = claimsState(pmicIO(), "PMIC_IO_1V8");
    expect(s.agreements).toEqual([{ key: "volts", agrees: false, text: "volts disagrees: the design declares 1.8 V (intent:io_rail), and the datasheet says 2.94 to 3.06 V" }]);
  });
});

describe("claimValue", () => {
  it("keeps a point as it is", () => {
    expect(claimValue("rail")).toBe("rail");
    expect(claimValue("3", undefined, 3.6)).toBe("3 (? to 3.6)");
  });
});
