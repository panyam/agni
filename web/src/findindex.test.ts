import { describe, expect, it } from "vitest";
import { find, findEntries, isPattern, matcher, membersOfMatches } from "./findindex.js";
import type { Inventory } from "./properties.js";

function inventory(): Inventory {
  const comp = (refDes: string, value: string) => [refDes, { refDes, value: { input: value } }] as const;
  return {
    components: new Map([comp("U1", "STM32"), comp("U12", "TPS62"), comp("R5", "10k"), comp("J3", "USB-C")]) as never,
    nets: new Map([["/USB Hub/USBC4_D+", {}], ["/USB Hub/USBC4_D-", {}], ["/USB Debug, PD/USBC0_D_P", {}], ["GND", {}], ["", {}]]) as never,
    pinsOf: new Map([
      ["U1", [{ pin: "5", name: "SDA", net: "SDA" }, { pin: "6", name: "6", net: "GND" }]],
      ["J3", [{ pin: "A6", name: "", net: "/USB Hub/USBC4_D+" }]],
    ]),
    pinName: new Map(),
    testPoints: new Set(),
    buses: new Map(),
    unexpanded: [],
  };
}

const labels = (q: string) => find(findEntries(inventory()), q).matches.map((m) => m.label);

describe("find (agni issue 2035)", () => {
  it("matches anywhere in a name, ignoring case", () => {
    expect(labels("usbc4")).toEqual(["/USB Hub/USBC4_D-", "/USB Hub/USBC4_D+"]);
  });

  it("ranks a whole-name match, then a prefix, then the rest", () => {
    expect(labels("u1")).toEqual(["U1", "U12", "U1.5", "U1.6"]);
    expect(labels("gnd")).toEqual(["GND"]);
  });

  it("finds a part by its value and a pin by its name, each once", () => {
    expect(labels("10k")).toEqual(["R5 (10k)"]);
    expect(labels("sda")).toEqual(["U1.5 (SDA)"]);
    expect(labels("U1.5")).toEqual(["U1.5"]);
  });

  it("reads * and ? as a pattern over the whole name", () => {
    expect(isPattern("*USBC*_D*")).toBe(true);
    expect(labels("*USBC*_D*")).toEqual(["/USB Hub/USBC4_D-", "/USB Hub/USBC4_D+", "/USB Debug, PD/USBC0_D_P"]);
    expect(labels("U?")).toEqual(["U1"]);
    expect(labels("U1*")).toEqual(["U1", "U12", "U1.5", "U1.6"]);
  });

  it("takes a regex character in a pattern literally", () => {
    const test = matcher("/usb hub/usbc4_d+*")!;
    expect(test("/USB Hub/USBC4_D+")).toBe(true);
    expect(test("/USB Hub/USBC4_DD")).toBe(false);
  });

  it("finds nothing for an empty query and no unnamed net", () => {
    expect(labels("   ")).toEqual([]);
    expect(findEntries(inventory()).filter((e) => e.kind === "net").map((e) => e.text)).not.toContain("");
  });

  it("gathers a pattern's matches into an area's members", () => {
    const r = find(findEntries(inventory()), "*U1*");
    expect(r.pattern).toBe(true);
    expect(membersOfMatches(r.matches)).toEqual({ refs: ["U1", "U12"], pins: ["U1.5", "U1.6"], wires: [] });
  });
});
