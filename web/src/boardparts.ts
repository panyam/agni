// Reads a board from its parts (agni issues 2196 and 2237). GetParts answers the board's catalog, which names
// each layer's geometry, keys and features, the stack and its keys, the outline and the footprints,
// each by the hash of its bytes. The page fetches a part from /parts/{hash} with the token the catalog
// came with, through tsappkit's fetchBlob, and decodes it as the message its ref names. The parts hold
// what GetBoardLayers, GetBoardKeys and GetBoardFeatures answer, so these functions answer the same
// shapes and the viewer draws the same board either way.
//
// A part is immutable under its hash, so the page's part cache (partcache.ts) answers a part any open
// fetched before, under fresh tokens too, and two boards that share a layer share its part.

import { Code, ConnectError } from "@connectrpc/connect";
import { create, fromBinary, type DescMessage, type MessageShape } from "@bufbuild/protobuf";
import { BlobFetchError, fetchBlob } from "@panyam/tsappkit";
import { BoardStackKeysSchema, BoardStackViewSchema, PackedSheetSchema, type BoardStackView, type PackedSheet } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import {
  BoardFeatureSetSchema,
  BoardFootprintsSchema,
  BoardOutlineSchema,
  GetBoardFeaturesResponseSchema,
  LayerKeysSchema,
  type BoardLayerParts,
  type BoardPartCatalog,
  type GetBoardFeaturesResponse,
  type PartRef,
} from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { joinStack } from "./boardstack.js";
import { defaultPartCache, type PartCache } from "./partcache.js";

// PARTS_PARAM is the query parameter that chooses how the viewer reads a board and its sheets.
export const PARTS_PARAM = "parts";

// pageReadsParts reports whether the page at search reads its board and sheets from their parts. It
// does unless the page asks for the rpcs with ?parts=0 (agni issue 2320). Reading parts, the server
// keeps no compressed copies of GetBoardLayers' answers for the viewer, about 15 MB on the pour
// board. A page whose engine can't reach /parts/, as the browser engine can't, reads through the
// rpcs either way (partsFetch).
export function pageReadsParts(search: string): boolean {
  return new URLSearchParams(search).get(PARTS_PARAM) !== "0";
}

// PartsFetcher is how a page fetches any catalog's parts: the tokens GetParts handed out with the
// catalog, the fetch to use, and where the server serves parts, "/parts". cache answers a part before
// the network: left out, it is the page's own (defaultPartCache), and null reads every part from the
// network.
export interface PartsFetcher {
  tokens: Record<string, string>;
  fetch: typeof globalThis.fetch;
  base: string;
  cache?: PartCache | null;
}

// PartsSource is a board's catalog with what fetches its parts.
export interface PartsSource extends PartsFetcher {
  cat: BoardPartCatalog;
}

// fetchPart reads one part, from the part cache when it holds the part and from the network
// otherwise, and decodes it as schema. A part fetched from the network goes into the cache. A part the
// server refuses or no longer holds throws NotFound, as an rpc does for a key the host no longer
// holds, so the viewer asks for the catalog again: a token expires, and a restarted server holds other
// tokens' key.
export async function fetchPart<D extends DescMessage>(src: PartsFetcher, ref: PartRef, schema: D): Promise<MessageShape<D>> {
  const cache = src.cache === undefined ? defaultPartCache() : src.cache;
  let buf = cache ? await cache.get(ref) : undefined;
  if (!buf) {
    try {
      buf = await fetchBlob(ref, { base: src.base, token: src.tokens[ref.hash], fetch: src.fetch });
    } catch (e) {
      if (e instanceof BlobFetchError && e.kind === "status") throw new ConnectError(`part ${ref.hash}: ${e.message}`, Code.NotFound);
      throw e;
    }
    // The page draws without waiting on the cache's write.
    if (cache) void cache.put(ref, buf);
  }
  return fromBinary(schema, new Uint8Array(buf));
}

// partsFor is the catalog's entries for the named layers, in the order named, each once, as the
// server picks them. A layer the catalog lacks is left out.
export function partsFor(cat: BoardPartCatalog, layers: string[]): BoardLayerParts[] {
  const by = new Map(cat.layers.map((lp) => [lp.layer, lp]));
  const seen = new Set<string>();
  const out: BoardLayerParts[] = [];
  for (const l of layers) {
    const lp = by.get(l);
    if (lp && !seen.has(l)) out.push(lp);
    seen.add(l);
  }
  return out;
}

// partsHalves answers what GetBoardLayers and GetBoardKeys answer together for layers: each chunk
// with its keys put back, and, with stack, the stack joined with what the schematic adds.
export async function partsHalves(src: PartsSource, layers: string[], stack: boolean): Promise<{ sheets: PackedSheet[]; stack: BoardStackView | undefined }> {
  const picked = partsFor(src.cat, layers).filter((lp) => lp.geometry);
  const sheets = await Promise.all(
    picked.map(async (lp) => {
      const [sheet, keys] = await Promise.all([fetchPart(src, lp.geometry!, PackedSheetSchema), lp.keys ? fetchPart(src, lp.keys, LayerKeysSchema) : undefined]);
      return { ...sheet, keyColumns: keys?.keys };
    }),
  );
  let view: BoardStackView | undefined;
  if (stack && src.cat.stack) {
    const [v, keys] = await Promise.all([fetchPart(src, src.cat.stack, BoardStackViewSchema), src.cat.stackKeys ? fetchPart(src, src.cat.stackKeys, BoardStackKeysSchema) : undefined]);
    view = joinStack(v, keys && (keys.bodies.length > 0 || keys.drills.length > 0) ? keys : undefined);
  }
  return { sheets, stack: view };
}

// partsFeatures answers what GetBoardFeatures answers for layers, and with parts, each placed part's
// footprint.
export async function partsFeatures(src: PartsSource, layers: string[], parts: boolean): Promise<GetBoardFeaturesResponse> {
  const [outline, sets, footprints] = await Promise.all([
    src.cat.outline ? fetchPart(src, src.cat.outline, BoardOutlineSchema) : undefined,
    Promise.all(
      partsFor(src.cat, layers)
        .filter((lp) => lp.features)
        .map((lp) => fetchPart(src, lp.features!, BoardFeatureSetSchema)),
    ),
    parts && src.cat.footprints ? fetchPart(src, src.cat.footprints, BoardFootprintsSchema) : undefined,
  ]);
  return create(GetBoardFeaturesResponseSchema, {
    outline: outline?.paths ?? [],
    unitsPerMm: src.cat.unitsPerMm,
    features: sets.flatMap((s) => s.features),
    parts: footprints?.parts ?? [],
  });
}
