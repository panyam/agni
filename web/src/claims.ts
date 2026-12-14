// The Properties panel's claims section (agni issue 2424). Imagine a reader who selects PMIC_IO_1V8
// on rev 2b. The name says 1.8 V, the intent row says 1.8 V, and the LDO's datasheet says 2.94 to
// 3.06 V. The section lists each claim with where it came from, and its agreement line says the
// intent disagrees with the datasheet. PropertyService.ExplainEntity answers, and this module only
// reads its answer into rows, the way `agni explain` prints it.

import type { ClaimLayer, ExplainEntityResponse } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { ClaimLayer as Layer } from "@panyam/agni-client/gen/agni/v1/webapi/properties_pb";
import { PropertySourceKind } from "@panyam/agni-client/gen/agni/v1/ir/ir_pb";

// ClaimRow is one claim as the section lists it.
export interface ClaimRow {
  key: string;
  // value is the value with its range, "1.8 (1.71 to 1.89)".
  value: string;
  // kind is "name", "declared" or "datasheet".
  kind: string;
  // producer names what made the claim, "assign:rail-volts".
  producer: string;
  // layer names the layer that made it, "project (properties)".
  layer: string;
  // standing is "counts", "beaten by assign:x" or "conflicts with assign:x".
  standing: string;
  counts: boolean;
  // assignment names the assignment behind the claim, "" when none made it. A click opens it in the
  // Pack panel.
  assignment: string;
  // shadowed lists the claims this one beat, each "key value by producer".
  shadowed: string[];
  // selector is an intent row's key when the row found the net by a selector rather than by its
  // name, such as "io_rail". It is "" otherwise.
  selector: string;
  // overlap marks a claim in an unresolved overlap, where two assignments set the key differently and
  // neither beats the other.
  overlap: boolean;
}

// AgreementLine is one key's agreement, said in words.
export interface AgreementLine {
  key: string;
  agrees: boolean;
  text: string;
}

// ClaimsState is the whole section.
export interface ClaimsState {
  rows: ClaimRow[];
  agreements: AgreementLine[];
}

// layerWord is a layer as one lower-case word, as LayerWord says it on the server.
export function layerWord(l: ClaimLayer): string {
  if (l === Layer.UNSPECIFIED) return "";
  return (Layer[l] ?? "").toLowerCase();
}

function kindWord(k: PropertySourceKind): string {
  switch (k) {
    case PropertySourceKind.DECLARED:
      return "declared";
    case PropertySourceKind.DATASHEET:
      return "datasheet";
    default:
      return "name";
  }
}

function num(f: number | undefined): string {
  return f === undefined ? "?" : String(f);
}

// claimValue is a value with its range when it has one, as `agni explain` prints it.
export function claimValue(value: string, min?: number, max?: number): string {
  if (min === undefined && max === undefined) return value;
  return `${value} (${num(min)} to ${num(max)})`;
}

// claimsState reads an ExplainEntity answer into the section. subject is the entity's name, so an
// intent row keyed by another name reads as one found by a selector.
export function claimsState(resp: ExplainEntityResponse, subject: string): ClaimsState {
  const shadowed = new Map<string, string[]>();
  for (const c of resp.claims) {
    const p = c.property;
    if (!p?.overriddenBy) continue;
    const list = shadowed.get(p.overriddenBy) ?? [];
    list.push(`${p.key} ${p.value} by ${p.source?.producer ?? ""}`);
    shadowed.set(p.overriddenBy, list);
  }
  const rows: ClaimRow[] = [];
  for (const c of resp.claims) {
    const p = c.property;
    if (!p) continue;
    const producer = p.source?.producer ?? "";
    let standing = "counts";
    if (p.conflictsWith) standing = `conflicts with ${p.conflictsWith}`;
    else if (p.overriddenBy) standing = `beaten by ${p.overriddenBy}`;
    const layer = layerWord(c.layer) + (c.layerName ? ` (${c.layerName})` : "");
    const intentKey = producer.startsWith("intent:") ? producer.slice("intent:".length) : "";
    rows.push({
      key: p.key,
      value: claimValue(p.value, p.min, p.max),
      kind: kindWord(p.source?.kind ?? PropertySourceKind.UNSPECIFIED),
      producer,
      layer,
      standing,
      counts: c.counts,
      assignment: c.assignment,
      shadowed: shadowed.get(producer) ?? [],
      selector: intentKey && intentKey !== subject ? intentKey : "",
      overlap: !!p.conflictsWith,
    });
  }
  const agreements = resp.agreements.map((a) => ({
    key: a.key,
    agrees: a.agrees,
    text: a.agrees ? `${a.key} agrees across ${a.kinds} kinds of claim` : `${a.key} disagrees: ${a.statement}`,
  }));
  return { rows, agreements };
}
