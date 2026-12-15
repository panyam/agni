// The library page imports a design from a private GitHub repo, connecting GitHub on the way (agni
// issues 2036, 2076). The server signs no one in and has a GitHub App that only connects. Nobody has
// connected GitHub yet, so the first import asks for a connection. The form opens /connect/github in
// a window of its own, the fake GitHub signs alice in and sends the window back, and the window says
// GitHub is connected and closes. The form imports again and opens the design's page, which names
// the repo, the ref and the commit.
//
// It reads agni's fake GitHub (tools/fakegithub), whose private repo holds a small KiCad schematic at
// one tag. SCREENSHOT_DIR keeps a screenshot of each page it reaches.

import { afterAll, beforeAll, describe, expect, it, inject } from "vitest";
import type { Browser, Page } from "playwright-core";
import { execFileSync } from "node:child_process";
import { mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve, dirname } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { launch, withPage } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const shots = process.env.SCREENSHOT_DIR ?? "";
const repo = "acme/board";
const tag = "1.1.2";
const clientID = "Iv1.import-walk";
const clientSecret = "import-walk-secret";

let browser: Browser;
let base: string;
let commit: string;
const servers: Server[] = [];

async function shot(page: Page, name: string): Promise<void> {
  if (!shots) return;
  mkdirSync(shots, { recursive: true });
  await page.screenshot({ path: join(shots, name), fullPage: true });
}

beforeAll(async () => {
  const dir = mkdtempSync(join(tmpdir(), "agni-import-walk-"));
  mkdirSync(join(dir, tag, "hw"), { recursive: true });
  writeFileSync(join(dir, tag, "hw", "board.kicad_sch"), readFileSync(join(repoRoot, "readers", "kicad", "testdata", "wirenet.kicad_sch"), "utf8"));
  const bin = join(dir, "fakegithub");
  execFileSync("go", ["build", "-o", bin, "./tools/fakegithub"], { cwd: repoRoot, stdio: "inherit" });
  const ghPort = await freePort();
  const answer = `http://127.0.0.1:${ghPort}`;
  servers.push(
    await start({
      what: "fakegithub",
      command: bin,
      args: ["--addr", `127.0.0.1:${ghPort}`, "--repo", repo, "--private", "--app", `${clientID}:${clientSecret}`, "--user", "alice", "--commit", `${tag}=${join(dir, tag)}`],
      cwd: repoRoot,
      base: answer,
      health: answer,
    }),
  );
  const gh = (await (await fetch(answer)).json()) as { api: string; raw: string; commits: Record<string, string> };
  commit = gh.commits[tag];

  const port = await freePort();
  base = `http://127.0.0.1:${port}`;
  const store = mkdtempSync(join(tmpdir(), "agni-import-store-"));
  const uploads = mkdtempSync(join(tmpdir(), "agni-import-uploads-"));
  servers.push(
    await start({
      what: "agni serve (import walk)",
      command: inject("agniBin"),
      args: [
        "serve", "--addr", `127.0.0.1:${port}`, "--store", pathToFileURL(store).href, "--uploads", pathToFileURL(uploads).href,
        "--github-api", gh.api, "--github-raw", gh.raw, "--github-client-id", clientID, "--github-client-secret", "env:AGNI_WALK_GITHUB_SECRET",
        "--connections-key", "env:AGNI_WALK_CONNECTIONS_KEY", "--web-dir", "web",
      ],
      cwd: repoRoot,
      env: { ...process.env, AGNI_WALK_GITHUB_SECRET: clientSecret, AGNI_WALK_CONNECTIONS_KEY: "5e".repeat(32) },
      base,
      health: base,
    }),
  );
  browser = await launch();
}, 180_000);

afterAll(async () => {
  await browser?.close();
  for (const s of servers.reverse()) await s.stop();
});

describe("importing a design from GitHub", () => {
  it(`connects GitHub in a window, imports ${repo}@${tag}, and opens the design`, async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${base}/designs/`);
      await page.getByTestId("new-btn").click();
      await page.locator('[data-source="github"]').click();
      const form = page.getByTestId("import-design");
      await form.locator('input[name="repo"]').fill(`https://github.com/${repo}`);
      await form.locator('input[name="ref"]').fill(tag);
      await form.locator('input[name="folder"]').fill("hw");
      await shot(page, "import-form.png");

      const popup = page.waitForEvent("popup", { timeout: 60_000 });
      await form.locator('button[type="submit"]').click();
      const connect = await popup;
      // The window ends on the callback page, says who connected, and closes itself.
      await connect.waitForEvent("close", { timeout: 60_000 });

      // The form asks for no id. The repo and folder name the design (agni issue 2568).
      await page.waitForURL(`${base}/designs/board-hw`, { timeout: 120_000 });
      const source = page.locator('tr[data-artifact="schematic"] .lb-source');
      await expect.poll(() => source.textContent(), { timeout: 60_000 }).toBe(`imported from github://${repo}@${tag} at ${commit.slice(0, 12)}`);
      await shot(page, "design-imported.png");
    });
  }, 300_000);
});
