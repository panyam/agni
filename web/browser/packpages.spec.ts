// A symbol pack's and a module's pages each make and edit their record through a draft, with no CLI
// (agni issue 2683). The walk starts a server with no packs and no modules. It makes symbol pack Lab
// symbols from its list page, adds devices/res.sym through the pack's draft, sees it marked while the
// pack is unchanged, and commits it. It makes module house from its list page, is refused an edit
// whose text does not parse with the clause the server names in the modal, saves a good one and commits it.
// SCREENSHOT_DIR keeps a screenshot of each page and modal it reaches.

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

const res = `v {xschem version=3.4.5 file_version=1.2}
K {type=resistor
format="@name @pinlist @value"
template="name=R1 value=1k"}
B 5 -2.5 -32.5 2.5 -27.5 {name=P dir=inout}
B 5 -2.5 27.5 2.5 32.5 {name=M dir=inout}
`;

const rule = 'pmic_rail(?n: net) :- net.rail(?n), str.prefix(?n, "PMIC_");\n';

beforeAll(async () => {
  const store = mkdtempSync(join(tmpdir(), "agni-packpages-store-"));
  const uploads = mkdtempSync(join(tmpdir(), "agni-packpages-uploads-"));
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agni serve (symbol pack and module pages)",
    command: inject("agniBin"),
    args: ["serve", "--addr", `127.0.0.1:${port}`, "--store", pathToFileURL(store).href, "--uploads", pathToFileURL(uploads).href, "--web-dir", "web"],
    cwd: repoRoot,
    base,
    health: base,
  });
  browser = await launch();
}, 120_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

describe("a symbol pack's pages", () => {
  it("makes a pack, adds a symbol through its draft and commits it", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/symbolPacks/`);
      await page.locator("[data-action=new-symbolPack]").click();
      const made = page.getByTestId("new-symbolPack");
      await made.locator("[name=title]").fill("Lab symbols");
      await made.getByText("More").click();
      await shot(page, "new-symbol-pack.png");
      await made.locator("[data-action=save]").click();
      await page.waitForURL(/\/symbolPacks\/lab-symbols$/);
      await expect.poll(() => page.getByTestId("symbol-pack-source").textContent()).toBe("its own files");
      await shot(page, "symbol-pack-overview.png");

      await page.goto(`${server.base}/symbolPacks/lab-symbols/symbols`);
      await page.locator("[data-action=new-symbol]").click();
      const modal = page.getByTestId("symbol-modal");
      await modal.locator("[name=file]").setInputFiles({ name: "res.sym", mimeType: "text/plain", buffer: Buffer.from(res) });
      await modal.locator("[name=key]").fill("devices/res.sym");
      await shot(page, "symbol-modal.png");
      await modal.locator("[data-action=save]").click();
      await modal.waitFor({ state: "detached" });
      await expect.poll(() => page.locator("[data-name='devices/res.sym'] [data-mark]").textContent()).toBe("added in draft");
      expect(await page.getByTestId("draft-bar").textContent()).toContain("1 change, not yet in the symbol pack");
      await shot(page, "symbol-pack-symbols.png");

      // The pack answers nothing until the draft commits.
      const before = (await rpc("SymbolPackService/ListSymbols", { parent: "symbolPacks/lab-symbols" })) as { symbols?: unknown[] };
      expect(before.symbols ?? []).toHaveLength(0);

      await page.goto(`${server.base}/symbolPacks/lab-symbols/draft`);
      await expect.poll(() => page.locator("[data-testid=draft-ops] tbody tr").count()).toBe(1);
      await shot(page, "symbol-pack-draft.png");
      await page.locator("[data-action=commit]").click();
      await expect.poll(() => page.getByTestId("symbolPack-status").textContent()).toContain("Committed as");
      const after = (await rpc("SymbolPackService/GetSymbol", { name: "symbolPacks/lab-symbols/symbols/devices%2Fres.sym" })) as { key: string; content: string };
      expect(after.key).toBe("devices/res.sym");
      expect(Buffer.from(after.content, "base64").toString()).toBe(res);
    });
  }, 120_000);
});

describe("a module's pages", () => {
  it("makes a module, is refused text that does not parse, and commits an edit", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/modules/`);
      await page.locator("[data-action=new-module]").click();
      const made = page.getByTestId("new-module");
      await made.locator("[name=path]").fill("house");
      await made.locator("[name=text]").fill(rule);
      await made.locator("[data-action=save]").click();
      await page.waitForURL(/\/modules\/house$/);
      await expect.poll(() => page.getByTestId("module-path").textContent()).toBe("house");
      await shot(page, "module-overview.png");

      await page.locator("[data-action=edit-module]").click();
      const modal = page.getByTestId("module-modal");
      await modal.locator("[name=text]").fill(rule + "broken(:- .\n");
      await modal.locator("[data-action=save]").click();
      // jaala names the clause it refused, not a line.
      await expect.poll(() => page.getByTestId("module-modal-error").textContent()).toContain('"broken(:- ." is a goal');
      await shot(page, "module-refused.png");

      const io = 'io_rail(?n: net) :- net.rail(?n), str.prefix(?n, "IO_");\n';
      await modal.locator("[name=text]").fill(rule + io);
      await modal.locator("[data-action=save]").click();
      await modal.waitFor({ state: "detached" });
      await expect.poll(() => page.getByTestId("module-text").textContent()).toContain("io_rail");
      expect(await page.getByTestId("draft-bar").textContent()).toContain("1 change, not yet in the module");
      const before = (await rpc("ModuleService/GetModule", { name: "modules/house" })) as { config: { text: string } };
      expect(before.config.text).not.toContain("io_rail");

      await page.locator("[data-action=commit]").click();
      await expect.poll(() => page.getByTestId("module-status").textContent()).toContain("Committed as");
      const after = (await rpc("ModuleService/GetModule", { name: "modules/house" })) as { config: { text: string } };
      expect(after.config.text).toBe(rule + io);
    });
  }, 120_000);
});
