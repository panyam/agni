// Publishing into a mounted folder from the browse page (agni issues 2005, 2006). The spec starts an
// in-memory S3 (tools/fakes3) holding one schematic under boards/gw, and `agni serve` with a local
// account, carol, whom a write grant names. The server mounts the bucket's boards/ prefix and signs
// its writes as itself. Carol signs in, opens the folder, and drops two files on "Publish here". The
// page says the board is new and the sheet is replaced. Someone else then changes the sheet in the
// bucket, so her publish is refused and nothing is written, and the page reads the folder again.
// Her second publish lands both files.

import { afterAll, beforeAll, describe, expect, it, inject } from "vitest";
import type { Browser } from "playwright-core";
import { execFileSync } from "node:child_process";
import { mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { launch, withPage } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const password = "carol's long password";

let browser: Browser;
let s3: Server;
let server: Server;

const object = (key: string) => `${s3.base}/designs/${key}`;
async function putObject(key: string, body: string): Promise<void> {
  const r = await fetch(object(key), { method: "PUT", body });
  if (!r.ok) throw new Error(`PUT ${key}: ${r.status}`);
}
async function getObject(key: string): Promise<string | null> {
  const r = await fetch(object(key));
  return r.ok ? r.text() : null;
}

beforeAll(async () => {
  const bin = join(mkdtempSync(join(tmpdir(), "agni-fakes3-")), "fakes3");
  execFileSync("go", ["build", "-o", bin, "./tools/fakes3"], { cwd: repoRoot });
  const s3Port = await freePort();
  s3 = await start({
    what: "fakes3",
    command: bin,
    args: ["-addr", `127.0.0.1:${s3Port}`, "-bucket", "designs"],
    cwd: repoRoot,
    base: `http://127.0.0.1:${s3Port}`,
    health: `http://127.0.0.1:${s3Port}/`,
  });
  await putObject("boards/gw/gw.kicad_sch", "(kicad_sch)");

  const store = pathToFileURL(mkdtempSync(join(tmpdir(), "agni-publish-store-"))).href;
  const uploads = pathToFileURL(mkdtempSync(join(tmpdir(), "agni-publish-uploads-"))).href;
  execFileSync(inject("agniBin"), ["users", "add", "carol", "--store", store, "--password-stdin"], { input: `${password}\n`, cwd: repoRoot });
  const ops = execFileSync(inject("agniBin"), ["token", "create", "ops", "--store", store], { cwd: repoRoot }).toString().trim().split("\n")[0];
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  const env = { ...process.env, AWS_ACCESS_KEY_ID: "AKIAFAKE", AWS_SECRET_ACCESS_KEY: "fake-secret", AWS_REGION: "us-east-1" };
  server = await start({
    what: "agni serve (publish)",
    command: inject("agniBin"),
    args: [
      "serve", "--addr", `127.0.0.1:${port}`, "--auth", "tokens", "--local-accounts", "--store", store, "--uploads", uploads,
      "--s3-endpoint", s3.base, "--grant-write", "s3://designs/boards=local:carol", "--web-dir", "web",
    ],
    cwd: repoRoot,
    env,
    base,
    health: `${base}/healthz`,
  });
  execFileSync(inject("agniBin"), ["mounts", "add", "boards", "s3://designs/boards", "--remote", base], { cwd: repoRoot, env: { ...env, AGNI_TOKEN: ops } });
  browser = await launch();
}, 180_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
  await s3?.stop();
});

describe("publishing into a mounted folder", () => {
  it("says what a drop adds and replaces, refuses it when the folder changed, and publishes on the second try", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/mounts/boards/gw/`);
      await page.waitForURL((u) => u.pathname === "/signin");
      await page.locator("#username").fill("carol");
      await page.locator("#password").fill(password);
      await page.locator('form[action="/signin/local"] button[type="submit"]').click();
      await page.waitForURL((u) => u.pathname.startsWith("/mounts/boards/gw"), { timeout: 60_000 });

      const panel = page.getByTestId("publish-here");
      await panel.waitFor({ timeout: 60_000 });
      await page.getByTestId("publish-files-files").setInputFiles([
        { name: "gw.kicad_sch", mimeType: "text/plain", buffer: Buffer.from("(kicad_sch (version 2))") },
        { name: "gw.kicad_pcb", mimeType: "text/plain", buffer: Buffer.from("(kicad_pcb)") },
      ]);
      await page.getByTestId("publish-review").waitFor();
      expect(await page.getByTestId("publish-adds").textContent()).toContain("gw.kicad_pcb");
      expect(await page.getByTestId("publish-replaces").textContent()).toContain("gw.kicad_sch");

      await putObject("boards/gw/gw.kicad_sch", "(kicad_sch (edited elsewhere))");
      await page.getByTestId("publish-send").click();
      await expect.poll(() => page.getByTestId("publish-status").textContent(), { timeout: 30_000 }).toContain("changed since you looked");
      expect(await getObject("boards/gw/gw.kicad_pcb")).toBeNull();
      expect(await getObject("boards/gw/gw.kicad_sch")).toBe("(kicad_sch (edited elsewhere))");

      await page.getByTestId("publish-send").click();
      await expect.poll(() => page.getByTestId("folder-status").textContent(), { timeout: 30_000 }).toContain("Published 2 files");
      expect(await getObject("boards/gw/gw.kicad_sch")).toBe("(kicad_sch (version 2))");
      expect(await getObject("boards/gw/gw.kicad_pcb")).toBe("(kicad_pcb)");
    });
  }, 180_000);
});
