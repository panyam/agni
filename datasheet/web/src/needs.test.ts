import { describe, expect, it } from "vitest";
import { needRowsFrom, needTarget } from "./needs.js";

// agni's work items become the landing page's rows (agni issue 2578): the maker a spec states, else
// the design's, the checks a part blocks counted, and each board named by its title.
describe("needRowsFrom", () => {
  it("maps agni's work items to rows, in agni's order", () => {
    const rows = needRowsFrom([
      {
        mpn: "SIC437AED-T1-GE3",
        manufacturer: "",
        partMaker: "Vishay",
        symbols: ["VIN", "VOUT"],
        blocked: ["regulator-output-exceeds-abs-max", "supply-exceeds-abs-max"],
        designs: [{ name: "designs/jetson-1-1-3", title: "Jetson AGX Thor baseboard, rev 1.1.3" }],
      },
      { mpn: "NTS0102GT", manufacturer: "NXP", partMaker: "Nexperia", symbols: ["VCCA"], blocked: ["pin-out-of-recommended"], designs: [{ name: "designs/x", title: "" }] },
    ]);
    expect(rows).toEqual([
      { mpn: "SIC437AED-T1-GE3", maker: "Vishay", symbols: ["VIN", "VOUT"], checksBlocked: 2, boards: ["Jetson AGX Thor baseboard, rev 1.1.3"] },
      { mpn: "NTS0102GT", maker: "NXP", symbols: ["VCCA"], checksBlocked: 1, boards: ["designs/x"] },
    ]);
  });
});

// agni issue 2633: a row's link names its maker, so the draft it starts names it from the first save.
describe("needTarget", () => {
  it("opens the part's first parameter with its maker", () => {
    expect(needTarget({ mpn: "SIC437AED-T1-GE3", maker: "Vishay", symbols: ["VIN", "VOUT"], checksBlocked: 2, boards: [] })).toBe("/datasheets/resolve/SIC437AED-T1-GE3/VIN?maker=Vishay");
    expect(needTarget({ mpn: "X1", maker: "", symbols: [], checksBlocked: 0, boards: [] })).toBe("/datasheets/resolve/X1");
  });
});
