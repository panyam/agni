// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { render } from "solid-js/web";
import { Code, ConnectError } from "@connectrpc/connect";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";
import { Landing, type LandingDeps } from "./landing.jsx";
import type { CatalogClients, ListedDs, StoredDs } from "./landingdata.js";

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
  render(() => <Landing deps={{ browse: () => {}, catalog: sources(), ...over }} />, el);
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
    await vi.waitFor(() => expect(el.querySelector(".ld-note")).toBeNull());
    search(el, "TXB0104");
    await vi.waitFor(() => expect(rows(el).length).toBe(2));
    expect(rows(el)).toEqual([
      `TXB0104PWR | Texas Instruments | Draft by ana@example.com, 2026-12-10; Datasheet pushed -> /datasheets/${TXB_ID}`,
      `TXB0104RUTR | Texas Instruments | Datasheet pushed, no spec yet -> /datasheets/${TXB_ID}`,
    ]);
  });

  it("finds parts on no board, and opens a listed document or resolves the part", async () => {
    const el = mount();
    await vi.waitFor(() => expect(el.querySelector(".ld-note")).toBeNull());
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
    await vi.waitFor(() => expect(el.querySelector(".ld-note")).toBeNull());
    search(el, "voltage translator");
    await vi.waitFor(() => expect(rows(el).length).toBe(2));
    expect(rows(el)[0]).toContain(`/datasheets/${TXB_ID}`);
  });

  it("offers the part's resolve page when nothing matches", async () => {
    const el = mount();
    await vi.waitFor(() => expect(el.querySelector(".ld-note")).toBeNull());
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
