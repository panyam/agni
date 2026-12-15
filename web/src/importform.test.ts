import { describe, expect, it } from "vitest";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import {
  AddOutcome,
  ArtifactImportSchema,
  ArtifactSchema,
  ArtifactSourceSchema,
  ConnectGitHubSchema,
  DesignRevisionSchema,
  ImportDesignResponseSchema,
  type ImportDesignResponse,
} from "@panyam/agni-client/gen/agni/v1/webapi/designs_pb";
import { connectUrl, importDesignId, importWithConnect, outcomeWords, type ImportRequest } from "./importform.js";
import { sourceWords } from "./librarypanels.js";

const req: ImportRequest = { designId: "bb", source: "acme/board", ref: "rev-b", folder: "hw" };

function needsGitHub(url: string): ConnectError {
  return new ConnectError("no GitHub connection of yours reads github://acme/board", Code.FailedPrecondition, undefined, [
    { desc: ConnectGitHubSchema, value: { source: "github://acme/board", url } },
  ]);
}

function imported(outcome: AddOutcome): ImportDesignResponse {
  return create(ImportDesignResponseSchema, {
    outcome,
    revision: create(DesignRevisionSchema, { imports: [create(ArtifactImportSchema, { source: "github://acme/board", ref: "rev-b", commit: "dfb41150cd63384f6af8" })] }),
  });
}

describe("importWithConnect", () => {
  it("opens the page the server names, and imports again once it says GitHub is connected", async () => {
    const calls: string[] = [];
    let first = true;
    const client = {
      importDesign: async () => {
        calls.push("import");
        if (first) {
          first = false;
          throw needsGitHub("/connect/github");
        }
        return imported(AddOutcome.ADDED);
      },
    };
    const r = await importWithConnect(client, req, async (url) => {
      calls.push(`connect ${url}`);
    });
    expect(calls).toEqual(["import", "connect /connect/github", "import"]);
    expect(r.outcome).toBe(AddOutcome.ADDED);
  });

  it("asks again only once, and leaves a second refusal to the caller", async () => {
    let imports = 0;
    const client = {
      importDesign: async (): Promise<ImportDesignResponse> => {
        imports++;
        throw needsGitHub("/connect/github");
      },
    };
    await expect(importWithConnect(client, req, async () => {})).rejects.toThrow("no GitHub connection");
    expect(imports).toBe(2);
  });

  it("connects nothing for an error with no page to connect at", async () => {
    let connects = 0;
    const client = {
      importDesign: async (): Promise<ImportDesignResponse> => {
        throw needsGitHub("");
      },
    };
    await expect(importWithConnect(client, req, async () => void connects++)).rejects.toThrow("no GitHub connection");
    expect(connects).toBe(0);
  });
});

describe("connectUrl", () => {
  it("reads the page from a failed precondition's detail, and nothing from another error", () => {
    expect(connectUrl(needsGitHub("/connect/github"))).toBe("/connect/github");
    expect(connectUrl(new ConnectError("no such ref", Code.NotFound))).toBe("");
    expect(connectUrl(new Error("offline"))).toBe("");
  });
});

describe("outcomeWords", () => {
  it("names the commit an import read, and whether it added a revision", () => {
    expect(outcomeWords(imported(AddOutcome.ADDED))).toBe("Imported at dfb41150cd63.");
    expect(outcomeWords(imported(AddOutcome.UPDATED))).toBe("Imported at dfb41150cd63, as a new revision.");
    expect(outcomeWords(imported(AddOutcome.UNCHANGED))).toBe("The design already holds these files, at dfb41150cd63.");
  });
});

describe("sourceWords", () => {
  it("names the repo, the ref and the commit of an imported artifact", () => {
    const a = create(ArtifactSchema, {
      source: create(ArtifactSourceSchema, {
        mount: "import-1a2b3c",
        readHash: "sha256:00",
        imported: create(ArtifactImportSchema, { source: "github://acme/board", ref: "rev-b", commit: "dfb41150cd63384f6af8" }),
      }),
    });
    expect(sourceWords(a)).toBe("imported from github://acme/board@rev-b at dfb41150cd63");
  });

  it("says when a push named a newer commit on the branch it was imported from", () => {
    const a = create(ArtifactSchema, {
      source: create(ArtifactSourceSchema, {
        readHash: "sha256:00",
        newerVersion: "494df4f246698c9e3a9a",
        imported: create(ArtifactImportSchema, { source: "github://acme/board", ref: "main", commit: "dfb41150cd63384f6af8" }),
      }),
    });
    expect(sourceWords(a)).toBe("imported from github://acme/board@main at dfb41150cd63; 494df4f24669 is newer, import again to read it");
  });
});

// agni issue 2568: the import form asks for no id. The repo and folder name the design, so an import
// of the same repo again adds a revision to the same design.
describe("importDesignId", () => {
  it("names the design by the repo, then the folder's last segment, in the server's id pattern", () => {
    expect(importDesignId("acme/board", "")).toBe("board");
    expect(importDesignId("acme/board", "hw")).toBe("board-hw");
    expect(importDesignId("Acme/Jetson_Board.git", "hw/Main Board/")).toBe("jetson_board-main-board");
    expect(importDesignId("acme/-x-", "")).toBe("x");
    expect(importDesignId("", "")).toBe("design");
  });
});
