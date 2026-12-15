// Interop check against the Go packer (render.PackSheet). Decodes the committed
// sample.pb fixture (produced by `agni render readers/edif/testdata/sample.eds --format pack
// --sheet 0 -o web/sample.pb`, which cmd/agni's TestSamplePBIsWhatThePackerWrites holds it to) and asserts the decoded shape matches the ground-truth content, including the
// sheet-level free graphics (GROUP_FREE) the Go packer now emits from sheet.Shapes. Also
// decodes a hand-built PackedSheet to lock the byte-record parsing independent of the fixture.

import { readFileSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { dirname, join } from "node:path";
import { describe, it, expect } from "vitest";
import { create, toBinary } from "@bufbuild/protobuf";
import { PackedSheetSchema } from "@panyam/agni-client/gen/agni/v1/geom/geom_packed_pb";
import {
  decodePackedSheet,
  KIND_LINE_STRIP,
  KIND_LINE_LOOP,
  KIND_POINTS,
  KIND_TRIANGLES,
  GROUP_SYMBOL,
  GROUP_WIRE,
  GROUP_PIN,
  GROUP_FREE,
  GROUP_FRAME,
  GROUP_BUS,
} from "./packed.js";
import { fromBinary } from "@bufbuild/protobuf";
import { keyColumns, labelColumns } from "./testpacked.js";

const here = dirname(fileURLToPath(import.meta.url));

describe("decodePackedSheet, sample.pb fixture from the Go packer", () => {
  const bytes = readFileSync(join(here, "..", "sample.pb"));
  const sheet = decodePackedSheet(new Uint8Array(bytes));

  it("decodes the sheet header", () => {
    expect(sheet.sheetId).toBe("P1");
    expect(sheet.layoutVersion).toBe(3); // 3 adds a board chunk's layer and runs (agni issue 2010)
    expect(sheet.originX).toBe(1);
    expect(sheet.originY).toBe(2);
  });

  it("exposes int32 vertices as flat pairs", () => {
    expect(sheet.vertices).toBeInstanceOf(Int32Array);
    expect(sheet.vertices.length).toBe(140); // 70 vertices, x/y interleaved
    // First few vertices are the inner frame line's corners, verified against the blob. The page
    // is too small for KiCad's millimetre frame, so the frame scales from A4 (agni issue 1389).
    expect(Array.from(sheet.vertices.slice(0, 6))).toEqual([45, 44, 953, 44, 953, 752]);
  });

  it("parses the fixed-width primitive records", () => {
    expect(sheet.primitives.length).toBe(30);
    // The synthesized worksheet furniture is packed first (behind the schematic): KiCad's two frame
    // lines, then zone-ruler ticks and the title-block box/dividers, all under GROUP_FRAME.
    expect(sheet.primitives[0]).toEqual({
      kind: KIND_LINE_LOOP,
      group: GROUP_FRAME,
      firstVertex: 0,
      count: 4,
    });
    const frame = sheet.primitives.filter((p) => p.group === GROUP_FRAME).length;
    // 2 frame lines + 14 ruler ticks (5 columns and 4 rows, each interior edge on both sides) +
    // 1 title box + 7 dividers. The title-block grid's five rows take four row dividers, and its
    // split Size|Date|Rev and Id rows three column dividers.
    expect(frame).toBe(24);
    // The schematic content still packs after the furniture: wire, free graphic, symbol, pin.
    expect(sheet.primitives.some((p) => p.group === GROUP_WIRE)).toBe(true);
    expect(sheet.primitives.some((p) => p.group === GROUP_FREE && p.kind === KIND_LINE_LOOP)).toBe(true);
    expect(sheet.primitives.some((p) => p.group === GROUP_SYMBOL)).toBe(true);
    expect(sheet.primitives[sheet.primitives.length - 1]).toEqual({
      kind: KIND_POINTS,
      group: GROUP_PIN,
      firstVertex: 69,
      count: 1,
    });
  });

  it("carries the primitive keys (furniture and free graphics carry none)", () => {
    // 30 primitives but 5 keys: wire + 3 symbol + pin. Worksheet furniture and free graphics
    // have no ref_des/net, so they get no key.
    expect(sheet.keys.length).toBe(5);
    const keyed = new Set(sheet.keys.map((k) => k.primitive));
    const framed = sheet.primitives.flatMap((p, i) => (p.group === GROUP_FRAME ? [i] : []));
    expect(framed.some((i) => keyed.has(i))).toBe(false);
  });

  it("decodes the text labels for the overlay", () => {
    // Zone ruler (1..5 x2, A..D x2) = 18, the title block's six filled cells (Sheet, Title, Size,
    // Date, Rev, Id; the Company cell is empty), HELLO, and R1 with its value 10k = 27 labels.
    expect(sheet.labels.length).toBe(27);
    expect(sheet.labels.map((l) => l.text)).toEqual(expect.arrayContaining(["10k", "Rev: ", "Id: 1/1"]));
    const title = sheet.labels.find((l) => l.text === "Title: Sheet 1");
    expect(title).toBeDefined();
    expect(title?.color).toBe("#333333"); // title-block text color, matching the SVG backend
    // R1 is a ref-des field, rotated with its symbol, in the field color.
    const r1 = sheet.labels.find((l) => l.text === "R1");
    expect(r1?.color).toBe("#1560bd");
    // 270, which the overlay draws as rotate(270), the SVG backend's rotate(-90) for the same text.
    expect(r1?.rotationDeg).toBe(270);
  });

  it("decodes the geometry palette and background from the server Style", () => {
    // Indexed by group: 0 symbol, 1 wire, 2 pin, 3 free, 4 frame (render.DefaultStyle).
    expect(sheet.groupColors).toEqual(["#222222", "#0a7d2c", "#dd1111", "#333333", "#8a6d3b"]);
    expect(sheet.backgroundColor).toBe("#fdfdfb");
  });
});

describe("decodePackedSheet, hand-built PackedSheet", () => {
  it("round-trips origin, vertices, and records", () => {
    // Build vertices [10,20, 30,40] as int32 LE.
    const vbuf = new ArrayBuffer(16);
    new Int32Array(vbuf).set([10, 20, 30, 40]);

    // One LINE_STRIP record over both vertices: kind=1, group=1, pad, first=0, count=2.
    const pbuf = new ArrayBuffer(12);
    const pv = new DataView(pbuf);
    pv.setUint8(0, KIND_LINE_STRIP);
    pv.setUint8(1, GROUP_WIRE);
    pv.setUint16(2, 0, true);
    pv.setUint32(4, 0, true);
    pv.setUint32(8, 2, true);

    const msg = create(PackedSheetSchema, {
      sheetId: "S",
      layoutVersion: 7,
      originX: 1000n,
      originY: -2000n,
      vertices: new Uint8Array(vbuf),
      primitives: new Uint8Array(pbuf),
      keyColumns: keyColumns([{ primitive: 0, refDes: "", net: "N1" }, { primitive: 0, refDes: "R2", pin: "1", placement: 4 }]),
    });
    const encoded = toBinary(PackedSheetSchema, msg);

    const sheet = decodePackedSheet(encoded);
    expect(sheet.sheetId).toBe("S");
    expect(sheet.layoutVersion).toBe(7);
    expect(sheet.originX).toBe(1000);
    expect(sheet.originY).toBe(-2000);
    expect(Array.from(sheet.vertices)).toEqual([10, 20, 30, 40]);
    expect(sheet.primitives).toEqual([
      { kind: KIND_LINE_STRIP, group: GROUP_WIRE, firstVertex: 0, count: 2 },
    ]);
    expect(sheet.keys[0]).toEqual({ primitive: 0, refDes: "", net: "N1", netId: "", pin: "", busId: "", placement: 0 });
    // A key carries the placement it was drawn by, so two placements of one ref-des light apart.
    expect(sheet.keys[1]).toEqual({ primitive: 0, refDes: "R2", net: "", netId: "", pin: "1", busId: "", placement: 4 });
  });

  it("decodes a bus triangle primitive in GROUP_BUS (WS7-042)", () => {
    expect(GROUP_BUS).toBe(12);
    // A bus quad: kind=TRIANGLES, group=GROUP_BUS, 6 vertices (two triangles).
    const pbuf = new ArrayBuffer(12);
    const pv = new DataView(pbuf);
    pv.setUint8(0, KIND_TRIANGLES);
    pv.setUint8(1, GROUP_BUS);
    pv.setUint16(2, 0, true);
    pv.setUint32(4, 0, true);
    pv.setUint32(8, 6, true);

    const msg = create(PackedSheetSchema, {
      sheetId: "S",
      primitives: new Uint8Array(pbuf),
      // Sparse palette, where only the bus slot (12) needs a color on a bus sheet.
      groupColors: ["", "", "", "", "", "", "", "", "", "", "", "", "#1a4de0"],
    });
    const sheet = decodePackedSheet(toBinary(PackedSheetSchema, msg));
    expect(sheet.primitives).toEqual([
      { kind: KIND_TRIANGLES, group: GROUP_BUS, firstVertex: 0, count: 6 },
    ]);
    expect(sheet.groupColors[GROUP_BUS]).toBe("#1a4de0");
  });

  it("reads a line's stroke width in micrometres as world nanometres (agni issue 1486)", () => {
    const pbuf = new ArrayBuffer(24);
    const pv = new DataView(pbuf);
    pv.setUint8(0, KIND_LINE_LOOP);
    pv.setUint16(2, 50, true);
    pv.setUint32(8, 4, true);
    pv.setUint8(12, KIND_LINE_STRIP);
    pv.setUint32(16, 4, true);
    pv.setUint32(20, 2, true);
    const sheet = decodePackedSheet(toBinary(PackedSheetSchema, create(PackedSheetSchema, { sheetId: "board", primitives: new Uint8Array(pbuf) })));
    expect(sheet.primitives).toEqual([
      { kind: KIND_LINE_LOOP, group: 0, firstVertex: 0, count: 4, width: 50_000 },
      { kind: KIND_LINE_STRIP, group: 0, firstVertex: 4, count: 2 },
    ]);
  });
});

// The Go packer's twin (core/render/packcolumns_test.go, TestPackedColumnsTwin). Both suites decode
// the same packed sheet and assert the same keys and labels, so the TypeScript decoder cannot drift
// from render.PackedKeys and render.PackedLabels (agni issue 1532, C26).
describe("the packed columns twin", () => {
  const dir = join(here, "..", "..", "core", "render", "testdata");
  const sheet = decodePackedSheet(new Uint8Array(readFileSync(join(dir, "packed_columns_twin.binpb"))));
  const wantKeys = JSON.parse(readFileSync(join(dir, "packed_columns_twin_keys.json"), "utf8")) as Record<string, unknown>[];
  const wantLabels = JSON.parse(readFileSync(join(dir, "packed_columns_twin_labels.json"), "utf8")) as Record<string, unknown>[];

  it("decodes every key field the Go decoder decodes", () => {
    expect(wantKeys.length).toBeGreaterThan(1);
    expect(sheet.keys).toEqual(
      wantKeys.map((k) => ({ primitive: k.primitive ?? 0, refDes: k.refDes ?? "", net: k.net ?? "", netId: k.netId ?? "", pin: k.pin ?? "", busId: k.busId ?? "", placement: k.placement ?? 0 })),
    );
  });

  it("decodes every label field the Go decoder decodes, runs and fonts included", () => {
    expect(wantLabels.length).toBeGreaterThan(1);
    const kinds: Record<string, number> = { KIND_PLAIN: 0, KIND_OVERBAR: 1, KIND_SUBSCRIPT: 2, KIND_SUPERSCRIPT: 3 };
    expect(sheet.labels).toEqual(
      wantLabels.map((l) => ({
        x: l.x ?? 0,
        y: l.y ?? 0,
        height: l.height ?? 0,
        rotationDeg: l.rotationDeg ?? 0,
        maxWidth: l.maxWidth ?? 0,
        width: l.width ?? 0,
        text: l.text ?? "",
        justify: l.justify ?? "",
        color: l.color ?? "",
        group: l.group ?? 0,
        mirror: l.mirror ?? false,
        runs: ((l.runs ?? []) as { text?: string; kind?: string }[]).map((r) => ({ text: r.text ?? "", kind: kinds[r.kind ?? "KIND_PLAIN"] })),
        ...(l.kind ? { textKind: l.kind } : {}),
        ...(l.refDes ? { refDes: l.refDes } : {}),
        ...(l.fontFamily ? { fontFamily: l.fontFamily } : {}),
      })),
    );
    expect(sheet.labels.filter((l) => l.fontFamily).length).toBeGreaterThan(1);
    expect(sheet.labels.filter((l) => l.textKind).length).toBeGreaterThan(1);
    expect(sheet.labels.filter((l) => l.refDes).length).toBeGreaterThan(1);
  });

  it("writes labels as the Go packer does (testpacked.labelColumns)", () => {
    const msg = fromBinary(PackedSheetSchema, new Uint8Array(readFileSync(join(dir, "packed_columns_twin.binpb"))));
    const mine = labelColumns(sheet.labels);
    expect(mine.strings).toEqual(msg.labelColumns?.strings);
    expect(Array.from(mine.records)).toEqual(Array.from(msg.labelColumns?.records ?? []));
    expect(mine.runs.map((r) => [r.label, r.runs.map((x) => [x.text, x.kind])])).toEqual(msg.labelColumns?.runs.map((r) => [r.label, r.runs.map((x) => [x.text, x.kind])]));
    expect(mine.fonts.map((f) => [f.label, f.fontFamily])).toEqual(msg.labelColumns?.fonts.map((f) => [f.label, f.fontFamily]));
    expect(mine.kinds).toEqual(msg.labelColumns?.kinds);
    expect(mine.refDes).toEqual(msg.labelColumns?.refDes);
  });

  it("writes keys as the Go packer does (testpacked.keyColumns)", () => {
    const msg = fromBinary(PackedSheetSchema, new Uint8Array(readFileSync(join(dir, "packed_columns_twin.binpb"))));
    const mine = keyColumns(sheet.keys);
    expect(mine.strings).toEqual(msg.keyColumns?.strings);
    expect(Array.from(mine.records)).toEqual(Array.from(msg.keyColumns?.records ?? []));
  });
});
