import { describe, expect, it } from "vitest";
import { create } from "@bufbuild/protobuf";
import { BoardFeatureSchema, BoardFeature_Kind } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { PolylineSchema, PointSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_pb";
import { GetBoardFeaturesResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { featureSet } from "./measurefeatures.js";
import { MAX_PAIRED, partGaps } from "./partdistance.js";

// The board stdlib/relations/partdistance_test.go places, in micrometres: U1 and C1 side by side with
// courtyards, and R9 above U1 with none.
function board() {
  const pad = (ref: string, pin: string, x: number, y: number, s: number) =>
    create(BoardFeatureSchema, { kind: BoardFeature_Kind.PAD, layer: "F.Cu", refDes: ref, pin, ax: BigInt(x), ay: BigInt(y), sizeX: BigInt(s), sizeY: BigInt(s), shape: "rect" });
  const yard = (ref: string, x0: number, y0: number, x1: number, y1: number) =>
    create(BoardFeatureSchema, {
      kind: BoardFeature_Kind.COURTYARD,
      layer: "F.CrtYd",
      refDes: ref,
      paths: [create(PolylineSchema, { points: [[x0, y0], [x1, y0], [x1, y1], [x0, y1], [x0, y0]].map(([x, y]) => create(PointSchema, { x: BigInt(x), y: BigInt(y) })) })],
    });
  return featureSet(
    create(GetBoardFeaturesResponseSchema, {
      unitsPerMm: 1000,
      features: [
        pad("U1", "1", -1000, 0, 1000),
        pad("U1", "2", 1000, 0, 1000),
        pad("C1", "1", 4500, 0, 600),
        pad("C1", "2", 5500, 0, 600),
        pad("R9", "1", -500, 10000, 600),
        pad("R9", "2", 500, 10000, 600),
        yard("U1", -2000, -1000, 2000, 1000),
        yard("C1", 4000, -500, 6000, 500),
      ],
    }),
  );
}

describe("partGaps (agni issue 2177)", () => {
  const set = board();

  it("gives two parts' centres, their copper gap and their courtyard gap, as board.part_distance does", () => {
    const [g] = partGaps(set, ["U1", "C1"]);
    expect(g.from).toBe("U1");
    expect(g.to).toBe("C1");
    expect(g.centre).toBeCloseTo(5, 9);
    expect(g.copper).toBeCloseTo(2.7, 9);
    expect(g.courtyard).toBeCloseTo(2, 9);
  });

  it("gives every pair of three, and no courtyard gap where a part has none", () => {
    const gaps = partGaps(set, ["C1", "R9", "U1"]);
    expect(gaps.map((g) => `${g.from}-${g.to}`)).toEqual(["C1-R9", "C1-U1", "R9-U1"]);
    const r9 = gaps.find((g) => g.from === "R9")!;
    expect(r9.centre).toBeCloseTo(10, 9);
    expect(r9.copper).toBeCloseTo(9.2, 9);
    expect(r9.courtyard).toBeNull();
  });

  it("leaves out a part the board does not place, and measures nothing past MAX_PAIRED", () => {
    expect(partGaps(set, ["U1", "X99"])).toEqual([]);
    expect(partGaps(set, ["U1", "C1", "X99"])).toHaveLength(1);
    const refs = Array.from({ length: MAX_PAIRED + 1 }, (_, i) => `R${i + 1}`);
    const row = featureSet(
      create(GetBoardFeaturesResponseSchema, {
        unitsPerMm: 1000,
        features: refs.map((ref, i) => create(BoardFeatureSchema, { kind: BoardFeature_Kind.PAD, layer: "F.Cu", refDes: ref, pin: "1", ax: BigInt(i * 2000), sizeX: 500n, sizeY: 500n, shape: "rect" })),
      }),
    );
    expect(partGaps(row, refs.slice(0, MAX_PAIRED))).toHaveLength((MAX_PAIRED * (MAX_PAIRED - 1)) / 2);
    expect(partGaps(row, refs)).toEqual([]);
  });
});
