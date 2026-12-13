import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { ArtifactSchema, ArtifactType } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { OperationSchema, OperationState } from "@panyam/agni-client/gen/agni/v1/webapi/operations_pb";
import type { OperationsClient } from "./preparing.js";

const fake = vi.hoisted(() => ({ features: [] as string[], updated: [] as unknown[] }));
vi.mock("./api.js", () => ({
  serverClient: () => ({ getServerInfo: async () => ({ features: fake.features }) }),
  designClient: () => ({
    updateArtifact: async (req: { artifact: { name: string }; expectType?: number }) => {
      fake.updated.push({ name: req.artifact.name, expectType: req.expectType });
      return {};
    },
  }),
  uploadsClient: () => ({ uploadBlobs: async () => undefined }),
  operationsClient: () => ({ listOperations: async () => ({ operations: [] }) }),
}));
import { forgetFeatures, storedFilesControl, type StoredClient } from "./designslots.jsx";

const client = (readOnly: boolean): StoredClient => ({
  getDesign: async () => ({ readOnly }),
  listArtifacts: async () => ({ artifacts: [create(ArtifactSchema, { name: "designs/g/artifacts/pcb", type: ArtifactType.BOARD })], nextPageToken: "" }),
});

beforeEach(() => {
  fake.features = ["design_files", "design_store"];
  fake.updated = [];
  forgetFeatures();
});

// agni issue 2219: the viewer changes a stored design's files only where the design page could.
describe("storedFilesControl", () => {
  it("offers no slots for a revision, a mounted design or a server that keeps no files", async () => {
    expect(await storedFilesControl("designs/g@v1", [], vi.fn(), client(false))).toBeUndefined();
    expect(await storedFilesControl("designs/g", [], vi.fn(), client(true))).toBeUndefined();
    fake.features = ["design_store"];
    forgetFeatures();
    expect(await storedFilesControl("designs/g", [], vi.fn(), client(false))).toBeUndefined();
  });

  it("writes an upload over the slot's artifact, then opens the design's current version under its rule sets", async () => {
    const go = vi.fn();
    const c = await storedFilesControl("designs/g", ["rulesets/house"], go, client(false));
    await c!.upload("board", { "g.kicad_pcb": new TextEncoder().encode("(kicad_pcb)") });
    expect(fake.updated).toEqual([{ name: "designs/g/artifacts/pcb", expectType: ArtifactType.BOARD }]);
    expect(go).toHaveBeenCalledWith("/designs/g/view?ruleset=house");
  });

  // agni issue 2318: the upload waits on the write's preparation before it opens the new version.
  it("opens the design only once its preparation is done, and stays when it failed", async () => {
    const ops = (end: OperationState): OperationsClient & { log: string[] } => {
      const log: string[] = [];
      let listed = 0;
      return {
        log,
        listOperations: async () => {
          listed++;
          // The first list is the page's pickup on load, before any upload.
          return { operations: listed === 1 ? [] : [create(OperationSchema, { name: "operations/1-a", design: "designs/g", state: OperationState.RUNNING })] };
        },
        waitOperation: async () => {
          log.push("waited");
          return create(OperationSchema, { name: "operations/1-a", design: "designs/g", state: end, error: "no board" });
        },
      };
    };
    const go = vi.fn((_u: string) => undefined);
    const done = ops(OperationState.DONE);
    const c = await storedFilesControl("designs/g", [], (u) => {
      done.log.push("opened");
      go(u);
    }, client(false), done);
    await c!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) });
    expect(done.log).toEqual(["waited", "opened"]);

    const failed = ops(OperationState.FAILED);
    const stay = vi.fn();
    const f = await storedFilesControl("designs/g", [], stay, client(false), failed);
    await f!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) });
    expect(stay).not.toHaveBeenCalled();
    expect(f!.preparing!.words()).toBe("Preparing the design failed: no board");
  });

  it("does not move the page when the server refuses the files", async () => {
    const go = vi.fn();
    const c = await storedFilesControl("designs/g", [], go, { ...client(false), listArtifacts: async () => Promise.reject(new Error("gone")) });
    await expect(c!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) })).rejects.toThrow("gone");
    expect(go).not.toHaveBeenCalled();
  });
});
