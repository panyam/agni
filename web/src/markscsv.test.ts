import { describe, expect, it } from "vitest";
import type { Inventory } from "./properties.js";
import { csvFilename, importNote, listNameOf, matchMark, namesOf, parseCsv, readMarksCsv, sortImport, writeMarksCsv, type CsvRow } from "./markscsv.js";

function inventory(): Inventory {
  return {
    components: new Map([["C38", {}], ["U1", {}], ["TP3", {}]] as [string, never][]),
    nets: new Map([["/Power/USBPD1_HV", {}], ["GND", {}], ["U1", {}]] as [string, never][]),
    pinsOf: new Map([["U1", [{ pin: "1", name: "SDA", net: "GND" }, { pin: "2", name: "", net: "GND" }]]]),
    pinName: new Map(),
    testPoints: new Set(),
    buses: new Map(),
    unexpanded: [],
  };
}

describe("reading a marks CSV (agni issue 2174)", () => {
  it("splits quoted cells that hold commas, quotes and newlines", () => {
    expect(parseCsv('a,"b, c","say ""hi""\nthere"\r\nd\n')).toEqual([["a", "b, c", 'say "hi"\nthere'], ["d"]]);
  });

  it("skips a header and blank rows, trims cells and reads the status", () => {
    const rows = readMarksCsv("Ref,Note\nC38, check its value ,resolved\n\nTP3\n");
    expect(rows).toEqual([
      { line: 2, mark: "C38", note: "check its value", resolved: true },
      { line: 4, mark: "TP3", note: "", resolved: false },
    ]);
  });

  it("keeps a first row that is a typo rather than a header, so the import lists it", () => {
    expect(readMarksCsv("C83,x\nC38\n").map((r) => r.mark)).toEqual(["C83", "C38"]);
  });

  it("writes what it reads back, notes with commas included", () => {
    const rows = [
      { mark: "C38", note: "suspect, check its value", resolved: true },
      { mark: "U1.1", note: 'the "SDA" pin', resolved: false },
    ];
    const text = writeMarksCsv(rows);
    expect(text.split("\n")[0]).toBe("mark,note,status");
    expect(readMarksCsv(text)).toEqual(rows.map((r, i) => ({ line: i + 2, ...r })));
  });

  it("names a list after its file, and a file after its list", () => {
    expect(listNameOf("C:\\reviews\\bring-up.csv")).toBe("bring-up");
    expect(listNameOf("layout review.CSV")).toBe("layout review");
    expect(csvFilename("")).toBe("marks.csv");
    expect(csvFilename("a/b")).toBe("a-b.csv");
  });
});

describe("matching a row to the design (agni issue 2174)", () => {
  const names = namesOf(inventory());

  it("finds a part, a pin and a net whatever their case, spelt as the design spells them", () => {
    expect(matchMark("c38", names)).toEqual({ anchor: { kind: { case: "component", value: "C38" } }, key: "component:C38" });
    expect(matchMark("u1.1", names)?.key).toBe("pin:U1.1");
    expect(matchMark("/power/usbpd1_hv", names)?.key).toBe("net:/Power/USBPD1_HV");
  });

  it("finds a pin by its functional name, and answers its number", () => {
    expect(matchMark("U1.sda", names)?.anchor).toEqual({ kind: { case: "pin", value: { ref: "U1", pin: "1" } } });
  });

  it("takes the part over a net of the same name", () => {
    expect(matchMark("U1", names)?.key).toBe("component:U1");
  });

  it("matches nothing for a misspelt name or a pin of a part the design lacks", () => {
    expect(matchMark("C83", names)).toBeUndefined();
    expect(matchMark("C83.1", names)).toBeUndefined();
  });

  it("sends a known part's pin that is on no net as typed, for the server to judge (agni issue 2720)", () => {
    expect(matchMark("u1.9", names)).toEqual({ anchor: { kind: { case: "pin", value: { ref: "U1", pin: "9" } } }, key: "pin:U1.9" });
  });
});

describe("sorting an import (agni issue 2174)", () => {
  const row = (line: number, mark: string): CsvRow => ({ line, mark, note: "", resolved: false });
  const match = (r: CsvRow) => matchMark(r.mark, namesOf(inventory()));

  it("adds each new anchor once, counts the ones the list has, and lists the ones that match nothing", () => {
    const got = sortImport([row(1, "C38"), row(2, "c38"), row(3, "TP3"), row(4, "C83"), row(5, "GND")], match, new Set(["component:TP3"]));
    expect(got.add.map((m) => m.key)).toEqual(["component:C38", "net:GND"]);
    expect(got.already.map((r) => r.line)).toEqual([2, 3]);
    expect(got.unmatched.map((r) => r.mark)).toEqual(["C83"]);
  });

  it("adds nothing the second time the same file comes in", () => {
    const rows = [row(1, "C38"), row(2, "GND")];
    const first = sortImport(rows, match, new Set());
    const second = sortImport(rows, match, new Set(first.add.map((m) => m.key)));
    expect(second.add).toEqual([]);
    expect(second.already).toHaveLength(2);
  });

  it("says what it did", () => {
    expect(importNote("bring-up", 7, 0, [row(8, "C83")])).toBe("7 marks added to bring-up; 1 matched nothing: line 8 C83.");
    expect(importNote("", 1, 2, [])).toBe("1 mark added to Marks; 2 already marked.");
  });
});
