// How big a selected part is on the board, for Properties (agni issue 2173). The host measures each
// part's footprint with geomath.FootprintExtent, as component.footprint_size does, so the panel and
// a query agree. This module reads the answer and writes the panel's rows.

import type { GetBoardFeaturesResponse } from "@panyam/agni-client/gen/agni/v1/webapi/design_view_pb";

// BoardPart is one placed part's footprint size along its own axes, in millimetres, the longer side
// first. courtyard is null when the part has none, and heightMm when the board gives no height.
export interface BoardPart {
  ref: string;
  side: "front" | "back";
  pads: [number, number];
  courtyard: [number, number] | null;
  heightMm: number | null;
}

// boardParts reads the parts of a GetBoardFeatures answer that asked for them.
export function boardParts(resp: Pick<GetBoardFeaturesResponse, "parts">): BoardPart[] {
  return resp.parts.map((p) => ({
    ref: p.refDes,
    side: p.side === "back" ? "back" : "front",
    pads: [p.lengthMm, p.widthMm],
    courtyard: p.courtyardLengthMm !== undefined && p.courtyardWidthMm !== undefined ? [p.courtyardLengthMm, p.courtyardWidthMm] : null,
    heightMm: p.heightMm ?? null,
  }));
}

// imperialCode reads a chip size code from a footprint's name, as KiCad's library writes one:
// `R_0402_1005Metric` gives "0402 (1005 metric)". It gives null for a name with no such pair.
export function imperialCode(name: string): string | null {
  const m = /(?:^|[_:])(\d{4})_(\d{4})Metric(?:$|_)/.exec(name);
  return m ? `${m[1]} (${m[2]} metric)` : null;
}

// FootprintState is what Properties knows of a part's size: undefined when nothing measures it, as
// on a design with no board, "unopened" until the page opens the board, null while the answer is on
// its way, and the part once it arrives, or "unplaced" when the board does not place it.
export type FootprintState = BoardPart | "unplaced" | "unopened" | null | undefined;

// footprintRows writes a part's footprint, size, body and side. name is the footprint the design
// names for the part, and may be empty.
export function footprintRows(name: string, state: FootprintState): { label: string; value: string }[] {
  const rows: { label: string; value: string }[] = [];
  if (name) {
    const code = imperialCode(name);
    rows.push({ label: "footprint", value: code ? `${name} · ${code}` : name });
  }
  if (state === undefined) return rows;
  if (state === null) return [...rows, { label: "size", value: "measuring…" }];
  if (state === "unopened") return [...rows, { label: "size", value: "open the board to measure it" }];
  if (state === "unplaced") return [...rows, { label: "size", value: "the board does not place it" }];
  const box = ([l, w]: [number, number]) => `${l.toFixed(3)} × ${w.toFixed(3)} mm`;
  const size = [`${box(state.pads)} over pads`, ...(state.courtyard ? [`courtyard ${box(state.courtyard)}`] : [])].join(" · ");
  rows.push(
    { label: "size", value: size },
    // No reader gives a body's length and width, so the body row says so rather than guess them from
    // the pads.
    { label: "body", value: state.heightMm === null ? "not given" : `${state.heightMm.toFixed(3)} mm tall · length and width not given` },
    { label: "side", value: state.side === "back" ? "bottom" : "top" },
  );
  return rows;
}
