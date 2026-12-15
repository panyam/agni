// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { render } from "solid-js/web";
import { Code, ConnectError } from "@connectrpc/connect";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { Landing, type LandingDeps } from "./landing.jsx";
import type { CatalogClients, ListedDs, StoredDs } from "./landingdata.js";
import type { CreateCall } from "./adddatasheet.js";
import { makePdf } from "./testpdf.js";
import { createHash } from "node:crypto";

// The landing page over fake sources (agni issue 2578). Each source names parts its own way, and the
// search merges them into one row per part with the part's state in words.

const TXB_ID = "a".repeat(64);
const SYN_ID = "b".repeat(64);

function stored(over: Partial<StoredDs>): StoredDs {
  return { name: "", title: "", maker: "", pageCount: 0, covers: [], variants: [], sourceUrl: "", pdfStored: true, pagesPresent: 0, ...over };
}
function listed(over: Partial<ListedDs>): ListedDs {
  return { pdf: "", document: "", title: "", vendor: "", kind: "datasheet", covers: [], variants: [], sourceUrl: "", ...over };
}

// sources is one part in each state, and one on no board that only the listing names.
function sources(): CatalogClients {
  return {
    store: {
      listDatasheets: vi.fn(async () => ({
        datasheets: [
          stored({ name: `datasheets/${TXB_ID}`, title: "TXB0104 voltage translator", maker: "Texas Instruments", pageCount: 50, pagesPresent: 41, covers: ["TXB0104"], variants: ["TXB0104PWR", "TXB0104RUTR"] }),
          stored({ name: `datasheets/${SYN_ID}`, title: "SYNTH0104", pageCount: 45, variants: ["SYNTH0104PWR"] }),
        ],
        nextPageToken: "",
      })),
    },
    listing: {
      listDatasheets: vi.fn(async () => ({
        datasheets: [
          listed({ pdf: "nxp/NTS0102.pdf", document: "mount://ds/nxp/NTS0102.pdf", title: "NTS0102", vendor: "NXP", variants: ["NTS0102GT"] }),
          listed({ pdf: "nxp/NTS0104.pdf", document: "https://example.com/NTS0104.pdf", title: "NTS0104", vendor: "NXP", variants: ["NTS0104BQ"] }),
        ],
      })),
    },
    specs: { listPartSpecs: vi.fn(async () => ({ specs: [{ mpn: "NTS0102GT", manufacturer: "NXP" }], nextPageToken: "" })) },
    drafts: {
      listDrafts: vi.fn(async () => ({
        drafts: [{ mpn: "TXB0104PWR", documentUris: [], updatedBy: "ana@example.com", updateTime: timestampFromDate(new Date("2026-12-10T09:00:00Z")), spec: { manufacturer: "Texas Instruments" } }],
      })),
    },
  };
}

function mount(over: Partial<LandingDeps> = {}): HTMLElement {
  const el = document.createElement("div");
  document.body.appendChild(el);
  const deps: LandingDeps = {
    browse: () => {},
    catalog: sources(),
    needs: null,
    countPages: async () => 0,
    create: async () => {
      throw new Error("no create in this test");
    },
    origin: "https://ds.example",
    copy: async () => {},
    ...over,
  };
  render(() => <Landing deps={deps} />, el);
  return el;
}

function search(el: HTMLElement, q: string): void {
  const input = el.querySelector(".ld-search-input") as HTMLInputElement;
  input.value = q;
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

// rows reads each result as "part | maker | badge; badge -> href".
function rows(el: HTMLElement): string[] {
  return [...el.querySelectorAll(".ld-result")].map((li) => {
    const a = li.querySelector(".ld-part") as HTMLAnchorElement;
    const maker = li.querySelector(".ld-maker")?.textContent ?? "";
    const states = [...li.querySelectorAll(".ld-badge")].map((b) => b.textContent).join("; ");
    return `${a.textContent} | ${maker} | ${states} -> ${a.getAttribute("href")}`;
  });
}

beforeEach(() => document.body.replaceChildren());

describe("the landing page's search", () => {
  it("asks every source once, drafts with no document named", async () => {
    const c = sources();
    mount({ catalog: c });
    await vi.waitFor(() => expect(c.drafts.listDrafts).toHaveBeenCalled());
    expect(c.drafts.listDrafts).toHaveBeenCalledWith({ documentUri: "" });
    expect(c.listing.listDatasheets).toHaveBeenCalledWith({ variant: "" });
    expect(c.store.listDatasheets).toHaveBeenCalledTimes(1);
    expect(c.specs.listPartSpecs).toHaveBeenCalledTimes(1);
  });

  it("merges the sources into one row per part, with its state", async () => {
    const el = mount();
    await vi.waitFor(() => expect(el.querySelector(".ld-loading")).toBeNull());
    search(el, "TXB0104");
    await vi.waitFor(() => expect(rows(el).length).toBe(2));
    expect(rows(el)).toEqual([
      `TXB0104PWR | Texas Instruments | Draft by ana@example.com, 2026-12-10; Datasheet pushed -> /datasheets/${TXB_ID}`,
      `TXB0104RUTR | Texas Instruments | Datasheet pushed, no spec yet -> /datasheets/${TXB_ID}`,
    ]);
  });

  it("finds parts on no board, and opens a listed document or resolves the part", async () => {
    const el = mount();
    await vi.waitFor(() => expect(el.querySelector(".ld-loading")).toBeNull());
    search(el, "nts01");
    await vi.waitFor(() => expect(rows(el).length).toBe(2));
    expect(rows(el)).toEqual([
      "NTS0102GT | NXP | Published spec; Datasheet listed -> /datasheets/mounts/ds/nxp/NTS0102.pdf",
      // The listing names this one's document at a vendor URL, which the workbench cannot open, so
      // the part's resolve page says so and offers the tree.
      "NTS0104BQ | NXP | Datasheet listed, no spec yet -> /datasheets/resolve/NTS0104BQ",
    ]);
  });

  it("finds a datasheet by its title", async () => {
    const el = mount();
    await vi.waitFor(() => expect(el.querySelector(".ld-loading")).toBeNull());
    search(el, "voltage translator");
    await vi.waitFor(() => expect(rows(el).length).toBe(2));
    expect(rows(el)[0]).toContain(`/datasheets/${TXB_ID}`);
  });

  it("offers the part's resolve page when nothing matches", async () => {
    const el = mount();
    await vi.waitFor(() => expect(el.querySelector(".ld-loading")).toBeNull());
    search(el, "LM1117");
    await vi.waitFor(() => expect(el.querySelector(".ld-none")).toBeTruthy());
    expect(el.querySelector(".ld-none")?.textContent).toContain("No part or datasheet matches LM1117.");
    expect(el.querySelector(".ld-resolve")?.getAttribute("href")).toBe("/datasheets/resolve/LM1117");
  });

  // A server with no corpus has no listing and no drafts. The other sources still answer, and the
  // page says which it lacks.
  it("says which sources the server lacks, and searches the rest", async () => {
    const c = sources();
    c.listing.listDatasheets = async () => {
      throw new ConnectError("no listing", Code.Unimplemented);
    };
    c.drafts.listDrafts = async () => {
      throw new ConnectError("no corpus", Code.FailedPrecondition);
    };
    const el = mount({ catalog: c });
    await vi.waitFor(() => expect(el.querySelectorAll(".ld-source-note").length).toBe(2));
    expect([...el.querySelectorAll(".ld-source-note")].map((n) => n.textContent)).toEqual([
      "This server keeps no corpus listing.",
      "This server keeps no drafts.",
    ]);
    search(el, "SYNTH");
    await vi.waitFor(() => expect(rows(el)).toEqual([`SYNTH0104PWR |  | Datasheet pushed, no spec yet -> /datasheets/${SYN_ID}`]));
  });
});

// needRow is a part the boards need data for, from the rpc's answer.
const needRow = (mpn: string, maker: string, symbols: string[], checksBlocked: number, boards: string[]) => ({ mpn, maker, symbols, checksBlocked, boards });

describe("the parts the boards need data for", () => {
  it("lists the rpc's rows in its order, each opening the part's resolve page", async () => {
    const asked: boolean[] = [];
    const el = mount({
      needs: async ({ allRevisions }) => {
        asked.push(allRevisions);
        return {
          parts: allRevisions
            ? [needRow("NTS0102GT", "NXP", ["VIH"], 1, ["jetson-carrier"])]
            : [
                needRow("TXB0104PWR", "Texas Instruments", ["VCCA", "VIH"], 4, ["jetson-carrier", "sensor-board"]),
                needRow("NTS0104BQ", "", ["VIL"], 4, ["jetson-carrier"]),
                needRow("NTS0102GT", "NXP", ["VIH"], 1, ["jetson-carrier"]),
              ],
        };
      },
    });
    const needs = () =>
      [...el.querySelectorAll(".ld-need")].map((li) =>
        [".ld-part", ".ld-maker", ".ld-symbols", ".ld-blocked", ".ld-boards"].map((c) => li.querySelector(c)?.textContent ?? "").join(" | ") +
        " -> " +
        li.querySelector(".ld-part")?.getAttribute("href"),
      );
    await vi.waitFor(() => expect(needs().length).toBe(3));
    expect(needs()).toEqual([
      "TXB0104PWR | Texas Instruments | VCCA, VIH | 4 checks blocked | jetson-carrier, sensor-board -> /datasheets/resolve/TXB0104PWR/VCCA?maker=Texas+Instruments",
      "NTS0104BQ |  | VIL | 4 checks blocked | jetson-carrier -> /datasheets/resolve/NTS0104BQ/VIL",
      "NTS0102GT | NXP | VIH | 1 check blocked | jetson-carrier -> /datasheets/resolve/NTS0102GT/VIH?maker=NXP",
    ]);
    // The latest revision of each series by default, and every revision when asked.
    expect(asked).toEqual([false]);
    const all = el.querySelector(".ld-all-revs") as HTMLInputElement;
    all.checked = true;
    all.dispatchEvent(new Event("change", { bubbles: true }));
    await vi.waitFor(() => expect(needs().length).toBe(1));
    expect(asked).toEqual([false, true]);
  });

  it("says no boards report needs when the server has no such rpc", async () => {
    const el = mount({
      needs: async () => {
        throw new ConnectError("unknown method", Code.Unimplemented);
      },
    });
    await vi.waitFor(() => expect(el.querySelector(".ld-needs-none")?.textContent).toBe("No boards report needs yet."));
    expect(el.querySelectorAll(".ld-need").length).toBe(0);
  });

  it("says the same with no rpc wired, and when the rpc answers no parts", async () => {
    const none = mount({ needs: null });
    const empty = mount({ needs: async () => ({ parts: [] }) });
    for (const el of [none, empty]) {
      await vi.waitFor(() => expect(el.querySelector(".ld-needs-none")?.textContent).toBe("No boards report needs yet."));
    }
  });
});

describe("a failing needs rpc", () => {
  it("says it failed, rather than that no boards report needs", async () => {
    const el = mount({
      needs: async () => {
        throw new ConnectError("database down", Code.Internal);
      },
    });
    await vi.waitFor(() => expect(el.querySelector(".ld-needs-none")?.textContent).toBe("Asking which parts the boards need failed (see console)."));
  });
});

describe("the drafts and datasheets lists", () => {
  it("lists every draft with who saved it and when, opening the datasheet it cites", async () => {
    const c = sources();
    c.drafts.listDrafts = async () => ({
      drafts: [
        { mpn: "NTS0102GT", documentUris: ["mount://ds/nxp/NTS0102.pdf"], updatedBy: "", updateTime: undefined, spec: { manufacturer: "NXP" } },
        { mpn: "TXB0104PWR", documentUris: [], updatedBy: "ana@example.com", updateTime: timestampFromDate(new Date("2026-12-10T09:00:00Z")), spec: { manufacturer: "" } },
      ],
    });
    const el = mount({ catalog: c });
    const drafts = () =>
      [...el.querySelectorAll(".ld-draft")].map((li) => `${li.querySelector(".ld-part")?.textContent} | ${li.querySelector(".ld-draft-by")?.textContent} -> ${li.querySelector(".ld-part")?.getAttribute("href")}`);
    await vi.waitFor(() => expect(drafts().length).toBe(2));
    expect(drafts()).toEqual([
      // A draft saved before drafts recorded who and when says only that it is a draft.
      "NTS0102GT | Draft -> /datasheets/mounts/ds/nxp/NTS0102.pdf",
      "TXB0104PWR | Draft by ana@example.com, 2026-12-10 -> /datasheets/resolve/TXB0104PWR",
    ]);
  });

  it("lists the pushed datasheets with their parts, pages extracted and PDF", async () => {
    const c = sources();
    const first = await c.store.listDatasheets({ pageSize: 0, pageToken: "" });
    first.datasheets[1].pdfStored = false;
    c.store.listDatasheets = async () => ({ datasheets: first.datasheets, nextPageToken: "" });
    const el = mount({ catalog: c });
    const ds = () =>
      [...el.querySelectorAll(".ld-ds")].map((li) =>
        [".ld-part", ".ld-ds-parts", ".ld-ds-pages", ".ld-ds-pdf"].map((k) => li.querySelector(k)?.textContent).join(" | ") + " -> " + li.querySelector(".ld-part")?.getAttribute("href"),
      );
    await vi.waitFor(() => expect(ds().length).toBe(2));
    expect(ds()).toEqual([
      `TXB0104 voltage translator | TXB0104PWR, TXB0104RUTR, TXB0104 | Pages 41 of 50 extracted | PDF stored -> /datasheets/${TXB_ID}`,
      `SYNTH0104 | SYNTH0104PWR | Pages 0 of 45 extracted | PDF not stored -> /datasheets/${SYN_ID}`,
    ]);
  });

  // A paged list is read to its end, so a team with many datasheets sees them all.
  it("reads every page of the pushed datasheets", async () => {
    const c = sources();
    const tokens: string[] = [];
    c.store.listDatasheets = async ({ pageToken }) => {
      tokens.push(pageToken);
      const n = tokens.length;
      return { datasheets: [stored({ name: `datasheets/${String(n).repeat(64)}`, title: `DS${n}` })], nextPageToken: n < 3 ? `t${n}` : "" };
    };
    const el = mount({ catalog: c });
    await vi.waitFor(() => expect(el.querySelectorAll(".ld-ds").length).toBe(3));
    expect(tokens).toEqual(["", "t1", "t2"]);
  });
});

// pickFile sets a file input's file, as a person picking one does.
function pickFile(input: HTMLInputElement, file: File): void {
  Object.defineProperty(input, "files", { configurable: true, value: [file] });
  input.dispatchEvent(new Event("change", { bubbles: true }));
}

function type(el: HTMLElement, sel: string, value: string): void {
  (el.querySelector(sel) as HTMLInputElement).value = value;
}

describe("adding a datasheet", () => {
  const pdf = makePdf(3);
  const sha = createHash("sha256").update(pdf).digest("hex");

  it("hashes and counts the picked PDF, creates the datasheet, and prints the push command", async () => {
    const counted: number[] = [];
    const calls: Parameters<CreateCall>[0][] = [];
    const copied: string[] = [];
    const el = mount({
      countPages: async (bytes) => {
        counted.push(bytes.byteLength);
        return 3;
      },
      create: async (req) => {
        calls.push(req);
        return stored({ name: `datasheets/${sha}`, pageCount: req.datasheet.pageCount, pagesPresent: 0, title: req.datasheet.title });
      },
      copy: async (t) => {
        copied.push(t);
      },
    });
    pickFile(el.querySelector(".ld-file") as HTMLInputElement, new File([pdf as BlobPart], "SYNTH0104 rev A.pdf", { type: "application/pdf" }));
    await vi.waitFor(() => expect(el.querySelector(".ld-picked")?.textContent).toBe(`SYNTH0104 rev A.pdf: 3 pages, sha256 ${sha}`));
    expect(counted).toEqual([pdf.byteLength]);

    type(el, ".ld-parts", "SYNTH0104PWR, SYNTH0104RUTR");
    type(el, ".ld-maker-in", "Synthetic Parts");
    type(el, ".ld-title-in", "SYNTH0104 translator");
    type(el, ".ld-source-in", "https://example.com/synth0104.pdf");
    (el.querySelector(".ld-create") as HTMLButtonElement).click();

    await vi.waitFor(() => expect(el.querySelector(".ld-created")).toBeTruthy());
    expect(calls).toEqual([
      {
        datasheet: {
          contentHash: `sha256:${sha}`,
          pageCount: 3,
          title: "SYNTH0104 translator",
          maker: "Synthetic Parts",
          variants: ["SYNTH0104PWR", "SYNTH0104RUTR"],
          sourceUrl: "https://example.com/synth0104.pdf",
          fileName: "SYNTH0104 rev A.pdf",
        },
      },
    ]);
    const url = `https://ds.example/datasheets/${sha}`;
    expect(el.querySelector(".ld-created-url")?.getAttribute("href")).toBe(url);
    expect(el.querySelector(".ld-created")?.textContent).toContain("pages 0 of 3 extracted");
    const cmd = `agnids push ${url} 'SYNTH0104 rev A.pdf' --remote https://ds.example --pages 1-3`;
    expect(el.querySelector(".ld-cmd")?.textContent).toBe(cmd);
    (el.querySelector(".ld-copy") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(copied).toEqual([cmd]));
    expect(el.querySelector(".ld-copy")?.textContent).toBe("Copied");
  });

  it("shows the server's refusal", async () => {
    const el = mount({
      countPages: async () => 3,
      create: async () => {
        throw new ConnectError("writing a datasheet needs a signed-in caller, as publishing a spec does", Code.PermissionDenied);
      },
    });
    pickFile(el.querySelector(".ld-file") as HTMLInputElement, new File([pdf as BlobPart], "synth.pdf"));
    await vi.waitFor(() => expect(el.querySelector(".ld-picked")).toBeTruthy());
    (el.querySelector(".ld-create") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector(".ld-error")).toBeTruthy());
    expect(el.querySelector(".ld-error")?.textContent).toBe(
      "The server refused to create the datasheet: writing a datasheet needs a signed-in caller, as publishing a spec does. Creating a datasheet needs the permission publishing a spec does.",
    );
    expect(el.querySelector(".ld-created")).toBeNull();
  });

  // The resolve page links here with the part it found no datasheet for (agni issue 2595).
  it("fills in the part numbers /datasheets/?add= names", () => {
    const el = mount({ addParts: "FUSB302BMPX" });
    expect((el.querySelector(".ld-parts") as HTMLInputElement).value).toBe("FUSB302BMPX");
    const plain = mount();
    expect((plain.querySelector(".ld-parts") as HTMLInputElement).value).toBe("");
  });

  it("creates nothing until a PDF is read", () => {
    const el = mount();
    expect((el.querySelector(".ld-create") as HTMLButtonElement).disabled).toBe(true);
  });
});
