import { describe, expect, it, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { ListKeyValuesResponseSchema, ListLensKeysResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { HighlightShape } from "./highlights.js";
import { LENS_HATCH, LENS_KEY_STORAGE, LENS_NONE, LENS_OTHER, LENS_PALETTE, LensPresenter, lensOf, paletteAvoidsFocus, type LensState } from "./lens.js";

function values(rows: [string, string, boolean?][]) {
  return create(ListKeyValuesResponseSchema, { nets: rows.map(([net, value, disagrees]) => ({ net, value, disagrees: !!disagrees })) });
}

describe("lensOf", () => {
  // The exercise board by domain: two values, a net with none, and a disagreement (agni issue 2425).
  it("colours each value, greys a net with none, and hatches a disagreement", () => {
    const l = lensOf("domain", values([["PMIC_IO_1V8", "io", true], ["PMIC_CORE_3V3", "core"], ["GND", ""]]));
    expect(l.legend.map((r) => [r.label, r.color, r.nets])).toEqual([
      ["core", LENS_PALETTE[0], 1],
      ["io", LENS_PALETTE[1], 1],
      ["no domain", LENS_NONE, 1],
      ["claims disagree", LENS_HATCH, 1],
    ]);
    expect(l.specs.map((s) => [s.nets, s.shape])).toEqual([
      [["PMIC_CORE_3V3"], HighlightShape.PATH],
      [["PMIC_IO_1V8"], HighlightShape.PATH],
      [["GND"], HighlightShape.PATH],
      [["PMIC_IO_1V8"], HighlightShape.HATCH],
    ]);
    expect(l.byNet.get("PMIC_IO_1V8")).toEqual({ value: "io", color: LENS_PALETTE[1] });
  });

  it("shows the eight most common values and folds the rest under other", () => {
    const rows: [string, string][] = [];
    for (let v = 0; v < 10; v++) for (let n = 0; n <= 10 - v; n++) rows.push([`N${v}_${n}`, `v${v}`]);
    const l = lensOf("bus", values(rows));
    expect(l.legend.slice(0, 8).map((r) => r.label)).toEqual(["v0", "v1", "v2", "v3", "v4", "v5", "v6", "v7"]);
    expect(l.legend[8]).toEqual({ label: "other (2 values)", color: LENS_OTHER, nets: 3 + 2 });
    expect(l.others).toBe(2);
    expect(l.specs).toHaveLength(9);
  });

  it("never colours a value with the focus magenta", () => {
    expect(paletteAvoidsFocus()).toBe(true);
    expect(LENS_PALETTE).toHaveLength(8);
  });
});

class MemStorage {
  m = new Map<string, string>();
  getItem(k: string) {
    return this.m.get(k) ?? null;
  }
  setItem(k: string, v: string) {
    this.m.set(k, v);
  }
  removeItem(k: string) {
    this.m.delete(k);
  }
}

describe("LensPresenter", () => {
  function harness(storage = new MemStorage()) {
    const states: LensState[] = [];
    const draw = vi.fn();
    const p = new LensPresenter({ setState: (s) => states.push(s) }, {
      snapshot: async () => "snapshots/s",
      listLensKeys: async () => create(ListLensKeysResponseSchema, { keys: [{ key: "domain", values: 2, nets: 2 }, { key: "role", values: 3, nets: 9 }] }),
      listKeyValues: async () => values([["PMIC_IO_1V8", "io"], ["PMIC_CORE_3V3", "core"]]),
      draw,
      storage: () => storage,
    });
    return { p, draw, storage, last: () => states[states.length - 1] };
  }

  it("keeps the chosen key per browser and colours by it on the next design", async () => {
    const h = harness();
    await h.p.reload();
    expect(h.last()).toMatchObject({ key: "", keys: [{ key: "domain", values: 2 }, { key: "role", values: 3 }] });
    await h.p.choose("domain");
    expect(h.storage.getItem(LENS_KEY_STORAGE)).toBe("domain");
    expect(h.last().legend.map((r) => r.label)).toEqual(["core", "io"]);
    const next = harness(h.storage);
    await next.p.reload();
    expect(next.last().key).toBe("domain");
    expect(next.draw.mock.lastCall?.[0]).toHaveLength(2);
    await next.p.choose("");
    expect(next.draw.mock.lastCall?.[0]).toEqual([]);
    expect(next.storage.getItem(LENS_KEY_STORAGE)).toBeNull();
  });

  it("drops a saved key the design does not offer", async () => {
    const storage = new MemStorage();
    storage.setItem(LENS_KEY_STORAGE, "zone");
    const h = harness(storage);
    await h.p.reload();
    expect(h.last().key).toBe("");
    expect(h.draw).toHaveBeenLastCalledWith([]);
  });
});
