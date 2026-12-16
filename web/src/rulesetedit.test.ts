import { describe, it, expect } from "vitest";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { create } from "@bufbuild/protobuf";
import { AssertSchema, EdgeClassSchema, GroupKindSchema } from "@panyam/agni-client/gen/agni/v1/config/packs_pb";
import { PackOperationSchema } from "@panyam/agni-client/gen/agni/v1/webapi/drafts_pb";
import { RuleSetConfigSchema } from "@panyam/agni-client/gen/agni/v1/webapi/rulesets_pb";
import { assertSummary, edgeClassSummary, groupKindSummary, partRows, ruleSetChanges, ruleSetOpRow, ruleSetSectionOf, TEMPLATES } from "./rulesetedit.js";

describe("TEMPLATES, twinned with core/pack via templates_twin.json", () => {
  it("lists each template with the parameters the engine reads", () => {
    const here = dirname(fileURLToPath(import.meta.url));
    const twin = JSON.parse(readFileSync(join(here, "..", "..", "core", "pack", "testdata", "templates_twin.json"), "utf8")) as { templates: Record<string, string[]> };
    expect(Object.keys(twin.templates).length).toBeGreaterThanOrEqual(7);
    expect(TEMPLATES).toEqual(twin.templates);
  });
});

const usbEsd = create(AssertSchema, { name: "usb-esd", template: "esd-protected", params: { kind: "usb", clamp: "tvs-path" } });

describe("a rule set's parts", () => {
  it("each say what they check in a line", () => {
    expect(assertSummary(usbEsd)).toBe("esd-protected over usb: clamp through tvs-path");
    expect(assertSummary(create(AssertSchema, { template: "pulled-up", params: { kind: "i2c", roles: ["scl", "sda"] } }))).toBe("pulled-up over i2c: roles scl, sda");
    expect(edgeClassSummary(create(EdgeClassSchema, { part: { class: ["resistor", "ferrite"], maxConnectedPins: 2 }, stopAt: { role: "rail" } }))).toBe(
      "parts of class resistor or ferrite, at most 2 pins, stops at role=rail",
    );
    expect(edgeClassSummary(create(EdgeClassSchema, { throughRails: true }))).toBe("any part, through rails");
    expect(groupKindSummary(create(GroupKindSchema, { key: "bus", role: "signal", roles: ["scl", "sda"] }))).toBe("key bus, role signal, roles scl, sda");
  });

  it("say whether a draft adds, changes or removes them, against the rule set as it is", () => {
    const base = create(RuleSetConfigSchema, { asserts: [usbEsd], groupKinds: { usb: { key: "usb" } } });
    const putAssert = (name: string) => create(PackOperationSchema, { op: { case: "putAssert", value: create(AssertSchema, { name, template: "not-dangling", params: { kind: "usb" } }) } });
    expect(ruleSetOpRow(putAssert("usb-esd"), base).verb).toBe("changed");
    expect(ruleSetOpRow(putAssert("usb-live"), base)).toEqual({ section: "asserts", verb: "added", what: "usb-live: not-dangling over usb" });
    const rmKind = create(PackOperationSchema, { op: { case: "removeGroupKind", value: "usb" } });
    expect(ruleSetOpRow(rmKind, base)).toEqual({ section: "group-kinds", verb: "removed", what: "usb" });
    expect([...ruleSetChanges([putAssert("a"), rmKind, putAssert("b")])]).toEqual([
      ["asserts", 2],
      ["group-kinds", 1],
    ]);
    expect(partRows(base, [rmKind]).map((r) => [r.section, r.holds, r.changes])).toEqual([
      ["Asserts", "1 assert", 0],
      ["Edge classes", "none", 0],
      ["Group kinds", "1 group kind", 1],
    ]);
  });

  it("read a section from the path, and the overview for one they do not know", () => {
    expect(ruleSetSectionOf("group-kinds")).toBe("group-kinds");
    expect(ruleSetSectionOf("keys")).toBe("overview");
  });
});
