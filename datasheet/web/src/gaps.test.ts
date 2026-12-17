import { describe, it, expect } from "vitest";
import { create } from "@bufbuild/protobuf";
import { groupGaps, regionPage } from "./gaps.js";
import { GapSchema } from "./gen/agni/v1/derive/derive_pb.js";
import { DocumentSchema } from "./gen/agni/v1/doc/doc_pb.js";

const doc = create(DocumentSchema, {
  pages: [
    { number: 4, tables: [{ id: "p4.t1" }, { id: "p4.t2" }] },
    { number: 7, tables: [{ id: "p7.t1" }], figures: [{ id: "p7.f1" }] },
  ],
});
const gap = (kind: string, region: string, detail = "") => create(GapSchema, { kind, region, detail });

describe("a derive run's gaps", () => {
  it("finds the page holding a region, and none for an unknown or empty one", () => {
    expect(regionPage(doc, "p4.t2")).toBe(4);
    expect(regionPage(doc, "p7.f1")).toBe(7);
    expect(regionPage(doc, "p9.t1")).toBe(0);
    expect(regionPage(doc, "")).toBe(0);
    expect(regionPage(undefined, "p4.t1")).toBe(0);
  });

  it("groups gaps by kind in name order, keeping the run's order within a kind", () => {
    const groups = groupGaps(
      [gap("unparsed-row", "p4.t1", "row 3"), gap("unclassified-table", "p7.t1"), gap("unparsed-row", "p4.t2", "row 1"), gap("unidentified-document", "")],
      doc,
    );
    expect(groups.map((g) => [g.kind, g.gaps.length])).toEqual([
      ["unclassified-table", 1],
      ["unidentified-document", 1],
      ["unparsed-row", 2],
    ]);
    expect(groups[2].gaps.map((g) => [g.region, g.detail, g.page])).toEqual([
      ["p4.t1", "row 3", 4],
      ["p4.t2", "row 1", 4],
    ]);
    expect(groups[1].gaps[0].page).toBe(0);
  });

  it("groups no gaps into no groups", () => {
    expect(groupGaps([], doc)).toEqual([]);
  });
});
