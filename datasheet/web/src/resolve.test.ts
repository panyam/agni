import { describe, it, expect } from "vitest";
import { create } from "@bufbuild/protobuf";
import { Code, ConnectError } from "@connectrpc/connect";
import { DatasheetSchema, type Datasheet } from "./gen/agni/v1/param/listing_pb.js";
import { findDocument, pickListed, sameMpn, type PushedRow } from "./resolve.js";

function row(pdf: string, extra: { kind?: string; title?: string; document?: string; sourceUrl?: string } = {}): Datasheet {
  return create(DatasheetSchema, { pdf, document: `mount://ds/${pdf}`, kind: "datasheet", ...extra });
}

describe("pickListed", () => {
  it("opens the one document the listing names", () => {
    const got = pickListed("RP2040", [row("rp2040/rp2040-datasheet.pdf")]);
    expect(got).toMatchObject({ kind: "open", mount: "ds", path: "rp2040/rp2040-datasheet.pdf" });
  });

  it("lists several, the datasheet ahead of its errata", () => {
    const got = pickListed("LM1117", [
      row("ti/LM1117-errata.pdf", { kind: "errata", title: "A" }),
      row("ti/LM1117.pdf", { title: "Z" }),
    ]);
    expect(got.kind).toBe("choose");
    if (got.kind !== "choose") return;
    expect(got.rows.map((r) => r.path)).toEqual(["ti/LM1117.pdf", "ti/LM1117-errata.pdf"]);
  });

  it("names the source when the listed document is not mounted here", () => {
    const got = pickListed("AD2428", [row("adi/AD2428.pdf", { document: "", sourceUrl: "https://example.com/ad2428.pdf" })]);
    expect(got).toEqual({
      kind: "none",
      why: "The listing names a document for AD2428, but this server does not mount it (it comes from https://example.com/ad2428.pdf).",
    });
  });

  it("says so when the listing names nothing", () => {
    expect(pickListed("XYZ", [])).toEqual({ kind: "none", why: "The corpus listing names no document for XYZ." });
  });
});

describe("findDocument", () => {
  it("asks the listing by variant", async () => {
    const asked: string[] = [];
    const got = await findDocument(
      { listDatasheets: async (r) => (asked.push(r.variant), { datasheets: [row("rp2040/ds.pdf")] }) },
      "RP2040",
    );
    expect(asked).toEqual(["RP2040"]);
    expect(got.kind).toBe("open");
  });

  it("reads a server with no listing as none, with the fix", async () => {
    const got = await findDocument(
      {
        listDatasheets: async () => {
          throw new ConnectError("no listing", Code.Unimplemented);
        },
      },
      "RP2040",
    );
    expect(got).toEqual({ kind: "none", why: "This server has no corpus listing. Start agnids serve with --corpus." });
  });

  it("passes any other failure on", async () => {
    const boom = new ConnectError("down", Code.Unavailable);
    await expect(
      findDocument(
        {
          listDatasheets: async () => {
            throw boom;
          },
        },
        "RP2040",
      ),
    ).rejects.toBe(boom);
  });
});

// A datasheet pushed with agnids push has no mount, so the listing can't open it. The page then asks
// the pushed datasheets by part (agni issue 2595).
describe("findDocument over pushed datasheets", () => {
  const ID = "e".repeat(64);
  const nothing = { listDatasheets: async () => ({ datasheets: [] as Datasheet[] }) };
  const pushed = (rows: PushedRow[], asked: string[] = []) => ({
    listDatasheets: async (r: { filter: string }) => (asked.push(r.filter), { datasheets: rows }),
  });

  it("opens the pushed datasheet naming the part when the listing opens nothing", async () => {
    const asked: string[] = [];
    const got = await findDocument(
      nothing,
      "FUSB302BMPX",
      pushed(
        [
          { name: `datasheets/${"f".repeat(64)}`, title: "FUSB302B rev 5", pdfUri: "" },
          { name: `datasheets/${ID}`, title: "FUSB302B", fileName: "FUSB302B-D.PDF", pdfUri: `/datasheets/pushed/${ID}/pdf` },
        ],
        asked,
      ),
    );
    expect(asked).toEqual(['part = "FUSB302BMPX"']);
    expect(got).toEqual({ kind: "pushed", ds: { id: ID, label: "FUSB302B-D.PDF", title: "FUSB302B", pdfUri: `/datasheets/pushed/${ID}/pdf` } });
  });

  it("prefers a document the listing opens", async () => {
    const asked: string[] = [];
    const got = await findDocument({ listDatasheets: async () => ({ datasheets: [row("rp2040/ds.pdf")] }) }, "RP2040", pushed([], asked));
    expect(got.kind).toBe("open");
    expect(asked).toEqual([]);
  });

  it("says neither names the part", async () => {
    const got = await findDocument(nothing, "XYZ", pushed([]));
    expect(got).toEqual({ kind: "none", why: "The corpus listing names no document for XYZ. No pushed datasheet names XYZ either." });
  });

  it("reads a server keeping no pushed datasheets as the listing's answer", async () => {
    const got = await findDocument(nothing, "XYZ", {
      listDatasheets: async () => {
        throw new ConnectError("no store", Code.FailedPrecondition);
      },
    });
    expect(got).toEqual({ kind: "none", why: "The corpus listing names no document for XYZ." });
  });
});

describe("sameMpn", () => {
  it("ignores case and surrounding spaces", () => {
    expect(sameMpn(" rp2040 ", "RP2040")).toBe(true);
    expect(sameMpn("RP2040", "RP2350")).toBe(false);
  });
});
