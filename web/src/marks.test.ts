import { describe, expect, it } from "vitest";
import { create } from "@bufbuild/protobuf";
import { MarkReading, MarkSchema, MarkStatus } from "@panyam/agni-client/gen/agni/v1/webapi/marks_pb";
import { anchorOf, markRow } from "./marks.js";

const here = "mount://probe/boards/jetson-cut-r2";

describe("a mark as the Marks panel shows it (agni issue 1594)", () => {
  it("keys each anchor kind and reads its state", () => {
    const part = create(MarkSchema, { name: "marks/k.m1", design: here, anchor: { kind: { case: "component", value: "C38" } }, note: "check value", reading: MarkReading.CHANGED, readingReason: "value 100n to 220n" });
    expect(markRow(part, here)).toMatchObject({ key: "component:C38", title: "C38", state: "changed", reason: "value 100n to 220n", from: "", sel: { kind: "component", ref: "C38" } });
    const pin = create(MarkSchema, { anchor: { kind: { case: "pin", value: { ref: "R123", pin: "1" } } }, reading: MarkReading.UNCHANGED });
    expect(markRow(pin, here)).toMatchObject({ key: "pin:R123.1", title: "R123.1", state: "open", sel: { kind: "pin", ref: "R123", pin: "1" } });
    const net = create(MarkSchema, { anchor: { kind: { case: "net", value: "GND" } }, reading: MarkReading.MISSING });
    expect(markRow(net, here)).toMatchObject({ key: "net:GND", state: "missing", sel: { kind: "net", net: "GND" } });
  });

  it("reads a resolved mark as resolved whatever became of its anchor", () => {
    const m = create(MarkSchema, { anchor: { kind: { case: "net", value: "GND" } }, status: MarkStatus.RESOLVED, reading: MarkReading.CHANGED });
    expect(markRow(m, here)?.state).toBe("resolved");
  });

  it("says which design a mark from another revision was made on", () => {
    const m = create(MarkSchema, { design: "mount://probe/boards/jetson-cut", anchor: { kind: { case: "component", value: "C34" } } });
    expect(markRow(m, here)?.from).toBe("mount://probe/boards/jetson-cut");
  });

  it("leaves acknowledgements to the Checks panel", () => {
    const ack = create(MarkSchema, { anchor: { kind: { case: "finding", value: { verdictId: "bulk-cap:(net:VBUS)" } } } });
    expect(markRow(ack, here)).toBeUndefined();
  });

  it("anchors a part, a pin or a net, and nothing else", () => {
    expect(anchorOf({ kind: "component", ref: "C38" })).toEqual({ kind: { case: "component", value: "C38" } });
    expect(anchorOf({ kind: "pin", ref: "R123", pin: "1" })).toEqual({ kind: { case: "pin", value: { ref: "R123", pin: "1" } } });
    expect(anchorOf({ kind: "net", net: "GND" })).toEqual({ kind: { case: "net", value: "GND" } });
    expect(anchorOf({ kind: "area", refs: ["C1"] })).toBeUndefined();
  });
});
