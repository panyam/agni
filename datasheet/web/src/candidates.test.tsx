// @vitest-environment jsdom
import { describe, it, expect, vi, beforeEach } from "vitest";
import { render } from "solid-js/web";
import { createSignal } from "solid-js";
import { create } from "@bufbuild/protobuf";
import { ProposeCandidatesResponseSchema, type ProposeCandidatesResponse } from "./gen/agni/v1/dsapi/datasheet_pb.js";
import { LimitKind } from "./gen/agni/v1/param/param_pb.js";
import { CandidatesPanel } from "./candidates.jsx";

// IOVDD's row in the RP2040 datasheet's Table 643, as derive reads it, and a retrieval hit that
// points at a passage with no value.
function answer(over: Partial<{ refused: number; extracted: boolean }> = {}): ProposeCandidatesResponse {
  return create(ProposeCandidatesResponseSchema, {
    extracted: over.extracted ?? true,
    refused: over.refused ?? 0,
    candidates: [
      {
        candidate: { citation: { page: 643, regionId: "p643.t1", row: 3, col: 4, quote: "3.63" }, source: "derived", confidence: 0.9 },
        parameter: { symbol: "IOVDD", limitKind: LimitKind.ABSOLUTE_MAX, value: { max: 3.63 }, unit: "V" },
      },
      {
        candidate: { citation: { page: 12, regionId: "p12.b4", row: -1, col: -1, quote: "IOVDD supplies the GPIO" }, source: "retrieval", confidence: 0.3 },
        parameter: { symbol: "IOVDD" },
      },
    ],
  });
}

function mountPanel(opts: { symbol?: string; extracted?: boolean; resp?: ProposeCandidatesResponse } = {}) {
  const el = document.createElement("div");
  document.body.appendChild(el);
  const propose = vi.fn(async (_s: string) => opts.resp ?? answer());
  const locate = vi.fn();
  const accept = vi.fn(async (_pc: unknown, _condition: string) => {});
  const [extracted, setExtracted] = createSignal(opts.extracted ?? true);
  render(
    () => <CandidatesPanel symbol={() => opts.symbol ?? "IOVDD"} extracted={extracted} propose={propose} locate={locate} accept={accept} />,
    el,
  );
  return { el, propose, locate, accept, setExtracted };
}

beforeEach(() => document.body.replaceChildren());

describe("candidates panel", () => {
  it("asks for the resolve request's symbol and shows each candidate with its citation", async () => {
    const { el, propose } = mountPanel();
    await vi.waitFor(() => expect(el.querySelectorAll(".cd-row").length).toBe(2));
    expect(propose).toHaveBeenCalledWith("IOVDD");
    const first = el.querySelector(".cd-row")!;
    expect(first.querySelector(".cd-val")?.textContent).toBe("max 3.63 V");
    expect(first.querySelector(".cd-kind")?.textContent).toBe("absolute maximum");
    expect(first.querySelector(".cd-cite")?.textContent).toBe("page 643, p643.t1 row 3 column 4");
    expect(first.querySelector(".cd-quote")?.textContent).toBe("3.63");
  });

  it("shows the cited region on the page", async () => {
    const { el, locate } = mountPanel();
    await vi.waitFor(() => expect(el.querySelector(".cd-cite")).toBeTruthy());
    (el.querySelector(".cd-cite") as HTMLButtonElement).click();
    expect(locate).toHaveBeenCalledWith(643, "p643.t1");
  });

  it("accepts a candidate under the condition the person names", async () => {
    const { el, accept } = mountPanel();
    await vi.waitFor(() => expect(el.querySelector(".cd-accept-btn")).toBeTruthy());
    const cond = el.querySelector(".cd-cond") as HTMLInputElement;
    cond.value = "TA = 25 °C";
    cond.dispatchEvent(new Event("input", { bubbles: true }));
    (el.querySelector(".cd-accept-btn") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(el.querySelector(".cd-done")).toBeTruthy());
    expect(accept).toHaveBeenCalledTimes(1);
    expect(accept.mock.calls[0][1]).toBe("TA = 25 °C");
  });

  it("offers no Accept for a passage with no value", async () => {
    const { el } = mountPanel();
    await vi.waitFor(() => expect(el.querySelectorAll(".cd-row").length).toBe(2));
    const second = el.querySelectorAll(".cd-row")[1];
    expect(second.querySelector(".cd-accept-btn")).toBeNull();
    expect(second.querySelector(".cd-hint")?.textContent).toContain("Transcribe it by hand");
  });

  it("counts the proposals the service refused", async () => {
    const { el } = mountPanel({ resp: answer({ refused: 2 }) });
    await vi.waitFor(() => expect(el.textContent).toContain("2 proposals were dropped, since the quote was not in the region cited."));
  });

  it("waits for a doc-IR, then asks", async () => {
    const { el, propose, setExtracted } = mountPanel({ extracted: false });
    expect(el.textContent).toContain("no doc-IR yet");
    expect(propose).not.toHaveBeenCalled();
    setExtracted(true);
    await vi.waitFor(() => expect(propose).toHaveBeenCalledWith("IOVDD"));
  });

  it("asks for nothing until a symbol is named, then asks for the one typed", async () => {
    const { el, propose } = mountPanel({ symbol: "" });
    expect(propose).not.toHaveBeenCalled();
    (el.querySelector(".cd-symbol") as HTMLInputElement).value = "VIN";
    (el.querySelector(".cd-propose") as HTMLButtonElement).click();
    await vi.waitFor(() => expect(propose).toHaveBeenCalledWith("VIN"));
  });
});
