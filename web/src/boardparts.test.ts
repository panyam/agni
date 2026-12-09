import { describe, it, expect } from "vitest";
import { Code, ConnectError } from "@connectrpc/connect";
import { create, toBinary, type DescMessage, type MessageShape } from "@bufbuild/protobuf";
import { BoardFeatureSchema, PackedKeysSchema, PackedSheetSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import { BoardFeatureSetSchema, BoardLayerPartsSchema, BoardOutlineSchema, BoardPartCatalogSchema, LayerKeysSchema, PartRefSchema, type PartRef } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { fetchPart, pageReadsParts, partsFeatures, partsFor, partsHalves, type PartsSource } from "./boardparts.js";
import type { PartCache } from "./partcache.js";

async function sha256(b: Uint8Array): Promise<string> {
  const d = await crypto.subtle.digest("SHA-256", new Uint8Array(b));
  return "sha256:" + [...new Uint8Array(d)].map((x) => x.toString(16).padStart(2, "0")).join("");
}

// A store of parts behind a fake /parts/ server that wants the token minted for each hash.
async function store() {
  const parts = new Map<string, Uint8Array>();
  const tokens: Record<string, string> = {};
  const asked: string[] = [];
  const put = async <D extends DescMessage>(schema: D, m: MessageShape<D>): Promise<PartRef> => {
    const b = toBinary(schema, m);
    const hash = await sha256(b);
    parts.set(hash, b);
    tokens[hash] = `t-${hash.slice(7, 15)}`;
    return create(PartRefSchema, { hash, size: BigInt(b.length), type: `application/x-protobuf; messageType=${schema.typeName}` });
  };
  const fetch: typeof globalThis.fetch = async (input) => {
    const url = new URL(String(input), "http://host");
    const hash = url.pathname.slice("/parts/".length);
    asked.push(hash);
    const b = parts.get(hash);
    if (!b) return new Response("not found", { status: 404 });
    if (url.searchParams.get("t") !== tokens[hash]) return new Response("forbidden", { status: 403 });
    return new Response(b.slice(), { status: 200 });
  };
  return { parts, tokens, asked, put, fetch };
}

describe("a board read from its parts", () => {
  it("answers each asked layer once, in the order asked, with its keys put back", async () => {
    const s = await store();
    const layer = async (name: string, op: number) => {
      const geometry = await s.put(PackedSheetSchema, create(PackedSheetSchema, { layer: name, primitives: new Uint8Array([op]) }));
      const keys = await s.put(LayerKeysSchema, create(LayerKeysSchema, { layer: name, keys: create(PackedKeysSchema, { strings: [`${name}-net`] }) }));
      const features = await s.put(BoardFeatureSetSchema, create(BoardFeatureSetSchema, { layer: name, features: [create(BoardFeatureSchema, { layer: name })] }));
      return create(BoardLayerPartsSchema, { layer: name, geometry, keys, features });
    };
    const cat = create(BoardPartCatalogSchema, {
      layers: [await layer("F.Cu", 1), await layer("B.Cu", 2), create(BoardLayerPartsSchema, { layer: "Pours" })],
      outline: await s.put(BoardOutlineSchema, create(BoardOutlineSchema, { paths: [] })),
      unitsPerMm: 1000,
    });
    const src: PartsSource = { cat, tokens: s.tokens, fetch: s.fetch, base: "/parts" };

    expect(partsFor(cat, ["B.Cu", "F.Cu", "B.Cu", "no such layer"]).map((lp) => lp.layer)).toEqual(["B.Cu", "F.Cu"]);
    const got = await partsHalves(src, ["B.Cu", "F.Cu", "B.Cu", "Pours"], false);
    expect(got.sheets.map((c) => [c.layer, c.primitives[0], c.keyColumns?.strings[0]])).toEqual([
      ["B.Cu", 2, "B.Cu-net"],
      ["F.Cu", 1, "F.Cu-net"],
    ]);
    expect(got.stack).toBeUndefined();
    expect(s.asked.length).toBe(4);

    const features = await partsFeatures(src, ["F.Cu"], false);
    expect(features.features.map((f) => f.layer)).toEqual(["F.Cu"]);
    expect(features.unitsPerMm).toBe(1000);
  });

  it("throws NotFound for a part the server refuses, so the viewer asks for the catalog again", async () => {
    const s = await store();
    const geometry = await s.put(PackedSheetSchema, create(PackedSheetSchema, { layer: "F.Cu" }));
    const cat = create(BoardPartCatalogSchema, { layers: [create(BoardLayerPartsSchema, { layer: "F.Cu", geometry })] });
    const expired = { ...s.tokens, [geometry.hash]: "expired" };
    const err = await partsHalves({ cat, tokens: expired, fetch: s.fetch, base: "/parts" }, ["F.Cu"], false).catch((e) => e);
    expect(err).toBeInstanceOf(ConnectError);
    expect((err as ConnectError).code).toBe(Code.NotFound);
  });

  it("reads a part it fetched before from the part cache, after its token changes", async () => {
    const s = await store();
    const ref = await s.put(PackedSheetSchema, create(PackedSheetSchema, {}));
    const held = new Map<string, ArrayBuffer>();
    const cache: PartCache = {
      get: async (r) => held.get(r.hash),
      put: async (r, b) => void held.set(r.hash, b),
    };
    await fetchPart({ tokens: s.tokens, fetch: s.fetch, base: "/parts", cache }, ref, PackedSheetSchema);
    expect(s.asked).toEqual([ref.hash]);

    // A restarted server signs with a new key, so every token, and every part URL, changes.
    s.tokens[ref.hash] = "t-after-restart";
    await fetchPart({ tokens: s.tokens, fetch: s.fetch, base: "/parts", cache }, ref, PackedSheetSchema);
    expect(s.asked).toEqual([ref.hash]);

    // With no cache the page fetches the part again.
    await fetchPart({ tokens: s.tokens, fetch: s.fetch, base: "/parts", cache: null }, ref, PackedSheetSchema);
    expect(s.asked).toEqual([ref.hash, ref.hash]);
  });

  // agni issue 2320: parts are the default, so a server keeps no compressed copies of the board rpcs'
  // answers for a viewer, and ?parts=0 reads through the rpcs.
  it("reads parts unless the page asks for the rpcs with ?parts=0", () => {
    expect(pageReadsParts("")).toBe(true);
    expect(pageReadsParts("?board=x")).toBe(true);
    expect(pageReadsParts("?parts=1")).toBe(true);
    expect(pageReadsParts("?board=x&parts=1")).toBe(true);
    expect(pageReadsParts("?parts=0")).toBe(false);
    expect(pageReadsParts("?board=x&parts=0")).toBe(false);
  });
});
