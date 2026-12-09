// A board asked for one layer at a time arrives as chunks (agni issue 2010). Each chunk is a packed
// sheet of its own, with its own primitive indices, its own origin and its own string tables. The
// canvas draws and picks a board in one pack order, and that order interleaves layers: every zone,
// then the pick areas, then each copper layer, then through copper and artwork. So the chunks merge
// back into one packed sheet in that order. Each chunk's runs say where its stretches of primitives
// and labels sit in the whole board's order, and sorting every run by start lays them out exactly as
// the whole board packs them. Picking, highlighting and drawing then read one sheet, as before.

import { create } from "@bufbuild/protobuf";
import {
  PackedKeysSchema,
  PackedLabelRunsSchema,
  PackedLabelsSchema,
  PackedSheetSchema,
  type PackedLabelRuns,
  type BoardLayerRow,
  type PackedSheet,
} from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";

// OTHER_CHUNK names the chunk holding what no layer row hides (render.OtherChunk). A board view asks
// for it with its first layers.
export const OTHER_CHUNK = "(other)";

// everyChunk names the chunks that draw rows: "(other)", and each row's own chunk. The Pours and
// Zones rows hide groups of the copper layers' chunks, so they hold none of their own.
export function everyChunk(rows: readonly BoardLayerRow[]): string[] {
  return [OTHER_CHUNK, ...rows.filter((r) => r.kind !== "pours" && r.kind !== "zones").map((r) => r.name)];
}

// shownChunks names the chunks a board drawn with hidden rows needs: "(other)", and each shown row's
// own chunk.
export function shownChunks(rows: readonly BoardLayerRow[], hidden: ReadonlySet<string>): string[] {
  return everyChunk(rows.filter((r) => !hidden.has(r.name)));
}

const RECORD = 12; // bytes per primitive record (packed.ts PRIMITIVE_RECORD_SIZE)
const KEY_WORDS = 7; // primitive, ref_des, net, net_id, pin, bus_id, placement
const LABEL_WORDS = 11; // x, y, height, rotation_deg, max_width, width, text, justify, color, group, mirror

// Origin is the corner a merged board's vertices are relative to.
export interface Origin {
  x: bigint;
  y: bigint;
}

// boardOrigin is the corner the chunks' vertices start from: the least origin among the chunks that
// draw anything. It matches the whole board's origin, so a merged board lines up with a whole one.
export function boardOrigin(chunks: readonly PackedSheet[]): Origin | null {
  let o: Origin | null = null;
  for (const c of chunks) {
    if (c.vertices.byteLength === 0) continue;
    o = o ? { x: c.originX < o.x ? c.originX : o.x, y: c.originY < o.y ? c.originY : o.y } : { x: c.originX, y: c.originY };
  }
  return o;
}

// words views bytes as little-endian u32 words, copying when the bytes are not 4-byte aligned.
function words(bytes: Uint8Array | undefined): DataView {
  const b = bytes ?? new Uint8Array();
  return new DataView(b.buffer, b.byteOffset, b.byteLength);
}

// strings interns a merged string table, with "" at index 0 as the packer writes it.
class Strings {
  readonly list: string[] = [""];
  private readonly at = new Map<string, number>([["", 0]]);
  index(s: string): number {
    let i = this.at.get(s);
    if (i === undefined) {
      i = this.list.length;
      this.list.push(s);
      this.at.set(s, i);
    }
    return i;
  }
}

interface Piece {
  start: number;
  chunk: number;
  first: number;
  count: number;
}

function pieces(chunks: readonly PackedSheet[], runsOf: (c: PackedSheet) => readonly { start: number; count: number }[]): Piece[] {
  const out: Piece[] = [];
  chunks.forEach((c, chunk) => {
    let first = 0;
    for (const r of runsOf(c)) {
      out.push({ start: r.start, chunk, first, count: r.count });
      first += r.count;
    }
  });
  return out.sort((a, b) => a.start - b.start);
}

// mergeBoardChunks merges a board's chunks into one packed sheet in the whole board's order, relative
// to origin (boardOrigin's by default). A viewer that adds a chunk later passes the origin it merged
// with first, so a remembered view still points at the same place. The chunks may come in any order.
export function mergeBoardChunks(chunks: readonly PackedSheet[], origin?: Origin): PackedSheet {
  const base = origin ?? boardOrigin(chunks) ?? { x: 0n, y: 0n };
  const prims = pieces(chunks, (c) => c.runs);
  const labelPieces = pieces(chunks, (c) => c.labelRuns);

  let nPrims = 0;
  let nVerts = 0;
  for (const p of prims) {
    const rec = words(chunks[p.chunk].primitives);
    nPrims += p.count;
    for (let i = p.first; i < p.first + p.count; i++) nVerts += rec.getUint32(i * RECORD + 8, true);
  }
  const records = new Uint8Array(nPrims * RECORD);
  const out = new DataView(records.buffer);
  const vertices = new Int32Array(nVerts * 2);
  const keyStrings = new Strings();
  const keyRecords: number[] = [];

  // Each chunk's keys, by the chunk's own primitive index.
  const keysOf = chunks.map((c) => {
    const w = words(c.keyColumns?.records);
    const m = new Map<number, number>();
    for (let k = 0; k * KEY_WORDS * 4 < w.byteLength; k++) m.set(w.getUint32(k * KEY_WORDS * 4, true), k);
    return { w, m, strs: c.keyColumns?.strings ?? [] };
  });

  let prim = 0;
  let vert = 0;
  for (const p of prims) {
    const c = chunks[p.chunk];
    const rec = words(c.primitives);
    const vs = words(c.vertices);
    const dx = Number(c.originX - base.x);
    const dy = Number(c.originY - base.y);
    const keys = keysOf[p.chunk];
    for (let i = p.first; i < p.first + p.count; i++, prim++) {
      const at = i * RECORD;
      const first = rec.getUint32(at + 4, true);
      const count = rec.getUint32(at + 8, true);
      out.setUint8(prim * RECORD, rec.getUint8(at));
      out.setUint8(prim * RECORD + 1, rec.getUint8(at + 1));
      out.setUint16(prim * RECORD + 2, rec.getUint16(at + 2, true), true);
      out.setUint32(prim * RECORD + 4, vert, true);
      out.setUint32(prim * RECORD + 8, count, true);
      for (let v = first; v < first + count; v++, vert++) {
        vertices[vert * 2] = vs.getInt32(v * 8, true) + dx;
        vertices[vert * 2 + 1] = vs.getInt32(v * 8 + 4, true) + dy;
      }
      const k = keys.m.get(i);
      if (k !== undefined) {
        const w = (j: number) => keys.w.getUint32((k * KEY_WORDS + j) * 4, true);
        const s = (j: number) => keyStrings.index(keys.strs[w(j)] ?? "");
        keyRecords.push(prim, s(1), s(2), s(3), s(4), s(5), w(6));
      }
    }
  }

  const labelStrings = new Strings();
  const labelRecords: number[] = [];
  const labelRuns: { label: number; runs: PackedLabelRuns["runs"] }[] = [];
  // Each label's kind goes with it, so the merged board shows, hides or thins its text as the whole
  // board does (agni issue 2251).
  const labelKinds: number[] = [];
  let label = 0;
  for (const p of labelPieces) {
    const c = chunks[p.chunk];
    const w = words(c.labelColumns?.records);
    const strs = c.labelColumns?.strings ?? [];
    const runsByLabel = new Map((c.labelColumns?.runs ?? []).map((r) => [r.label, r.runs]));
    const kinds = c.labelColumns?.kinds ?? [];
    const dx = Number(c.originX - base.x);
    const dy = Number(c.originY - base.y);
    for (let i = p.first; i < p.first + p.count; i++, label++) {
      const u = (j: number) => w.getUint32((i * LABEL_WORDS + j) * 4, true);
      const s = (j: number) => w.getInt32((i * LABEL_WORDS + j) * 4, true);
      const str = (j: number) => labelStrings.index(strs[u(j)] ?? "");
      labelRecords.push(s(0) + dx, s(1) + dy, s(2), s(3), s(4), s(5), str(6), str(7), str(8), u(9), u(10));
      const runs = runsByLabel.get(i);
      if (runs) labelRuns.push({ label, runs });
      labelKinds.push(labelStrings.index(strs[kinds[i] ?? 0] ?? ""));
    }
  }

  const head = chunks[0];
  return create(PackedSheetSchema, {
    sheetId: head?.sheetId ?? "board",
    layoutVersion: head?.layoutVersion ?? 0,
    originX: base.x,
    originY: base.y,
    vertices: new Uint8Array(vertices.buffer),
    primitives: records,
    fontFamily: head?.fontFamily ?? "",
    groupColors: head?.groupColors ?? [],
    groupAlphas: head?.groupAlphas ?? [],
    backgroundColor: head?.backgroundColor ?? "",
    unitsPerMm: head?.unitsPerMm ?? 0,
    keyColumns: create(PackedKeysSchema, { strings: keyStrings.list, records: u32Bytes(keyRecords) }),
    labelColumns: create(PackedLabelsSchema, {
      strings: labelStrings.list,
      records: u32Bytes(labelRecords),
      runs: labelRuns.map((r) => create(PackedLabelRunsSchema, r)),
      kinds: labelKinds.some((k) => labelStrings.list[k]) ? labelKinds : [],
    }),
  });
}

// u32Bytes writes words as little-endian u32s. A negative word, a rebased coordinate, keeps its
// two's-complement bits, which the reader decodes as an int32.
function u32Bytes(ws: readonly number[]): Uint8Array {
  const b = new Uint8Array(ws.length * 4);
  const v = new DataView(b.buffer);
  ws.forEach((w, i) => v.setUint32(i * 4, w >>> 0, true));
  return b;
}
