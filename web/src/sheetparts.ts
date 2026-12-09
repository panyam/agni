// Reads a schematic's sheets from their parts (agni issue 2240). GetParts with the sheets kind answers
// a catalog under one layout and symbol source, naming each sheet's packed drawing by the hash of its
// bytes. A part holds what GetSheet answers in PACKED, so the canvas draws the same sheet either way.
// A part is immutable under its hash, so the browser's cache answers a sheet any open fetched before.

import { Code, ConnectError } from "@connectrpc/connect";
import { PackedSheetSchema, type PackedSheet } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import type { MessageInitShape } from "@bufbuild/protobuf";
import type { GetPartsRequestSchema, GetPartsResponse, SheetPart, SheetPartCatalog, SymbolSource } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";
import { fetchPart, type PartsFetcher } from "./boardparts.js";

// pickSheetPart finds sel in cat as the server's GetSheet finds a sheet: by id or name, then by index.
export function pickSheetPart(cat: SheetPartCatalog, sel: string): SheetPart | undefined {
  const found = cat.sheets.find((s) => s.id === sel || s.name === sel);
  if (found) return found;
  if (/^\d+$/.test(sel)) return cat.sheets[Number(sel)];
  return undefined;
}

// PartsClient is the one rpc SheetParts asks.
export interface PartsClient {
  getParts(req: MessageInitShape<typeof GetPartsRequestSchema>): Promise<GetPartsResponse>;
}

interface Catalog extends PartsFetcher {
  cat: SheetPartCatalog;
}

// SheetParts keeps each snapshot's sheet catalogs, one per layout and symbol source, and answers a
// sheet's packed drawing from its part. A part the server refuses or lost drops the catalog, and the
// sheet is asked once more against a fresh one, since a token expires and a restarted server signs
// with another key.
export class SheetParts {
  private catalogs = new Map<string, Promise<Catalog>>();

  constructor(
    private client: PartsClient,
    private fetch: typeof globalThis.fetch,
    private base = "/parts",
  ) {}

  async sheet(snapshot: string, sel: string, layout: string, symbols: SymbolSource): Promise<PackedSheet> {
    const key = `${snapshot}\u0000${layout}\u0000${symbols}`;
    for (let attempt = 0; ; attempt++) {
      let p = this.catalogs.get(key);
      if (!p) {
        p = this.catalog(snapshot, layout, symbols);
        this.catalogs.set(key, p);
      }
      try {
        const c = await p;
        const part = pickSheetPart(c.cat, sel || "0");
        if (!part?.packed) throw new ConnectError(`no sheet ${sel} among this design's sheet parts`, Code.NotFound);
        return await fetchPart(c, part.packed, PackedSheetSchema);
      } catch (e) {
        this.catalogs.delete(key);
        if (attempt > 0 || !(e instanceof ConnectError) || e.code !== Code.NotFound) throw e;
      }
    }
  }

  private async catalog(snapshot: string, layout: string, symbols: SymbolSource): Promise<Catalog> {
    const resp = await this.client.getParts({ snapshot, kind: { case: "sheets", value: { layout, symbols } } });
    if (resp.catalog.case !== "sheets") throw new Error("GetParts answered no sheet catalog");
    return { cat: resp.catalog.value, tokens: resp.tokens, fetch: this.fetch, base: this.base };
  }
}
