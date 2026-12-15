// A person adds a datasheet from the workbench's landing page, then opens its page (agni issue 2578).
// The walk opens /datasheets/ on agnids, picks a PDF, creates the datasheet with no upload, and reads
// the push command the page prints. It runs that command for pages 1-2 of 3, the way the person would
// on their machine, then opens the datasheet's URL. The page says 2 of 3 pages are extracted with page
// 3 not yet, and that the PDF is not stored, since creating sent none. Attach PDF with the same file
// stores it, and the page renders it.
//
// The PDF is the synthetic one exercises/datasheets_push.py makes, and its pdf2doc stand-in reads it,
// so no vendor document and no docling are involved.

import { afterAll, beforeAll, describe, expect, it } from "vitest";
import type { Browser } from "playwright-core";
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { launch, withPage } from "./browser.js";
import { freePort, start, type Server } from "./childserver.js";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const helper = join(repoRoot, "exercises", "datasheets_push.py");

let browser: Browser;
let server: Server;
let lab: string;
let agnids: string;
let pdf: string;
let sha: string;

beforeAll(async () => {
  lab = mkdtempSync(join(tmpdir(), "agni-dslanding-"));
  for (const d of ["store", "uploads", "answers", "corpus"]) mkdirSync(join(lab, d));
  pdf = join(lab, "SYNTH0104.pdf");
  execFileSync("python3", ["-I", helper, "pdf", pdf, "3"]);
  sha = createHash("sha256").update(readFileSync(pdf)).digest("hex");

  // agnids is the datasheet module's binary, which the suite's setup does not build.
  agnids = join(lab, "agnids");
  execFileSync("go", ["build", "-o", agnids, "./cmd/agnids"], { cwd: join(repoRoot, "datasheet"), stdio: "inherit" });
  const port = await freePort();
  const base = `http://127.0.0.1:${port}`;
  server = await start({
    what: "agnids serve (the landing page)",
    command: agnids,
    args: [
      "serve",
      "--addr", `127.0.0.1:${port}`,
      "--store", `file://${join(lab, "store")}`,
      "--uploads", `file://${join(lab, "uploads")}`,
      "--answers-store", `file://${join(lab, "answers")}`,
      "--corpus", join(lab, "corpus"),
      "--web-dir", join(repoRoot, "datasheet", "web"),
    ],
    cwd: repoRoot,
    base,
    health: `${base}/healthz`,
  });
  browser = await launch();
}, 300_000);

afterAll(async () => {
  await browser?.close();
  await server?.stop();
});

describe("adding a datasheet from the landing page", () => {
  it("creates it, prints the push command, and opens its page with the gap and no PDF", async () => {
    await withPage(browser, async (page) => {
      await page.goto(`${server.base}/datasheets/`);
      await expect.poll(() => page.locator(".ld-title").textContent(), { timeout: 30_000 }).toBe("Which part?");
      expect(await page.locator("body").textContent()).not.toContain("Select a datasheet to scan.");
      await expect.poll(() => page.locator(".ld-needs-none").textContent()).toBe("No boards report needs yet.");

      await page.locator(".ld-file").setInputFiles(pdf);
      await expect.poll(() => page.locator(".ld-picked").textContent(), { timeout: 30_000 }).toBe(`SYNTH0104.pdf: 3 pages, sha256 ${sha}`);
      await page.locator(".ld-parts").fill("SYNTH0104PWR");
      await page.locator(".ld-maker-in").fill("Example Semiconductor");
      await page.locator(".ld-title-in").fill("SYNTH0104 translator");
      await page.getByRole("button", { name: "Create datasheet" }).click();

      const url = `${server.base}/datasheets/${sha}`;
      await expect.poll(() => page.locator(".ld-created-url").getAttribute("href")).toBe(url);
      const cmd = await page.locator(".ld-cmd").textContent();
      expect(cmd).toBe(`agnids push ${url} SYNTH0104.pdf --remote ${server.base} --pages 1-3`);

      // The person runs the command on their machine, for pages 1-2 only.
      const args = cmd!.split(" ").slice(1).map((a) => (a === "SYNTH0104.pdf" ? pdf : a === "1-3" ? "1-2" : a));
      execFileSync(agnids, [...args, "--pdf2doc", `python3 -I ${helper} pdf2doc`], { cwd: repoRoot, stdio: "inherit" });

      await page.goto(url);
      await expect.poll(() => page.locator(".pv-title").textContent(), { timeout: 30_000 }).toBe("SYNTH0104 translator");
      expect(await page.locator(".pv-extracted").textContent()).toBe("Pages 2 of 3 extracted: 1–2, 3 (not yet)");
      expect(await page.locator(".pv-nopdf-label").textContent()).toBe("PDF not stored here.");
      // With no PDF, an extracted page shows its words where they sit.
      await expect.poll(() => page.locator(".pv-text").first().textContent()).toBe("SYNTH0104 page 1");
      await page.locator(".pv-next").click();
      await page.locator(".pv-next").click();
      await expect.poll(() => page.locator(".pv-nopage").textContent()).toBe("Page 3 is not extracted yet, and this server does not keep the PDF.");

      // Attaching the same PDF stores it, and the page renders it.
      await page.locator(".pv-attach input").setInputFiles(pdf);
      await expect.poll(() => page.locator(".pv-attach-ok").textContent(), { timeout: 30_000 }).toBe("Attached SYNTH0104.pdf.");
      await expect.poll(() => page.locator(".pv-sheet canvas").count(), { timeout: 30_000 }).toBe(1);
      expect(await page.locator(".pv-nopdf").count()).toBe(0);

      // The landing page now finds the part, with its datasheet.
      await page.goto(`${server.base}/datasheets/`);
      await page.locator(".ld-search-input").fill("synth0104");
      await expect.poll(() => page.locator(".ld-result .ld-part").getAttribute("href"), { timeout: 30_000 }).toBe(`/datasheets/${sha}`);
      expect(await page.locator(".ld-ds .ld-ds-pages").textContent()).toBe("Pages 2 of 3 extracted");
    });

    // The same URL still answers an API client with the record.
    const json = execFileSync("curl", ["-fsS", "-H", "Accept: application/json", `${server.base}/datasheets/${sha}`]).toString();
    expect(JSON.parse(json)).toMatchObject({ name: `datasheets/${sha}`, pagesPresent: 2, pdfStored: true });
  }, 600_000);
});
