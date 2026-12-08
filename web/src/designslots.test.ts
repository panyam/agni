import { describe, it, expect, vi, beforeEach } from "vitest";
import { create } from "@bufbuild/protobuf";
import { ArtifactSchema, ArtifactType } from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";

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

  it("writes an upload over the slot's artifact, then opens the design's current version under its packs", async () => {
    const go = vi.fn();
    const c = await storedFilesControl("designs/g", ["packs/house"], go, client(false));
    await c!.upload("board", { "g.kicad_pcb": new TextEncoder().encode("(kicad_pcb)") });
    expect(fake.updated).toEqual([{ name: "designs/g/artifacts/pcb", expectType: ArtifactType.BOARD }]);
    expect(go).toHaveBeenCalledWith("/designs/g/view?pack=house");
  });

  it("does not move the page when the server refuses the files", async () => {
    const go = vi.fn();
    const c = await storedFilesControl("designs/g", [], go, { ...client(false), listArtifacts: async () => Promise.reject(new Error("gone")) });
    await expect(c!.upload("board", { "g.kicad_pcb": new Uint8Array([1]) })).rejects.toThrow("gone");
    expect(go).not.toHaveBeenCalled();
  });
});
