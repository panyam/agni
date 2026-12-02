import { describe, expect, it } from "vitest";
import { find, findEntries, isPattern, litCount, matcher, membersOfMatches, score } from "./findindex.js";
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

describe("fuzzy find (agni issue 2052)", () => {
  it("finds a name by its letters in order with gaps", () => {
    expect(labels("usbc4dp")).toEqual(["/USB Hub/USBC4_D+"]);
    expect(labels("usbc4dn")).toEqual(["/USB Hub/USBC4_D-"]);
    expect(labels("usbc0dp")).toEqual(["/USB Debug, PD/USBC0_D_P"]);
  });

  it("ranks a prefix, then a last segment, then a word start, then anywhere, then gaps", () => {
    expect(score("usb", "usb3")).toBe(1);
    expect(score("usbc4", "/USB Hub/USBC4_D+")).toBe(2);
    expect(score("hub", "/USB Hub/USBC4_D+")).toBe(3);
    expect(score("sbc", "/USB Hub/USBC4_D+")).toBe(4);
    expect(score("ub4", "/USB Hub/USBC4_D+")).toBe(5 + 2);
  });

  it("puts a match with fewer gaps first", () => {
    expect(score("usbc4dp", "/USB Hub/USBC4_D+")).toBe(5);
    expect(score("usbd", "/USB Hub/USBC4_D+")).toBeLessThan(score("ubd", "/USB Hub/USBC4_D+") ?? 0);
  });

  it("needs three letters before it matches with gaps", () => {
    expect(score("u5", "U1.5")).toBeNull();
    expect(score("u15", "U1.5")).toBe(5);
  });

  it("lists a gap match after every closer match", () => {
    expect(labels("j3a")).toEqual(["J3.A6"]);
    expect(labels("usbc4")).not.toContain("/USB Debug, PD/USBC0_D_P");
  });

  it("lists gap matches only when no name holds the query (agni issue 2074)", () => {
    const entries = findEntries({
      ...inventory(),
      components: new Map([["J14", { refDes: "J14", value: { input: "" } }], ["J1", { refDes: "J1", value: { input: "" } }]]) as never,
      pinsOf: new Map([
        ["J14", [{ pin: "1", name: "", net: "GND" }]],
        ["J1", [{ pin: "A14", name: "", net: "GND" }, { pin: "4", name: "", net: "GND" }]],
      ]),
    });
    expect(find(entries, "j14").matches.map((m) => m.label)).toEqual(["J14", "J14.1"]);
    expect(find(entries, "j1a14").matches.map((m) => m.label)).toEqual(["J1.A14"]);
  });

  it("matches a pattern as before", () => {
    expect(score("*usbc*_d*", "/USB Hub/USBC4_D+")).toBe(0);
    expect(score("u1", "U12")).toBe(1);
    expect(score("u1?", "U12")).toBe(0);
    expect(score("u1?", "U1")).toBeNull();
  });
});

describe("litCount (agni issue 2052)", () => {
  it("counts a pattern's matches on the sheet on show and on the others", () => {
    expect(litCount("s1", [["s1"], ["s1", "s2"], ["s2"], ["s3", "s2"], []])).toEqual({ here: 2, elsewhere: 2, sheets: 2 });
    expect(litCount("board", [["s1"]])).toEqual({ here: 0, elsewhere: 1, sheets: 1 });
  });
});
