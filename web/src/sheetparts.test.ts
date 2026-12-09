import { describe, it, expect } from "vitest";
import { create, toBinary, type DescMessage, type MessageShape } from "@bufbuild/protobuf";
import { PackedSheetSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { GetPartsResponseSchema, PartRefSchema, SheetPartCatalogSchema, SheetPartSchema, SymbolSource, type PartRef } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { pickSheetPart, SheetParts, type PartsClient } from "./sheetparts.js";

async function sha256(b: Uint8Array): Promise<string> {
  const d = await crypto.subtle.digest("SHA-256", new Uint8Array(b));
  return "sha256:" + [...new Uint8Array(d)].map((x) => x.toString(16).padStart(2, "0")).join("");
}

// A /parts/ server whose tokens are minted per round, so a token from an older catalog is refused.
async function server() {
  const parts = new Map<string, Uint8Array>();
  let round = 0;
  const put = async <D extends DescMessage>(schema: D, m: MessageShape<D>): Promise<PartRef> => {
    const b = toBinary(schema, m);
    const hash = await sha256(b);
    parts.set(hash, b);
    return create(PartRefSchema, { hash, size: BigInt(b.length) });
  };
  const fetch: typeof globalThis.fetch = async (input) => {
    const url = new URL(String(input), "http://host");
    const b = parts.get(url.pathname.slice("/parts/".length));
    if (!b) return new Response("not found", { status: 404 });
    if (url.searchParams.get("t") !== `round-${round}`) return new Response("forbidden", { status: 403 });
    return new Response(b.slice(), { status: 200 });
  };
  return { put, fetch, parts, expire: () => round++, round: () => round };
}

describe("sheets read from their parts", () => {
  it("picks a sheet by id, by name, then by index, as GetSheet does", () => {
    const cat = create(SheetPartCatalogSchema, { sheets: [create(SheetPartSchema, { id: "/", name: "root" }), create(SheetPartSchema, { id: "/power", name: "Power" })] });
    expect(pickSheetPart(cat, "/power")?.id).toBe("/power");
    expect(pickSheetPart(cat, "root")?.id).toBe("/");
    expect(pickSheetPart(cat, "1")?.id).toBe("/power");
    expect(pickSheetPart(cat, "7")).toBeUndefined();
    expect(pickSheetPart(cat, "nowhere")).toBeUndefined();
  });

  it("asks for the catalog once, and again only when a part's token is refused", async () => {
    const s = await server();
    const sheets = [
      create(SheetPartSchema, { id: "/", packed: await s.put(PackedSheetSchema, create(PackedSheetSchema, { primitives: new Uint8Array([1]) })) }),
      create(SheetPartSchema, { id: "/power", packed: await s.put(PackedSheetSchema, create(PackedSheetSchema, { primitives: new Uint8Array([2]) })) }),
    ];
    const asked: unknown[] = [];
    const client: PartsClient = {
      getParts: async (req) => {
        asked.push(req.kind);
        const tokens = Object.fromEntries(sheets.map((sh) => [sh.packed!.hash, `round-${s.round()}`]));
        return create(GetPartsResponseSchema, { catalog: { case: "sheets", value: create(SheetPartCatalogSchema, { sheets }) }, tokens });
      },
    };
    const parts = new SheetParts(client, s.fetch);
    expect((await parts.sheet("snapshots/a", "/power", "", SymbolSource.GLYPH)).primitives[0]).toBe(2);
    expect((await parts.sheet("snapshots/a", "", "", SymbolSource.GLYPH)).primitives[0]).toBe(1);
    expect(asked).toEqual([{ case: "sheets", value: { layout: "", symbols: SymbolSource.GLYPH } }]);

    s.expire();
    expect((await parts.sheet("snapshots/a", "/power", "", SymbolSource.GLYPH)).primitives[0]).toBe(2);
    expect(asked.length).toBe(2);
    await expect(parts.sheet("snapshots/a", "/nowhere", "", SymbolSource.GLYPH)).rejects.toThrow(/no sheet/);
  });
});
