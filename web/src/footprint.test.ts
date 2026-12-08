import { describe, it, expect } from "vitest";
import { create } from "@bufbuild/protobuf";
import { GetBoardFeaturesResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { boardParts, footprintRows, imperialCode } from "./footprint.js";

// agni issue 2173: Properties reads each part's footprint size from the host's answer.
describe("boardParts", () => {
  it("reads sizes, side and height, and a missing courtyard or height as null", () => {
    const parts = boardParts(
      create(GetBoardFeaturesResponseSchema, {
        parts: [
          { refDes: "R119", side: "front", lengthMm: 1.55, widthMm: 0.64, courtyardLengthMm: 1.85, courtyardWidthMm: 0.94 },
          { refDes: "U6", side: "back", lengthMm: 3.4, widthMm: 3.2, heightMm: 1.04 },
        ],
      }),
    );
    expect(parts).toEqual([
      { ref: "R119", side: "front", pads: [1.55, 0.64], courtyard: [1.85, 0.94], heightMm: null },
      { ref: "U6", side: "back", pads: [3.4, 3.2], courtyard: null, heightMm: 1.04 },
    ]);
  });
});

describe("imperialCode", () => {
  it("reads KiCad's chip size pair, with a library or a suffix", () => {
    expect(imperialCode("R_0402_1005Metric")).toBe("0402 (1005 metric)");
    expect(imperialCode("antmicro-footprints:C_0603_1608Metric")).toBe("0603 (1608 metric)");
    expect(imperialCode("LED_0603_1608Metric_G")).toBe("0603 (1608 metric)");
  });

  it("gives null for a name with no pair", () => {
    expect(imperialCode("SOT-23-6")).toBeNull();
    expect(imperialCode("Vishay_PowerPAK_1212-8_Single")).toBeNull();
    expect(imperialCode("R_10402_1005Metric")).toBeNull();
  });
});

describe("footprintRows", () => {
  it("writes only the footprint's name where nothing measures it", () => {
    expect(footprintRows("SOT-23-6", undefined)).toEqual([{ label: "footprint", value: "SOT-23-6" }]);
    expect(footprintRows("", undefined)).toEqual([]);
  });

  it("says why there is no size", () => {
    expect(footprintRows("", null)).toEqual([{ label: "size", value: "measuring…" }]);
    expect(footprintRows("", "unopened")).toEqual([{ label: "size", value: "open the board to measure it" }]);
    expect(footprintRows("", "unplaced")).toEqual([{ label: "size", value: "the board does not place it" }]);
  });
});
