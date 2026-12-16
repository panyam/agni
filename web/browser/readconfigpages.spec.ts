// A lexicon's, a BOM mapping's and a part list's pages each edit their record through a draft (agni
// issues 2646, 2651, 2665, 2677). The walk keeps lexicon, mapping and part list lab on a server
// through the API, then drives each page as a person does. On the lexicon it adds key zone and two
// assignments, sees each marked while the lexicon is unchanged, is refused a removal of zone naming
// the assignment that sets it, undoes one change on the draft page and commits the rest. On the
// mapping it sets the quantity column and commits it. On the part list it approves an alternate maker
// for a part and commits it. SCREENSHOT_DIR keeps a screenshot of each page it reaches. These pages
// took over the library page's sections in agni issue 2677.

import { afterAll, beforeAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { mkdirSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { launch, withPage } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const shots = process.env.SCREENSHOT_DIR ?? "";

let browser: Browser;
let server: Server;

async function shot(page: Page, name: string): Promise<void> {
  if (!shots) return;
  mkdirSync(shots, { recursive: true });
  await page.screenshot({ path: join(shots, name), fullPage: true });
}

// rpc calls the server's API as Connect JSON and returns the answer.
async function rpc(method: string, body: unknown): Promise<Record<string, unknown>> {
  const r = await fetch(`${server.base}/agni.v1.webapi.${method}`, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  const out = (await r.json()) as Record<string, unknown>;
  if (!r.ok) throw new Error(`${method}: ${JSON.stringify(out)}`);
  return out;
}

beforeAll(async () => {
  const store = mkdtempSync(join(tmpdir(), "agni-readconfig-store-"));
  const uploads = mkdtempSync(join(tmpdir(), "agni-readconfig-uploads-"));
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agni serve (read config pages)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `127.0.0.1:${port}`, "--store", pathToFileURL(store).href, "--uploads", pathToFileURL(uploads).href, "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
  browser = await launch();
  await rpc("LexiconService/CreateLexicon", { lexiconId: "lab", lexicon: { title: "Lab", lexicon: { assign: [{ name: "i2c", nameIs: "SDA", sets: { bus: "i2c" } }] } } });
  await rpc("BomMappingService/CreateBomMapping", { bomMappingId: "lab", bomMapping: { title: "Lab", mapping: { refDesColumn: "Ref", mpnColumn: "MPN" } } });
  await rpc("PartListService/CreatePartList", { partListId: "lab", partList: { title: "Lab" } });
}, 120_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

describe("a lexicon's page", () => {
  it("edits keys and assignments into one draft, refuses a key an assignment sets, undoes one change and commits the rest", async () => {
    await withPage(browser, async (page) => {
      const lex = `${server.base}/lexicons/lab`;
      await page.goto(lex);
      await page.getByTestId("lexicon-overview").waitFor();
      expect(await page.getByTestId("draft-bar").textContent()).toContain("No draft.");
      await shot(page, "lexicon-overview.png");

      await page.goto(`${lex}/keys`);
      await page.locator("[data-action=new-key]").click();
      const key = page.getByTestId("key-modal");
      await key.locator("[name=name]").fill("zone");
      await key.locator("[name=type]").selectOption("enum");
      await key.locator("[name=values]").fill("io, core");
      await key.locator("[data-action=save]").click();
      await key.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-name=zone] [data-mark]").textContent()).toBe("added in draft");

      await page.goto(`${lex}/assignments`);
      for (const [name, match] of [
        ["io-bank", "^IO_"],
        ["core-bank", "^CORE_"],
      ]) {
        await page.locator("[data-action=new-assignment]").click();
        const assign = page.getByTestId("assignment-modal");
        await assign.locator("[name=name]").fill(name);
        await assign.locator("[name=match]").fill(match);
        await assign.locator("[name=sets]").fill(name === "io-bank" ? "zone=io" : "zone=core");
        await assign.locator("[data-action=save]").click();
        await assign.waitFor({ state: "detached" });
        await expect.poll(() => page.locator(`[data-name=${name}] [data-mark]`).textContent()).toBe("added in draft");
      }
      expect(await page.getByTestId("draft-bar").textContent()).toContain("3 changes, not yet in the lexicon");
      await shot(page, "lexicon-assignments.png");

      // The lexicon itself has none of the three until the draft commits.
      const before = (await rpc("LexiconService/GetLexicon", { name: "lexicons/lab" })) as { lexicon: { assign: unknown[] } };
      expect(before.lexicon.assign).toHaveLength(1);

      await page.goto(`${lex}/keys`);
      await page.locator("[data-name=zone] [data-action=remove]").click();
      const confirm = page.getByTestId("confirm-remove");
      await confirm.locator("[data-action=save]").click();
      await expect.poll(() => page.getByTestId("confirm-remove-error").textContent()).toContain("sets key zone");
      await shot(page, "lexicon-remove-refused.png");
      await confirm.locator("[data-action=cancel]").click();

      await page.goto(`${lex}/draft`);
      await expect.poll(() => page.locator("[data-testid=draft-ops] tbody tr").count()).toBe(3);
      await shot(page, "lexicon-draft.png");
      // Undo takes back core-bank, the last operation, and keeps the key and io-bank.
      await page.locator("[data-testid=draft-ops] tbody tr").last().locator("[data-action=undo]").click();
      await expect.poll(() => page.locator("[data-testid=draft-ops] tbody tr").count()).toBe(2);

      await page.locator("[data-action=commit]").click();
      await expect.poll(() => page.getByTestId("lexicon-status").textContent()).toContain("Committed as");
      expect(await page.getByTestId("draft-bar").textContent()).toContain("No draft.");
      const after = (await rpc("LexiconService/GetLexicon", { name: "lexicons/lab" })) as { lexicon: { assign: { name: string }[]; keys: Record<string, unknown> } };
      expect(after.lexicon.assign.map((a) => a.name)).toEqual(["i2c", "io-bank"]);
      expect(Object.keys(after.lexicon.keys)).toEqual(["zone"]);
    });
  }, 120_000);
});

describe("a BOM mapping's page", () => {
  it("sets a column into a draft and commits it", async () => {
    await withPage(browser, async (page) => {
      const m = `${server.base}/bomMappings/lab`;
      await page.goto(m);
      await page.locator("[data-action=edit-bom]").click();
      const bom = page.getByTestId("bom-modal");
      await bom.locator("[name=quantityColumn]").fill("Qty");
      await bom.locator("[data-action=save]").click();
      await bom.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-field=quantityColumn] td:nth-child(2)").textContent()).toBe("Qty changed in draft");
      await shot(page, "bom-mapping.png");
      const before = (await rpc("BomMappingService/GetBomMapping", { name: "bomMappings/lab" })) as { mapping: Record<string, string> };
      expect(before.mapping.quantityColumn).toBeUndefined();

      await page.locator("[data-action=commit]").click();
      await expect.poll(() => page.getByTestId("bomMapping-status").textContent()).toContain("Committed as");
      const after = (await rpc("BomMappingService/GetBomMapping", { name: "bomMappings/lab" })) as { mapping: Record<string, string> };
      expect(after.mapping.quantityColumn).toBe("Qty");
      expect(after.mapping.mpnColumn).toBe("MPN");
    });
  }, 120_000);
});

describe("a part list's page", () => {
  // agni issue 2665: a person approves Samsung's 100 nF cap as an alternate, and the list approves
  // both makers once the draft commits.
  it("approves an alternate for a part, marks it in the draft and commits it", async () => {
    await withPage(browser, async (page) => {
      const list = `${server.base}/partLists/lab`;
      await page.goto(list);
      await page.getByTestId("approved-parts-table").waitFor();
      await page.locator("[data-action=new-approved-part]").click();
      const modal = page.getByTestId("approved-part-modal");
      await modal.locator("[name=partNumber]").fill("CAP-100N");
      await modal.locator("[name=mpn-0]").fill("GRM155R61H104KE14D");
      await modal.locator("[name=manufacturer-0]").fill("Murata");
      await modal.locator("[data-action=add-source]").click();
      await modal.locator("[name=mpn-1]").fill("CL05B104KB5NNNC");
      await modal.locator("[name=manufacturer-1]").fill("Samsung");
      await modal.getByText("More").click();
      await shot(page, "approved-part-modal.png");
      await modal.locator("[data-action=save]").click();
      await modal.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-name=CAP-100N] [data-mark]").textContent()).toBe("added in draft");
      expect(await page.locator("[data-name=CAP-100N] td:nth-child(2)").textContent()).toBe("GRM155R61H104KE14D (Murata), CL05B104KB5NNNC (Samsung)");
      await shot(page, "approved-parts.png");

      const before = (await rpc("PartListService/ListApprovedParts", { parent: "partLists/lab" })) as { approvedParts?: unknown[] };
      expect(before.approvedParts ?? []).toHaveLength(0);

      await page.goto(`${list}/draft`);
      await page.locator("[data-action=commit]").click();
      await expect.poll(() => page.getByTestId("partList-status").textContent()).toContain("Committed as");
      const after = (await rpc("PartListService/ListApprovedParts", { parent: "partLists/lab" })) as { approvedParts: { part: { partNumber: string; sources: { mpn: string }[] } }[] };
      expect(after.approvedParts.map((p) => [p.part.partNumber, p.part.sources.map((s) => s.mpn)])).toEqual([["CAP-100N", ["GRM155R61H104KE14D", "CL05B104KB5NNNC"]]]);
    });
  }, 120_000);
});
