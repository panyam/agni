import { describe, it, expect } from "vitest";
import { create } from "@bufbuild/protobuf";
import { TableSchema, TableEncoding, type EncodeTablesRequest, type TabulateRequest } from "@panyam/agni-client/gen/agni/v1/webapi/tables_pb";
import { CheckDesignResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/checks_pb";
import { type LengthsOptions, type SavedTable, type TableAnswer, type TableClient, type TablesState, TablesPresenter, lengthPatterns, measuredLengths, nextOrder } from "./tables.js";

// The tests here cover agni issues 898 and 956: the panel shows Tabulate's tables for an answer the
// page holds, orders them by asking Tabulate again, and saves through Encode.

const table = (name: string, rows: string[][]) =>
  create(TableSchema, { name, columns: [{ name: "net" }], rows: rows.map((cells) => ({ cells })) });

const answer: TableAnswer = { case: "check", value: create(CheckDesignResponseSchema, {}) };

// harness's has is null for a source with no answer. It is null because undefined would take the
// default.
function harness(has: TableAnswer | null = answer) {
  const tabulated: Partial<TabulateRequest>[] = [];
  const encoded: Partial<EncodeTablesRequest>[] = [];
  const client = {
    tabulate: async (req: Partial<TabulateRequest>) => {
      tabulated.push(req);
      return { tables: [table("findings", [["GND"], ["VCC"]]), table("verdicts", [["GND"]])] };
    },
    encode: async (req: Partial<EncodeTablesRequest>) => {
      encoded.push(req);
      return { files: (req.tables ?? []).map((t) => ({ name: t.name, filename: `${req.stem}.${t.name}.csv`, contentType: "text/csv", content: new Uint8Array([1]) })) };
    },
  } as unknown as TableClient;
  let state: TablesState | undefined;
  const saved: SavedTable[] = [];
  const p = new TablesPresenter(
    client,
    { setState: (s) => (state = s) },
    { answer: async () => ({ answer: has ?? undefined, label: "Checks", stem: "gateway", reason: "Run the checks first." }) },
    (f) => saved.push(f),
  );
  return { p, tabulated, encoded, saved, state: () => state! };
}

describe("TablesPresenter", () => {
  it("shows the tables Tabulate projects from the source's answer", async () => {
    const h = harness();
    await h.p.show("checks");
    expect(h.tabulated).toHaveLength(1);
    expect(h.tabulated[0].answer).toBe(answer);
    expect(h.state().tables.map((t) => t.name)).toEqual(["findings", "verdicts"]);
    expect(h.state().active).toBe(0);
    expect(h.state().error).toBe("");
  });

  it("says why when the source has no answer yet, and asks Tabulate nothing", async () => {
    const h = harness(null);
    await h.p.show("checks");
    expect(h.tabulated).toHaveLength(0);
    expect(h.state().tables).toEqual([]);
    expect(h.state().error).toBe("Run the checks first.");
  });

  it("orders by asking Tabulate again, ascending and then descending", async () => {
    const h = harness();
    await h.p.show("checks");
    await h.p.sortBy("net");
    await h.p.sortBy("net");
    expect(h.tabulated.slice(1).map((r) => r.orderBy)).toEqual([["net"], ["-net"]]);
    expect(h.tabulated.slice(1).every((r) => r.answer === answer)).toBe(true);
    expect(h.state().orderBy).toBe("-net");
  });

  it("saves the table on screen through Encode as csv, named for the design", async () => {
    const h = harness();
    await h.p.show("checks");
    h.p.select(1);
    await h.p.saveActive();
    expect(h.encoded).toHaveLength(1);
    expect(h.encoded[0].encoding).toBe(TableEncoding.CSV);
    expect(h.encoded[0].stem).toBe("gateway");
    expect(h.encoded[0].tables?.map((t) => t.name)).toEqual(["verdicts"]);
    expect(h.saved.map((f) => f.filename)).toEqual(["gateway.verdicts.csv"]);
  });

  it("saves only the named tables of an answer", async () => {
    const h = harness();
    expect(await h.p.saveAnswer(answer, "gateway", ["findings"])).toBe("");
    expect(h.encoded[0].tables?.map((t) => t.name)).toEqual(["findings"]);
  });

  // A diff link that paired near-renames ticks the option before the comparison is shown, and asks
  // nothing until the panel shows it (agni issue 1126).
  it("sets near-renames for the comparison without asking for its tables", async () => {
    const h = harness();
    h.p.setNearRenames(true);
    expect(h.state().compare.nearRenames).toBe(true);
    expect(h.tabulated).toHaveLength(0);
  });

  it("clears a comparison's tables when the comparison closes, and keeps others", async () => {
    const h = harness();
    await h.p.show("compare");
    h.p.setCompareOpen(false);
    expect(h.state().tables).toEqual([]);
    expect(h.state().source).toBe("");
    await h.p.show("checks");
    h.p.setCompareOpen(false);
    expect(h.state().tables).toHaveLength(2);
  });
});

// agni issue 2028: the Lengths source hands the answer what was typed, keeps what the answer says it
// measured, and shows its note.
describe("TablesPresenter lengths", () => {
  it("asks for the nets typed and keeps the nets the answer measured", async () => {
    const asked: LengthsOptions[] = [];
    let state: TablesState | undefined;
    const client = { tabulate: async () => ({ tables: [table("lengths", [["/USB Hub/USBC4_D+"]])] }) } as unknown as TableClient;
    const p = new TablesPresenter(
      client,
      { setState: (s) => (state = s) },
      {
        answer: async (_source, _compare, lengths) => {
          asked.push(lengths);
          return { answer, label: "Lengths of 1 net(s)", stem: "jetson-lengths", note: "NOPE names no net.", lengths: { ...lengths, nets: "/USB Hub/USBC4_D+" } };
        },
      },
    );
    await p.measureLengths({ nets: "", reference: "" });
    expect(asked).toEqual([{ nets: "", reference: "" }]);
    expect(state!.source).toBe("lengths");
    expect(state!.lengths.nets).toBe("/USB Hub/USBC4_D+");
    expect(state!.note).toBe("NOPE names no net.");
    expect(state!.tables.map((t) => t.name)).toEqual(["lengths"]);
  });

  // agni issue 2061: Properties measures a net with its differential partner, the net as reference.
  it("measures a net's pair against the net, and fills in the nets the answer measured", async () => {
    const asked: LengthsOptions[] = [];
    let state: TablesState | undefined;
    const client = { tabulate: async () => ({ tables: [table("lengths", [["USB_N"], ["USB_P"]])] }) } as unknown as TableClient;
    const p = new TablesPresenter(
      client,
      { setState: (s) => (state = s) },
      {
        answer: async (_source, _compare, lengths) => {
          asked.push(lengths);
          return { answer, label: "Lengths of 2 net(s)", stem: "s", lengths: measuredLengths(lengths, [{ net: "USB_N" }, { net: "USB_P" }]) };
        },
      },
    );
    await p.measurePair("USB_P");
    expect(asked).toEqual([{ nets: "USB_P", reference: "USB_P", partners: true }]);
    expect(state!.source).toBe("lengths");
    expect(state!.lengths).toEqual({ nets: "USB_N, USB_P", reference: "USB_P" });
  });

  it("keeps the nets typed when no partner was asked for", () => {
    expect(measuredLengths({ nets: "*USB*", reference: "" }, [{ net: "USB_N" }, { net: "USB_P" }])).toEqual({ nets: "*USB*", reference: "" });
  });

  it("splits the nets on commas only, since a net name may hold a space", () => {
    expect(lengthPatterns(" /USB Hub/USBC4_D+ , *PCIE*TX*,, ")).toEqual(["/USB Hub/USBC4_D+", "*PCIE*TX*"]);
  });
});

describe("nextOrder", () => {
  it("goes ascending, then descending, then ascending on another column", () => {
    expect(nextOrder("", "net")).toBe("net");
    expect(nextOrder("net", "net")).toBe("-net");
    expect(nextOrder("-net", "net")).toBe("net");
    expect(nextOrder("net", "rule")).toBe("rule");
  });
});
