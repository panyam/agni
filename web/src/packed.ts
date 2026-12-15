// Decode a tier-2 PackedSheet (geom_packed.proto) into a shape the WebGL renderer can
// upload directly. The proto envelope carries geometry as two opaque byte blobs:
//   - vertices: int32 LE pairs, sheet-relative: [x0,y0,x1,y1,...]
//   - primitives: fixed-width 12-byte LE records
//       kind:u8, group:u8, stroke_um:u16, first_vertex:u32, count:u32
// We keep the int32 vertices as an Int32Array VIEW over the decoded bytes so the same
// backing store goes straight to gl.bufferData without a copy.

import { fromBinary } from "@bufbuild/protobuf";
import { PackedSheetSchema, type PackedKeys, type PackedLabels, type PackedSheet } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";

// DEFAULT_FONT_STACK mirrors render.SchematicFontStack (core/render/style.go). The server sends
// the family list on every sheet, so this is only the fallback for a sheet packed before the field
// existed; it is kept byte-identical so the overlay never lays text out in a different face from
// the SVG backend. Change it only alongside the Go constant.
export const DEFAULT_FONT_STACK = "Arial, 'Liberation Sans', Helvetica, sans-serif";

// Primitive kinds (geom_packed.proto). GL draw modes are mapped in webgl.ts.
export const KIND_LINE_STRIP = 1;
export const KIND_LINE_LOOP = 2;
export const KIND_POINTS = 3;
// Filled areas as a triangle list (WS7-035). Boards need it for copper at true width, pads and via
// barrels, but the kind is generic.
export const KIND_TRIANGLES = 4;

// Primitive groups. Colors are chosen per group in webgl.ts.
export const GROUP_SYMBOL = 0;
export const GROUP_WIRE = 1;
export const GROUP_PIN = 2;
// Sheet-level free graphics: junction dots, no-connect markers, notes (geom sheet.Shapes).
export const GROUP_FREE = 3;
// Synthesized worksheet furniture: page frame, zone-ruler ticks, title-block box/dividers.
export const GROUP_FRAME = 4;
// Board strata (WS7-035), mirroring core/render/packboard.go. The packed board reuses this
// envelope with these groups, so layer visibility is group visibility.
export const GROUP_BOARD_EDGE = 5;
export const GROUP_BOARD_COPPER_FRONT = 6;
export const GROUP_BOARD_COPPER_BACK = 7;
export const GROUP_BOARD_COPPER_INNER = 8;
export const GROUP_BOARD_THROUGH = 9;
export const GROUP_BOARD_HOLE = 10;
export const GROUP_BOARD_SILK = 11;
// Bus trunk/entry (WS7-042), mirroring core/render/pack.go groupBus. It sits after the board
// strata in the shared flat group space and draws as true-width triangle quads (GL can't stroke >1px).
export const GROUP_BUS = 12;
// The cross over a do-not-populate part (agni 1344), mirroring core/render/pack.go groupDNP.
export const GROUP_DNP = 13;
// A board footprint's pick area, by the side the part sits on, mirroring core/render/packboard.go
// groupBoardPickBack and groupBoardPickFront. Nothing draws them and no highlight lights them. A
// click reads them, so a click between a part's pads picks the part (agni issue 1332).
export const GROUP_BOARD_PICK_BACK = 254;
export const GROUP_BOARD_PICK_FRONT = 255;

// pickOnly reports whether a primitive group is a pick area, read by a click and never drawn.
export function pickOnly(group: number): boolean {
  return group === GROUP_BOARD_PICK_BACK || group === GROUP_BOARD_PICK_FRONT;
}

// Width of one packed primitive record in bytes.
export const PRIMITIVE_RECORD_SIZE = 12;

export interface Primitive {
  kind: number;
  group: number;
  firstVertex: number;
  count: number;
  // width is the world width a line's source draws it at (the record's stroke_um), so WebGL can draw
  // a board's outlines as wide as SVG strokes them (agni issue 1486). Absent means a hairline.
  width?: number;
}

export interface PrimitiveKey {
  primitive: number;
  refDes: string;
  net: string;
  // per-instance net id (geom PrimitiveKey.net_id) for a wire primitive, so a highlight can target
  // one of two nets that share a name (WS9); empty when the solve produced no id.
  netId: string;
  // pin designator (e.g. "3") for a pin primitive, so highlights can target a single pin;
  // empty for symbol/wire primitives.
  pin: string;
  // source id (KiCad uuid, geom PrimitiveKey.bus_id) for a bus trunk/entry primitive, so a
  // bus-not-modeled finding highlights its own bus (WS7-042b); empty for every other primitive.
  busId: string;
  // the 1-based index of the symbol placement a symbol, pin or DNP primitive belongs to (geom
  // PrimitiveKey.placement), so two placements of one ref-des light apart (agni issue 1477). 0 or
  // absent on a board and on every primitive no placement drew.
  placement?: number;
}

// A text label in sheet-relative world coordinates (rebased like the vertex blob). The WebGL
// line pipeline draws no glyphs, so labels are rendered by the text overlay (textoverlay.ts).
export interface Label {
  x: number;
  y: number;
  text: string;
  height: number; // world units; the camera scales it to pixels
  rotationDeg: number;
  justify: string; // canonical "<h> <v>"
  color: string; // "#rrggbb"
  maxWidth: number; // world width to condense into (0 = unbounded); see textoverlay
  // width is the world length the run draws at exactly (geom.PackedLabel.width), so a board text
  // covers what its source font covers. 0 or absent means the font's own width.
  width?: number;
  // runs is the text split by its markup, as the engine split it (geom.PackedLabel.runs). Empty
  // means the text draws as one plain run.
  runs: TextRun[];
  // group is the primitive group the label hides with (geom.PackedLabel.group), 0 or absent for a
  // label that always draws.
  group?: number;
  // mirror flips the text left to right about its anchor after rotating it, as a board draws its
  // back-side text (geom.PackedLabel.mirror).
  mirror?: boolean;
  // textKind is a board text's role, "reference", "value", "user" or "gr", which a viewer shows,
  // hides or thins on its own (agni issue 2251). On a schematic it is "cell" for a part's Cell
  // caption (agni issue 2581), and absent on every other label.
  textKind?: string;
  // refDes is the part a placement field belongs to (geom.PackedLabel.ref_des), absent for any other
  // label.
  refDes?: string;
  // fontFamily is the label's own font, such as an xschem code block's Monospace
  // (geom.PackedLabel.font_family, agni issue 154). Absent draws in the sheet's font.
  fontFamily?: string;
}

// TextRun is one piece of a label in one style. kind is geom.TextRun.Kind: 0 plain, 1 overbar,
// 2 subscript, 3 superscript.
export interface TextRun {
  text: string;
  kind: number;
}

// Image is a sheet raster image positioned in world coordinates (x,y = min corner, w/h = span),
// drawn by the overlay above the geometry. href is the data URI built from the packed mime+bytes.
export interface Image {
  x: number;
  y: number;
  w: number;
  h: number;
  href: string;
  rotationDeg: number;
  mirror: boolean;
}

export interface DecodedSheet {
  sheetId: string;
  layoutVersion: number;
  // Sheet min corner. Blob coordinates are relative to this; the renderer works in
  // sheet-local int32 space, so origin is only needed to map back to source units.
  originX: number;
  originY: number;
  // unitsPerMm is how many source units make a millimetre on a board, and 0 or absent on a
  // schematic. A vertex plus the origin, divided by it, is a board position in millimetres (agni
  // issue 133).
  unitsPerMm?: number;
  // int32 LE pairs [x0,y0,x1,y1,...], a view over the decoded vertex bytes.
  vertices: Int32Array;
  primitives: Primitive[];
  keys: PrimitiveKey[];
  labels: Label[];
  images: Image[];
  // Default font-family for the sheet's text, chosen server-side to match the SVG backend.
  fontFamily: string;
  // Geometry colors indexed by primitive group (server-resolved from render.Style), and the
  // page background, so the WebGL renderer colors from the same palette as the SVG backend.
  groupColors: string[];
  // groupAlphas is each group's opacity, indexed like groupColors, 0 or absent for opaque. A
  // board's zones draw as a translucent wash (geom.PackedSheet.group_alphas, agni issue 1334).
  groupAlphas?: number[];
  backgroundColor: string;
}

// Interpret a bytes blob as an Int32Array. The proto decoder does not guarantee the
// Uint8Array is 4-byte aligned into its ArrayBuffer, so copy into a fresh buffer when the
// offset is not aligned (an Int32Array view requires a multiple-of-4 byteOffset).
function asInt32Array(bytes: Uint8Array): Int32Array {
  if (bytes.byteLength % 4 !== 0) {
    throw new Error(`vertices blob length ${bytes.byteLength} is not a multiple of 4`);
  }
  if (bytes.byteOffset % 4 === 0) {
    return new Int32Array(bytes.buffer, bytes.byteOffset, bytes.byteLength / 4);
  }
  const copy = bytes.slice(); // fresh, 0-offset buffer
  return new Int32Array(copy.buffer, 0, copy.byteLength / 4);
}

// Parse the fixed-width primitive records with a DataView (little-endian).
function parsePrimitives(bytes: Uint8Array): Primitive[] {
  if (bytes.byteLength % PRIMITIVE_RECORD_SIZE !== 0) {
    throw new Error(
      `primitives blob length ${bytes.byteLength} is not a multiple of ${PRIMITIVE_RECORD_SIZE}`,
    );
  }
  const view = new DataView(bytes.buffer, bytes.byteOffset, bytes.byteLength);
  const n = bytes.byteLength / PRIMITIVE_RECORD_SIZE;
  const out: Primitive[] = new Array(n);
  for (let i = 0; i < n; i++) {
    const off = i * PRIMITIVE_RECORD_SIZE;
    out[i] = {
      kind: view.getUint8(off + 0),
      group: view.getUint8(off + 1),
      firstVertex: view.getUint32(off + 4, true),
      count: view.getUint32(off + 8, true),
    };
    // Bytes 2..3 are the stroke width in micrometres, and a world unit is a nanometre.
    const um = view.getUint16(off + 2, true);
    if (um > 0) out[i].width = um * 1000;
  }
  return out;
}

// A packed sheet sends its keys and labels as columns, a string table and fixed-width LE records,
// rather than one message each (agni issue 1532). On Jetson's board the messages took about 35 ms to
// decode, and the columns take about 1 ms. render.PackedKeys and render.PackedLabels decode the same
// layout in Go (core/render/packcolumns.go), and both suites decode core/render/testdata's twin.
const KEY_RECORD_WORDS = 7; // primitive, ref_des, net, net_id, pin, bus_id, placement
const LABEL_RECORD_WORDS = 11; // x, y, height, rotation_deg, max_width, width, text, justify, color, group, mirror

// recordWords views a column's records as u32 words. A trailing partial record is dropped.
function recordWords(bytes: Uint8Array | undefined, width: number): { words: DataView; n: number } {
  const b = bytes ?? new Uint8Array();
  return { words: new DataView(b.buffer, b.byteOffset, b.byteLength), n: Math.floor(b.byteLength / (width * 4)) };
}

// decodeKeys turns key columns into one PrimitiveKey per keyed primitive. A string index past the
// table reads as "", as render.PackedKeys reads it.
export function decodeKeys(cols: PackedKeys | undefined): PrimitiveKey[] {
  const strs = cols?.strings ?? [];
  const { words, n } = recordWords(cols?.records, KEY_RECORD_WORDS);
  const w = (i: number, j: number) => words.getUint32((i * KEY_RECORD_WORDS + j) * 4, true);
  const str = (i: number) => strs[i] ?? "";
  const out: PrimitiveKey[] = new Array(n);
  for (let i = 0; i < n; i++) {
    out[i] = { primitive: w(i, 0), refDes: str(w(i, 1)), net: str(w(i, 2)), netId: str(w(i, 3)), pin: str(w(i, 4)), busId: str(w(i, 5)), placement: w(i, 6) };
  }
  return out;
}

// decodeLabels turns label columns into one Label per text, in draw order, with each label's markup
// runs.
export function decodeLabels(cols: PackedLabels | undefined): Label[] {
  const strs = cols?.strings ?? [];
  const { words, n } = recordWords(cols?.records, LABEL_RECORD_WORDS);
  const u = (i: number, j: number) => words.getUint32((i * LABEL_RECORD_WORDS + j) * 4, true);
  const s = (i: number, j: number) => words.getInt32((i * LABEL_RECORD_WORDS + j) * 4, true);
  const str = (i: number) => strs[i] ?? "";
  const out: Label[] = new Array(n);
  for (let i = 0; i < n; i++) {
    out[i] = {
      x: s(i, 0),
      y: s(i, 1),
      height: s(i, 2),
      rotationDeg: s(i, 3),
      maxWidth: s(i, 4),
      width: s(i, 5),
      text: str(u(i, 6)),
      justify: str(u(i, 7)),
      color: str(u(i, 8)),
      group: u(i, 9),
      mirror: u(i, 10) !== 0,
      runs: [],
    };
  }
  for (const r of cols?.runs ?? []) {
    if (r.label < n) out[r.label].runs = r.runs.map((x) => ({ text: x.text, kind: x.kind }));
  }
  for (const f of cols?.fonts ?? []) {
    if (f.label < n && f.fontFamily) out[f.label].fontFamily = f.fontFamily;
  }
  (cols?.kinds ?? []).forEach((k, i) => {
    if (i < n && str(k)) out[i].textKind = str(k);
  });
  (cols?.refDes ?? []).forEach((r, i) => {
    if (i < n && str(r)) out[i].refDes = str(r);
  });
  return out;
}

// toRenderable maps a decoded PackedSheet message into the renderer's upload-ready shape.
// The RPC path (GetSheet) already holds a PackedSheet message, so it calls this directly;
// decodePackedSheet is the binary-blob entry point built on top of it, and the decode tests use it.
export function toRenderable(msg: PackedSheet): DecodedSheet {
  return {
    sheetId: msg.sheetId,
    layoutVersion: msg.layoutVersion,
    originX: Number(msg.originX),
    originY: Number(msg.originY),
    unitsPerMm: msg.unitsPerMm,
    vertices: asInt32Array(msg.vertices),
    primitives: parsePrimitives(msg.primitives),
    keys: decodeKeys(msg.keyColumns),
    labels: decodeLabels(msg.labelColumns),
    images: msg.images.map((im) => ({
      x: im.x,
      y: im.y,
      w: im.w,
      h: im.h,
      href: `data:${im.mime || "image/png"};base64,${bytesToBase64(im.data)}`,
      rotationDeg: im.rotationDeg,
      mirror: im.mirror,
    })),
    fontFamily: msg.fontFamily || DEFAULT_FONT_STACK,
    groupColors: msg.groupColors,
    groupAlphas: msg.groupAlphas,
    backgroundColor: msg.backgroundColor,
  };
}

// bytesToBase64 encodes raw image bytes for a data URI. It works in chunks, so a large image does
// not exceed the argument limit of String.fromCharCode(...spread). btoa is available in browsers
// and Node.
function bytesToBase64(bytes: Uint8Array): string {
  let binary = "";
  const chunk = 0x8000;
  for (let i = 0; i < bytes.length; i += chunk) {
    binary += String.fromCharCode(...bytes.subarray(i, i + chunk));
  }
  return btoa(binary);
}

export function decodePackedSheet(buf: Uint8Array | ArrayBuffer): DecodedSheet {
  const bytes = buf instanceof ArrayBuffer ? new Uint8Array(buf) : buf;
  return toRenderable(fromBinary(PackedSheetSchema, bytes));
}
