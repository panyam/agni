import { describe, expect, it, vi } from "vitest";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { OverlayConfigSchema } from "@panyam/agni-client/gen/agni/v1/webapi/config_pb";
import { SnapshotUnavailableSchema, SnapshotUnavailable_Reason, type Snapshot } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { SnapshotRegistry, recoveringInterceptor, type RegistryOptions } from "./snapshots.js";

// A registry over recorded SnapshotService calls, minting ids in order.
function registry(options: RegistryOptions = {}) {
  const ingests: unknown[] = [];
  const updates: unknown[] = [];
  let n = 0;
  const calls = {
    ingest: vi.fn(async (req: { snapshotId?: string }) => {
      ingests.push(req);
      return { name: `snapshots/${req.snapshotId}` } as Snapshot;
    }),
    updateSnapshot: vi.fn(async (req: unknown) => {
      updates.push(req);
      return {} as Snapshot;
    }),
  };
  return { reg: new SnapshotRegistry(calls, () => `id${++n}`, options), calls, ingests, updates };
}

const conv = create(OverlayConfigSchema, { config: { conventions: { name: "acme" } } });

describe("SnapshotRegistry", () => {
  it("ingests a design once per config, under an id the page minted", async () => {
    const { reg, ingests } = registry();
    expect(await reg.of("mount://m/b.edn")).toBe("snapshots/id1");
    expect(await reg.of("mount://m/b.edn")).toBe("snapshots/id1");
    expect(await reg.of("mount://m/b.edn", conv)).toBe("snapshots/id2");
    expect(await reg.of("mount://m/b.edn", create(OverlayConfigSchema, { config: { conventions: { name: "acme" } } }))).toBe("snapshots/id2");
    expect(ingests).toEqual([
      { snapshot: { uri: "mount://m/b.edn", overlay: undefined }, snapshotId: "id1" },
      { snapshot: { uri: "mount://m/b.edn", overlay: conv }, snapshotId: "id2" },
    ]);
    expect(reg.uriOf("snapshots/id2")).toBe("mount://m/b.edn");
  });

  // A design compared against the page's own is read by its name too, so a serving replica reads it
  // prepared, with its project (agni issue 2566).
  it("reads a uri named as a stored design's entry by the design's name", async () => {
    const { reg, ingests } = registry();
    reg.nameDesign("mount://uploads/bb/r3/bb.kicad_sch", "designs/bb");
    await reg.of("mount://uploads/bb/r3/bb.kicad_sch");
    await reg.of("mount://uploads/other/o.kicad_sch");
    expect((ingests as { snapshot: unknown }[]).map((i) => i.snapshot)).toEqual([
      { design: "designs/bb", ruleSets: [], overlay: undefined },
      { uri: "mount://uploads/other/o.kicad_sch", overlay: undefined },
    ]);
  });

  it("forgets an ingest that failed, so the next ask tries again", async () => {
    const { reg, calls } = registry();
    calls.ingest.mockRejectedValueOnce(new Error("unreadable"));
    await expect(reg.of("mount://m/b.edn")).rejects.toThrow("unreadable");
    expect(await reg.of("mount://m/b.edn")).toBe("snapshots/id2");
  });

  it("reads the board under the snapshot it already holds", async () => {
    const { reg, ingests } = registry();
    await reg.readBoard("mount://m/b.edn");
    expect(ingests).toEqual([
      { snapshot: { uri: "mount://m/b.edn", overlay: undefined }, snapshotId: "id1" },
      { snapshot: { uri: "mount://m/b.edn", overlay: undefined }, snapshotId: "id1", readBoard: true },
    ]);
  });

  it("ingests a missing snapshot again under its id, and updates a stale one", async () => {
    const { reg, ingests, updates } = registry();
    const name = await reg.of("mount://m/b.edn", conv);
    expect(await reg.recover(name, SnapshotUnavailable_Reason.MISSING)).toBe(true);
    expect(ingests[1]).toEqual({ snapshot: { uri: "mount://m/b.edn", overlay: conv }, snapshotId: "id1" });
    expect(await reg.recover(name, SnapshotUnavailable_Reason.STALE)).toBe(true);
    expect(updates).toEqual([{ snapshot: { name, uri: "mount://m/b.edn", overlay: conv } }]);
    // As a control, a snapshot this page never ingested is left alone.
    expect(await reg.recover("snapshots/other", SnapshotUnavailable_Reason.MISSING)).toBe(false);
  });
});

describe("SnapshotRegistry on a page attaching a board", () => {
  it("names the board on every ingest, board read and recovery (agni issue 1367)", async () => {
    const { reg, ingests, updates } = registry({ board: "mount://m/odb/gateway-layout" });
    const name = await reg.of("mount://m/odb/gateway.edn");
    await reg.readBoard("mount://m/odb/gateway.edn");
    await reg.recover(name, SnapshotUnavailable_Reason.STALE);
    const def = { uri: "mount://m/odb/gateway.edn", overlay: undefined, boardUri: "mount://m/odb/gateway-layout" };
    expect(ingests).toEqual([
      { snapshot: def, snapshotId: "id1" },
      { snapshot: def, snapshotId: "id1", readBoard: true },
    ]);
    expect(updates).toEqual([{ snapshot: { name, ...def } }]);
  });

  it("names no board when the page attaches none", async () => {
    const { reg, ingests } = registry();
    await reg.of("mount://m/x.edn");
    expect(ingests).toEqual([{ snapshot: { uri: "mount://m/x.edn", overlay: undefined }, snapshotId: "id1" }]);
  });
});

describe("SnapshotRegistry on a page reading a stored design by name", () => {
  it("names the design and its rule sets for the page's own file, and reads any other file by uri (agni issue 1697)", async () => {
    const { reg, ingests, updates } = registry({ board: "mount://m/other.kicad_pcb", design: { uri: "mount://uploads/bb/r/schematic/bb.kicad_sch", name: "designs/bb", ruleSets: ["rulesets/jetson"] } });
    const own = await reg.of("mount://uploads/bb/r/schematic/bb.kicad_sch", conv);
    await reg.of("mount://uploads/old/r/schematic/old.kicad_sch");
    expect(ingests).toEqual([
      { snapshot: { design: "designs/bb", ruleSets: ["rulesets/jetson"], overlay: conv }, snapshotId: "id1" },
      { snapshot: { uri: "mount://uploads/old/r/schematic/old.kicad_sch", overlay: undefined, boardUri: "mount://m/other.kicad_pcb" }, snapshotId: "id2" },
    ]);
    expect(reg.uriOf(own)).toBe("mount://uploads/bb/r/schematic/bb.kicad_sch");
    await reg.recover(own, SnapshotUnavailable_Reason.STALE);
    expect(updates).toEqual([{ snapshot: { name: own, design: "designs/bb", ruleSets: ["rulesets/jetson"], overlay: conv } }]);
  });
});

describe("SnapshotRegistry on a page reading designs whole", () => {
  it("asks every ingest, board read and recovery for the netlist read whole (agni issue 1102)", async () => {
    const { reg, ingests, updates } = registry({ flatten: true });
    const name = await reg.of("mount://m/b.edn");
    await reg.readBoard("mount://m/b.edn");
    await reg.recover(name, SnapshotUnavailable_Reason.MISSING);
    await reg.recover(name, SnapshotUnavailable_Reason.STALE);
    expect(ingests).toEqual([
      { snapshot: { uri: "mount://m/b.edn", overlay: undefined, flattenHierarchy: true }, snapshotId: "id1" },
      { snapshot: { uri: "mount://m/b.edn", overlay: undefined, flattenHierarchy: true }, snapshotId: "id1", readBoard: true },
      { snapshot: { uri: "mount://m/b.edn", overlay: undefined, flattenHierarchy: true }, snapshotId: "id1" },
    ]);
    expect(updates).toEqual([{ snapshot: { name, uri: "mount://m/b.edn", overlay: undefined, flattenHierarchy: true } }]);
  });

  it("leaves the field out on a page that does not ask", async () => {
    const { reg, ingests } = registry();
    await reg.readBoard("mount://m/b.edn");
    for (const req of ingests) expect((req as { snapshot: object }).snapshot).not.toHaveProperty("flattenHierarchy");
    expect(ingests).toHaveLength(2);
  });
});

describe("recoveringInterceptor", () => {
  const unavailable = (code: Code, name: string, reason: SnapshotUnavailable_Reason) =>
    new ConnectError("snapshot", code, undefined, [{ desc: SnapshotUnavailableSchema, value: { name, reason } }]);

  it("asks again once the registry has made the snapshot answerable", async () => {
    const { reg, ingests } = registry();
    const name = await reg.of("mount://m/b.edn");
    const next = vi.fn().mockRejectedValueOnce(unavailable(Code.NotFound, name, SnapshotUnavailable_Reason.MISSING)).mockResolvedValueOnce("answer");
    const call = recoveringInterceptor(() => reg)(next as never);
    expect(await call({} as never)).toBe("answer");
    expect(next).toHaveBeenCalledTimes(2);
    expect(ingests).toHaveLength(2);
  });

  it("passes on an error that names no snapshot, and one about a missing file", async () => {
    const { reg } = registry();
    const notFound = new ConnectError("no such file", Code.NotFound);
    const next = vi.fn().mockRejectedValue(notFound);
    await expect(recoveringInterceptor(() => reg)(next as never)({} as never)).rejects.toBe(notFound);
    expect(next).toHaveBeenCalledTimes(1);
  });

  it("asks only once more, so a snapshot that stays missing is reported", async () => {
    const { reg } = registry();
    const name = await reg.of("mount://m/b.edn");
    const err = unavailable(Code.NotFound, name, SnapshotUnavailable_Reason.MISSING);
    const next = vi.fn().mockRejectedValue(err);
    await expect(recoveringInterceptor(() => reg)(next as never)({} as never)).rejects.toBe(err);
    expect(next).toHaveBeenCalledTimes(2);
  });
});
