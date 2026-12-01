import { describe, it, expect } from "vitest";
import { Code, ConnectError } from "@connectrpc/connect";
import { create } from "@bufbuild/protobuf";
import { BlobsMissingSchema } from "@panyam/agni-client/gen/agni/v1/webapi/snapshot_pb";
import { StatMountFilesResponseSchema, WriteMountFilesResponseSchema } from "@panyam/agni-client/gen/agni/v1/webapi/workspace_pb";
import { changedSince, planPublish, sendPublish, tooLarge, type PublishClient } from "./publish.js";

const bytes = (s: string) => new TextEncoder().encode(s);

// fakeMount is a folder holding files at versions, and records each call a publish makes.
function fakeMount(existing: Record<string, string>, maxBytes = 1 << 20) {
  const writes: Parameters<PublishClient["writeMountFiles"]>[0][] = [];
  const stats: string[][] = [];
  let missing: string[] = [];
  const ws: PublishClient = {
    statMountFiles: async ({ paths }) => {
      stats.push(paths);
      return create(StatMountFilesResponseSchema, { files: paths.map((path) => ({ path, version: existing[path] ?? "" })), maxBytes: BigInt(maxBytes) });
    },
    writeMountFiles: async (req) => {
      writes.push(req);
      if (missing.length) {
        const m = missing;
        missing = [];
        throw new ConnectError("contents missing", Code.FailedPrecondition, undefined, [{ desc: BlobsMissingSchema, value: { sha256: m } }]);
      }
      return create(WriteMountFilesResponseSchema, { written: req.files.map((f) => f.path), designs: ["designs/gw"] });
    },
  };
  return { ws, writes, stats, askFor: (h: string[]) => (missing = h) };
}

describe("planPublish", () => {
  it("says which files a dropped folder adds and which it replaces, under the folder, and leaves hidden files out", async () => {
    const m = fakeMount({ "gw.kicad_sch": '"0x1"' });
    const plan = await planPublish(m.ws, "boards", "gw", { "gw-1.2/gw.kicad_sch": bytes("sch"), "gw-1.2/gw.kicad_pcb": bytes("pcb!"), "gw-1.2/.DS_Store": bytes("x") });
    expect(plan.uri).toBe("mount://boards/gw");
    expect(m.stats).toEqual([["gw.kicad_pcb", "gw.kicad_sch"]]);
    expect(plan.adds).toEqual(["gw.kicad_pcb"]);
    expect(plan.replaces).toEqual(["gw.kicad_sch"]);
    expect(plan.bytes).toBe(7);
    expect(tooLarge(plan)).toBe("");
  });

  it("refuses a folder of only hidden files before asking the server anything", async () => {
    const m = fakeMount({});
    await expect(planPublish(m.ws, "boards", "gw", { ".DS_Store": bytes("x"), ".git/config": bytes("y") })).rejects.toThrow(/hidden/);
    expect(m.stats).toEqual([]);
  });
});

describe("sendPublish", () => {
  it("guards a replaced file by the version it had and a new one as absent, sending contents only when asked", async () => {
    const m = fakeMount({ "gw.kicad_sch": '"0x1"' });
    const plan = await planPublish(m.ws, "boards", "gw", { "gw.kicad_sch": bytes("sch"), "gw.kicad_pcb": bytes("pcb") });
    const sent: Uint8Array[][] = [];
    m.askFor([plan.manifest.files[0].sha256]);
    const got = await sendPublish(m.ws, { uploadBlobs: async ({ contents }) => sent.push(contents) }, plan, "rev 2");
    expect(got.designs).toEqual(["designs/gw"]);
    expect(sent).toEqual([[bytes("pcb")]]);
    expect(m.writes).toHaveLength(2);
    expect(m.writes[1].message).toBe("rev 2");
    expect(m.writes[1].files).toEqual([
      { path: "gw.kicad_pcb", sha256: plan.manifest.files[0].sha256, ifMatch: "", ifAbsent: true },
      { path: "gw.kicad_sch", sha256: plan.manifest.files[1].sha256, ifMatch: '"0x1"', ifAbsent: false },
    ]);
  });

  it("refuses a publish over the server's cap before it uploads or writes anything", async () => {
    const m = fakeMount({}, 4);
    const plan = await planPublish(m.ws, "boards", "", { "big.kicad_pcb": bytes("12345") });
    expect(tooLarge(plan)).toMatch(/over the/);
    let uploaded = false;
    await expect(sendPublish(m.ws, { uploadBlobs: async () => (uploaded = true) }, plan, "")).rejects.toThrow(/over the/);
    expect(uploaded).toBe(false);
    expect(m.writes).toEqual([]);
  });
});

describe("changedSince", () => {
  it("knows the server's abort for files changed since they were read", () => {
    expect(changedSince(new ConnectError("2 files changed", Code.Aborted))).toBe(true);
    expect(changedSince(new ConnectError("no", Code.PermissionDenied))).toBe(false);
  });
});
