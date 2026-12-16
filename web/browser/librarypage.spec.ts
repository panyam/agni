// A library's page edits its sections through one draft (agni issues 2646, 2651). The walk keeps
// library lab on a server through the API, then drives the page as a person does. It sets the BOM
// mapping's quantity column, adds key zone and an assignment that sets it, and sees each change marked
// in its table while the library itself is unchanged. A removal of zone is refused and names the
// assignment that sets it. The draft page lists the operations, Undo takes one back, and Commit makes
// the rest the library's next version, which the API then reads. SCREENSHOT_DIR keeps a screenshot of
// each page it reaches.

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
  const store = mkdtempSync(join(tmpdir(), "agni-librarypage-store-"));
  const uploads = mkdtempSync(join(tmpdir(), "agni-librarypage-uploads-"));
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agni serve (library page)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `127.0.0.1:${port}`, "--store", pathToFileURL(store).href, "--uploads", pathToFileURL(uploads).href, "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
  browser = await launch();
  await rpc("LibraryService/CreateLibrary", {
    libraryId: "lab",
    library: { title: "Lab", config: { bom: { refDesColumn: "Ref", mpnColumn: "MPN" }, lexicon: { assign: [{ name: "i2c", nameIs: "SDA", sets: { bus: "i2c" } }] } } },
  });
}, 120_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

describe("a library's page", () => {
  it("edits three sections into one draft, refuses a key an assignment sets, undoes one change and commits the rest", async () => {
    await withPage(browser, async (page) => {
      const lib = `${server.base}/libraries/lab`;
      await page.goto(lib);
      await page.getByTestId("library-overview").waitFor();
      expect(await page.getByTestId("draft-bar").textContent()).toContain("No draft.");
      await shot(page, "overview.png");

      await page.goto(`${lib}/bom-mapping`);
      await page.locator("[data-action=edit-bom]").click();
      const bom = page.getByTestId("bom-modal");
      await bom.locator("[name=quantityColumn]").fill("Qty");
      await bom.locator("[data-action=save]").click();
      await bom.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-field=quantityColumn] td:nth-child(2)").textContent()).toBe("Qty changed in draft");
      await shot(page, "bom-mapping.png");

      await page.goto(`${lib}/keys`);
      await page.locator("[data-action=new-key]").click();
      const key = page.getByTestId("key-modal");
      await key.locator("[name=name]").fill("zone");
      await key.locator("[name=type]").selectOption("enum");
      await key.locator("[name=values]").fill("io, core");
      await key.locator("[data-action=save]").click();
      await key.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-name=zone] [data-mark]").textContent()).toBe("added in draft");

      await page.goto(`${lib}/assignments`);
      await page.locator("[data-action=new-assignment]").click();
      const assign = page.getByTestId("assignment-modal");
      await assign.locator("[name=name]").fill("io-bank");
      await assign.locator("[name=match]").fill("^IO_");
      await assign.locator("[name=sets]").fill("zone=io");
      await assign.locator("[data-action=save]").click();
      await assign.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-name=io-bank] [data-mark]").textContent()).toBe("added in draft");
      expect(await page.getByTestId("draft-bar").textContent()).toContain("3 changes, not yet in the library");
      await shot(page, "assignments.png");

      // The library itself has none of the three until the draft commits.
      const before = (await rpc("LibraryService/GetLibrary", { name: "libraries/lab" })) as { config: { bom: Record<string, string>; lexicon: { assign: unknown[] } } };
      expect(before.config.bom.quantityColumn).toBeUndefined();
      expect(before.config.lexicon.assign).toHaveLength(1);

      await page.goto(`${lib}/keys`);
      await page.locator("[data-name=zone] [data-action=remove]").click();
      const confirm = page.getByTestId("confirm-remove");
      await confirm.locator("[data-action=save]").click();
      await expect.poll(() => page.getByTestId("confirm-remove-error").textContent()).toContain("assignment io-bank: sets key zone");
      await shot(page, "remove-refused.png");
      await confirm.locator("[data-action=cancel]").click();

      await page.goto(`${lib}/draft`);
      await expect.poll(() => page.locator("[data-testid=draft-ops] tbody tr").count()).toBe(3);
      await shot(page, "draft.png");
      // Undo takes back the BOM mapping change, the first operation, and keeps the other two.
      await page.locator("[data-testid=draft-ops] tbody tr").first().locator("[data-action=undo]").click();
      await expect.poll(() => page.locator("[data-testid=draft-ops] tbody tr").count()).toBe(2);

      await page.locator("[data-action=commit]").click();
      await expect.poll(() => page.getByTestId("library-status").textContent()).toContain("Committed as");
      expect(await page.getByTestId("draft-bar").textContent()).toContain("No draft.");
      const after = (await rpc("LibraryService/GetLibrary", { name: "libraries/lab" })) as { config: { bom: Record<string, string>; lexicon: { assign: { name: string }[]; keys: Record<string, unknown> } } };
      expect(after.config.lexicon.assign.map((a) => a.name)).toEqual(["i2c", "io-bank"]);
      expect(Object.keys(after.config.lexicon.keys)).toEqual(["zone"]);
      expect(after.config.bom.quantityColumn).toBeUndefined();
    });
  }, 120_000);
});
